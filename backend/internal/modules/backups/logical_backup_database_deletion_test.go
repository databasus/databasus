package backups_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

//nolint:tparallel // The subtests share one source server.
func TestDeleteDatabaseWithLogicalBackups(t *testing.T) {
	t.Parallel()

	server := startRestoreServer(t, restoreServerImage)

	t.Run("removes the backups, their restore and token and their files with the database", func(t *testing.T) {
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, server)
		secondBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		restoredBackupRestore := requireStartedRestore(t, tm.owner, database.backup.Id,
			server.newRestoreTarget(t, server.newTargetSpec(t)))
		waitForRestoreStatus(t, tm.owner, restoredBackupRestore.Id, apiclient.RestoreStatusCOMPLETED)
		issuedToken := issueDownloadToken(t, tm.owner, database.backup.Id)
		backupFileNames := []string{
			getBackupFileName(t, tm, database.backup.Id),
			getBackupFileName(t, tm, secondBackup.Id),
		}

		deleteResponse, err := tm.owner.Client.DeleteDatabaseWithResponse(t.Context(), database.databaseID)

		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, deleteResponse.StatusCode(), string(deleteResponse.Body))
		for _, backupFileName := range backupFileNames {
			assert.Equal(t, []string{backupFileName}, listPendingFileDeletions(t, tm, backupFileName))
		}

		for _, backupID := range []apiclient.BackupId{database.backup.Id, secondBackup.Id} {
			readResponse := requestLogicalBackup(t, tm.owner, backupID)
			requireProblem(t, readResponse.StatusCode(), readResponse.Body, http.StatusNotFound,
				apiclient.ProblemCodeNotFound)
		}

		restoreResponse, err := tm.owner.Client.GetRestoreWithResponse(t.Context(), restoredBackupRestore.Id)
		require.NoError(t, err)
		requireProblem(t, restoreResponse.StatusCode(), restoreResponse.Body, http.StatusNotFound,
			apiclient.ProblemCodeNotFound)

		downloadResponse := requestBackupDownload(t, tm, database.backup.Id, issuedToken.Token)
		requireProblem(t, downloadResponse.StatusCode(), downloadResponse.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)

		tm.app.RunJobPass(t, storageFileDeletionJobName)

		for _, backupFileName := range backupFileNames {
			assert.Empty(t, tm.app.ListLocalStorageFiles(t, backupFileName))
		}
	})

	t.Run("deletes the file of every copy of each backup in both storages with the database", func(t *testing.T) {
		tm := newTeam(t)
		source := newBackupSourceDatabase(t, tm, server)
		bucket := apptest.CreateLockedStorageNamespace(t, tm.owner, tm.workspace.Id)
		checks := bucket.ObserveInspections(t, tm.owner)
		saveStorageList(
			t,
			tm,
			source.databaseID,
			apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(source.storageID, bucket.StorageID),
		)
		backupIDs := []uuid.UUID{
			completeRestorableBackup(t, tm.owner, source.databaseID).Id,
			completeRestorableBackup(t, tm.owner, source.databaseID).Id,
		}
		for _, backupID := range backupIDs {
			deliverCopyUntil(t, tm, backupID, bucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
		}

		copyFiles := listCopyFiles(t, tm, backupIDs...)
		require.Len(t, copyFiles, 4)
		held := getStoredCopyFileName(t, tm, backupIDs[0], bucket.StorageID)
		bucket.SetLegalHold(t, held, minio.LegalHoldEnabled)
		checks.Requests.Store(0)

		deleteResponse, err := tm.owner.Client.DeleteDatabaseWithResponse(t.Context(), source.databaseID)

		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, deleteResponse.StatusCode(), string(deleteResponse.Body))
		require.Zero(t, checks.Requests.Load())
		require.ElementsMatch(t, copyFiles, listPendingDeletionsOfCopyFiles(t, tm, copyFiles))

		tm.app.RunJobPass(t, storageFileDeletionJobName)
		bucket.RequireFile(t, held)
		require.Equal(t, []string{held}, listPendingDeletionFileNames(t, tm, bucket.StorageID))
		bucket.SetLegalHold(t, held, minio.LegalHoldDisabled)
		tm.app.Clock.Advance(time.Hour)

		tm.app.RunJobPass(t, storageFileDeletionJobName)

		require.Empty(t, listPendingDeletionsOfCopyFiles(t, tm, copyFiles))
		for _, deletedCopyFile := range copyFiles {
			assert.False(t, isCopyFilePresent(t, tm, bucket, deletedCopyFile), deletedCopyFile.FileName)
		}
	})
}
