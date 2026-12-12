package backups_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

//nolint:tparallel // The subtests share one source server.
func TestLogicalBackupInLocalSubPath(t *testing.T) {
	t.Parallel()

	server := startRestoreServer(t, restoreServerImage)

	t.Run("preserves an earlier deletion when the primary dump cannot register", func(t *testing.T) {
		tm := newTeam(t, apptest.WithStorageWriteBarriers())
		primary := tm.createLocalStorage(t)
		databaseID := createSubPathSourceDatabase(t, tm, server, primary)
		barrier := tm.app.HoldLocalWrites(t, apptest.BeforeRegistration, "")
		backup := startRestorableBackup(t, tm.owner, databaseID)
		name := barrier.Wait(t)
		checkUnchanged := tm.app.SeedConflictingDeletion(t, primary, name)

		barrier.Release()
		waitForRestorableBackupStatus(t, tm.owner, backup.Id, apiclient.LogicalBackupStatusFAILED)
		tm.app.WaitForBackupRuns(t)
		checkUnchanged()
		assert.False(t, tm.app.IsLocalStorageFilePresent(t, name))
	})

	t.Run("delivers a visible file only after publication", func(t *testing.T) {
		tm := newTeam(t)
		primary := createLocalStorageWithSubPath(t, tm, "primary")
		target := createLocalStorageWithSubPath(t, tm, "secondary")
		databaseID := createSubPathSourceDatabase(t, tm, server, primary)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE, apptest.ToStorageInputs(primary, target))
		backup := completeRestorableBackup(t, tm.owner, databaseID)
		name := getStoredCopyFileName(t, tm, backup.Id, primary)
		content, err := os.ReadFile(filepath.Join(tm.app.GetDataFolder(), "primary", name))
		require.NoError(t, err)
		require.NotEmpty(t, content)

		tm.app.ExecuteSQL(t, "UPDATE backups_logical SET status='IN_PROGRESS' WHERE id=?", backup.Id)
		tm.app.ExecuteSQL(
			t,
			"UPDATE backups_logical_copies SET status='PENDING',stored_at=NULL WHERE backup_id=? AND storage_id=?",
			backup.Id,
			primary,
		)
		publication := tm.app.BeginSQLTransaction(t)
		publication.ExecuteSQL(
			t,
			"UPDATE backups_logical_copies SET status='STORED',stored_at=now() WHERE backup_id=? AND storage_id=?",
			backup.Id,
			primary,
		)
		publication.ExecuteSQL(t, "UPDATE backups_logical SET status='COMPLETED' WHERE id=?", backup.Id)
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
		tm.app.WaitForBackupRuns(t)
		assert.Equal(
			t,
			1,
			countRows(
				t,
				tm,
				"SELECT count(*) FROM backups_logical_copies c JOIN backups_config_storages s ON s.id=c.config_storage_id WHERE c.backup_id=? AND c.storage_id=? AND c.attempt_count=0 AND c.status='PENDING' AND c.next_attempt_at<=?",
				backup.Id,
				target,
				tm.app.Clock.Now(),
			),
		)
		entries, err := os.ReadDir(filepath.Join(tm.app.GetDataFolder(), "secondary"))
		if !os.IsNotExist(err) {
			require.NoError(t, err)
		}
		assert.Empty(t, entries)

		publication.Commit(t)
		deliverCopyUntil(t, tm, backup.Id, target, apiclient.LogicalBackupCopyStatusSTORED)
		delivered, err := os.ReadFile(
			filepath.Join(tm.app.GetDataFolder(), "secondary", getStoredCopyFileName(t, tm, backup.Id, target)),
		)
		require.NoError(t, err)
		assert.Equal(t, content, delivered)
	})

	t.Run("rejects a visible uncommitted file and removes it after restart", func(t *testing.T) {
		tm := newTeam(t)
		storageID := createLocalStorageWithSubPath(t, tm, "nfs/team")
		databaseID := createSubPathSourceDatabase(t, tm, server, storageID)
		committed := completeRestorableBackup(t, tm.owner, databaseID)
		stored := getBackupFileName(t, tm, committed.Id)
		interrupted := uuid.New()
		name := "partial-" + interrupted.String()
		tm.app.InsertLogicalBackupRow(
			t,
			apptest.LogicalBackupRow{
				ID:         interrupted,
				DatabaseID: databaseID,
				StorageID:  storageID,
				Status:     "IN_PROGRESS",
				FileName:   name,
			},
		)
		tm.app.WriteUnpublishedFile(t, storageID, name)
		path := filepath.Join(tm.app.GetDataFolder(), "nfs/team", name)
		require.FileExists(t, path)
		token := issueDownloadToken(t, tm.owner, interrupted)
		download := requestBackupDownload(t, tm, interrupted, token.Token)
		require.GreaterOrEqual(t, download.StatusCode(), 400, string(download.Body))
		restore := startRestore(t, tm.owner, interrupted, server.newRestoreTarget(t, server.newTargetSpec(t)))
		requireInvalidField(t, restore.StatusCode(), restore.Body, "backupId")
		tm.app.RestartModules(t)
		waitForRestorableBackupStatus(t, tm.owner, interrupted, apiclient.LogicalBackupStatusFAILED)
		tm.app.RunJobPass(t, storageFileDeletionJobName)
		assert.NoFileExists(t, path)
		assert.FileExists(t, filepath.Join(tm.app.GetDataFolder(), "nfs/team", stored))
		retry := completeRestorableBackup(t, tm.owner, databaseID)
		assert.NotEqual(t, name, getBackupFileName(t, tm, retry.Id))
	})
	t.Run("stores, downloads and deletes the backup in the sub-path folder", func(t *testing.T) {
		tm := newTeam(t)
		storageID := createLocalStorageWithSubPath(t, tm, "nfs/team-a")
		databaseID := createSubPathSourceDatabase(t, tm, server, storageID)

		completedBackup := completeRestorableBackup(t, tm.owner, databaseID)
		fileName := getBackupFileName(t, tm, completedBackup.Id)

		assert.FileExists(t, filepath.Join(tm.app.GetDataFolder(), "nfs", "team-a", fileName))
		assert.False(t, tm.app.IsLocalStorageFilePresent(t, fileName))

		issuedToken := issueDownloadToken(t, tm.owner, completedBackup.Id)
		downloadedFile := downloadBackupFile(t, tm, completedBackup.Id, issuedToken.Token)
		assert.InDelta(t, float64(len(downloadedFile))/(1024*1024), completedBackup.SizeMb, 1e-9)

		response := requestLogicalBackupDeletion(t, tm.owner, completedBackup.Id)
		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		tm.app.RunJobPass(t, storageFileDeletionJobName)

		assert.NoFileExists(t, filepath.Join(tm.app.GetDataFolder(), "nfs", "team-a", fileName))
	})

	t.Run("copies the backup into a local storage with another sub-path", func(t *testing.T) {
		tm := newTeam(t)
		primaryStorageID := createLocalStorageWithSubPath(t, tm, "team-a")
		copyStorageID := createLocalStorageWithSubPath(t, tm, "team-b")
		databaseID := createSubPathSourceDatabase(t, tm, server, primaryStorageID)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(primaryStorageID, copyStorageID))

		completedBackup := completeRestorableBackup(t, tm.owner, databaseID)
		deliverCopyUntil(t, tm, completedBackup.Id, copyStorageID, apiclient.LogicalBackupCopyStatusSTORED)

		primaryContent, err := os.ReadFile(filepath.Join(tm.app.GetDataFolder(), "team-a",
			getStoredCopyFileName(t, tm, completedBackup.Id, primaryStorageID)))
		require.NoError(t, err)
		copiedContent, err := os.ReadFile(filepath.Join(tm.app.GetDataFolder(), "team-b",
			getStoredCopyFileName(t, tm, completedBackup.Id, copyStorageID)))
		require.NoError(t, err)
		assert.Equal(t, primaryContent, copiedContent)
	})

	t.Run("fails the backup and writes nothing when the sub-path folder links outside the data folder",
		func(t *testing.T) {
			tm := newTeam(t)
			storageID := createLocalStorageWithSubPath(t, tm, "escape")
			targetFolder := t.TempDir()
			require.NoError(t, os.Symlink(targetFolder, filepath.Join(tm.app.GetDataFolder(), "escape")))
			databaseID := createSubPathSourceDatabase(t, tm, server, storageID)

			startedBackup := startRestorableBackup(t, tm.owner, databaseID)
			failedBackup := waitForRestorableBackupStatus(t, tm.owner, startedBackup.Id,
				apiclient.LogicalBackupStatusFAILED)

			require.NotNil(t, failedBackup.FailMessage)
			assert.Contains(t, *failedBackup.FailMessage, "escapes the data folder")
			targetEntries, err := os.ReadDir(targetFolder)
			require.NoError(t, err)
			assert.Empty(t, targetEntries)
		})
}

func createLocalStorageWithSubPath(t *testing.T, tm team, subPath string) uuid.UUID {
	t.Helper()

	var settings apiclient.StorageSettings
	require.NoError(t, settings.FromLocalStorageSettings(apiclient.LocalStorageSettings{
		Type:    apiclient.LocalStorageSettingsTypeLOCAL,
		SubPath: &subPath,
	}))

	return apptest.CreateStorage(t, tm.owner, tm.workspace.Id, settings).Id
}

func createSubPathSourceDatabase(t *testing.T, tm team, server restoreServer, storageID uuid.UUID) uuid.UUID {
	t.Helper()

	sourceName := server.createSourceDatabase(t)
	createdDatabase := apptest.CreateDatabase(t, tm.owner, tm.workspace.Id, server.newDatabaseSettings(t, sourceName))
	saveLogicalBackupConfig(t, tm.owner, createdDatabase.Id, storageID)

	return createdDatabase.Id
}
