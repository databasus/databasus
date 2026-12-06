package invitations

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/audit"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/lib/mailer"
	"databasus-backend/internal/modules/users"
	"databasus-backend/internal/modules/workspaces/internal/access"
	"databasus-backend/internal/modules/workspaces/internal/members"
	"databasus-backend/internal/modules/workspaces/internal/workspace"
)

type Deps struct {
	Repositories Repositories
	Transactor   *database.Transactor
	Clock        clock.Source
	AuditLog     *audit.Log
	Users        users.Module
	Authorizer   *access.Authorizer
	Workspaces   *workspace.Service
	Members      *members.Service
	Mailer       mailer.Sender
	Logger       *slog.Logger
	// PublicURL is the address an emailed link points to, empty when the operator set none.
	PublicURL string
}

type Service struct {
	repository *invitationRepository
	transactor *database.Transactor
	clock      clock.Source
	auditLog   *audit.Log
	users      users.Module
	authorizer *access.Authorizer
	workspaces *workspace.Service
	members    *members.Service
	mailer     mailer.Sender
	logger     *slog.Logger
	publicURL  string
}

func NewService(deps Deps) *Service {
	return &Service{
		repository: deps.Repositories.invitations,
		transactor: deps.Transactor,
		clock:      deps.Clock,
		auditLog:   deps.AuditLog,
		users:      deps.Users,
		authorizer: deps.Authorizer,
		workspaces: deps.Workspaces,
		members:    deps.Members,
		mailer:     deps.Mailer,
		logger:     deps.Logger,
		publicURL:  deps.PublicURL,
	}
}

// CreateInvitation checks permission before the mail settings, so an actor without the right learns
// nothing else. The email goes out only after the invitation is recorded, and a refused send keeps
// the invitation.
func (s *Service) CreateInvitation(
	ctx context.Context,
	actor users.Actor,
	creation Creation,
) (CreatedInvitation, error) {
	if !creation.Role.IsAssignable() {
		return CreatedInvitation{}, ErrRoleNotAssignable
	}

	temporaryName := strings.TrimSpace(creation.TemporaryName)
	if temporaryName == "" {
		return CreatedInvitation{}, ErrTemporaryNameMissing
	}

	invitedWorkspace, err := s.authorizeExistingWorkspace(
		ctx, actor, creation.WorkspaceID, creation.Role.GetActionToManage(),
	)
	if err != nil {
		return CreatedInvitation{}, err
	}

	canInviteUsers, err := s.users.CanInviteUsers(ctx, actor)
	if err != nil {
		return CreatedInvitation{}, err
	}

	if !canInviteUsers {
		return CreatedInvitation{}, ErrInvitationNotAllowed
	}

	err = s.checkEmailCanBeSent(creation.Email)
	if err != nil {
		return CreatedInvitation{}, err
	}

	now := s.clock.Now()
	created := CreatedInvitation{
		ID:            uuid.New(),
		WorkspaceID:   creation.WorkspaceID,
		Role:          creation.Role,
		TemporaryName: temporaryName,
		CreatedAt:     now,
		ExpiresAt:     now.Add(invitationLifetime),
		Token:         generateToken(),
		EmailDelivery: nil,
	}

	var inviter users.User

	err = s.transactor.Transaction(ctx, func(ctx context.Context) error {
		err := s.repository.insert(ctx, created.Invitation, hashToken(created.Token))
		if err != nil {
			return err
		}

		message := fmt.Sprintf("Invitation created: %s as %s", temporaryName, creation.Role)
		if creation.Email != nil {
			message += ", email requested to " + *creation.Email
		}

		inviter, err = s.getActingUser(ctx, actor)
		if err != nil {
			return err
		}

		return s.recordAuditEvent(ctx, inviter, creation.WorkspaceID, message)
	})
	if err != nil {
		return CreatedInvitation{}, err
	}

	if creation.Email != nil {
		delivery := s.sendInvitationEmail(ctx, invitationEmailRequest{
			to:            *creation.Email,
			inviterName:   inviter.Name,
			workspaceName: invitedWorkspace.Name,
			invitation:    created.Invitation,
			token:         created.Token,
		})
		created.EmailDelivery = &delivery
	}

	return created, nil
}

func (s *Service) ListInvitations(
	ctx context.Context,
	actor users.Actor,
	query InvitationListQuery,
) (InvitationPage, error) {
	limit := defaultInvitationPageLimit
	if query.Limit != nil {
		limit = *query.Limit
	}

	if limit < 1 || limit > maxInvitationPageLimit {
		return InvitationPage{}, apierror.NewInvalidFieldsProblem([]apierror.FieldError{{
			Field:  "limit",
			Detail: fmt.Sprintf("must be between 1 and %d", maxInvitationPageLimit),
		}})
	}

	var after *invitationCursor

	if query.After != nil {
		cursor, err := decodeInvitationCursor(*query.After)
		if err != nil {
			return InvitationPage{}, err
		}

		after = &cursor
	}

	_, err := s.authorizeExistingWorkspace(ctx, actor, query.WorkspaceID, access.ActionManageMembers)
	if err != nil {
		return InvitationPage{}, err
	}

	pageInvitations, err := s.repository.list(ctx, invitationListFilter{
		workspaceID: query.WorkspaceID,
		now:         s.clock.Now(),
		limit:       limit + 1,
		after:       after,
	})
	if err != nil {
		return InvitationPage{}, err
	}

	page := InvitationPage{Invitations: pageInvitations, NextCursor: nil}

	if len(pageInvitations) > limit {
		lastInvitation := pageInvitations[limit-1]
		nextCursor := invitationCursor{
			createdAt:    lastInvitation.CreatedAt,
			invitationID: lastInvitation.ID,
		}.encode()
		page.NextCursor = &nextCursor
		page.Invitations = pageInvitations[:limit]
	}

	return page, nil
}

// RevokeInvitation checks access only after finding the live invitation, because the permission
// depends on its role.
func (s *Service) RevokeInvitation(ctx context.Context, actor users.Actor, invitationID uuid.UUID) error {
	return s.transactor.Transaction(ctx, func(ctx context.Context) error {
		now := s.clock.Now()

		invitation, isFound, err := s.repository.getLiveByID(ctx, invitationID, now)
		if err != nil {
			return err
		}

		if !isFound {
			return ErrInvitationNotFound
		}

		err = s.authorizer.Authorize(ctx, actor, invitation.WorkspaceID, invitation.Role.GetActionToManage())
		if err != nil {
			return err
		}

		isDeleted, err := s.repository.delete(ctx, invitationID, now)
		if err != nil {
			return err
		}

		if !isDeleted {
			return ErrInvitationNotFound
		}

		message := fmt.Sprintf("Invitation revoked: %s as %s", invitation.TemporaryName, invitation.Role)
		revoker, err := s.getActingUser(ctx, actor)
		if err != nil {
			return err
		}

		return s.recordAuditEvent(ctx, revoker, invitation.WorkspaceID, message)
	})
}

// CheckInvitation answers ErrInvitationNotUsable for every link that does not work.
func (s *Service) CheckInvitation(ctx context.Context, token string) (CheckedInvitation, error) {
	invitation, isFound, err := s.repository.getLiveByTokenHash(ctx, hashToken(token), s.clock.Now())
	if err != nil {
		return CheckedInvitation{}, err
	}

	if !isFound {
		return CheckedInvitation{}, ErrInvitationNotUsable
	}

	foundWorkspaces, err := s.workspaces.GetWorkspaces(ctx, []uuid.UUID{invitation.WorkspaceID})
	if err != nil {
		return CheckedInvitation{}, err
	}

	if len(foundWorkspaces) == 0 {
		return CheckedInvitation{}, fmt.Errorf("%w: invitation %s", errWorkspaceMissing, invitation.ID)
	}

	return CheckedInvitation{
		WorkspaceName: foundWorkspaces[0].Name,
		TemporaryName: invitation.TemporaryName,
	}, nil
}

// AcceptOnSignUp runs in the sign-up's transaction. Taking the row in one statement makes the link
// work once, and an error rolls the new account back with the invitation still in place.
func (s *Service) AcceptOnSignUp(ctx context.Context, event users.UserSigningUpByInvitation) error {
	invitation, isFound, err := s.repository.deleteLiveByTokenHash(ctx, hashToken(event.InvitationToken), s.clock.Now())
	if err != nil {
		return err
	}

	if !isFound {
		return ErrInvitationNotUsable
	}

	err = s.members.AddInvitedMember(ctx, members.Member{
		ID:          uuid.New(),
		WorkspaceID: invitation.WorkspaceID,
		UserID:      event.User.ID,
		Role:        invitation.Role,
		CreatedAt:   s.clock.Now(),
	})
	if err != nil {
		return err
	}

	return s.auditLog.Record(ctx, audit.Event{
		Author:      event.User.GetAuditAuthor(),
		WorkspaceID: &invitation.WorkspaceID,
		Message:     fmt.Sprintf("User joined by invitation: %s as %s", event.User.Email, invitation.Role),
	})
}

func (s *Service) checkEmailCanBeSent(email *string) error {
	if email == nil {
		return nil
	}

	if !s.mailer.IsConfigured() {
		return ErrEmailNotConfigured
	}

	if s.publicURL == "" {
		return ErrPublicURLNotConfigured
	}

	return nil
}

// authorizeExistingWorkspace also finds the workspace, because an instance admin passes Authorize
// for any ID.
func (s *Service) authorizeExistingWorkspace(
	ctx context.Context,
	actor users.Actor,
	workspaceID uuid.UUID,
	action access.Action,
) (workspace.Workspace, error) {
	err := s.authorizer.Authorize(ctx, actor, workspaceID, action)
	if err != nil {
		return workspace.Workspace{}, err
	}

	foundWorkspaces, err := s.workspaces.GetWorkspaces(ctx, []uuid.UUID{workspaceID})
	if err != nil {
		return workspace.Workspace{}, err
	}

	if len(foundWorkspaces) == 0 {
		return workspace.Workspace{}, ErrWorkspaceNotFound
	}

	return foundWorkspaces[0], nil
}

func (s *Service) getActingUser(ctx context.Context, actor users.Actor) (users.User, error) {
	user, isFound, err := s.users.GetUser(ctx, actor.UserID)
	if err != nil {
		return users.User{}, err
	}

	if !isFound {
		return users.User{}, ErrActorNotFound
	}

	return user, nil
}

func (s *Service) recordAuditEvent(
	ctx context.Context,
	author users.User,
	workspaceID uuid.UUID,
	message string,
) error {
	return s.auditLog.Record(ctx, audit.Event{
		Author:      author.GetAuditAuthor(),
		WorkspaceID: &workspaceID,
		Message:     message,
	})
}
