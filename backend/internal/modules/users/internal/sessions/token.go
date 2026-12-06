package sessions

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
)

const tokenByteCount = 32

func newToken() (string, error) {
	tokenBytes := make([]byte, tokenByteCount)

	_, err := rand.Read(tokenBytes)
	if err != nil {
		return "", fmt.Errorf("generate the session token: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(tokenBytes), nil
}

// GetTokenSha256 is the digest the server stores and binds identity proofs to.
func GetTokenSha256(token string) string {
	digest := sha256.Sum256([]byte(token))

	return hex.EncodeToString(digest[:])
}
