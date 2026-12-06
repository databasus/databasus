package identity

import (
	"context"

	"github.com/google/uuid"
)

type sessionContextKey struct{}

type requestSession struct {
	id     uuid.UUID
	sha256 string
}

// WithSession records which session a request runs in: its ID, so the user can end it, and the
// SHA-256 of its token, so a proof can be bound to that session without keeping the token.
func WithSession(ctx context.Context, sessionID uuid.UUID, sessionSha256 string) context.Context {
	return context.WithValue(ctx, sessionContextKey{}, requestSession{id: sessionID, sha256: sessionSha256})
}

func GetSessionID(ctx context.Context) (uuid.UUID, bool) {
	session, isFound := ctx.Value(sessionContextKey{}).(requestSession)

	return session.id, isFound && session.id != uuid.Nil
}

// GetSessionSha256 reports false for a request without a session.
func GetSessionSha256(ctx context.Context) (string, bool) {
	session, isFound := ctx.Value(sessionContextKey{}).(requestSession)

	return session.sha256, isFound && session.sha256 != ""
}
