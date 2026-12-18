package s3

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"testing"
	"testing/iotest"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/clock"
)

func TestSaveFile(t *testing.T) {
	t.Parallel()

	t.Run("selects a single object through five GiB when the encrypted size is known", func(t *testing.T) {
		t.Parallel()

		for _, size := range []int64{16 << 20, 16<<20 + 1, 100 << 20, 4800<<20 + 1, 5 << 30} {
			require.True(t, (partLayout{}).fitsPreparedObject(&size))
		}

		require.False(t, (partLayout{}).fitsPreparedObject(new(int64(5<<30+1))))
		require.False(t, (partLayout{}).fitsPreparedObject(nil))
	})

	t.Run("rejects an interrupted stream after one full block", func(t *testing.T) {
		t.Parallel()

		client, target := startMinioBucket(t, 2)
		name := uuid.NewString()
		source := io.MultiReader(
			bytes.NewReader(generateBytes(testInnerPartSize)),
			iotest.ErrReader(io.ErrUnexpectedEOF),
		)

		err := target.provider.SaveFile(t.Context(), target.access(name), source)

		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		require.Empty(t, client.listObjectKeys(t, name))
	})

	t.Run("rejects unexpected EOF before the declared size", func(t *testing.T) {
		t.Parallel()

		client, target := startMinioBucket(t, 2)

		for _, size := range []int{32, testInnerPartSize + 37} {
			name := uuid.NewString()
			access := target.access(name)
			access.PreparedSizeBytes = new(int64(size + 1))
			source := io.MultiReader(bytes.NewReader(generateBytes(size)), iotest.ErrReader(io.ErrUnexpectedEOF))

			require.ErrorIs(t, target.provider.SaveFile(t.Context(), access, source), errPreparedSize)
			require.Empty(t, client.listObjectKeys(t, name))
		}
	})

	t.Run("splits oversized prepared archives and records exact spans", func(t *testing.T) {
		t.Parallel()

		client, target := startMinioBucket(t, 2)
		limit := 2 * testInnerPartSize
		target.provider.partLayout.maxPreparedSize = int64(limit)
		content := generateBytes(limit + 2)

		for _, offset := range []int{-1, 1} {
			name := uuid.NewString() + ".dbbackup"
			access := target.access(name)
			access.PreparedSizeBytes = new(int64(len(content) + offset))

			err := target.provider.SaveFile(t.Context(), access, bytes.NewReader(content))

			require.ErrorIs(t, err, errPreparedSize)
			require.Empty(t, client.listObjectKeys(t, name))
		}

		name := uuid.NewString() + ".dbbackup"
		access := target.access(name)
		access.PreparedSizeBytes = new(int64(len(content)))

		require.NoError(t, target.provider.SaveFile(t.Context(), access, bytes.NewReader(content)))

		first, second := name+".part000001", name+".part000002"
		require.ElementsMatch(
			t,
			[]string{first, second, name + ".parts"},
			client.listObjectKeys(t, name),
		)

		expectedManifest := fmt.Sprintf(
			`{"version":1,"totalSize":%d,"parts":[
				{"key":%q,"size":%d,"sha256":"%x"},
				{"key":%q,"size":%d,"sha256":"%x"}
			]}`,
			len(content),
			first, len(content[:limit]), sha256.Sum256(content[:limit]),
			second, len(content[limit:]), sha256.Sum256(content[limit:]),
		)

		require.JSONEq(t, expectedManifest, string(client.readObject(t, name+".parts")))
		require.Equal(t, content, append(client.readObject(t, first), client.readObject(t, second)...))
		require.Equal(t, content, target.readWholeFile(t, name))
	})

	t.Run("stores one prepared object across normal rollover and rejects length mismatches", func(t *testing.T) {
		t.Parallel()

		client, target := startMinioBucket(t, 2)
		content := generateBytes(3 * testInnerPartSize)

		for _, offset := range []int64{-1, 1, 0} {
			name := uuid.NewString() + ".dbbackup"
			access := target.access(name)
			access.PreparedSizeBytes = new(int64(len(content)) + offset)
			if offset == 0 {
				target.provider.partLayout.maxPreparedSize = int64(len(content))
			}

			err := target.provider.SaveFile(t.Context(), access, bytes.NewReader(content))
			keys := client.listObjectKeys(t, name)

			if offset != 0 {
				require.Error(t, err)
				require.Empty(t, keys)
				continue
			}

			require.NoError(t, err)
			require.Equal(t, []string{name}, keys)
			require.Equal(t, content, client.readObject(t, name))
			require.Equal(t, content, target.readWholeFile(t, name))

			require.NoError(t, target.provider.DeleteFile(t.Context(), access))
			require.Empty(t, client.listObjectKeys(t, name))
		}
	})

	for _, stream := range []struct {
		name string
		size int
	}{
		{"writes one empty object when the stream is empty", 0},
		{"writes one object when the stream fits one part", 1024},
		{"writes one object when the stream fills one part", testInnerPartSize},
	} {
		t.Run(stream.name, func(t *testing.T) {
			t.Parallel()

			client, target := startMinioBucket(t, 2)
			name := uuid.NewString()
			content := generateBytes(stream.size)

			target.saveFile(t, name, content)

			require.Equal(t, []string{name}, client.listObjectKeys(t, name))
			assert.Equal(t, content, target.readWholeFile(t, name))
		})
	}

	t.Run("splits the file into objects and reads it back when the stream exceeds one object", func(t *testing.T) {
		t.Parallel()

		rawClient, testedBucket := startMinioBucket(t, 2)

		persistedBytes := generateBytes(23 << 20)
		require.False(t, bytes.Equal(persistedBytes[:10<<20], persistedBytes[10<<20:20<<20]))

		fileName := uuid.NewString()
		testedBucket.saveFile(t, fileName, persistedBytes)

		require.ElementsMatch(t, []string{
			fileName + ".part000001",
			fileName + ".part000002",
			fileName + ".part000003",
			fileName + ".parts",
		}, rawClient.listObjectKeys(t, fileName))

		reassembledBytes := testedBucket.readWholeFile(t, fileName)
		assert.Equal(t, persistedBytes, reassembledBytes)

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))
		assert.Empty(t, rawClient.listObjectKeys(t, fileName))
	})

	t.Run("removes all versions and aborts the upload when cancellation follows a committed chunk", func(t *testing.T) {
		t.Parallel()

		rawClient, testedBucket := startMinioBucket(t, 2)

		ctx, cancel := context.WithCancel(t.Context())

		require.NoError(t, rawClient.EnableVersioning(t.Context(), testedBucket.settings.Bucket))
		fileName := uuid.NewString()
		bucketName := testedBucket.settings.Bucket
		// With 10 MiB objects, cancellation at 17 MiB leaves one committed chunk and a second upload in progress.
		source := &cancelAfterReader{
			payload:  generateBytes(30 * 1024 * 1024),
			cancelAt: 17 * 1024 * 1024,
			cancel: func() {
				defer cancel()
				var committed []string
				for version := range rawClient.ListObjects(t.Context(), bucketName, minio.ListObjectsOptions{Prefix: fileName, WithVersions: true, Recursive: true}) {
					require.NoError(t, version.Err)
					assert.NotEmpty(t, version.VersionID)
					assert.False(t, version.IsDeleteMarker)
					committed = append(committed, version.Key)
				}

				assert.Equal(t, []string{fileName + ".part000001"}, committed)
				require.True(t, rawClient.hasIncompleteUpload(t, fileName+".part000002"))
			},
		}

		err := testedBucket.provider.SaveFile(ctx, testedBucket.access(fileName), source)
		require.ErrorIs(t, err, context.Canceled)
		require.ErrorIs(t, ctx.Err(), context.Canceled)

		for version := range rawClient.ListObjects(t.Context(), testedBucket.settings.Bucket, minio.ListObjectsOptions{Prefix: fileName, WithVersions: true, Recursive: true}) {
			require.NoError(t, version.Err)
			t.Errorf("residual version %s for %s", version.VersionID, version.Key)
		}

		require.False(t, rawClient.hasIncompleteUpload(t, fileName+".part000002"))
		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))
	})

	t.Run("writes, reads and deletes a chunked file under the prefix", func(t *testing.T) {
		t.Parallel()

		rawClient, testedBucket := startMinioBucket(t, 2)
		testedBucket.settings.Prefix = "team-a/nested"

		persistedBytes := generateBytes(23 * 1024 * 1024)
		fileName := uuid.NewString()

		testedBucket.saveFile(t, fileName, persistedBytes)

		// Parts and manifest land under the prefix, and the manifest must reference the prefixed keys so
		// read and delete reconstruct them correctly.
		assert.ElementsMatch(t, []string{
			"team-a/nested/" + fileName + ".part000001",
			"team-a/nested/" + fileName + ".part000002",
			"team-a/nested/" + fileName + ".part000003",
			"team-a/nested/" + fileName + manifestSuffix,
		}, rawClient.listObjectKeys(t, "team-a/"))

		reassembledBytes := testedBucket.readWholeFile(t, fileName)
		assert.Equal(t, persistedBytes, reassembledBytes)

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))
		assert.Empty(t, rawClient.listObjectKeys(t, "team-a/"))
	})

	t.Run("keeps every object within 5 GiB with the production layout", func(t *testing.T) {
		t.Parallel()

		const smallestCommonObjectCap = 5 * 1024 * 1024 * 1024

		productionLayout := New(
			Deps{MaxPartsPerObject: 0, Clock: clock.NewSystem(), Repositories: Repositories{}, FieldEncryptor: nil},
		).partLayout

		largestObjectSize := productionLayout.innerPartSize * productionLayout.maxPartsPerObject
		assert.LessOrEqual(t, largestObjectSize, smallestCommonObjectCap)
	})

	t.Run("reads and deletes a file whose objects are larger than the current layout writes", func(t *testing.T) {
		t.Parallel()

		rawClient, testedBucket := startMinioBucket(t, 3)

		persistedBytes := generateBytes(23 * 1024 * 1024)
		fileName := uuid.NewString()

		testedBucket.saveFile(t, fileName, persistedBytes)

		testedBucket.provider.partLayout = partLayout{innerPartSize: testInnerPartSize, maxPartsPerObject: 2}

		reassembledBytes := testedBucket.readWholeFile(t, fileName)
		assert.Equal(t, persistedBytes, reassembledBytes)

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))
		assert.Empty(t, rawClient.listObjectKeys(t, fileName))
	})

	t.Run("writes no trailing empty object when the stream fills the objects exactly", func(t *testing.T) {
		t.Parallel()

		rawClient, testedBucket := startMinioBucket(t, 2)

		// 20 MiB is exactly two 10 MiB objects (5 MiB part x 2). The boundary must not commit an empty
		// trailing object: the bucket holds two parts plus the manifest, not three.
		persistedBytes := generateBytes(20 * 1024 * 1024)
		fileName := uuid.NewString()

		testedBucket.saveFile(t, fileName, persistedBytes)

		assert.ElementsMatch(t, []string{
			fileName + ".part000001",
			fileName + ".part000002",
			fileName + manifestSuffix,
		}, rawClient.listObjectKeys(t, fileName))

		reassembledBytes := testedBucket.readWholeFile(t, fileName)
		assert.Equal(t, persistedBytes, reassembledBytes)
	})
}

// cancelAfterReader serves data and cancels its context once cancelAt bytes have been read, to
// simulate a backup cancelled partway through a chunked upload.
type cancelAfterReader struct {
	payload  []byte
	pos      int
	cancelAt int
	cancel   context.CancelFunc
}

func (r *cancelAfterReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.payload) {
		return 0, io.EOF
	}

	n := copy(p, r.payload[r.pos:])
	r.pos += n

	if r.cancel != nil && r.pos >= r.cancelAt {
		r.cancel()
		r.cancel = nil
	}

	return n, nil
}
