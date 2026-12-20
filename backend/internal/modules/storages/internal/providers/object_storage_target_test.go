package providers_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/clock"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/modules/storages/internal/providers"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
	"databasus-backend/internal/modules/storages/internal/providers/s3"
)

// objectStorageTarget is one bucket the object storage scenario writes to: the S3 provider with the
// settings the storage form saves, and a raw client that lists and removes what the scenario leaves.
type objectStorageTarget struct {
	isR2, isVersioned bool
	service           string
	cleanupClient     *minio.Client
	provider          *s3.Provider
	settings          s3.Settings
	rawClient         *minio.Client
}

func (target objectStorageTarget) describe() string {
	if target.service != "" && target.service != "NEON" {
		return target.service
	}

	return fmt.Sprintf("bucket %s at %s", target.settings.Bucket, target.settings.Endpoint)
}

func (target objectStorageTarget) getLocation(prefix string) providers.Location {
	settings := target.settings
	settings.Prefix = prefix

	return providers.Location{StorageID: uuid.New(), Settings: settings}
}

func newManagedObjectStorageTarget(t *testing.T, settings providertest.Cloud) objectStorageTarget {
	t.Helper()

	rawClient, cleanup := newCloudClients(t, settings)

	target := newObjectStorageTarget(t, settings, rawClient)
	target.service = settings.Service
	target.isVersioned = settings.Service == "AWS" || settings.Service == "B2" || settings.Service == "B2_RESTRICTED"
	target.cleanupClient = cleanup

	return target
}

// startMinioObjectStorageTarget is the scenario's twin on a MinIO container, configured the same way.
// The provider authenticates with secretKey, so a twin can be given a key MinIO refuses while its raw
// client still cleans up.
func startMinioObjectStorageTarget(t *testing.T, secretKey string) objectStorageTarget {
	t.Helper()

	address := providertest.GetAddress(containers.StartMinioContainer(t).Endpoint)
	rawClient := createTestBucket(t, address)

	return newObjectStorageTarget(t, providertest.Cloud{
		Endpoint:  "http://" + address,
		Region:    containers.MinioRegion,
		Bucket:    testBucketName,
		AccessKey: containers.MinioRootUser,
		SecretKey: secretKey,
	}, rawClient)
}

// withRawClientThrough sends the target's own listing and removal through address, such as a proxy
// that refuses them.
func (target objectStorageTarget) withRawClientThrough(t *testing.T, address string) objectStorageTarget {
	t.Helper()

	rawClient, err := minio.New(address, &minio.Options{
		Creds:      credentials.NewStaticV4(containers.MinioRootUser, containers.MinioRootPassword, ""),
		Secure:     false,
		Region:     containers.MinioRegion,
		MaxRetries: 1,
	})
	require.NoError(t, err)

	target.rawClient = rawClient
	target.cleanupClient = rawClient

	return target
}

func newObjectStorageTarget(t *testing.T, spec providertest.Cloud, rawClient *minio.Client) objectStorageTarget {
	t.Helper()

	fieldEncryptor := providertest.NewFieldEncryptor(t)

	return objectStorageTarget{
		isR2: s3.IsR2Endpoint(spec.Endpoint),
		provider: s3.New(
			s3.Deps{
				MaxPartsPerObject: 0,
				Clock:             clock.NewSystem(),
				Repositories:      s3.Repositories{},
				FieldEncryptor:    fieldEncryptor,
			},
		),
		settings: s3.Settings{
			Bucket:               spec.Bucket,
			Region:               spec.Region,
			AccessKey:            providertest.Encrypt(t, fieldEncryptor, spec.AccessKey),
			SecretKey:            providertest.Encrypt(t, fieldEncryptor, spec.SecretKey),
			Endpoint:             spec.Endpoint,
			Prefix:               "",
			IsVirtualHostedStyle: false,
			IsSkipTLSVerify:      false,
			StorageClass:         "",
		},
		rawClient:     rawClient,
		cleanupClient: rawClient,
	}
}
