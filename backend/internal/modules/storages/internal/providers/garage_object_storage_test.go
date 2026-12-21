package providers_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"testing"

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

	target := newObjectStorageTarget(t, providertest.Cloud{
		Endpoint:  "http://" + address,
		Region:    "",
		Bucket:    containers.GarageBucket,
		AccessKey: server.AccessKey,
		SecretKey: server.SecretKey,
	}, rawClient)

	t.Run("removes backup files and unfinished uploads after cancellation", func(t *testing.T) {
		t.Parallel()

		run := startObjectStorageRun(t, target)

		runObjectStorageFileCycle(t, run)
	})

	t.Run("preserves backups when a proxy rewrites Accept-Encoding", func(t *testing.T) {
		t.Parallel()

		garage := httputil.NewSingleHostReverseProxy(rawClient.EndpointURL())
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Header.Set("Accept-Encoding", "gzip")
			garage.ServeHTTP(w, r)
		}))
		t.Cleanup(proxy.Close)

		proxied := target
		proxied.settings.Endpoint = proxy.URL
		run := startObjectStorageRun(t, proxied)

		runObjectStorageFileCycle(t, run)
	})

	t.Run("removes only its own probes after failure", func(t *testing.T) {
		t.Parallel()

		neighbor := startObjectStorageRun(t, target)
		neighborKey := neighbor.prefix + "keep"
		original := []byte("neighbor")
		putRawObject(t, target, neighborKey, original)

		recorder := testreport.NewRecorder(t)
		var failedRun *objectStorageRun

		recorder.RunWithCleanups(func(reporter testreport.Reporter) {
			failedRun = startObjectStorageRun(reporter, target)
			putRawObject(reporter, target, failedRun.prefix+"probe/file", []byte("probe"))
			startRawMultipartUpload(t, target, failedRun.prefix+"upload")
			reporter.Fatalf("interrupted check")
		})

		require.Equal(t, []string{"interrupted check"}, recorder.GetFailures())

		leftovers, err := failedRun.getInventory(t.Context())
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
