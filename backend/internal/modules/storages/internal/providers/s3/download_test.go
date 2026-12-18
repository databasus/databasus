package s3

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

func TestOpenFile(t *testing.T) {
	t.Parallel()

	t.Run("hides the trailer and signed address when a resumed read is refused", func(t *testing.T) {
		t.Parallel()

		var reads atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.True(t, strings.HasPrefix(r.URL.Path, "/gateway/"))
			r.URL.Path = strings.TrimPrefix(r.URL.Path, "/gateway")

			switch {
			case r.URL.Path == "/test-bucket/backup.parts":
				w.WriteHeader(404)
			case r.Method == "HEAD":
				w.Header().Set("Content-Length", "42")
			case r.Method == "GET" && r.URL.Path == "/test-bucket/backup" && reads.Add(1) == 1:
				writeMalformedTrailer(t, w)
			case r.Method == "GET" && r.URL.Path == "/test-bucket/backup":
				assert.Equal(t, "bytes=1-41", r.Header.Get("Range"))
				writeXMLResponse(w, 403, signedRefusal)
			}
		}))
		t.Cleanup(server.Close)
		target := newStubBucket(t, server)
		target.settings.Endpoint += "/gateway"

		var logs bytes.Buffer
		access := target.access("backup")
		access.Logger = slog.New(slog.NewJSONHandler(&logs, nil))

		stream, err := target.provider.OpenFile(t.Context(), access)
		require.NoError(t, err)
		defer func() { _ = stream.Close() }()

		_, err = io.Copy(io.Discard, stream)

		require.EqualValues(t, 2, reads.Load())
		require.False(t, sensitiveText.MatchString(logs.String()))
		require.Contains(t, logs.String(), "s3 chunk read failed, resuming")
		require.Error(t, err)
		require.False(t, sensitiveText.MatchString(err.Error()))
	})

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
}

func TestOpenLegacyChunks(t *testing.T) {
	t.Parallel()

	client, target := startMinioBucket(t, 2)
	const name = "old +%/archive"
	client.putRawObject(t, name, []byte("stale"))
	client.putRawObject(t, name+".parts", []byte("not a valid manifest{"))

	_, err := target.provider.OpenFile(t.Context(), target.access(name))

	require.ErrorContains(t, err, "manifest")

	client.putRawObject(t, name+".part000001", []byte("abc"))
	client.putRawObject(
		t,
		name+".parts",
		[]byte(
			`{"version":1,"totalSize":3,"parts":[{"key":"old +%/archive.part000001","size":3,"sha256":"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"}]}`,
		),
	)

	require.Equal(t, []byte("abc"), target.readWholeFile(t, name))

	target.settings.AccessKey = providertest.Encrypt(t, target.provider.fieldEncryptor, "rotated-key")

	_, err = target.provider.OpenFile(t.Context(), target.access(name))

	require.Error(t, err)
}

func TestManifestLookup(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name, status string
	}{
		{"reads the manifest with one GET", "healthy"},
		{"rejects the manifest when access is denied", "denied"},
		{"rejects the manifest when the response is truncated", "truncated"},
		{"hides malformed trailers when reading the manifest", "trailer"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/test-bucket/backup.parts", r.URL.Path)

				switch scenario.status {
				case "trailer":
					writeMalformedTrailer(t, w)
					return
				case "truncated":
					w.Header().Set("Content-Length", "1000")
				case "denied":
					writeXMLResponse(w, 403, "<Error><Code>AccessDenied</Code></Error>")
					return
				}

				_, _ = io.WriteString(w, `{"version":1,"totalSize":0,"parts":[]}`)
			}))
			t.Cleanup(server.Close)
			target := newStubBucket(t, server)

			reader, err := target.provider.OpenFile(t.Context(), target.access("backup"))

			if scenario.status == "healthy" {
				require.NoError(t, err)
				require.NoError(t, reader.Close())
			} else {
				require.Error(t, err)
				require.False(t, sensitiveText.MatchString(err.Error()))
			}

			require.EqualValues(t, 1, requests.Load())
		})
	}
}

func writeMalformedTrailer(t *testing.T, w http.ResponseWriter) {
	t.Helper()

	conn, _, err := http.NewResponseController(w).Hijack()
	if err != nil {
		t.Error(err)
		return
	}

	const response = "HTTP/1.1 200 OK\r\nTransfer-Encoding: chunked\r\n\r\n1\r\nx\r\n0\r\nEchoedSecret\r\n\r\n"
	_, _ = io.WriteString(conn, response)
	_ = conn.Close()
}
