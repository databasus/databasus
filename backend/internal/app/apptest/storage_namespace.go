package apptest

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

type StorageNamespace struct {
	StorageID uuid.UUID
	Bucket    string
	Client    *minio.Client

	app          *App
	endpointHold *currentEndpointHold
}

// CreateStorageNamespace creates an S3 storage over a bucket of its own. The owner must come from an
// App, because the endpoint changes wait for the writes that application runs.
func CreateStorageNamespace(t *testing.T, owner Session, workspaceID uuid.UUID) StorageNamespace {
	t.Helper()
	return createStorageNamespace(t, owner, workspaceID, false)
}

func CreateLockedStorageNamespace(t *testing.T, owner Session, workspaceID uuid.UUID) StorageNamespace {
	t.Helper()
	return createStorageNamespace(t, owner, workspaceID, true)
}

func createStorageNamespace(t *testing.T, owner Session, workspaceID uuid.UUID, hasObjectLock bool) StorageNamespace {
	t.Helper()
	if owner.app == nil {
		t.Fatalf("create a storage namespace: the owner session was not signed up through an App")
	}

	endpoint := containers.StartMinio(t)
	address := fmt.Sprintf("%s:%d", endpoint.Host, endpoint.Port)

	client, err := minio.New(address, &minio.Options{
		Creds:  credentials.NewStaticV4(containers.MinioRootUser, containers.MinioRootPassword, ""),
		Region: containers.MinioRegion,
	})
	require.NoError(t, err)
	bucket := "switch-" + uuid.NewString()
	require.NoError(
		t,
		client.MakeBucket(
			t.Context(),
			bucket,
			minio.MakeBucketOptions{Region: containers.MinioRegion, ObjectLocking: hasObjectLock},
		),
	)

	var settings apiclient.StorageSettings
	require.NoError(t, settings.FromS3StorageSettings(apiclient.S3StorageSettings{
		Type:        apiclient.S3StorageSettingsTypeS3,
		S3Bucket:    bucket,
		S3Region:    new(containers.MinioRegion),
		S3Endpoint:  new("http://" + address),
		S3AccessKey: new(containers.MinioRootUser),
		S3SecretKey: new(containers.MinioRootPassword),
	}))
	storage := CreateStorage(t, owner, workspaceID, settings)

	return StorageNamespace{
		StorageID: storage.Id, Bucket: bucket, Client: client,
		app: owner.app, endpointHold: &currentEndpointHold{mutex: sync.Mutex{}, hold: nil},
	}
}

func (namespace StorageNamespace) RequireFile(t *testing.T, fileName string) {
	t.Helper()

	object, err := namespace.Client.StatObject(t.Context(), namespace.Bucket, fileName, minio.StatObjectOptions{})
	require.NoError(t, err)
	require.Positive(t, object.Size)
}

func (namespace StorageNamespace) RequireFileAbsent(t *testing.T, fileName string) {
	t.Helper()
	_, err := namespace.Client.StatObject(t.Context(), namespace.Bucket, fileName, minio.StatObjectOptions{})
	require.Equal(t, http.StatusNotFound, minio.ToErrorResponse(err).StatusCode)
}

// MakeUnavailable points the storage at an endpoint that refuses every request, and returns once no
// write that started before can still publish into the bucket.
func (namespace StorageNamespace) MakeUnavailable(t *testing.T, owner Session) {
	t.Helper()
	namespace.switchEndpoint(t, owner, StartDenyingS3(t), nil)
}

// MakeUnavailableWithMessage is MakeUnavailable whose refusals carry the message as the provider's
// error text.
func (namespace StorageNamespace) MakeUnavailableWithMessage(t *testing.T, owner Session, message string) {
	t.Helper()
	url, _ := startRefusalServer(t, message)
	namespace.switchEndpoint(t, owner, url, nil)
}

func (namespace StorageNamespace) MakeAvailable(t *testing.T, owner Session) {
	t.Helper()
	namespace.SetEndpoint(t, owner, namespace.Client.EndpointURL().String())
}

// SetEndpoint only changes the storage's settings: a write that located the storage before still
// reaches the previous endpoint, and an earlier hold keeps what it holds. The helpers that take
// writes away from the bucket wait for such writes through switchEndpoint.
func (namespace StorageNamespace) SetEndpoint(t *testing.T, owner Session, endpoint string) {
	t.Helper()

	response, err := owner.Client.GetStorageWithResponse(t.Context(), namespace.StorageID)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)

	s3Settings, err := response.JSON200.Settings.AsS3StorageSettings()
	require.NoError(t, err)
	s3Settings.S3Endpoint = &endpoint
	s3Settings.S3AccessKey = new(containers.MinioRootUser)
	s3Settings.S3SecretKey = new(containers.MinioRootPassword)
	var settings apiclient.StorageSettings
	require.NoError(t, settings.FromS3StorageSettings(s3Settings))

	updated, err := owner.Client.UpdateStorageWithResponse(t.Context(), namespace.StorageID, apiclient.StorageUpdate{
		Name: response.JSON200.Name, Settings: settings,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, updated.StatusCode(), "%s", updated.Body)
}

func (namespace StorageNamespace) SetLegalHold(t *testing.T, name string, status minio.LegalHoldStatus) {
	t.Helper()
	require.NoError(
		t,
		namespace.Client.PutObjectLegalHold(
			t.Context(),
			namespace.Bucket,
			name,
			minio.PutObjectLegalHoldOptions{Status: &status},
		),
	)
}
