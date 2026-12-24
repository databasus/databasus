package databases_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/engines/sqlite/sqlitetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

const sqliteTestDatabasePath = "/srv/app.db"

func TestSqliteDatabase(t *testing.T) {
	t.Parallel()

	host := containers.StartSqliteHost(t, containers.SqliteHostSpec{
		Distribution:       containers.SqliteHostDebian,
		IsSqlite3Installed: false,
		ReportedPlatform:   "",
		IsOwnerHomeNoexec:  false,
	})
	builds := sqlitetest.BuildReaderBuilds(t, host)
	host.PutFile(t, sqlitetest.CreateDatabaseContent(t, 10), sqliteTestDatabasePath, containers.SqliteHostOwner, 0o640)
	newSqliteTeam := func(t *testing.T) team {
		t.Helper()

		return newTeam(t, apptest.WithSqliteReaderBuildsDir(builds.Dir))
	}

	t.Run("creates a database over SSH without returning its secrets", func(t *testing.T) {
		t.Parallel()
		tm := newSqliteTeam(t)

		createdDatabase := tm.createDatabaseNamed(t, "Vaultwarden", fromSqliteSettings(t, newSqliteSettings(host)))

		readResponse, err := tm.owner.Client.GetDatabaseWithResponse(t.Context(), createdDatabase.Id)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, readResponse.StatusCode(), string(readResponse.Body))
		assert.NotContains(t, string(readResponse.Body), containers.SqliteHostPassword)
		readSqlite := getSqliteSettings(t, *readResponse.JSON200)
		assert.Equal(t, sqliteTestDatabasePath, readSqlite.FilePath)
		assert.Equal(t, containers.SqliteHostOwner, readSqlite.SshConnection.Username)
		assert.Nil(t, readSqlite.SshConnection.Password)
		assert.Nil(t, readSqlite.SshConnection.PrivateKey)
		assert.Nil(t, readSqlite.SshConnection.PrivateKeyPassphrase)

		testResponse, err := tm.owner.Client.TestDatabaseWithResponse(t.Context(), createdDatabase.Id)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, testResponse.StatusCode(), string(testResponse.Body))
		assert.True(t, testResponse.JSON200.IsConnected, string(testResponse.Body))
	})

	t.Run("reads a database that signs in with a protected key without returning the key or the passphrase",
		func(t *testing.T) {
			t.Parallel()
			tm := newSqliteTeam(t)
			protectedKey := readSqliteHostKey(t, "test_key_passphrase")
			protectedSqlite := newSqliteKeySettings(t, host)
			protectedSqlite.SshConnection.PrivateKey = new(protectedKey)
			protectedSqlite.SshConnection.PrivateKeyPassphrase = new("testpassphrase")
			createdDatabase := tm.createDatabaseNamed(t, "Protected key", fromSqliteSettings(t, protectedSqlite))

			readResponse, err := tm.owner.Client.GetDatabaseWithResponse(t.Context(), createdDatabase.Id)

			require.NoError(t, err)
			require.Equal(t, http.StatusOK, readResponse.StatusCode(), string(readResponse.Body))
			assert.NotContains(t, string(readResponse.Body), strings.TrimSpace(protectedKey)[40:80])
			assert.NotContains(t, string(readResponse.Body), "testpassphrase")
			readSqlite := getSqliteSettings(t, *readResponse.JSON200)
			assert.Equal(t, host.Endpoint.Host, readSqlite.SshConnection.Host)
			assert.Equal(t, host.Endpoint.Port, readSqlite.SshConnection.Port)
			assert.Equal(t, containers.SqliteHostOwner, readSqlite.SshConnection.Username)
			assert.Equal(t, apiclient.SshAuthTypePRIVATEKEY, readSqlite.SshConnection.AuthType)
			assert.Equal(t, sqliteTestDatabasePath, readSqlite.FilePath)
			assert.Nil(t, readSqlite.SshConnection.Password)
			assert.Nil(t, readSqlite.SshConnection.PrivateKey)
			assert.Nil(t, readSqlite.SshConnection.PrivateKeyPassphrase)
		})

	t.Run("reports the step that failed when the file is missing", func(t *testing.T) {
		t.Parallel()
		tm := newSqliteTeam(t)
		sqlite := newSqliteSettings(host)
		sqlite.FilePath = "/srv/missing.db"

		testResult := testUnsavedSettings(t, tm.owner, newSettingsTarget(tm.workspace.Id, nil,
			fromSqliteSettings(t, sqlite)))

		assert.False(t, testResult.IsConnected)
		assert.Equal(t, new(apiclient.DatabaseConnectionFailureFILENOTFOUND), testResult.Reason)
		require.NotNil(t, testResult.Error)
		assert.Contains(t, *testResult.Error, "/srv/missing.db")
	})

	t.Run("returns 400 invalid_request and connects nowhere when the SSH host moves without the key",
		func(t *testing.T) {
			t.Parallel()
			tm := newSqliteTeam(t)
			recorder := startConnectionRecorder(t)
			createdDatabase := tm.createDatabaseNamed(t, "By key", fromSqliteSettings(t, newSqliteKeySettings(t, host)))
			movedSqlite := getSqliteSettings(t, createdDatabase)
			movedSqlite.SshConnection.Host = recorder.host
			movedSqlite.SshConnection.Port = recorder.port
			update := toUpdate(createdDatabase)
			update.Settings = fromSqliteSettings(t, movedSqlite)

			response := updateDatabase(t, tm.owner, createdDatabase.Id, update)

			requireInvalidField(t, response.StatusCode(), response.Body, "settings.sshConnection.privateKey")
			assert.Zero(t, recorder.getAcceptedCount())
			storedConnection := getStoredSSHTunnel(t, tm, "databases_sqlite", createdDatabase.Id)
			assert.Equal(t, host.Endpoint.Host, storedConnection.SSHHost)
			assert.Equal(t, readBastionTestKey(t), tm.app.DecryptSecret(t, storedConnection.SSHPrivateKey))
		})

	t.Run("returns 400 invalid_request and keeps the port when the SSH port changes without the password",
		func(t *testing.T) {
			t.Parallel()
			tm := newSqliteTeam(t)
			createdDatabase := tm.createDatabaseNamed(t, "By password", fromSqliteSettings(t, newSqliteSettings(host)))
			movedSqlite := getSqliteSettings(t, createdDatabase)
			movedSqlite.SshConnection.Port = startConnectionRecorder(t).port
			update := toUpdate(createdDatabase)
			update.Settings = fromSqliteSettings(t, movedSqlite)

			response := updateDatabase(t, tm.owner, createdDatabase.Id, update)

			requireInvalidField(t, response.StatusCode(), response.Body, "settings.sshConnection.password")
			assert.Equal(t, host.Endpoint.Port,
				getSqliteSettings(t, getDatabase(t, tm.owner, createdDatabase.Id)).SshConnection.Port)
			storedConnection := getStoredSSHTunnel(t, tm, "databases_sqlite", createdDatabase.Id)
			assert.Equal(t, containers.SqliteHostPassword, tm.app.DecryptSecret(t, storedConnection.SSHPassword))
		})

	t.Run("keeps the stored password when the file path changes", func(t *testing.T) {
		t.Parallel()
		tm := newSqliteTeam(t)
		host.PutFile(t, sqlitetest.CreateDatabaseContent(t, 5), "/srv/second.db", containers.SqliteHostOwner, 0o640)
		createdDatabase := tm.createDatabaseNamed(t, "Moving file", fromSqliteSettings(t, newSqliteSettings(host)))
		movedSqlite := getSqliteSettings(t, createdDatabase)
		movedSqlite.FilePath = "/srv/second.db"
		update := toUpdate(createdDatabase)
		update.Settings = fromSqliteSettings(t, movedSqlite)

		response := updateDatabase(t, tm.owner, createdDatabase.Id, update)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Equal(t, "/srv/second.db",
			getSqliteSettings(t, getDatabase(t, tm.owner, createdDatabase.Id)).FilePath)
	})

	t.Run("signs in as the new user with the stored password when the user name changes", func(t *testing.T) {
		t.Parallel()
		tm := newSqliteTeam(t)
		createdDatabase := tm.createDatabaseNamed(t, "Renamed user", fromSqliteSettings(t, newSqliteSettings(host)))
		renamedSqlite := getSqliteSettings(t, createdDatabase)
		renamedSqlite.SshConnection.Username = containers.SqliteHostGroupMember
		update := toUpdate(createdDatabase)
		update.Settings = fromSqliteSettings(t, renamedSqlite)

		response := updateDatabase(t, tm.owner, createdDatabase.Id, update)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		testResponse, err := tm.owner.Client.TestDatabaseWithResponse(t.Context(), createdDatabase.Id)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, testResponse.StatusCode(), string(testResponse.Body))
		assert.True(t, testResponse.JSON200.IsConnected, string(testResponse.Body))
	})

	t.Run("removes the stored passphrase when the database moves to another host with a new key", func(t *testing.T) {
		t.Parallel()
		tm := newSqliteTeam(t)
		protectedSqlite := newSqliteKeySettings(t, host)
		protectedSqlite.SshConnection.PrivateKey = new(readSqliteHostKey(t, "test_key_passphrase"))
		protectedSqlite.SshConnection.PrivateKeyPassphrase = new("testpassphrase")
		createdDatabase := tm.createDatabaseNamed(t, "Protected key", fromSqliteSettings(t, protectedSqlite))
		movedHost := getAnotherAddress(t, host.Endpoint)
		movedSqlite := getSqliteSettings(t, createdDatabase)
		movedSqlite.SshConnection.Host = movedHost.Host
		movedSqlite.SshConnection.Port = movedHost.Port
		movedSqlite.SshConnection.PrivateKey = new(readBastionTestKey(t))
		update := toUpdate(createdDatabase)
		update.Settings = fromSqliteSettings(t, movedSqlite)

		response := updateDatabase(t, tm.owner, createdDatabase.Id, update)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		storedConnection := getStoredSSHTunnel(t, tm, "databases_sqlite", createdDatabase.Id)
		assert.Empty(t, storedConnection.SSHPrivateKeyPassphrase)
	})

	t.Run("returns 400 invalid_request and connects nowhere with an invalid file path", func(t *testing.T) {
		t.Parallel()
		tm := newSqliteTeam(t)
		recorder := startConnectionRecorder(t)

		for _, invalidPath := range []string{"data/app.db", "/srv/app.db\n/etc/passwd", ""} {
			sqlite := newSqliteSettings(host)
			sqlite.SshConnection.Host = recorder.host
			sqlite.SshConnection.Port = recorder.port
			sqlite.FilePath = invalidPath

			response, err := tm.owner.Client.CreateDatabaseWithResponse(t.Context(),
				newCreation(tm, fromSqliteSettings(t, sqlite)))

			require.NoError(t, err)
			requireInvalidField(t, response.StatusCode(), response.Body, "settings.filePath")
		}

		assert.Zero(t, recorder.getAcceptedCount())
		assert.Empty(t, tm.listDatabaseIDs(t))
	})

	t.Run("returns 400 invalid_request and connects nowhere when the password is missing", func(t *testing.T) {
		t.Parallel()
		tm := newSqliteTeam(t)
		recorder := startConnectionRecorder(t)
		sqlite := newSqliteSettings(host)
		sqlite.SshConnection.Host = recorder.host
		sqlite.SshConnection.Port = recorder.port
		sqlite.SshConnection.Password = nil

		response, err := tm.owner.Client.CreateDatabaseWithResponse(t.Context(),
			newCreation(tm, fromSqliteSettings(t, sqlite)))

		require.NoError(t, err)
		requireInvalidField(t, response.StatusCode(), response.Body, "settings.sshConnection.password")
		assert.Zero(t, recorder.getAcceptedCount())
	})

	t.Run("answers the limited user requests without connecting", func(t *testing.T) {
		t.Parallel()
		tm := newSqliteTeam(t)
		recorder := startConnectionRecorder(t)
		sqlite := newSqliteSettings(host)
		sqlite.SshConnection.Host = recorder.host
		sqlite.SshConnection.Port = recorder.port
		target := newSettingsTarget(tm.workspace.Id, nil, fromSqliteSettings(t, sqlite))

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

func newSqliteSettings(host containers.SqliteHost) apiclient.SqliteSettings {
	return apiclient.SqliteSettings{
		Type: apiclient.SqliteSettingsTypeSQLITE,
		SshConnection: apiclient.SshConnectionSettings{
			Host:                 host.Endpoint.Host,
			Port:                 host.Endpoint.Port,
			Username:             containers.SqliteHostOwner,
			AuthType:             apiclient.SshAuthTypePASSWORD,
			Password:             new(containers.SqliteHostPassword),
			PrivateKey:           nil,
			PrivateKeyPassphrase: nil,
		},
		FilePath: sqliteTestDatabasePath,
	}
}

func newSqliteKeySettings(t *testing.T, host containers.SqliteHost) apiclient.SqliteSettings {
	t.Helper()

	sqlite := newSqliteSettings(host)
	sqlite.SshConnection.AuthType = apiclient.SshAuthTypePRIVATEKEY
	sqlite.SshConnection.Password = nil
	sqlite.SshConnection.PrivateKey = new(readBastionTestKey(t))

	return sqlite
}

// readSqliteHostKey reads a key the SQLite hosts accept; they install the bastion's public keys.
func readSqliteHostKey(t *testing.T, keyFileName string) string {
	t.Helper()

	privateKey, err := os.ReadFile(filepath.Join(containers.GetSSHBastionTestdataDir(t), keyFileName))
	require.NoError(t, err)

	return string(privateKey)
}

func fromSqliteSettings(t *testing.T, sqlite apiclient.SqliteSettings) apiclient.DatabaseSettings {
	t.Helper()

	return toSettings(t, func(settings *apiclient.DatabaseSettings) error {
		return settings.FromSqliteSettings(sqlite)
	})
}

func getSqliteSettings(t *testing.T, database apiclient.Database) apiclient.SqliteSettings {
	t.Helper()

	sqlite, err := database.Settings.AsSqliteSettings()
	require.NoError(t, err)

	return sqlite
}
