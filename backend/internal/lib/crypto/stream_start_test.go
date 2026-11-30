package crypto_test

import (
	"bytes"
	"testing"

	"github.com/google/uuid"
	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/crypto"
)

func TestIsEncryptedStreamStart(t *testing.T) {
	t.Parallel()

	t.Run("detects an encrypted stream from its first bytes", func(t *testing.T) {
		t.Parallel()

		encryptedBytes, _ := encryptStream(t, []byte("timeline history"), openMasterKey(t), uuid.New())

		assert.True(t, crypto.IsEncryptedStreamStart(encryptedBytes[:crypto.EncryptedStreamStartLen]))
		assert.True(t, crypto.IsEncryptedStreamStart(encryptedBytes))
	})

	t.Run("rejects a plain zstd stream", func(t *testing.T) {
		t.Parallel()

		var compressedStream bytes.Buffer
		zstdWriter, err := zstd.NewWriter(&compressedStream)
		require.NoError(t, err)

		_, err = zstdWriter.Write([]byte("1\t0/3000000\tno recovery target specified\n"))
		require.NoError(t, err)
		require.NoError(t, zstdWriter.Close())

		assert.False(t, crypto.IsEncryptedStreamStart(compressedStream.Bytes()))
	})

	t.Run("rejects a stream shorter than the magic bytes", func(t *testing.T) {
		t.Parallel()

		assert.False(t, crypto.IsEncryptedStreamStart([]byte("PGRS")))
		assert.False(t, crypto.IsEncryptedStreamStart(nil))
	})
}
