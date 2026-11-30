package backups_test

import (
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

//nolint:tparallel // The subtests share one source server.
func TestDeleteLogicalBackup(t *testing.T) {
	t.Parallel()

	server := startRestoreServer(t, restoreServerImage)

	t.Run("removes the backup from the list and deletes its file", func(t *testing.T) {
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, server)
		keptBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		deletedFileName := getBackupFileName(t, tm, database.backup.Id)
		keptFileName := getBackupFileName(t, tm, keptBackup.Id)
		require.Equal(t, []string{deletedFileName}, tm.app.ListLocalStorageFiles(t, deletedFileName))

		response := requestLogicalBackupDeletion(t, tm.owner, database.backup.Id)

		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Equal(t, []uuid.UUID{keptBackup.Id}, listLogicalBackupIDs(t, tm.owner, database.databaseID))

		readResponse := requestLogicalBackup(t, tm.owner, database.backup.Id)
		requireProblem(t, readResponse.StatusCode(), readResponse.Body, http.StatusNotFound,
			apiclient.ProblemCodeNotFound)

		tm.app.RunJobPass(t, storageFileDeletionJobName)
		assert.Empty(t, tm.app.ListLocalStorageFiles(t, deletedFileName))
		assert.Equal(t, []string{keptFileName}, tm.app.ListLocalStorageFiles(t, keptFileName))
	})

	t.Run("removes a backup stored in three storages and deletes the file of each copy", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		thirdBucket := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)
		saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			append(database.listInputs(), apptest.ToStorageInputs(thirdBucket.StorageID)...))
		deletedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		deliverCopyUntil(t, tm, deletedBackup.Id, database.bucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
		deliverCopyUntil(t, tm, deletedBackup.Id, thirdBucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
		copyFiles := listCopyFiles(t, tm, deletedBackup.Id)
		require.Len(t, copyFiles, 3)

		response := requestLogicalBackupDeletion(t, tm.owner, deletedBackup.Id)

		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Empty(t, listLogicalBackupIDs(t, tm.owner, database.databaseID))
		assert.ElementsMatch(t, copyFiles, listPendingDeletionsOfCopyFiles(t, tm, copyFiles))

		tm.app.RunJobPass(t, storageFileDeletionJobName)

		assert.Empty(
			t,
			tm.app.ListLocalStorageFiles(t, getCopyFileIn(t, copyFiles, database.primaryStorageID).FileName),
		)
		assert.Empty(t, listBucketObjects(t, database.bucket))
		assert.Empty(t, listBucketObjects(t, thirdBucket))
	})

	t.Run("keeps the metadata file of the previous release when its backup is deleted", func(t *testing.T) {
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, server)
		backupFileName := getBackupFileName(t, tm, database.backup.Id)
		previousReleaseMetadataFileName := backupFileName + ".metadata"
		require.NoError(t, os.WriteFile(
			tm.app.GetLocalStorageFilePath(previousReleaseMetadataFileName), []byte(`{"encryption":"NONE"}`), 0o600,
		))

		response := requestLogicalBackupDeletion(t, tm.owner, database.backup.Id)
		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		tm.app.RunJobPass(t, storageFileDeletionJobName)

		assert.Equal(t, []string{previousReleaseMetadataFileName}, tm.app.ListLocalStorageFiles(t, backupFileName))
	})

	for _, finishedStatus := range []apiclient.LogicalBackupStatus{
		apiclient.LogicalBackupStatusFAILED,
		apiclient.LogicalBackupStatusCANCELED,
	} {
		t.Run("removes the backup from the list and leaves no pending file deletion with status "+
			string(finishedStatus), func(t *testing.T) {
			tm := newTeam(t)
			database := newBackedUpDatabase(t, tm, server)
			finishedBackupID := insertLogicalBackupRecord(
				t,
				tm,
				database.databaseID,
				database.storageID,
				finishedStatus,
				database.backup.CreatedAt.Add(time.Minute),
			)

			pendingDeletionsQuery := "SELECT count(*) FROM storages_pending_file_deletions WHERE storage_id = ?"
			pendingDeletionsBefore := countRows(t, tm, pendingDeletionsQuery, database.storageID)

			response := requestLogicalBackupDeletion(t, tm.owner, finishedBackupID)

			require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
			assert.Equal(t, []uuid.UUID{database.backup.Id}, listLogicalBackupIDs(t, tm.owner, database.databaseID))
			assert.Equal(t, pendingDeletionsBefore, countRows(t, tm, pendingDeletionsQuery, database.storageID))
		})
	}

	t.Run("returns 409 already_running for a running backup and keeps it running", func(t *testing.T) {
		tm := newTeam(t)
		source := newBackupSourceDatabase(t, tm, server)
		runningBackup, _ := startBlockedSourceBackup(t, tm, server, source)

		response := requestLogicalBackupDeletion(t, tm.owner, runningBackup.Id)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict,
			apiclient.ProblemCodeAlreadyRunning)
		assert.Equal(t, apiclient.LogicalBackupStatusINPROGRESS, getLogicalBackupStatus(t, tm.owner, runningBackup.Id))
	})

	t.Run("returns 404 not_found for a backup that does not exist", func(t *testing.T) {
		tm := newTeam(t)

		response := requestLogicalBackupDeletion(t, tm.owner, uuid.New())

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
	})
}

// listPendingFileDeletions reads the queue of the storage file deletions, which the API does not
// return, for the files whose names start with namePrefix.
func listPendingFileDeletions(t *testing.T, tm team, namePrefix string) []string {
	t.Helper()

	fileNames := []string{}
	tm.app.QuerySQL(t, &fileNames,
		"SELECT file_name FROM storages_pending_file_deletions WHERE starts_with(file_name, ?) ORDER BY file_name",
		namePrefix)

	return fileNames
}
