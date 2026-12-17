package providers_test

import (
	"io"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testreport"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

func TestGarageObjectStorage(t *testing.T) {
	t.Parallel()

	server := containers.StartGarage(t)
	address := providertest.GetAddress(server.Endpoint)
	rawClient, err := minio.New(address, &minio.Options{
		Creds:        credentials.NewStaticV4(server.AccessKey, server.SecretKey, ""),
		Region:       containers.GarageRegion,
		BucketLookup: minio.BucketLookupPath,
	})
	require.NoError(t, err)

	target := newObjectStorageTarget(t, objectStorageSpec{
		endpoint:  "http://" + address,
		region:    containers.GarageRegion,
		bucket:    containers.GarageBucket,
		accessKey: server.AccessKey,
		secretKey: server.SecretKey,
		rawClient: rawClient,
	})

	t.Run("removes backup files and unfinished uploads after cancellation", func(t *testing.T) {
		t.Parallel()

		run := startObjectStorageRun(t, target, time.Now())

		runObjectStorageFileCycle(t, run)
	})

	t.Run("removes only its own probes after failure", func(t *testing.T) {
		t.Parallel()

		neighbor := startObjectStorageRun(t, target, time.Now())
		neighborKey := neighbor.prefix + "keep"
		original := []byte("neighbor")
		putRawObject(t, target, neighborKey, original)

		recorder := testreport.NewRecorder(t)
		var failedRun *objectStorageRun

		recorder.RunWithCleanups(func(reporter testreport.Reporter) {
			failedRun = startObjectStorageRun(reporter, target, time.Now())
			putRawObject(reporter, target, failedRun.prefix+"probe/file", []byte("probe"))
			reporter.Fatalf("interrupted check")
		})

		require.Equal(t, []string{"interrupted check"}, recorder.GetFailures())

		leftovers, err := findLeftovers(t.Context(), target, failedRun.prefix)
		require.NoError(t, err)

		require.Empty(t, leftovers)

		object, err := rawClient.GetObject(t.Context(), target.settings.Bucket, neighborKey, minio.GetObjectOptions{})
		require.NoError(t, err)
		defer func() { _ = object.Close() }()

		content, err := io.ReadAll(object)
		require.NoError(t, err)

		require.Equal(t, original, content)
	})
}
