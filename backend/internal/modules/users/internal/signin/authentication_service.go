package signin

import (
	"context"
	"errors"

	"databasus-backend/internal/modules/users/internal/accounts"
	"databasus-backend/internal/modules/users/internal/identity"
	"databasus-backend/internal/modules/users/internal/sessions"
)

func (s *Service) AuthenticateAPIToken(ctx context.Context, digest string) (identity.Actor, error) {
	return activeActor(s.accounts.GetAPITokenOwner(ctx, digest))
}

func (s *Service) Authenticate(ctx context.Context, token string) (identity.Actor, sessions.Current, error) {
	session, err := s.sessions.Authenticate(ctx, token)
	if errors.Is(err, sessions.ErrSessionNotFound) {
		return identity.Actor{}, sessions.Current{}, ErrInvalidCredential
	}

	if err != nil {
		return identity.Actor{}, sessions.Current{}, err
	}

	actor, err := activeActor(s.accounts.GetRecord(ctx, session.UserID))

	return actor, session, err
}

func activeActor(user accounts.UserRecord, isFound bool, err error) (identity.Actor, error) {
	if err != nil {
		return identity.Actor{}, err
	}

	if !isFound || !user.IsActive() {
		return identity.Actor{}, ErrInvalidCredential
	}

	return user.ToActor(), nil
}
