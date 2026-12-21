package sessions

import (
	"crypto/rand"
	"encoding/base64"
	"testing"
	"testing/cryptotest"

	"github.com/stretchr/testify/require"
)

func TestNewTokenEncodesOnlyRandomBytes(t *testing.T) {
	// SetGlobalRandom affects the whole process, so this test runs sequentially.
	const seed = 42

	cryptotest.SetGlobalRandom(t, seed)
	randomBytes := make([]byte, 32)
	_, err := rand.Read(randomBytes)
	require.NoError(t, err)

	cryptotest.SetGlobalRandom(t, seed)

	token, err := newToken()
	require.NoError(t, err)

	require.Equal(t, base64.RawURLEncoding.EncodeToString(randomBytes), token)
}
