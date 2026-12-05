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
