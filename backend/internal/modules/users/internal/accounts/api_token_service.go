package accounts

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/users/internal/identity"
	"databasus-backend/internal/modules/users/internal/sessions"
)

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

	random, err := sessions.NewToken()
	if err != nil {
		return IssuedAPIToken{}, err
	}

	metadata := APIToken{ID: uuid.New(), Name: name, CreatedAt: s.clock.Now().UTC()}
	issued := IssuedAPIToken{
		APIToken: metadata,
		Token:    "dbs_" + random,
	}

	err = s.transactor.Transaction(ctx, func(ctx context.Context) error {
		err := s.repository.insertAPIToken(ctx, tokenRecord{
			APIToken: issued.APIToken, UserID: actor.UserID, TokenSha256: sessions.GetTokenSha256(issued.Token),
		})
		if err != nil {
			return err
		}

		return s.recordTokenEvent(ctx, actor, "API token created")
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
