package accounts

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/audit"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/modules/users/internal/identity"
	"databasus-backend/internal/modules/users/internal/sessions"
)

func (s *Service) SubscribeToAPITokenIssued(handler func(context.Context)) {
	s.onTokenIssued = handler
}

func (s *Service) HasAPITokens(ctx context.Context) (bool, error) {
	return s.repository.hasAPITokens(ctx)
}

func (s *Service) GetAPITokenOwner(ctx context.Context, digest string) (UserRecord, bool, error) {
	return s.repository.getByAPITokenDigest(ctx, digest)
}

func (s *Service) CreateAPIToken(ctx context.Context, name string) (IssuedAPIToken, error) {
	actor, err := identity.RequireActor(ctx)
	if err != nil {
		return IssuedAPIToken{}, err
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return IssuedAPIToken{}, apierror.NewInvalidFieldsProblem(
			[]apierror.FieldError{{Field: "name", Detail: "is required"}},
		)
	}

	return s.issueAPIToken(ctx, tokenRequest{ownerID: actor.UserID, name: name, actor: &actor})
}

func (s *Service) CreateAPITokenFromConsole(ctx context.Context, email string) (string, error) {
	user, isFound, err := s.repository.getByEmail(ctx, email)
	if err != nil {
		return "", err
	}

	if !isFound {
		return "", ErrConsoleUserNotFound
	}

	if !user.IsActive() {
		return "", ErrConsoleUserInactive
	}

	ctx = logging.With(ctx, "target_user_id", user.ID.String())
	issued, err := s.issueAPIToken(ctx, tokenRequest{ownerID: user.ID, name: "CLI", consoleEmail: user.Email})

	return issued.Token, err
}

type tokenRequest struct {
	ownerID      uuid.UUID
	name         string
	actor        *identity.Actor
	consoleEmail string
}

func (s *Service) issueAPIToken(ctx context.Context, request tokenRequest) (IssuedAPIToken, error) {
	random, err := sessions.NewToken()
	if err != nil {
		return IssuedAPIToken{}, err
	}

	metadata := APIToken{ID: uuid.New(), Name: request.name, CreatedAt: s.clock.Now().UTC()}
	issued := IssuedAPIToken{
		APIToken: metadata,
		Token:    "dbs_" + random,
	}

	err = s.transactor.Transaction(ctx, func(ctx context.Context) error {
		err := s.repository.insertAPIToken(ctx, tokenRecord{
			APIToken: issued.APIToken, UserID: request.ownerID, TokenSha256: sessions.GetTokenSha256(issued.Token),
		})
		if err != nil {
			return err
		}

		if s.onTokenIssued != nil {
			if err := database.AfterCommit(ctx, s.onTokenIssued); err != nil {
				s.logger.WarnContext(ctx, "could not register api token issuance notification")
			}
		}

		if request.actor != nil {
			return s.recordTokenEvent(ctx, *request.actor, "API token created")
		}

		return s.auditLog.Record(ctx, audit.Event{
			Author: nil, WorkspaceID: nil,
			Message: "API token created from the host console: " + request.consoleEmail,
		})
	})
	if err != nil {
		return IssuedAPIToken{}, err
	}

	return issued, nil
}

func (s *Service) DeleteAPIToken(ctx context.Context, tokenID uuid.UUID) error {
	actor, err := identity.RequireActor(ctx)
	if err != nil {
		return err
	}

	return s.transactor.Transaction(ctx, func(ctx context.Context) error {
		err := s.repository.deleteAPIToken(ctx, tokenOwner{userID: actor.UserID, tokenID: tokenID})
		if err != nil {
			return err
		}

		return s.recordTokenEvent(ctx, actor, "API token deleted")
	})
}

func (s *Service) recordTokenEvent(ctx context.Context, actor identity.Actor, message string) error {
	user, isFound, err := s.repository.getByID(ctx, actor.UserID)
	if err != nil {
		return err
	}

	if !isFound {
		return ErrUserNotFound
	}

	return s.recordAuditEvent(ctx, user, message)
}

func (s *Service) ListAPITokens(ctx context.Context, limit *int, after *string) (APITokenPage, error) {
	actor, err := identity.RequireActor(ctx)
	if err != nil {
		return APITokenPage{}, err
	}

	pageSize, err := getPageLimit(limit)
	if err != nil {
		return APITokenPage{}, err
	}

	filter := tokenFilter{userID: actor.UserID, limit: pageSize + 1, after: nil}

	if after != nil {
		cursor, err := database.DecodeTimeCursor(*after)
		if err != nil {
			return APITokenPage{}, ErrInvalidCursor
		}

		filter.after = &cursor
	}

	items, err := s.repository.listAPITokens(ctx, filter)
	if err != nil {
		return APITokenPage{}, err
	}

	page := APITokenPage{Items: items, NextCursor: nil}

	if len(items) > pageSize {
		page.Items = items[:pageSize]
		last := page.Items[pageSize-1]
		page.NextCursor = new(database.TimeCursor{Time: last.CreatedAt, ID: last.ID}.Encode())
	}

	return page, nil
}
