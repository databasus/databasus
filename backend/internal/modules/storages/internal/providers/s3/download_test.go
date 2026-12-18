package s3

import (
	"bytes"
	"io"
	"testing"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenFile(t *testing.T) {
	t.Parallel()

	t.Run("returns the content of a file stored as one object without a manifest", func(t *testing.T) {
		t.Parallel()

		rawClient, testedBucket := startMinioBucket(t, 2)
		persistedBytes := generateBytes(4096)

		fileName := uuid.NewString()
		rawClient.putRawObject(t, fileName, persistedBytes)

		reassembledBytes := testedBucket.readWholeFile(t, fileName)

		assert.Equal(t, persistedBytes, reassembledBytes)

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))
		assert.Empty(t, rawClient.listObjectKeys(t, fileName))

		_, err := testedBucket.provider.OpenFile(t.Context(), testedBucket.access(fileName))
		assert.Error(t, err)
	})

	for _, damage := range []struct {
		name    string
		size    int
		message string
	}{
		{"fails when a chunk is missing", 0, ""},
		{"rejects the download when a chunk changes without changing size", 10 << 20, "checksum mismatch"},
		{"rejects the download when a chunk is truncated", 4 << 20, "size mismatch"},
	} {
		t.Run(damage.name, func(t *testing.T) {
			t.Parallel()

			client, target := startMinioBucket(t, 2)
			access := target.access(uuid.NewString())
			require.NoError(t, target.provider.SaveFile(t.Context(), access, bytes.NewReader(generateBytes(23<<20))))

			key := access.FileName + ".part000002"
			if damage.size == 0 {
				require.NoError(t, client.RemoveObject(t.Context(), testBucketName, key, minio.RemoveObjectOptions{}))
			} else {
				client.putRawObject(t, key, bytes.Repeat([]byte{0xab}, damage.size))
			}

			reader, err := target.provider.OpenFile(t.Context(), access)
			require.NoError(t, err)
			defer func() { _ = reader.Close() }()

			_, err = io.Copy(io.Discard, reader)

			require.Error(t, err)

			if damage.message != "" {
				assert.ErrorContains(t, err, damage.message)
			}
		})
	}

	t.Run("fails when the manifest cannot be parsed", func(t *testing.T) {
		t.Parallel()

		rawClient, testedBucket := startMinioBucket(t, 2)
		fileName := uuid.NewString()

		rawClient.putRawObject(t, fileName+manifestSuffix, []byte("not a valid manifest{"))

		_, err := testedBucket.provider.OpenFile(t.Context(), testedBucket.access(fileName))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "manifest")
	})
}
