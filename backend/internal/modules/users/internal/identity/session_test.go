package identity_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"databasus-backend/internal/modules/users/internal/identity"
)

func TestWithCredential(t *testing.T) {
	t.Parallel()

	t.Run("gives back the session id and digest the request runs in", func(t *testing.T) {
		t.Parallel()
		sessionID := uuid.New()
		ctx := identity.WithCredential(t.Context(), sessionID, "5f1c0a")

		storedSessionID, hasSessionID := identity.GetSessionID(ctx)
		storedSessionSha256, hasSessionSha256 := identity.GetCredentialDigest(ctx)

		assert.True(t, hasSessionID)
		assert.Equal(t, sessionID, storedSessionID)
		assert.True(t, hasSessionSha256)
		assert.Equal(t, "5f1c0a", storedSessionSha256)
	})

	t.Run("reports no session for a request without one", func(t *testing.T) {
		t.Parallel()

		_, hasSessionID := identity.GetSessionID(t.Context())
		_, hasSessionSha256 := identity.GetCredentialDigest(t.Context())

		assert.False(t, hasSessionID)
		assert.False(t, hasSessionSha256)
	})
}
