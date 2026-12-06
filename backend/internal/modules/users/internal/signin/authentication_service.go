package signin

import (
	"context"
	"errors"
	"fmt"

	"databasus-backend/internal/modules/users/internal/identity"
	"databasus-backend/internal/modules/users/internal/sessions"
)

func (s *Service) Authenticate(ctx context.Context, token string) (identity.Actor, sessions.Current, error) {
	session, err := s.sessions.Authenticate(ctx, token)
	if errors.Is(err, sessions.ErrSessionNotFound) {
		return identity.Actor{}, sessions.Current{}, fmt.Errorf("%w: %w", ErrInvalidSession, err)
	}

	if err != nil {
		return identity.Actor{}, sessions.Current{}, err
	}

	user, isFound, err := s.accounts.GetRecord(ctx, session.UserID)
	if err != nil {
		return identity.Actor{}, sessions.Current{}, err
	}

	if !isFound {
		return identity.Actor{}, sessions.Current{}, fmt.Errorf("%w: the user does not exist", ErrInvalidSession)
	}

	if !user.IsActive() {
		return identity.Actor{}, sessions.Current{}, fmt.Errorf("%w: the user is not active", ErrInvalidSession)
	}

	return user.ToActor(), session, nil
}
