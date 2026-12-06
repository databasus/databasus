package members

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/audit"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/users"
	"databasus-backend/internal/modules/workspaces/internal/access"
	"databasus-backend/internal/modules/workspaces/internal/workspace"
)

// memberUniqueConstraintName allows one member per user and workspace.
const memberUniqueConstraintName = "uk_workspaces_members_user_workspace"

type Deps struct {
	Repositories Repositories
	Transactor   *database.Transactor
	Clock        clock.Source
	AuditLog     *audit.Log
	Users        users.Module
	Authorizer   *access.Authorizer
	Workspaces   *workspace.Service
	Logger       *slog.Logger
}

type Service struct {
	repository *memberRepository
	transactor *database.Transactor
	clock      clock.Source
	auditLog   *audit.Log
	users      users.Module
	authorizer *access.Authorizer
	workspaces *workspace.Service
	logger     *slog.Logger
}

func NewService(deps Deps) *Service {
	return &Service{
		repository: deps.Repositories.members,
		transactor: deps.Transactor,
		clock:      deps.Clock,
		auditLog:   deps.AuditLog,
		users:      deps.Users,
		authorizer: deps.Authorizer,
		workspaces: deps.Workspaces,
		logger:     deps.Logger,
	}
}

// ListMembers pages through the members of a workspace in the order they joined.
func (s *Service) ListMembers(ctx context.Context, actor users.Actor, query MemberListQuery) (MemberPage, error) {
	limit := defaultMemberPageLimit
	if query.Limit != nil {
		limit = *query.Limit
	}

	if limit < 1 || limit > maxMemberPageLimit {
		return MemberPage{}, apierror.NewInvalidFieldsProblem([]apierror.FieldError{{
			Field:  "limit",
			Detail: fmt.Sprintf("must be between 1 and %d", maxMemberPageLimit),
		}})
	}

	var after *memberCursor

	if query.After != nil {
		cursor, err := decodeMemberCursor(*query.After)
		if err != nil {
			return MemberPage{}, err
		}

		after = &cursor
	}

	err := s.authorizeExistingWorkspace(ctx, actor, query.WorkspaceID, access.ActionView)
	if err != nil {
		return MemberPage{}, err
	}

	pageMembers, err := s.repository.list(ctx, memberListFilter{
		workspaceID: query.WorkspaceID,
		limit:       limit + 1,
		after:       after,
	})
	if err != nil {
		return MemberPage{}, err
	}

	page := MemberPage{Members: nil, NextCursor: nil}

	if len(pageMembers) > limit {
		lastMember := pageMembers[limit-1]
		nextCursor := memberCursor{createdAt: lastMember.CreatedAt, memberID: lastMember.ID}.encode()
		page.NextCursor = &nextCursor
		pageMembers = pageMembers[:limit]
	}

	page.Members, err = s.toListedMembers(ctx, pageMembers)
	if err != nil {
		return MemberPage{}, err
	}

	return page, nil
}

// AddMember adds an existing user. The permission check comes first, so an actor without it learns
// nothing about which addresses have accounts.
func (s *Service) AddMember(ctx context.Context, actor users.Actor, addition Addition) (ListedMember, error) {
	if !addition.Role.IsAssignable() {
		return ListedMember{}, ErrRoleNotAssignable
	}

	err := s.authorizeExistingWorkspace(ctx, actor, addition.WorkspaceID, addition.Role.GetActionToManage())
	if err != nil {
		return ListedMember{}, err
	}

	var addedMember ListedMember

	err = s.transactor.Transaction(ctx, func(ctx context.Context) error {
		memberUser, isFound, err := s.users.GetUserByEmail(ctx, addition.Email)
		if err != nil {
			return err
		}

		if !isFound {
			return ErrUserNotFound
		}

		addedMember = ListedMember{
			ID:          uuid.New(),
			WorkspaceID: addition.WorkspaceID,
			UserID:      memberUser.ID,
			Role:        addition.Role,
			CreatedAt:   s.clock.Now(),
			Email:       memberUser.Email,
			Name:        memberUser.Name,
		}

		err = s.repository.insert(ctx, addedMember.Member)
		if isMemberDuplicate(err) {
			return ErrAlreadyMember
		}

		if err != nil {
			return err
		}

		message := fmt.Sprintf("User added to workspace: %s as %s", memberUser.Email, addition.Role)

		return s.recordAuditEvent(ctx, actor, addition.WorkspaceID, message)
	})
	if err != nil {
		return ListedMember{}, err
	}

	return addedMember, nil
}

// AddInvitedMember makes a user who signed up by an invitation link a member. The invitation already
// authorized it, so nothing is checked here.
func (s *Service) AddInvitedMember(ctx context.Context, invitedMember Member) error {
	err := s.repository.insert(ctx, invitedMember)
	if isMemberDuplicate(err) {
		return ErrAlreadyMember
	}

	return err
}

// ChangeMemberRole checks in a fixed order: the member exists, the actor may manage the member,
// the member is not the actor's own, and the member is not the owner. Permission comes first, so an
// actor without it never learns more from a 409. The checks run on the member's row locked in the
// transaction, so a concurrent ownership transfer cannot make the member the owner in between.
func (s *Service) ChangeMemberRole(
	ctx context.Context,
	actor users.Actor,
	memberID uuid.UUID,
	newRole access.Role,
) (ListedMember, error) {
	if !newRole.IsAssignable() {
		return ListedMember{}, ErrRoleNotAssignable
	}

	var changedMember ListedMember

	err := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		member, err := s.lockMember(ctx, memberID)
		if err != nil {
			return err
		}

		action := newRole.GetActionToManage()
		if member.Role == access.RoleAdmin {
			action = access.ActionManageAdmins
		}

		err = s.authorizer.Authorize(ctx, actor, member.WorkspaceID, action)
		if err != nil {
			return err
		}

		if member.UserID == actor.UserID {
			return ErrCannotChangeOwnRole
		}

		if member.Role == access.RoleOwner {
			return ErrOwnerRequiresTransfer
		}

		changedMember, err = s.toListedMember(ctx, member)
		if err != nil {
			return err
		}

		_, err = s.repository.updateRole(ctx, member.ID, newRole)
		if err != nil {
			return err
		}

		changedMember.Role = newRole

		return s.recordAuditEvent(ctx, actor, member.WorkspaceID,
			fmt.Sprintf("Member role changed: %s from %s to %s", changedMember.Email, member.Role, newRole))
	})
	if err != nil {
		return ListedMember{}, err
	}

	return changedMember, nil
}

// RemoveMember ends the user's access to the workspace and keeps their account. It checks the
// member's row locked in the transaction, as ChangeMemberRole does.
func (s *Service) RemoveMember(ctx context.Context, actor users.Actor, memberID uuid.UUID) error {
	return s.transactor.Transaction(ctx, func(ctx context.Context) error {
		member, err := s.lockMember(ctx, memberID)
		if err != nil {
			return err
		}

		err = s.authorizer.Authorize(ctx, actor, member.WorkspaceID, member.Role.GetActionToManage())
		if err != nil {
			return err
		}

		if member.Role == access.RoleOwner {
			return ErrOwnerRequiresTransfer
		}

		removedMember, err := s.toListedMember(ctx, member)
		if err != nil {
			return err
		}

		err = s.repository.delete(ctx, member.ID)
		if err != nil {
			return err
		}

		return s.recordAuditEvent(ctx, actor, member.WorkspaceID,
			"Member removed from workspace: "+removedMember.Email)
	})
}

// TransferOwnership demotes the current owner to admin and then promotes the new owner in one
// transaction, so the workspace never has two owners. Both rows are locked before either changes,
// so a concurrent removal or role change of the new owner cannot leave the workspace without one.
// Naming the current owner changes nothing.
func (s *Service) TransferOwnership(
	ctx context.Context,
	actor users.Actor,
	workspaceID uuid.UUID,
	newOwnerMemberID uuid.UUID,
) error {
	err := s.authorizeExistingWorkspace(ctx, actor, workspaceID, access.ActionTransferOwnership)
	if err != nil {
		return err
	}

	return s.transactor.Transaction(ctx, func(ctx context.Context) error {
		currentOwner, hasOwner, err := s.repository.lockOwner(ctx, workspaceID)
		if err != nil {
			return err
		}

		newOwner, err := s.lockMember(ctx, newOwnerMemberID)
		if err != nil {
			return err
		}

		if newOwner.WorkspaceID != workspaceID {
			return ErrMemberNotFound
		}

		if newOwner.Role == access.RoleOwner {
			return nil
		}

		listedNewOwner, err := s.toListedMember(ctx, newOwner)
		if err != nil {
			return err
		}

		if hasOwner {
			_, err = s.repository.updateRole(ctx, currentOwner.ID, access.RoleAdmin)
			if err != nil {
				return err
			}
		}

		isPromoted, err := s.repository.updateRole(ctx, newOwner.ID, access.RoleOwner)
		if err != nil {
			return err
		}

		if !isPromoted {
			return ErrMemberNotFound
		}

		return s.recordAuditEvent(ctx, actor, workspaceID,
			"Workspace ownership transferred to: "+listedNewOwner.Email)
	})
}

// authorizeExistingWorkspace also answers not found to an instance admin, whom Authorize lets
// through without looking at the workspace.
func (s *Service) authorizeExistingWorkspace(
	ctx context.Context,
	actor users.Actor,
	workspaceID uuid.UUID,
	action access.Action,
) error {
	err := s.authorizer.Authorize(ctx, actor, workspaceID, action)
	if err != nil {
		return err
	}

	foundWorkspaces, err := s.workspaces.GetWorkspaces(ctx, []uuid.UUID{workspaceID})
	if err != nil {
		return err
	}

	if len(foundWorkspaces) == 0 {
		return ErrWorkspaceNotFound
	}

	return nil
}

func (s *Service) lockMember(ctx context.Context, memberID uuid.UUID) (Member, error) {
	member, isFound, err := s.repository.lockByID(ctx, memberID)
	if err != nil {
		return Member{}, err
	}

	if !isFound {
		return Member{}, ErrMemberNotFound
	}

	return member, nil
}

func (s *Service) toListedMember(ctx context.Context, member Member) (ListedMember, error) {
	listedMembers, err := s.toListedMembers(ctx, []Member{member})
	if err != nil {
		return ListedMember{}, err
	}

	return listedMembers[0], nil
}

// toListedMembers reads the users of the members in one call and joins them in Go.
func (s *Service) toListedMembers(ctx context.Context, pageMembers []Member) ([]ListedMember, error) {
	userIDs := make([]uuid.UUID, 0, len(pageMembers))
	for _, member := range pageMembers {
		userIDs = append(userIDs, member.UserID)
	}

	memberUsers, err := s.users.GetUsers(ctx, userIDs)
	if err != nil {
		return nil, err
	}

	usersByID := make(map[uuid.UUID]users.User, len(memberUsers))
	for _, memberUser := range memberUsers {
		usersByID[memberUser.ID] = memberUser
	}

	listedMembers := make([]ListedMember, 0, len(pageMembers))

	for _, member := range pageMembers {
		memberUser, isFound := usersByID[member.UserID]
		if !isFound {
			return nil, fmt.Errorf("%w: member %s", errMemberUserMissing, member.ID)
		}

		listedMembers = append(listedMembers, ListedMember{
			Member: member,
			Email:  memberUser.Email,
			Name:   memberUser.Name,
		})
	}

	return listedMembers, nil
}

func (s *Service) recordAuditEvent(
	ctx context.Context,
	actor users.Actor,
	workspaceID uuid.UUID,
	message string,
) error {
	author, isFound, err := s.users.GetUser(ctx, actor.UserID)
	if err != nil {
		return err
	}

	if !isFound {
		return ErrActorNotFound
	}

	return s.auditLog.Record(ctx, audit.Event{
		Author:      author.GetAuditAuthor(),
		WorkspaceID: &workspaceID,
		Message:     message,
	})
}

func isMemberDuplicate(err error) bool {
	var pgError *pgconn.PgError

	return errors.As(err, &pgError) && pgError.ConstraintName == memberUniqueConstraintName
}
