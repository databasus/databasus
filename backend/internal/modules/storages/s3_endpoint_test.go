package storages_test

import (
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

type rejectedAddress struct {
	field string
	host  string
}

func (problem rejectedAddress) requireRejected(t *testing.T, status int, body []byte) {
	t.Helper()
	requireProblem(t, status, body, 400, apiclient.ProblemCodeInvalidRequest)
	requireFieldError(t, body, problem.field)
	require.NotContains(t, string(body), "marker")
	require.NotContains(t, string(body), problem.host)
}

func (problem rejectedAddress) requireCreateRejected(t *testing.T, tm team, settings apiclient.S3StorageSettings) {
	t.Helper()

	creation, err := tm.owner.Client.CreateStorageWithResponse(t.Context(), apiclient.StorageCreate{
		WorkspaceId: tm.workspace.Id, Name: "Invalid", Settings: newS3Settings(t, settings),
	})
	require.NoError(t, err)

	problem.requireRejected(t, creation.StatusCode(), creation.Body)
}

func TestS3EndpointValidation(t *testing.T) {
	t.Parallel()

	tm, host := newEndpointTeam(t)
	endpointError := rejectedAddress{field: "settings.s3Endpoint", host: host}
	regionError := rejectedAddress{field: "settings.s3Region", host: host}
	settings := newEndpointSettings()

	for _, endpoint := range []string{
		"ftp:/gateway", "https:/storage.example", "https://", "ftp://marker",
		"https://@marker", "https://user@marker", "https://user:marker@example.org",
		"https://user:marker@example.org/%zz",
		host + "?", host + "#", host + "?token=marker", host + "#marker", host + "/a?", host + "/a#",
		host + "//", host + "/a//b", host + "/a//", host + "/.", host + "/..", host + "/%61", host + "/a+b", host + "/a\\b",
	} {
		invalid := settings
		invalid.S3Endpoint = &endpoint

		endpointError.requireCreateRejected(t, tm, invalid)
	}

	gateway := settings
	gateway.S3Endpoint = new(host + "/gateway")
	gateway.IsVirtualHostedStyle = true

	endpointError.requireCreateRejected(t, tm, gateway)

	for _, region := range []string{"-a", "a-", "a.b", "a/b", "a@marker", "a:9", "a?", "a#", "%61", "\u00e9", strings.Repeat("a", 64)} {
		invalid := settings
		invalid.S3Region = &region

		regionError.requireCreateRejected(t, tm, invalid)
	}

	require.Empty(t, listStorages(t, tm.owner, tm.workspace.Id))

	for _, region := range []string{"", "a", strings.Repeat("z", 63)} {
		settings.S3Region = &region

		createGatewayStorage(t, tm, settings)
	}

	settings.S3Endpoint = new(strings.TrimPrefix(host, "http://") + "/gateway")
	settings.S3Region = new("custom.region")

	createGatewayStorage(t, tm, settings)
}

func TestS3EndpointEdits(t *testing.T) {
	t.Parallel()

	tm, host := newEndpointTeam(t)
	storage := createGatewayStorage(t, tm, newEndpointSettings())
	keys := getStoredS3Keys(t, tm.app, storage.Id)

	for _, scenario := range []struct {
		draft apiclient.S3StorageSettings
		field string
	}{
		{apiclient.S3StorageSettings{S3Endpoint: new(host + "?token=marker")}, "settings.s3Endpoint"},
		{apiclient.S3StorageSettings{S3Endpoint: new(host + "/gateway"), IsVirtualHostedStyle: true}, "settings.s3Endpoint"},
		{apiclient.S3StorageSettings{S3Region: new("a.b")}, "settings.s3Region"},
	} {
		problem := rejectedAddress{field: scenario.field, host: host}
		draft := scenario.draft
		draft.S3Bucket = "backups"
		body := newS3Settings(t, draft)

		update := updateStorage(t, tm.owner, storage.Id, apiclient.StorageUpdate{Name: "Invalid", Settings: body})

		probe, err := tm.owner.Client.TestStorageSettingsWithResponse(t.Context(), apiclient.StorageSettingsTest{
			WorkspaceId: tm.workspace.Id, StorageId: &storage.Id, Settings: body,
		})
		require.NoError(t, err)

		problem.requireRejected(t, update.StatusCode(), update.Body)
		problem.requireRejected(t, probe.StatusCode(), probe.Body)

		if draft.S3Endpoint != nil {
			for _, response := range [][]byte{update.Body, probe.Body} {
				requireFieldError(t, response, "settings.s3AccessKey")
				requireFieldError(t, response, "settings.s3SecretKey")
			}
		}

		draft.S3AccessKey, draft.S3SecretKey = new("access"), new("secret")
		request := apiclient.StorageSettingsTest{WorkspaceId: tm.workspace.Id, Settings: newS3Settings(t, draft)}

		unsaved, err := tm.owner.Client.TestStorageSettingsWithResponse(t.Context(), request)
		require.NoError(t, err)

		problem.requireRejected(t, unsaved.StatusCode(), unsaved.Body)
	}

	require.Equal(t, storage, getStorage(t, tm.owner, storage.Id))
	require.Equal(t, keys, getStoredS3Keys(t, tm.app, storage.Id))
}

func TestS3SavedEndpointValidation(t *testing.T) {
	t.Parallel()

	tm, host := newEndpointTeam(t)
	id := createCleanupStorage(t, tm, host)

	for _, legacy := range []struct {
		endpoint string
		region   string
	}{{host + "?token=marker", "us-east-1"}, {"", "a@marker"}} {
		const seed = "UPDATE storages_s3 SET s3_endpoint=?, s3_region=? WHERE storage_id=?"
		tm.app.ExecuteSQL(t, seed, legacy.endpoint, legacy.region, id)

		storage := getStorage(t, tm.owner, id)
		saved, err := storage.Settings.AsS3StorageSettings()
		require.NoError(t, err)

		require.Nil(t, saved.S3AccessKey)
		require.Nil(t, saved.S3SecretKey)
		require.Equal(t, &legacy.region, saved.S3Region)

		if legacy.endpoint != "" {
			require.Equal(t, &legacy.endpoint, saved.S3Endpoint)
		}

		probe := testSavedStorage(t, tm.owner, id)

		require.False(t, probe.IsConnected)
		require.NotNil(t, probe.Error)
		require.NotEmpty(t, *probe.Error)
		require.NotContains(t, *probe.Error, "marker")
		require.NotContains(t, *probe.Error, host)
	}
}

func newEndpointSettings() apiclient.S3StorageSettings {
	return apiclient.S3StorageSettings{S3Bucket: "backups", S3AccessKey: new("access"), S3SecretKey: new("secret")}
}

func newEndpointTeam(t *testing.T) (team, string) {
	t.Helper()

	remote := &providertest.S3Bucket{}
	host := remote.Start(t).URL
	t.Cleanup(func() { require.Zero(t, remote.RequestCount.Load()) })

	var logs strings.Builder
	t.Cleanup(func() {
		require.NotContains(t, logs.String(), "marker")
		require.NotContains(t, logs.String(), host)
	})

	return newTeam(t, apptest.WithLogSink(slog.NewTextHandler(&logs, nil))), host
}
