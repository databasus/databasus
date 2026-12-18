package s3

import (
	"bytes"
	"context"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/clock"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/modules/storages/internal/providers"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

// testInnerPartSize is the S3 minimum non-final part size (5 MiB). Combined with a tiny per-object
// part count it forces object rollover on a few tens of MiB instead of the production 4800 MiB.
const testInnerPartSize = 5 * 1024 * 1024

const testBucketName = "test-bucket"

type rawBucket struct {
	*minio.Client
}

func startMinioBucket(t *testing.T, partsPerObject int) (rawBucket, *testBucket) {
	t.Helper()

	endpoint := containers.StartMinio(t)
	address := providertest.GetAddress(endpoint)
	rawClient := newRawClient(t, address)
	createTestBucket(t, rawClient)

	testedBucket := newTestBucket(t, Settings{
		Bucket:   testBucketName,
		Region:   containers.MinioRegion,
		Endpoint: "http://" + address,
	})
	if partsPerObject > 0 {
		testedBucket.provider.partLayout = partLayout{
			innerPartSize:     testInnerPartSize,
			maxPartsPerObject: partsPerObject,
		}
	}

	return rawBucket{Client: rawClient}, testedBucket
}

func newStubBucket(t *testing.T, server *httptest.Server) *testBucket {
	t.Helper()

	return newTestBucket(t, Settings{Bucket: testBucketName, Region: containers.MinioRegion, Endpoint: server.URL})
}

// testBucket is a provider with the settings of one storage, holding encrypted keys as a repository
// returns them.
type testBucket struct {
	provider  *Provider
	settings  Settings
	storageID uuid.UUID
}

func newTestBucket(t *testing.T, settings Settings) *testBucket {
	t.Helper()

	fieldEncryptor := providertest.NewFieldEncryptor(t)
	settings.AccessKey = providertest.Encrypt(t, fieldEncryptor, containers.MinioRootUser)
	settings.SecretKey = providertest.Encrypt(t, fieldEncryptor, containers.MinioRootPassword)

	return &testBucket{
		provider: New(
			Deps{
				MaxPartsPerObject: 0,
				Clock:             clock.NewSystem(),
				Repositories:      Repositories{settings: nil},
				FieldEncryptor:    fieldEncryptor,
			},
		),
		settings:  settings,
		storageID: uuid.New(),
	}
}

func (b *testBucket) location() providers.Location {
	return providers.Location{StorageID: b.storageID, Settings: b.settings}
}

func (b *testBucket) access(fileName string) providers.FileAccess {
	return providers.FileAccess{Location: b.location(), FileName: fileName, Logger: providertest.NewDiscardLogger()}
}

func newRawClient(t *testing.T, address string) *minio.Client {
	t.Helper()

	rawClient, err := minio.New(address, &minio.Options{
		Creds:  credentials.NewStaticV4(containers.MinioRootUser, containers.MinioRootPassword, ""),
		Secure: false,
		Region: containers.MinioRegion,
	})
	require.NoError(t, err, "failed to create raw minio client")

	return rawClient
}

func createTestBucket(t *testing.T, rawClient *minio.Client) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	require.NoError(
		t,
		rawClient.MakeBucket(ctx, testBucketName, minio.MakeBucketOptions{Region: containers.MinioRegion}),
	)
}

func writeXMLResponse(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>` + body))
}

func (client rawBucket) putRawObject(t *testing.T, key string, payload []byte) {
	t.Helper()

	_, err := client.PutObject(
		t.Context(),
		testBucketName,
		key,
		bytes.NewReader(payload),
		int64(len(payload)),
		minio.PutObjectOptions{},
	)
	require.NoError(t, err, "failed to write raw object %s", key)
}

func (client rawBucket) readObject(t *testing.T, key string) []byte {
	t.Helper()

	object, err := client.GetObject(t.Context(), testBucketName, key, minio.GetObjectOptions{})
	require.NoError(t, err)
	defer func() { _ = object.Close() }()

	payload, err := io.ReadAll(object)
	require.NoError(t, err)

	return payload
}

func (b *testBucket) saveFile(t *testing.T, name string, payload []byte) {
	t.Helper()
	require.NoError(t, b.provider.SaveFile(t.Context(), b.access(name), bytes.NewReader(payload)))
}

func (b *testBucket) readWholeFile(t *testing.T, fileName string) []byte {
	t.Helper()

	reader, err := b.provider.OpenFile(t.Context(), b.access(fileName))
	require.NoError(t, err)
	defer func() { _ = reader.Close() }()

	content, err := io.ReadAll(reader)
	require.NoError(t, err)

	return content
}

func (client rawBucket) listObjectKeys(t *testing.T, prefix string) []string {
	t.Helper()

	var keys []string
	for object := range client.ListObjects(t.Context(), testBucketName, minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
		require.NoError(t, object.Err)
		keys = append(keys, object.Key)
	}

	return keys
}

func generateBytes(size int) []byte {
	payload := make([]byte, size)
	_, _ = rand.NewChaCha8([32]byte{}).Read(payload)

	return payload
}

func (client rawBucket) hasIncompleteUpload(t *testing.T, key string) bool {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	for upload := range client.ListIncompleteUploads(ctx, testBucketName, key, true) {
		require.NoError(t, upload.Err)

		if upload.Key == key {
			return true
		}
	}

	return false
}

func TestEndpointRouting(t *testing.T) {
	t.Parallel()

	var signed, redirected atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		redirected.Add(1)
	}))
	t.Cleanup(destination.Close)

	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.NotEmpty(t, r.Header.Get("Authorization"))
		signed.Add(1)
		http.Redirect(w, r, destination.URL, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(origin.Close)

	target := newStubBucket(t, origin)
	target.settings.Endpoint += "/gateway"
	target.settings.Region = ""

	require.Error(t, target.provider.TestConnection(t.Context(), target.location()))
	require.Zero(t, signed.Load())

	target.settings.Endpoint = origin.URL
	target.settings.Region = "us-east-1"

	require.Error(t, target.provider.TestConnection(t.Context(), target.location()))
	require.EqualValues(t, 1, signed.Load())
	require.Zero(t, redirected.Load())
}

func TestBucketAddressing(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name      string
		endpoint  string
		bucket    string
		isVirtual bool
		host      string
		path      string
	}{
		{"uses path addressing with a custom endpoint", "http://storage.example", "backups", false, "storage.example", "/backups/archive.parts"},
		{"uses a virtual host when requested", "http://storage.example", "backups", true, "backups.storage.example", "/archive.parts"},
		{"uses a virtual host with a dotted bucket when forced", "https://storage.example", "team.backups", true, "team.backups.storage.example", "/archive.parts"},
		{"uses the regional AWS host without a custom endpoint", "", "backups", false, "backups.s3.eu-west-1.amazonaws.com", "/archive.parts"},
		{"uses path addressing with a dotted AWS bucket", "", "team.backups", false, "s3.eu-west-1.amazonaws.com", "/team.backups/archive.parts"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			var requests atomic.Int32
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				assert.False(t, r.URL.Query().Has("location"))
				assert.True(t, hasSigningRegion(r, "eu-west-1"))
				assert.Equal(t, scenario.host, r.Host)
				assert.Equal(t, scenario.path, r.URL.Path)
				writeXMLResponse(w, 403, "<Error><Code>AccessDenied</Code></Error>")
			}))
			if strings.HasPrefix(scenario.endpoint, "http://") {
				server.Start()
			} else {
				server.StartTLS()
			}
			t.Cleanup(server.Close)

			target := newTestBucket(
				t,
				Settings{
					Bucket:               scenario.bucket,
					Endpoint:             scenario.endpoint,
					Region:               "eu-west-1",
					IsVirtualHostedStyle: scenario.isVirtual,
					IsSkipTLSVerify:      true,
				},
			)
			transport := target.provider.transports.skippingCheck
			transport.Proxy = nil
			transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
			}
			t.Cleanup(transport.CloseIdleConnections)

			_, err := target.provider.OpenFile(t.Context(), target.access("archive"))

			require.Error(t, err)
			require.EqualValues(t, 1, requests.Load())
		})
	}
}
