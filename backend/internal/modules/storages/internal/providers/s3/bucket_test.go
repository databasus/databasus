package s3

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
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
	test_utils "databasus-backend/internal/lib/httpclienttest"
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

		if signed.Add(1) == 1 {
			assert.True(t, strings.HasPrefix(r.URL.Path, "/gateway/test-bucket/connection-test-"))
		}

		http.Redirect(w, r, destination.URL, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(origin.Close)

	target := newStubBucket(t, origin)
	target.settings.Region = ""

	for _, path := range []string{"//", "/a//b", "/a/.", "/../b", "/a//", "/%61", "/a+b", "/a?", "/a#"} {
		target.settings.Endpoint = origin.URL + path

		require.Error(t, target.provider.TestConnection(t.Context(), target.location()))
	}

	target.settings.Endpoint = origin.URL + "/gateway"
	target.settings.IsVirtualHostedStyle = true

	require.Error(t, target.provider.TestConnection(t.Context(), target.location()))
	require.Zero(t, signed.Load())

	target.settings.IsVirtualHostedStyle = false
	target.settings.Region = "us-east-1"

	require.Error(t, target.provider.TestConnection(t.Context(), target.location()))
	require.EqualValues(t, 1, signed.Load())
	require.Zero(t, redirected.Load())

	target.settings.Endpoint = origin.URL

	require.Error(t, target.provider.TestConnection(t.Context(), target.location()))
	require.EqualValues(t, 2, signed.Load())
	require.Zero(t, redirected.Load())
}

func TestBucketAddressing(t *testing.T) {
	t.Parallel()

	type discovery struct {
		host, path, region string
		status             int
	}

	for _, scenario := range []struct {
		name      string
		endpoint  string
		bucket    string
		isVirtual bool
		host      string
		path      string
		region    string
		lookup    *discovery
		requests  int32
	}{
		{"uses path addressing with a custom endpoint", "http://storage.example", "backups", false, "storage.example", "/backups/archive.parts", "eu-west-1", nil, 1},
		{"keeps standard signing with a Google lookalike", "https://storage.googleapis.com.example.org", "backups", false, "storage.googleapis.com.example.org", "/backups/archive.parts", "eu-west-1", nil, 1},
		{"keeps the bucket after a gateway path on AWS", "https://s3.eu-west-1.amazonaws.com/gateway", "backups", false, "s3.eu-west-1.amazonaws.com", "/gateway/backups/archive.parts", "eu-west-1", nil, 1},
		{"defaults to HTTPS with a gateway path", "storage.example/a-._~9/b/", "backups", false, "storage.example", "/a-._~9/b/backups/archive.parts", "eu-west-1", nil, 1},
		{"uses a virtual host when requested", "http://storage.example", "backups", true, "backups.storage.example", "/archive.parts", "eu-west-1", nil, 1},
		{"uses a virtual host with a dotted bucket when forced", "https://storage.example", "team.backups", true, "team.backups.storage.example", "/archive.parts", "eu-west-1", nil, 1},
		{"uses the regional AWS host without a custom endpoint", "", "backups", false, "backups.s3.eu-west-1.amazonaws.com", "/archive.parts", "eu-west-1", nil, 1},
		{"uses path addressing with a dotted AWS bucket", "", "team.backups", false, "s3.eu-west-1.amazonaws.com", "/team.backups/archive.parts", "eu-west-1", nil, 1},
		{
			"discovers the regional host when AWS returns a location", "", "backups", false, "backups.s3.eu-west-1.amazonaws.com", "/archive.parts", "",
			&discovery{"backups.s3.amazonaws.com", "/", "eu-west-1", 200}, 2,
		},
		{
			"uses a regional path after an AWS redirect", "", "team.backups", false, "s3.eu-west-1.amazonaws.com", "/team.backups/archive.parts", "",
			&discovery{"s3.amazonaws.com", "/team.backups", "eu-west-1", 301}, 2,
		},
		{
			"uses a regional path after a temporary AWS redirect", "", "team.backups", false, "s3.eu-west-1.amazonaws.com", "/team.backups/archive.parts", "",
			&discovery{"s3.amazonaws.com", "/team.backups", "eu-west-1", 307}, 2,
		},
		{
			"stops discovery with an invalid redirect region", "", "team.backups", false, "", "", "",
			&discovery{"s3.amazonaws.com", "/team.backups", "eu-west-1-", 307}, 1,
		},
		{"rejects a dotted region before dialing", "", "backups", false, "", "", "a.b", nil, 0},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			var requests, dials atomic.Int32
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attempt := requests.Add(1)
				if lookup := scenario.lookup; lookup != nil && attempt == 1 {
					assert.Equal(t, lookup.host, r.Host)
					assert.Equal(t, lookup.path, r.URL.Path)
					assert.NotNil(t, r.TLS)
					assert.True(t, r.URL.Query().Has("location"))
					assert.True(t, hasSigningRegion(r, "us-east-1"))

					if lookup.status == http.StatusOK {
						writeXMLResponse(w, 200, "<LocationConstraint>"+lookup.region+"</LocationConstraint>")
						return
					}

					w.Header().Set("X-Amz-Bucket-Region", lookup.region)
					w.Header().Set("Location", "https://untrusted.invalid")
					w.WriteHeader(lookup.status)
					return
				}

				assert.False(t, r.URL.Query().Has("location"))
				assert.True(t, hasSigningRegion(r, "eu-west-1"))
				assert.Contains(t, getSignedHeaders(r), "accept-encoding")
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
					Region:               scenario.region,
					IsVirtualHostedStyle: scenario.isVirtual,
					IsSkipTLSVerify:      true,
				},
			)
			transport := target.provider.transports.skippingCheck
			transport.Proxy = nil
			transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
				dials.Add(1)
				return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
			}
			t.Cleanup(transport.CloseIdleConnections)

			_, err := target.provider.OpenFile(t.Context(), target.access("archive"))

			require.Error(t, err)
			require.Equal(t, scenario.requests, requests.Load())

			if scenario.requests == 0 {
				require.Zero(t, dials.Load())
			}
		})
	}
}

func TestGatewayTransfers(t *testing.T) {
	t.Parallel()

	raw, target := startMinioBucket(t, 2)
	gateway := providertest.StartS3Gateway(t, raw.Client, testBucketName)
	tunnel := test_utils.StartTunnelProxy(t)
	target.provider.transports.verifying.Proxy = http.ProxyURL(tunnel.URL)
	target.provider.transports.skippingCheck.Proxy = http.ProxyURL(tunnel.URL)
	target.settings.Endpoint = strings.TrimPrefix(gateway.Endpoint, "https://") + "/"
	target.settings.Bucket = "backups"
	target.settings.Prefix = "team"

	err := target.provider.TestConnection(t.Context(), target.location())

	require.ErrorContains(t, err, "S3 did not return a valid response")
	require.Zero(t, gateway.Requests.Load())
	require.Len(t, tunnel.GetReceivedRequests(), 1)

	target.settings.IsSkipTLSVerify = true

	const prefix = "v1/s3/backups/team/"
	small, large := generateBytes(4096), generateBytes(11<<20)

	target.saveFile(t, "a +%.db", small)
	target.saveFile(t, "archive", large)

	require.ElementsMatch(t, []string{
		prefix + "a +%.db",
		prefix + "archive.parts",
		prefix + "archive.part000001",
		prefix + "archive.part000002",
	}, raw.listObjectKeys(t, ""))
	require.Equal(t, small, target.readWholeFile(t, "a +%.db"))
	require.Equal(t, large, target.readWholeFile(t, "archive"))
	require.True(t, gateway.HasResumed.Load())

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	key := prefix + "cancelled.part000001"
	source := providertest.NewCancelAfterReader(large, 7<<20, func() {
		cancel()
		assert.True(t, raw.hasIncompleteUpload(t, key))
	})

	err = target.provider.SaveFile(ctx, target.access("cancelled"), source)

	require.ErrorIs(t, err, context.Canceled)
	require.False(t, raw.hasIncompleteUpload(t, key))
	require.Empty(t, raw.listObjectKeys(t, prefix+"cancelled"))

	for _, name := range []string{"a +%.db", "archive"} {
		require.NoError(t, target.provider.DeleteFile(t.Context(), target.access(name)))
	}

	require.Empty(t, raw.listObjectKeys(t, ""))

	requests := tunnel.GetReceivedRequests()
	require.GreaterOrEqual(t, len(requests), 2)
	for _, request := range requests {
		assert.Equal(t, http.MethodConnect, request.Method)
	}
}

func getSignedHeaders(request *http.Request) []string {
	_, fields, _ := strings.Cut(request.Header.Get("Authorization"), "SignedHeaders=")
	names, _, _ := strings.Cut(fields, ",")
	return strings.Split(names, ";")
}

func TestGCSSigning(t *testing.T) {
	t.Parallel()

	var archive bytes.Buffer
	compressor := gzip.NewWriter(&archive)
	_, err := compressor.Write([]byte("backup"))
	require.NoError(t, err)
	require.NoError(t, compressor.Close())

	var writes atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers := getSignedHeaders(r)

		assert.True(t, hasSigningRegion(r, "auto"))
		assert.Contains(t, headers, "host")
		assert.Contains(t, headers, "x-amz-date")
		assert.NotContains(t, headers, "accept-encoding")
		assert.Subset(t, []string{"identity"}, r.Header.Values("Accept-Encoding"))

		if r.Method == http.MethodPut {
			assert.Equal(t, "backups.storage.googleapis.com", r.Host)
			assert.Equal(t, "/archive", r.URL.Path)

			if writes.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
			}

			return
		}

		assert.Equal(t, "storage.googleapis.com", r.Host)

		if strings.HasSuffix(r.URL.Path, ".parts") {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		assert.Equal(t, "/team.backups/archive", r.URL.Path)

		w.Header().Set("Content-Length", strconv.Itoa(archive.Len()))
		w.Header().Set("Content-Encoding", "gzip")

		if r.Method == http.MethodGet {
			assert.Empty(t, r.Header.Get("Range"))
			_, _ = w.Write(archive.Bytes())
		}
	}))
	t.Cleanup(server.Close)

	target := newTestBucket(t, Settings{
		Endpoint: "https://storage.googleapis.com", Region: "auto", Bucket: "backups", IsSkipTLSVerify: true,
	})
	transport := target.provider.transports.skippingCheck
	transport.Proxy = nil
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	t.Cleanup(transport.CloseIdleConnections)

	target.saveFile(t, "archive", archive.Bytes())

	require.Greater(t, writes.Load(), int32(1))

	target.settings.Bucket = "team.backups"

	require.Equal(t, archive.Bytes(), target.readWholeFile(t, "archive"))
}
