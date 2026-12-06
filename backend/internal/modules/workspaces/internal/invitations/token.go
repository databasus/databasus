package invitations

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

const tokenSizeBytes = 32

// generateToken panics when the system's random source fails, because no weaker token may stand in
// for it.
func generateToken() string {
	randomBytes := make([]byte, tokenSizeBytes)

	if _, err := rand.Read(randomBytes); err != nil {
		panic("read the random bytes of an invitation token: " + err.Error())
	}

	return base64.RawURLEncoding.EncodeToString(randomBytes)
}

// hashToken needs no slow hash: the token has full entropy, and lookups go through an index.
func hashToken(token string) []byte {
	digest := sha256.Sum256([]byte(token))

	return digest[:]
}
