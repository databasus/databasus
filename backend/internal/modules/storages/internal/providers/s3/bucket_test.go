package s3

import (
	"bytes"
	"context"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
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
