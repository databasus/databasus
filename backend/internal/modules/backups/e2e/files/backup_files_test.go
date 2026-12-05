package files

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

const (
	storageFileDeletionJobName    = "storage_file_deletion"
	logicalBackupSchedulerJobName = "backups_logical_scheduler"
)

//nolint:tparallel // The scenarios share one server.
func TestBackupFiles(t *testing.T) {
	t.Parallel()

	server := startFilesServer(t)

	for _, storageEncryption := range []apiclient.BackupEncryption{
		apiclient.BackupEncryptionNONE,
		apiclient.BackupEncryptionENCRYPTED,
	} {
		t.Run("downloads an archive that extracts to the same tree when storage is "+string(storageEncryption),
			func(t *testing.T) {
				appDir := server.makeScenarioDir(t, "app")
				server.host.RunAsRoot(t, `set -e
					cd `+appDir+`
					mkdir -p uploads/2026/12 config empty
					head -c 3000000 /dev/urandom > uploads/2026/12/photo.jpg
					printf 'key = value' > config/app.toml
					printf '' > uploads/empty.txt`)
				tm := enginetest.NewTeam(t)

				backup := tm.BackUp(t, tm.CreateDatabase(t, server.newSettings(appDir)).Id, storageEncryption)

				extractedDir := extractTarGz(t, tm.DownloadBackup(t, backup.Id))
				assert.Equal(t, server.describeTreeOnServer(t, appDir), describeExtractedTree(t, extractedDir, appDir))
			})
	}

	t.Run("records the sum of the archived file sizes as the raw size", func(t *testing.T) {
		appDir := server.makeScenarioDir(t, "sized")
		server.host.RunAsRoot(t, "head -c 3145728 /dev/zero > "+appDir+"/three && "+
			"head -c 5242880 /dev/zero > "+appDir+"/five")
		tm := enginetest.NewTeam(t)

		backup := tm.BackUp(t, tm.CreateDatabase(t, server.newSettings(appDir)).Id, apiclient.BackupEncryptionNONE)

		assert.InDelta(t, 8.0, backup.RawDatabaseSizeMb, 0.001)
	})

	t.Run("fails naming both files and deletes the file when two files cannot be read", func(t *testing.T) {
		appDir := server.makeScenarioDir(t, "keys")
		server.host.RunAsRoot(t, "printf 'ok' > "+appDir+"/readable.txt")
		tm := enginetest.NewTeam(t)
		databaseID := tm.CreateDatabase(t, server.newSettings(appDir)).Id
		server.host.RunAsRoot(t, "printf 'a' > "+appDir+"/a.key && printf 'b' > "+appDir+"/b.key && "+
			"chmod 600 "+appDir+"/a.key "+appDir+"/b.key")

		failedBackup := tm.WaitForBackupOutcome(t, startBackup(t, tm, databaseID).Id)

		assert.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)
		assert.Contains(t, getFailMessage(failedBackup), "2")
		assert.Contains(t, getFailMessage(failedBackup), appDir+"/a.key")
		assert.Contains(t, getFailMessage(failedBackup), appDir+"/b.key")
		require.NotEmpty(t, tm.App.ListLocalStorageFiles(t, ""))
		tm.App.RunJobPass(t, storageFileDeletionJobName)
		assert.Empty(t, tm.App.ListLocalStorageFiles(t, ""))
	})

	t.Run("fails naming the file when a file is truncated while the backup reads it", func(t *testing.T) {
		appDir := server.makeScenarioDir(t, "truncated")
		server.host.RunAsRoot(t, "head -c 41943040 /dev/urandom > "+appDir+"/app.log && chmod 644 "+appDir+"/app.log")
		tm := enginetest.NewTeam(t)
		databaseID := tm.CreateDatabase(t, server.newSettings(appDir)).Id
		proxy := routeThroughPausingProxy(t, tm, server, databaseID)
		runningBackup := startBackup(t, tm, databaseID)
		waitUntilPaused(t, proxy)

		server.host.RunAsRoot(t, "truncate -s 0 "+appDir+"/app.log")
		proxy.Resume()

		failedBackup := tm.WaitForBackupOutcome(t, runningBackup.Id)
		assert.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)
		assert.Contains(t, getFailMessage(failedBackup), appDir+"/app.log")
	})

	t.Run("fails naming the lost connection and retries when the network goes silent", func(t *testing.T) {
		appDir := server.makeScenarioDir(t, "silent")
		server.host.RunAsRoot(t, "head -c 41943040 /dev/urandom > "+appDir+"/data.bin && chmod 644 "+appDir+"/data.bin")
		tm := enginetest.NewTeam(t)
		databaseID := tm.CreateDatabase(t, server.newSettings(appDir)).Id
		proxy := routeThroughPausingProxy(t, tm, server, databaseID)
		enableRetryingBackups(t, tm, databaseID)
		runningBackup := tm.StartBackup(t, databaseID)
		waitUntilPaused(t, proxy)

		failedBackup := tm.WaitForBackupOutcome(t, runningBackup.Id)
		tm.App.RunJobPass(t, logicalBackupSchedulerJobName)

		assert.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)
		assert.Contains(t, getFailMessage(failedBackup), "connection was lost")
		assert.Equal(t, 2, countBackups(t, tm, databaseID))
	})

	t.Run("fails the backup with the storage error when the storage fails", func(t *testing.T) {
		appDir := server.makeScenarioDir(t, "storage")
		server.host.RunAsRoot(t, "printf 'ok' > "+appDir+"/file.txt")
		tm := enginetest.NewTeam(t)

		failedBackup := tm.RequireBackupFailsWithoutHanging(t, tm.CreateDatabase(t, server.newSettings(appDir)).Id)

		assert.Contains(t, getFailMessage(failedBackup), "save to storage")
		assert.Contains(t, getFailMessage(failedBackup), "The specified bucket does not exist")
		assert.NotContains(t, getFailMessage(failedBackup), "backup cancelled")
	})

	t.Run("records a cancel without a failure notification", func(t *testing.T) {
		appDir := server.makeScenarioDir(t, "cancelled")
		server.host.RunAsRoot(t, "head -c 41943040 /dev/urandom > "+appDir+"/data.bin && chmod 644 "+appDir+"/data.bin")
		tm := enginetest.NewTeam(t)
		webhook := startFailureWebhook(t, tm)
		databaseID := createDatabaseWithNotifier(t, tm, server.newSettings(appDir), webhook.notifierID)
		proxy := routeThroughPausingProxy(t, tm, server, databaseID)
		runningBackup := startBackup(t, tm, databaseID)
		waitUntilPaused(t, proxy)

		cancelResponse, err := tm.Owner.Client.CancelLogicalBackupWithResponse(t.Context(), runningBackup.Id)
		require.NoError(t, err)
		require.Equal(t, http.StatusAccepted, cancelResponse.StatusCode(), string(cancelResponse.Body))
		proxy.Resume()

		assert.Equal(t, apiclient.LogicalBackupStatusCANCELED, tm.WaitForBackupOutcome(t, runningBackup.Id).Status)
		tm.App.WaitForBackupRuns(t)
		tm.App.WaitForNotificationDeliveries(t)
		assert.Zero(t, webhook.requestCount.Load())
		assert.Nil(t, getLastBackupErrorMessage(t, tm, databaseID))
	})

	t.Run("refuses to restore a backup without connecting to the target", func(t *testing.T) {
		appDir := server.makeScenarioDir(t, "restored")
		server.host.RunAsRoot(t, "printf 'ok' > "+appDir+"/file.txt")
		tm := enginetest.NewTeam(t)
		backup := tm.BackUp(t, tm.CreateDatabase(t, server.newSettings(appDir)).Id, apiclient.BackupEncryptionNONE)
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
