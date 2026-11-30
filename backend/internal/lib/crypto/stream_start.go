package crypto

import "bytes"

// EncryptedStreamStartLen is how many first bytes of a file IsEncryptedStreamStart needs.
const EncryptedStreamStartLen = len(streamMagicBytes)

// IsEncryptedStreamStart reports whether the given first bytes of a file carry the magic bytes of an
// encrypted stream. It needs only the magic bytes, so a plain file shorter than a full header is
// still told apart from an encrypted one.
func IsEncryptedStreamStart(prefix []byte) bool {
	return bytes.HasPrefix(prefix, []byte(streamMagicBytes))
}
