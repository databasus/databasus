package storages_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

func createGatewayStorage(t *testing.T, tm team, settings apiclient.S3StorageSettings) apiclient.Storage {
	t.Helper()

	return createStorage(t, tm.owner, apiclient.StorageCreate{
		WorkspaceId: tm.workspace.Id, Name: "Gateway", Settings: newS3Settings(t, settings),
	})
}

func TestS3GatewayCredentials(t *testing.T) {
	t.Parallel()

	tm := newTeam(t)
	bucket := startMinioBucket(t)
	gateway := providertest.StartS3Gateway(t, bucket.client, bucket.name)
	implicitEndpoint := strings.TrimPrefix(gateway.Endpoint, "https://")
	settings := apiclient.S3StorageSettings{
		S3Bucket:        "backups",
		S3Endpoint:      &implicitEndpoint,
		IsSkipTlsVerify: true,
		S3Region:        new(containers.MinioRegion),
		S3AccessKey:     new(containers.MinioRootUser),
		S3SecretKey:     new(containers.MinioRootPassword),
	}

	storage := createGatewayStorage(t, tm, settings)
	keys := getStoredS3Keys(t, tm.app, storage.Id)

	settings.S3AccessKey, settings.S3SecretKey = nil, nil
	draft := apiclient.StorageSettingsTest{
		WorkspaceId: tm.workspace.Id,
		StorageId:   &storage.Id,
		Settings:    newS3Settings(t, settings),
	}

	require.True(t, testSavedStorage(t, tm.owner, storage.Id).IsConnected)
	require.True(t, testUnsavedSettings(t, tm.owner, draft).IsConnected)

	requests := gateway.Requests.Load()

	requireRejectedChange := func(replacement string) {
		t.Helper()

		settings.S3Endpoint = &replacement
		draft.Settings = newS3Settings(t, settings)

		update := updateStorage(t, tm.owner, storage.Id, apiclient.StorageUpdate{
			Name: storage.Name, Settings: draft.Settings,
		})

		probe, err := tm.owner.Client.TestStorageSettingsWithResponse(t.Context(), draft)
		require.NoError(t, err)

		requireProblem(t, update.StatusCode(), update.Body, 400, apiclient.ProblemCodeInvalidRequest)
		requireProblem(t, probe.StatusCode(), probe.Body, 400, apiclient.ProblemCodeInvalidRequest)
		requireFieldError(t, update.Body, "settings.s3AccessKey")
		requireFieldError(t, probe.Body, "settings.s3AccessKey")
		require.Equal(t, keys, getStoredS3Keys(t, tm.app, storage.Id))
		require.Equal(t, requests, gateway.Requests.Load())
	}

	requireRejectedChange(gateway.Endpoint)
	requireRejectedChange(implicitEndpoint + "/other")
}

func TestS3GatewayCleanup(t *testing.T) {
	t.Parallel()

	tm := newTeam(t)
	remote := &providertest.S3Bucket{Versioning: "Unversioned"}
	host := remote.Start(t).URL
	const path = "/storage/v1/s3"
	remote.Respond = func(w http.ResponseWriter, r *http.Request) bool {
		assert.True(t, strings.HasPrefix(r.URL.Path, path+"/backups"))
		r.URL.Path = strings.TrimPrefix(r.URL.Path, path)

		if r.URL.Query().Has("location") {
			_, _ = w.Write([]byte("<LocationConstraint>us-east-1</LocationConstraint>"))
			return true
		}

		return false
	}

	settings := apiclient.S3StorageSettings{
		S3Bucket:    "backups",
		S3Endpoint:  new(host + path),
		S3AccessKey: new("access"),
		S3SecretKey: new("secret"),
	}

	storage := createGatewayStorage(t, tm, settings)

	file := storages.StoredFileReference{StorageID: storage.Id, FileName: "backup"}
	tm.app.PublishStorageFile(t, file, strings.NewReader("payload"))
	tm.app.RequestStorageFileDeletions(t, storages.FileDeletionRequest{
		References: []storages.StoredFileReference{file},
	})

	worker := cleanupWorker{S3Bucket: remote, app: tm.app, file: file}
	remote.Versions = []s3Object{{Key: "backup"}}
	updateGatewayEndpoint := func(endpoint string) {
		settings.S3Endpoint = &endpoint

		response := updateStorage(t, tm.owner, storage.Id, apiclient.StorageUpdate{
			Name: storage.Name, Settings: newS3Settings(t, settings),
		})

		require.Equal(t, 200, response.StatusCode())
	}

	updateGatewayEndpoint(host + "/other")
	requests := remote.RequestCount.Load()

	worker.restart(t)

	worker.requireProtected(t)
	require.Equal(t, requests, remote.RequestCount.Load())

	updateGatewayEndpoint(host + path)
	remote.Before = refuse("uploads")

	worker.restart(t)

	worker.requireProtected(t)

	getCleanupCheckpoint := func() string {
		var checkpoint string
		tm.app.QuerySQL(t, &checkpoint, "SELECT to_jsonb(c)::text FROM storages_file_cleanup_checkpoints c")
		require.NotEmpty(t, checkpoint)
		return checkpoint
	}

	saved := getCleanupCheckpoint()
	requests = remote.RequestCount.Load()

	remote.Before = nil
	updateGatewayEndpoint(host + "/other")
	tm.app.ExecuteSQL(t, "UPDATE storages_file_destinations SET endpoint=?", host+"/other")

	worker.restart(t)

	worker.requireProtected(t)
	require.Equal(t, requests, remote.RequestCount.Load())
	require.Equal(t, saved, getCleanupCheckpoint())

	tm.app.ExecuteSQL(t, "UPDATE storages_file_destinations SET endpoint=?", host+path)
	updateGatewayEndpoint(host + path)

	worker.restart(t)

	worker.requireRemoved(t)
	require.Equal(t, []s3Object{{Key: "backup"}}, remote.Deleted)
	require.Zero(t, remote.Requests["delete"])
}
