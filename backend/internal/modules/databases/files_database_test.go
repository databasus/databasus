package databases_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestFilesDatabase(t *testing.T) {
	t.Parallel()
	host := startFilesHost(t)
	host.RunAsRoot(t, "mkdir -p /srv/app/uploads /srv/app/config && printf 'c' > /etc/app.conf")

	t.Run("creates a database without returning its secrets and keeps paths and patterns in order", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		filesSettings := newFilesSettings(
			host.Endpoint,
			[]string{"/srv/app/uploads", "/etc/app.conf", "/srv/app/config"},
		)
		filesSettings.ExclusionPatterns = []string{"*.log", "/srv/app/uploads/tmp", "node_modules"}

		createResponse, err := tm.owner.Client.CreateDatabaseWithResponse(t.Context(), apiclient.DatabaseCreate{
			WorkspaceId: tm.workspace.Id,
			Name:        "Vaultwarden files",
			NotifierIds: []uuid.UUID{},
			Settings:    fromFilesSettings(t, filesSettings),
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusCreated, createResponse.StatusCode(), string(createResponse.Body))
		assert.NotContains(t, string(createResponse.Body), `"version"`)
		assert.NotContains(t, string(createResponse.Body), containers.SqliteHostPassword)
		createdDatabase := *createResponse.JSON201
		assert.Nil(t, getFilesSettings(t, createdDatabase).SshConnection.Password)

		readResponse, err := tm.owner.Client.GetDatabaseWithResponse(t.Context(), createdDatabase.Id)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, readResponse.StatusCode(), string(readResponse.Body))
		assert.NotContains(t, string(readResponse.Body), containers.SqliteHostPassword)
		assert.NotContains(t, string(readResponse.Body), `"version"`)
		readFiles := getFilesSettings(t, *readResponse.JSON200)
		assert.Equal(t, filesSettings.Paths, readFiles.Paths)
		assert.Equal(t, filesSettings.ExclusionPatterns, readFiles.ExclusionPatterns)
		assert.Nil(t, readFiles.SshConnection.Password)
		assert.Equal(t, host.Endpoint.Host, readFiles.SshConnection.Host)
		assert.Equal(t, host.Endpoint.Port, readFiles.SshConnection.Port)
		assert.Equal(t, filesSettings.SshConnection.Username, readFiles.SshConnection.Username)
		assert.Equal(t, apiclient.SshAuthTypePASSWORD, readFiles.SshConnection.AuthType)

		testResponse, err := tm.owner.Client.TestDatabaseWithResponse(t.Context(), createdDatabase.Id)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, testResponse.StatusCode(), string(testResponse.Body))
		assert.True(t, testResponse.JSON200.IsConnected, string(testResponse.Body))
		assert.NotContains(t, string(testResponse.Body), `"version"`)
	})

	t.Run("reads a database that signs in with a protected key without returning the key or the passphrase",
		func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			protectedKey := readSqliteHostKey(t, "test_key_passphrase")
			protectedFiles := newFilesKeySettings(t, host.Endpoint)
			protectedFiles.SshConnection.PrivateKey = new(protectedKey)
			protectedFiles.SshConnection.PrivateKeyPassphrase = new("testpassphrase")

			createdDatabase := tm.createDatabaseNamed(t, "Protected key", fromFilesSettings(t, protectedFiles))

			readResponse, err := tm.owner.Client.GetDatabaseWithResponse(t.Context(), createdDatabase.Id)
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, readResponse.StatusCode(), string(readResponse.Body))
			readFiles := getFilesSettings(t, *readResponse.JSON200)
			assert.Equal(t, apiclient.SshAuthTypePRIVATEKEY, readFiles.SshConnection.AuthType)
			assert.Equal(t, protectedFiles.Paths, readFiles.Paths)
			assert.Nil(t, readFiles.SshConnection.PrivateKey)
			assert.Nil(t, readFiles.SshConnection.PrivateKeyPassphrase)
			assert.NotContains(t, string(readResponse.Body), strings.TrimSpace(protectedKey)[40:80])
			assert.NotContains(t, string(readResponse.Body), "testpassphrase")
			assert.True(t, testDatabase(t, tm, createdDatabase).IsConnected)
		})

	t.Run("reports FILE_NOT_FOUND naming the path when a listed path is missing", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)

		testResult := testUnsavedSettings(t, tm.owner, newSettingsTarget(tm.workspace.Id, nil,
			fromFilesSettings(t, newFilesSettings(host.Endpoint, []string{"/srv/app", "/srv/missing"}))))

		assert.False(t, testResult.IsConnected)
		assert.Equal(t, new(apiclient.DatabaseConnectionFailureFILENOTFOUND), testResult.Reason)
		require.NotNil(t, testResult.Error)
		assert.Contains(t, *testResult.Error, "/srv/missing")
	})

	t.Run("reports SFTP_UNAVAILABLE when the server refuses the sftp subsystem", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		hostWithoutSftp := containers.StartSqliteHostWithoutSftp(t)

		testResult := testUnsavedSettings(t, tm.owner, newSettingsTarget(tm.workspace.Id, nil,
			fromFilesSettings(t, newFilesSettings(hostWithoutSftp.Endpoint, []string{"/srv"}))))

		assert.False(t, testResult.IsConnected)
		assert.Equal(t, new(apiclient.DatabaseConnectionFailureSFTPUNAVAILABLE), testResult.Reason)
	})

	t.Run("returns 400 invalid_request and connects nowhere when the SSH host moves without the password",
		func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			recorder := startConnectionRecorder(t)
			createdDatabase := tm.createDatabaseNamed(t, "By password",
				fromFilesSettings(t, newFilesSettings(host.Endpoint, []string{"/srv/app"})))
			movedFiles := getFilesSettings(t, createdDatabase)
			movedFiles.SshConnection.Host = recorder.host
			movedFiles.SshConnection.Port = recorder.port
			update := toUpdate(createdDatabase)
			update.Settings = fromFilesSettings(t, movedFiles)

			response := updateDatabase(t, tm.owner, createdDatabase.Id, update)

			requireInvalidField(t, response.StatusCode(), response.Body, "settings.sshConnection.password")
			assert.Zero(t, recorder.getAcceptedCount())
			keptConnection := getFilesSettings(t, getDatabase(t, tm.owner, createdDatabase.Id)).SshConnection
			assert.Equal(t, host.Endpoint.Host, keptConnection.Host)
			assert.Equal(t, host.Endpoint.Port, keptConnection.Port)
			storedConnection := getStoredSSHTunnel(t, tm, "databases_files", createdDatabase.Id)
			assert.Equal(t, host.Endpoint.Host, storedConnection.SSHHost)
			assert.Equal(t, containers.SqliteHostPassword, tm.app.DecryptSecret(t, storedConnection.SSHPassword))
		})

	t.Run("keeps the stored key when the paths change", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		createdDatabase := tm.createDatabaseNamed(
			t,
			"By key",
			fromFilesSettings(t, newFilesKeySettings(t, host.Endpoint)),
		)
		changedFiles := getFilesSettings(t, createdDatabase)
		changedFiles.Paths = []string{"/srv/app/config", "/etc/app.conf"}
		changedFiles.ExclusionPatterns = []string{"*.tmp"}
		update := toUpdate(createdDatabase)
		update.Settings = fromFilesSettings(t, changedFiles)

		response := updateDatabase(t, tm.owner, createdDatabase.Id, update)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		storedConnection := getStoredSSHTunnel(t, tm, "databases_files", createdDatabase.Id)
		assert.Equal(t, readBastionTestKey(t), tm.app.DecryptSecret(t, storedConnection.SSHPrivateKey))
		assert.Equal(t, changedFiles.Paths, getFilesSettings(t, getDatabase(t, tm.owner, createdDatabase.Id)).Paths)
		assert.True(t, testDatabase(t, tm, createdDatabase).IsConnected)
	})

	refusedCases := []struct {
		name          string
		change        func(settings *apiclient.FilesSettings)
		expectedField string
	}{
		{"without paths", func(settings *apiclient.FilesSettings) { settings.Paths = []string{} }, "settings.paths"},
		{
			"with 51 paths",
			func(settings *apiclient.FilesSettings) { settings.Paths = numberedFilesPaths(51) },
			"settings.paths",
		},
		{"with 101 patterns", func(settings *apiclient.FilesSettings) {
			settings.ExclusionPatterns = numberedFilesPatterns(101)
		}, "settings.exclusionPatterns"},
		{"with a port out of range", func(settings *apiclient.FilesSettings) {
			settings.SshConnection.Port = 70000
		}, "settings.sshConnection.port"},
		{"without a host", func(settings *apiclient.FilesSettings) {
			settings.SshConnection.Host = ""
		}, "settings.sshConnection.host"},
		{"without a user name", func(settings *apiclient.FilesSettings) {
			settings.SshConnection.Username = ""
		}, "settings.sshConnection.username"},
		{
			"with a relative path",
			func(settings *apiclient.FilesSettings) { settings.Paths = []string{"srv/app"} },
			"settings.paths",
		},
		{"with a path inside another", func(settings *apiclient.FilesSettings) {
			settings.Paths = []string{"/srv/app", "/srv/app/uploads"}
		}, "settings.paths"},
		{"with a relative pattern with a slash", func(settings *apiclient.FilesSettings) {
			settings.ExclusionPatterns = []string{"app/cache"}
		}, "settings.exclusionPatterns"},
		{"with a misplaced double star", func(settings *apiclient.FilesSettings) {
			settings.ExclusionPatterns = []string{"/srv/**cache"}
		}, "settings.exclusionPatterns"},
	}

	for _, refusedCase := range refusedCases {
		t.Run("returns 400 invalid_request and connects nowhere when created "+refusedCase.name, func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			recorder := startConnectionRecorder(t)
			filesSettings := newFilesSettings(containers.Endpoint{Host: recorder.host, Port: recorder.port},
				[]string{"/srv/app"})
			refusedCase.change(&filesSettings)

			response, err := tm.owner.Client.CreateDatabaseWithResponse(t.Context(),
				newCreation(tm, fromFilesSettings(t, filesSettings)))

			require.NoError(t, err)
			requireInvalidField(t, response.StatusCode(), response.Body, refusedCase.expectedField)
			assert.Zero(t, recorder.getAcceptedCount())
			assert.Empty(t, tm.listDatabaseIDs(t))
		})
	}

	t.Run("answers the limited user requests without connecting", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		recorder := startConnectionRecorder(t)
		target := newSettingsTarget(tm.workspace.Id, nil, fromFilesSettings(t,
			newFilesSettings(containers.Endpoint{Host: recorder.host, Port: recorder.port}, []string{"/srv/app"})))

		limitedUserCheck := checkLimitedUser(t, tm.owner, target)
		createResponse, err := tm.owner.Client.CreateLimitedUserWithResponse(t.Context(), target)

		assert.False(t, limitedUserCheck.IsAdvisable)
		assert.Empty(t, limitedUserCheck.Privileges)
		require.NoError(t, err)
		requireProblem(t, createResponse.StatusCode(), createResponse.Body, http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest)
		assert.Zero(t, recorder.getAcceptedCount())
	})
}

func startFilesHost(t *testing.T) containers.SqliteHost {
	t.Helper()

	return containers.StartSqliteHost(t, containers.SqliteHostSpec{
		Distribution:       containers.SqliteHostDebian,
		IsSqlite3Installed: false,
		ReportedPlatform:   "",
		IsOwnerHomeNoexec:  false,
	})
}

func newFilesSettings(endpoint containers.Endpoint, paths []string) apiclient.FilesSettings {
	return apiclient.FilesSettings{
		Type: apiclient.FilesSettingsTypeFILES,
		SshConnection: apiclient.SshConnectionSettings{
			Host:                 endpoint.Host,
			Port:                 endpoint.Port,
			Username:             containers.SqliteHostOwner,
			AuthType:             apiclient.SshAuthTypePASSWORD,
			Password:             new(containers.SqliteHostPassword),
			PrivateKey:           nil,
			PrivateKeyPassphrase: nil,
		},
		Paths:             paths,
		ExclusionPatterns: []string{},
	}
}

func newFilesKeySettings(t *testing.T, endpoint containers.Endpoint) apiclient.FilesSettings {
	t.Helper()

	filesSettings := newFilesSettings(endpoint, []string{"/srv/app"})
	filesSettings.SshConnection.AuthType = apiclient.SshAuthTypePRIVATEKEY
	filesSettings.SshConnection.Password = nil
	filesSettings.SshConnection.PrivateKey = new(readBastionTestKey(t))

	return filesSettings
}

func fromFilesSettings(t *testing.T, filesSettings apiclient.FilesSettings) apiclient.DatabaseSettings {
	t.Helper()

	return toSettings(t, func(settings *apiclient.DatabaseSettings) error {
		return settings.FromFilesSettings(filesSettings)
	})
}

func getFilesSettings(t *testing.T, database apiclient.Database) apiclient.FilesSettings {
	t.Helper()

	filesSettings, err := database.Settings.AsFilesSettings()
	require.NoError(t, err)

	return filesSettings
}

func testDatabase(t *testing.T, tm team, database apiclient.Database) apiclient.DatabaseTestResult {
	t.Helper()

	response, err := tm.owner.Client.TestDatabaseWithResponse(t.Context(), database.Id)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	return *response.JSON200
}

func numberedFilesPaths(count int) []string {
	paths := make([]string, 0, count)
	for index := range count {
		paths = append(paths, fmt.Sprintf("/srv/app%d", index))
	}

	return paths
}

func numberedFilesPatterns(count int) []string {
	patterns := make([]string, 0, count)
	for index := range count {
		patterns = append(patterns, fmt.Sprintf("cache%d", index))
	}

	return patterns
}
