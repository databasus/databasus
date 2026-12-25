package identity

import (
	"context"

	"github.com/google/uuid"
)

type credentialContextKey struct{}

type requestCredential struct {
	sessionID uuid.UUID
	sha256    string
}

// Only cookies have a session ID. Both credentials bind emailed confirmations to their digest.
func WithCredential(ctx context.Context, sessionID uuid.UUID, digest string) context.Context {
	return context.WithValue(ctx, credentialContextKey{}, requestCredential{sessionID: sessionID, sha256: digest})
}

func GetSessionID(ctx context.Context) (uuid.UUID, bool) {
	credential, isFound := ctx.Value(credentialContextKey{}).(requestCredential)

	return credential.sessionID, isFound && credential.sessionID != uuid.Nil
}

func GetCredentialDigest(ctx context.Context) (string, bool) {
	credential, isFound := ctx.Value(credentialContextKey{}).(requestCredential)

	return credential.sha256, isFound && credential.sha256 != ""
}
