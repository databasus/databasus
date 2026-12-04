package sqlite

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

const (
	storageFileDeletionJobName = "storage_file_deletion"
	// quickStopLimit is well below the 30-second SSH handshake timeout, so a stop that only the
	// timeout ended fails the check.
	quickStopLimit = 10 * time.Second
)

var (
	errStillLocked     = errors.New("the application still cannot write")
	errNotConnectedYet = errors.New("the backup has not connected yet")
)

//nolint:tparallel // The scenarios share one server.
func TestSqliteBackupInterruption(t *testing.T) {
	t.Parallel()

	server := startDebianServerWithSqlite3(t)

	t.Run("cancels a backup of a rollback-mode database and frees it for the application", func(t *testing.T) {
		databasePath := server.putApplicationDatabase(t, "rollback.db", rollbackJournalMode)
		tm := server.newTeam(t)
		webhook := startFailureWebhook(t, tm)
		databaseID := createDatabaseWithNotifier(t, tm, server.newSettings(databasePath), webhook.notifierID)
		proxy := routeThroughPausingProxy(t, tm, server, databaseID)
		runningBackup := startBackup(t, tm, databaseID)
		waitUntilPaused(t, proxy)
		_, lockedExitCode := server.runSqlite(t, databasePath, "INSERT INTO sequence(n) VALUES (1);")
		require.NotZero(t, lockedExitCode, "the reader holds no lock on the database")

		cancelResponse, err := tm.Owner.Client.CancelLogicalBackupWithResponse(t.Context(), runningBackup.Id)
		require.NoError(t, err)
		require.Equal(t, http.StatusAccepted, cancelResponse.StatusCode(), string(cancelResponse.Body))
		proxy.Resume()

		assert.Equal(t, apiclient.LogicalBackupStatusCANCELED, tm.WaitForBackupOutcome(t, runningBackup.Id).Status)
		server.waitUntilReaderExits(t)
		server.waitUntilWritable(t, databasePath)
		tm.App.WaitForBackupRuns(t)
		tm.App.WaitForNotificationDeliveries(t)
		assert.Zero(t, webhook.requestCount.Load())
		assert.Nil(t, getLastBackupErrorMessage(t, tm, databaseID))
	})

	t.Run("fails the backup and deletes its file when the reader is killed", func(t *testing.T) {
		databasePath := server.putApplicationDatabase(t, "killed.db", walJournalMode)
		tm := server.newTeam(t)
		databaseID := tm.CreateDatabase(t, server.newSettings(databasePath)).Id
		proxy := routeThroughPausingProxy(t, tm, server, databaseID)
		runningBackup := startBackup(t, tm, databaseID)
		waitUntilPaused(t, proxy)
		backupFileName := getBackupFileName(t, tm, runningBackup.Id)

		server.host.RunAsRoot(t, `for p in /proc/[0-9]*; do `+
			`if tr '\0' ' ' < "$p/cmdline" 2>/dev/null | grep -q '/\.databasus-[A-Za-z0-9]\{6\}/r'; `+
			`then kill -9 "${p#/proc/}"; fi; done`)
		proxy.Resume()

		failedBackup := tm.WaitForBackupOutcome(t, runningBackup.Id)
		assert.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)
		tm.App.RunJobPass(t, storageFileDeletionJobName)
		assert.Empty(t, tm.App.ListLocalStorageFiles(t, backupFileName))
	})

	t.Run("fails the backup with the lost connection when the network goes silent", func(t *testing.T) {
		databasePath := server.putApplicationDatabase(t, "silent.db", walJournalMode)
		tm := server.newTeam(t)
		databaseID := tm.CreateDatabase(t, server.newSettings(databasePath)).Id
		proxy := routeThroughPausingProxy(t, tm, server, databaseID)
		runningBackup := startBackup(t, tm, databaseID)
		waitUntilPaused(t, proxy)

		failedBackup := tm.WaitForBackupOutcome(t, runningBackup.Id)

		assert.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)
		assert.Contains(t, getFailMessage(failedBackup), "connection was lost")
		server.waitUntilReaderExits(t)
	})

	t.Run("fails the backup with the storage error when the storage fails", func(t *testing.T) {
		databasePath := server.putApplicationDatabase(t, "storage.db", walJournalMode)
		tm := server.newTeam(t)

		failedBackup := tm.RequireBackupFailsWithoutHanging(
			t,
			tm.CreateDatabase(t, server.newSettings(databasePath)).Id,
		)

		assert.Contains(t, getFailMessage(failedBackup), "save to storage")
		assert.Contains(t, getFailMessage(failedBackup), "The specified bucket does not exist")
	})

	t.Run("fails the backup with the error of the reader when the file cannot be read", func(t *testing.T) {
		const databasePath = "/srv/app.db"
		server.putDatabase(t, databasePath, readTestDataFile(t, sqliteFileTestData))
		tm := server.newTeam(t)
		databaseID := tm.CreateDatabase(t, server.newSettings(databasePath)).Id
		server.host.RunAsRoot(t, "chmod 000 "+databasePath)

		failedBackup := tm.WaitForBackupOutcome(t, startBackup(t, tm, databaseID).Id)

		assert.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)
		assert.Contains(t, getFailMessage(failedBackup), "cannot read /srv/app.db: permission denied")
	})

	t.Run("refuses to restore a backup without connecting to the target", func(t *testing.T) {
		databasePath := server.putApplicationDatabase(t, "restored.db", walJournalMode)
		tm := server.newTeam(t)
		backup := tm.BackUp(t, tm.CreateDatabase(t, server.newSettings(databasePath)).Id,
			apiclient.BackupEncryptionNONE)
		target := startCountingListener(t)

		response, err := tm.Owner.Client.StartRestoreWithResponse(t.Context(), apiclient.RestoreStart{
			BackupId: backup.Id,
			Target:   newPostgresqlRestoreTarget(t, target.endpoint),
		})

		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, response.StatusCode(), string(response.Body))
		assert.Contains(t, string(response.Body), string(apiclient.ProblemCodeInvalidRequest))
		assert.Zero(t, target.connectionCount.Load())
		assert.Zero(t, tm.CountRestores(t, backup.Id))
	})
}

//nolint:tparallel // The scenarios share one server.
func TestSqliteBackupDuringSshHandshake(t *testing.T) {
	t.Parallel()

	server := startDebianServerWithSqlite3(t)

	t.Run("records a cancel at once without marking the database as failing", func(t *testing.T) {
		tm := server.newTeam(t)
		webhook := startFailureWebhook(t, tm)
		databaseID := createSilentServerDatabase(t, tm, server, webhook.notifierID)
		silentServer := startCountingListener(t)
		routeToEndpoint(t, tm, databaseID, silentServer.endpoint)
		runningBackup := startBackup(t, tm, databaseID)
		silentServer.waitForConnection(t)
		cancelledAt := time.Now()

		cancelResponse, err := tm.Owner.Client.CancelLogicalBackupWithResponse(t.Context(), runningBackup.Id)

		require.NoError(t, err)
		require.Equal(t, http.StatusAccepted, cancelResponse.StatusCode(), string(cancelResponse.Body))
		assert.Equal(t, apiclient.LogicalBackupStatusCANCELED, tm.WaitForBackupOutcome(t, runningBackup.Id).Status)
		tm.App.WaitForBackupRuns(t)
		assert.Less(t, time.Since(cancelledAt), quickStopLimit)
		tm.App.WaitForNotificationDeliveries(t)
		assert.Zero(t, webhook.requestCount.Load())
		assert.Nil(t, getLastBackupErrorMessage(t, tm, databaseID))
	})

	t.Run("records the shutdown message when Databasus stops", func(t *testing.T) {
		tm := server.newTeam(t)
		webhook := startFailureWebhook(t, tm)
		databaseID := createSilentServerDatabase(t, tm, server, webhook.notifierID)
		silentServer := startCountingListener(t)
		routeToEndpoint(t, tm, databaseID, silentServer.endpoint)
		runningBackup := startBackup(t, tm, databaseID)
		silentServer.waitForConnection(t)
		stoppedAt := time.Now()

		tm.App.RestartModules(t)

		assert.Less(t, time.Since(stoppedAt), quickStopLimit)
		failedBackup := tm.WaitForBackupOutcome(t, runningBackup.Id)
		assert.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)
		assert.Equal(t, "backup interrupted by application shutdown", getFailMessage(failedBackup))
		tm.App.WaitForBackupRuns(t)
		tm.App.WaitForNotificationDeliveries(t)
		assert.Equal(t, int64(1), webhook.requestCount.Load())
	})
}

func startBackup(t *testing.T, tm enginetest.Team, databaseID uuid.UUID) apiclient.LogicalBackup {
	t.Helper()

	tm.EnableBackups(t, databaseID, tm.StorageID, apiclient.BackupEncryptionNONE)

	return tm.StartBackup(t, databaseID)
}

// createSilentServerDatabase creates a database on the real server, because creating it tests the
// connection, for a test that then points it at a server that never answers.
func createSilentServerDatabase(
	t *testing.T,
	tm enginetest.Team,
	server sqliteServer,
	notifierID uuid.UUID,
) uuid.UUID {
	t.Helper()

	databasePath := applicationDataDir + "/silent-" + uuid.NewString()[:8] + ".db"
	server.putDatabase(t, databasePath, readTestDataFile(t, sqliteFileTestData))

	return createDatabaseWithNotifier(t, tm, server.newSettings(databasePath), notifierID)
}

// failureWebhook counts the notifications its notifier delivers, which accepts every category.
type failureWebhook struct {
	notifierID   uuid.UUID
	requestCount *atomic.Int64
}

func startFailureWebhook(t *testing.T, tm enginetest.Team) failureWebhook {
	t.Helper()

	requestCount := &atomic.Int64{}
	endpoint := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requestCount.Add(1)
		writer.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(endpoint.Close)

	var notifierSettings apiclient.NotifierSettings
	require.NoError(t, notifierSettings.FromWebhookNotifierSettings(apiclient.WebhookNotifierSettings{
		Type:               apiclient.WebhookNotifierSettingsTypeWEBHOOK,
		WebhookUrl:         endpoint.URL,
		WebhookMethod:      apiclient.WebhookNotifierSettingsWebhookMethodPOST,
		BodyTemplate:       nil,
		Headers:            []apiclient.WebhookHeader{},
		AcceptedCategories: []apiclient.NotificationCategory{apiclient.NotificationCategoryALL},
	}))
	notifier := apptest.CreateNotifier(t, tm.Owner, tm.Workspace.Id, notifierSettings)

	return failureWebhook{notifierID: notifier.Id, requestCount: requestCount}
}

func createDatabaseWithNotifier(
	t *testing.T,
	tm enginetest.Team,
	settings apiclient.SqliteSettings,
	notifierID uuid.UUID,
) uuid.UUID {
	t.Helper()

	response, err := tm.Owner.Client.CreateDatabaseWithResponse(t.Context(), apiclient.DatabaseCreate{
		WorkspaceId: tm.Workspace.Id,
		Name:        "Database with a failure webhook",
		NotifierIds: []uuid.UUID{notifierID},
		Settings:    enginetest.NewDatabaseSettings(t, settings),
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))

	return response.JSON201.Id
}

func getLastBackupErrorMessage(t *testing.T, tm enginetest.Team, databaseID uuid.UUID) *string {
	t.Helper()

	readDatabase, err := tm.Owner.Client.GetDatabaseWithResponse(t.Context(), databaseID)
	require.NoError(t, err)
	require.NotNil(t, readDatabase.JSON200, string(readDatabase.Body))

	return readDatabase.JSON200.LastBackupErrorMessage
}

// routeToEndpoint points the database's SSH connection at endpoint by SQL, because saving it through
// the API would test the connection there.
func routeToEndpoint(t *testing.T, tm enginetest.Team, databaseID uuid.UUID, endpoint containers.Endpoint) {
	t.Helper()

	tm.App.ExecuteSQL(t, "UPDATE databases_sqlite SET ssh_host = ?, ssh_port = ? WHERE database_id = ?",
		endpoint.Host, endpoint.Port, databaseID)
}

func (s sqliteServer) waitUntilWritable(t *testing.T, databasePath string) {
	t.Helper()

	testwait.Until(t, "the application writes to the database again", func(context.Context) error {
		if _, exitCode := s.runSqlite(t, databasePath, "INSERT INTO sequence(n) VALUES (1);"); exitCode != 0 {
			return errStillLocked
		}

		return nil
	})
}

func getBackupFileName(t *testing.T, tm enginetest.Team, backupID uuid.UUID) string {
	t.Helper()

	var fileNames []string
	tm.App.QuerySQL(t, &fileNames,
		"SELECT file_name FROM backups_logical_copies WHERE backup_id = ? ORDER BY created_at LIMIT 1", backupID)
	require.Len(t, fileNames, 1)

	return fileNames[0]
}

// countingListener accepts TCP connections, counts them and never answers, as a server that accepted
// the connection and hangs, or a target that must not be reached.
type countingListener struct {
	endpoint        containers.Endpoint
	connectionCount *atomic.Int64
}

func startCountingListener(t *testing.T) countingListener {
	t.Helper()

	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	counted := countingListener{connectionCount: &atomic.Int64{}, endpoint: containers.Endpoint{}}

	go func() {
		for {
			connection, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}

			t.Cleanup(func() { _ = connection.Close() })
			counted.connectionCount.Add(1)
		}
	}()

	listenerAddress, isTCPAddress := listener.Addr().(*net.TCPAddr)
	require.True(t, isTCPAddress)
	counted.endpoint = containers.Endpoint{Host: "127.0.0.1", Port: listenerAddress.Port}

	return counted
}

func (l countingListener) waitForConnection(t *testing.T) {
	t.Helper()

	testwait.Until(t, "the backup connects to the SSH server", func(context.Context) error {
		if l.connectionCount.Load() == 0 {
			return errNotConnectedYet
		}

		return nil
	})
}

func newPostgresqlRestoreTarget(t *testing.T, endpoint containers.Endpoint) apiclient.RestoreTarget {
	t.Helper()

	var target apiclient.RestoreTarget
	require.NoError(t, target.FromPostgresqlRestoreTarget(apiclient.PostgresqlRestoreTarget{
		Type:                apiclient.PostgresqlRestoreTargetTypePOSTGRESLOGICAL,
		Host:                endpoint.Host,
		Port:                endpoint.Port,
		Username:            "postgres",
		Password:            new("password"),
		Database:            "restored",
		CpuCount:            1,
		IsExcludeExtensions: false,
		IsRestoreOwnership:  false,
		IsRestorePrivileges: false,
		SshTunnel:           enginetest.NewDisabledSSHTunnelSettings(),
		SslMode:             apiclient.PostgresqlSslModeDisable,
		SslClientCert:       nil,
		SslClientKey:        nil,
		SslRootCert:         nil,
	}))

	return target
}
