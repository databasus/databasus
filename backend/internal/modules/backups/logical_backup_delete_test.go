package backups_test

import (
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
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

	t.Run("refuses deletion without inspecting a reachable replacement bucket", func(t *testing.T) {
		tm := newTeam(t)
		source := newBackupSourceDatabase(t, tm, server)
		bucket := apptest.CreateLockedStorageNamespace(t, tm.owner, tm.workspace.Id)
		checks := bucket.ObserveInspections(t, tm.owner)
		saveLogicalBackupConfig(t, tm.owner, source.databaseID, bucket.StorageID)
		backup := completeRestorableBackup(t, tm.owner, source.databaseID)
		name := getBackupFileName(t, tm, backup.Id)
		bucket.SetLegalHold(t, name, minio.LegalHoldEnabled)
		replacement := "replacement-" + uuid.NewString()
		require.NoError(t, bucket.Client.MakeBucket(t.Context(), replacement, minio.MakeBucketOptions{}))

		setBucket := func(name string, lockDays *int) {
			t.Helper()

			storage, err := tm.owner.Client.GetStorageWithResponse(t.Context(), bucket.StorageID)
			require.NoError(t, err)
			settings, err := storage.JSON200.Settings.AsS3StorageSettings()
			require.NoError(t, err)

			settings.S3Bucket = name
			settings.ObjectLockDays = lockDays
			settings.S3AccessKey = new(containers.MinioRootUser)
			settings.S3SecretKey = new(containers.MinioRootPassword)
			var update apiclient.StorageSettings
			require.NoError(t, update.FromS3StorageSettings(settings))

			response, err := tm.owner.Client.UpdateStorageWithResponse(
				t.Context(),
				bucket.StorageID,
				apiclient.StorageUpdate{Name: storage.JSON200.Name, Settings: update},
			)
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		}

		setBucket(replacement, nil)
		checks.Requests.Store(0)

		response := requestLogicalBackupDeletion(t, tm.owner, backup.Id)

		requireProblem(t, response.StatusCode(), response.Body, 409, apiclient.ProblemCodeBackupDeletionBlocked)
		require.Zero(t, checks.Requests.Load())
		require.Equal(t, []uuid.UUID{backup.Id}, listLogicalBackupIDs(t, tm.owner, source.databaseID))
		require.Empty(t, listPendingDeletionFileNames(t, tm, bucket.StorageID))
		bucket.RequireFile(t, name)

		setBucket(bucket.Bucket, nil)

		require.Equal(t, 409, requestLogicalBackupDeletion(t, tm.owner, backup.Id).StatusCode())
		require.Positive(t, checks.Requests.Load())

		bucket.SetLegalHold(t, name, minio.LegalHoldDisabled)

		setBucket(bucket.Bucket, new(1))
		protected := completeRestorableBackup(t, tm.owner, source.databaseID)

		setBucket(bucket.Bucket, nil)
		checks.IsPolicyRestricted.Store(true)

		response = requestLogicalBackupDeletion(t, tm.owner, protected.Id)

		requireProblem(t, response.StatusCode(), response.Body, 409, apiclient.ProblemCodeBackupDeletionBlocked)
		require.Empty(t, listPendingDeletionFileNames(t, tm, bucket.StorageID))

		require.Equal(t, 204, requestLogicalBackupDeletion(t, tm.owner, backup.Id).StatusCode())
		require.Equal(t, []uuid.UUID{protected.Id}, listLogicalBackupIDs(t, tm.owner, source.databaseID))
		require.Equal(t, []string{name}, listPendingDeletionFileNames(t, tm, bucket.StorageID))
	})

	t.Run("keeps both copies when the second check reaches the shared deadline", func(t *testing.T) {
		tm := newTeam(t)
		id, first, second, check := prepareSlowDeletion(t, tm, server)
		copies := listCopyFiles(t, tm, id)
		require.Len(t, copies, 2)

		start := time.Now()
		response := requestLogicalBackupDeletion(t, tm.owner, id)
		requireProblem(t, response.StatusCode(), response.Body, 409, apiclient.ProblemCodeBackupDeletionBlocked)
		require.Empty(t, listPendingDeletionsOfCopyFiles(t, tm, copies))
		check.ReleaseAfterCancellation(t)
		require.Less(t, time.Since(start), 25*time.Second)
		tm.app.RunJobPass(t, storageFileDeletionJobName)
		first.RequireFile(t, getCopyFileIn(t, copies, first.StorageID).FileName)
		second.RequireFile(t, getCopyFileIn(t, copies, second.StorageID).FileName)
		require.ElementsMatch(t, copies, listCopyFiles(t, tm, id))
		require.Empty(t, listPendingDeletionsOfCopyFiles(t, tm, copies))
		require.Equal(t, 204, requestLogicalBackupDeletion(t, tm.owner, id).StatusCode())
		check.RequireRetry(t)
	})

	t.Run("keeps both copies when the secondary publishes during inspection", func(t *testing.T) {
		tm := newTeam(t)
		database := newBackupSourceDatabase(t, tm, server)
		primary := apptest.CreateLockedStorageNamespace(t, tm.owner, tm.workspace.Id)
		checks := primary.ObserveInspections(t, tm.owner)
		saveStorageList(
			t,
			tm,
			database.databaseID,
			apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(primary.StorageID, database.storageID),
		)
		backup := completeRestorableBackup(t, tm.owner, database.databaseID)
		require.Len(t, listCopyFiles(t, tm, backup.Id), 1)

		var response *apiclient.DeleteLogicalBackupResponse
		err := checks.DuringCheck(t, func() error {
			var requestErr error
			response, requestErr = tm.owner.Client.DeleteLogicalBackupWithResponse(t.Context(), backup.Id)
			return requestErr
		}, func() {
			deliverCopyUntil(t, tm, backup.Id, database.storageID, apiclient.LogicalBackupCopyStatusSTORED)
		})
		require.NoError(t, err)
		require.Equal(t, 409, response.StatusCode())
		copies := listCopyFiles(t, tm, backup.Id)
		require.Len(t, copies, 2)
		require.Empty(t, listPendingDeletionsOfCopyFiles(t, tm, copies))
		for _, file := range copies {
			require.True(t, isCopyFilePresent(t, tm, primary, file))
		}
	})

	t.Run("queues deletion when the local storage folder is inaccessible", func(t *testing.T) {
		tm := newTeam(t)
		database := newBackedUpDatabase(t, tm, server)
		files := listCopyFiles(t, tm, database.backup.Id)
		folder := tm.app.GetLocalStorageFilePath("")
		require.NoError(t, os.Rename(folder, folder+".offline"))
		require.NoError(t, os.WriteFile(folder, nil, 0o600))

		response := requestLogicalBackupDeletion(t, tm.owner, database.backup.Id)
		require.Equal(t, 204, response.StatusCode())
		require.Empty(t, listLogicalBackupIDs(t, tm.owner, database.databaseID))
		tm.app.RunJobPass(t, storageFileDeletionJobName)
		require.ElementsMatch(t, files, listPendingDeletionsOfCopyFiles(t, tm, files))

		require.NoError(t, os.Remove(folder))
		require.NoError(t, os.Rename(folder+".offline", folder))
		tm.app.Clock.Advance(time.Hour)
		tm.app.RunJobPass(t, storageFileDeletionJobName)
		require.Empty(t, listPendingDeletionsOfCopyFiles(t, tm, files))
		require.False(t, tm.app.IsLocalStorageFilePresent(t, files[0].FileName))
	})

	t.Run("keeps all copies when an older secondary version has active retention", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		locked := apptest.CreateLockedStorageNamespace(t, tm.owner, tm.workspace.Id)
		saveStorageList(
			t,
			tm,
			database.databaseID,
			apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(database.primaryStorageID, locked.StorageID),
		)
		backup := completeRestorableBackup(t, tm.owner, database.databaseID)
		deliverCopyUntil(t, tm, backup.Id, locked.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
		copies := listCopyFiles(t, tm, backup.Id)
		name := getCopyFileIn(t, copies, locked.StorageID).FileName
		original, err := locked.Client.StatObject(t.Context(), locked.Bucket, name, minio.StatObjectOptions{})
		require.NoError(t, err)
		until := time.Now().UTC().Add(24 * time.Hour)
		require.NoError(
			t,
			locked.Client.PutObjectRetention(
				t.Context(),
				locked.Bucket,
				name,
				minio.PutObjectRetentionOptions{Mode: new(minio.Governance), RetainUntilDate: &until},
			),
		)
		newer, err := locked.Client.PutObject(
			t.Context(),
			locked.Bucket,
			name,
			strings.NewReader("new"),
			3,
			minio.PutObjectOptions{},
		)
		require.NoError(t, err)

		response := requestLogicalBackupDeletion(t, tm.owner, backup.Id)
		require.Equal(t, http.StatusConflict, response.StatusCode(), string(response.Body))
		require.ElementsMatch(t, copies, listCopyFiles(t, tm, backup.Id))
		require.Empty(t, listPendingDeletionsOfCopyFiles(t, tm, copies))
		for _, version := range []string{original.VersionID, newer.VersionID} {
			_, err = locked.Client.StatObject(
				t.Context(),
				locked.Bucket,
				name,
				minio.StatObjectOptions{VersionID: version},
			)
			require.NoError(t, err)
		}
		target := server.newTargetSpec(t)
		restore := requireStartedRestore(t, tm.owner, backup.Id, server.newRestoreTarget(t, target))
		waitForRestoreStatus(t, tm.owner, restore.Id, apiclient.RestoreStatusCOMPLETED)
		require.Equal(t, 3, server.countItems(t, target.databaseName))

		require.NoError(
			t,
			locked.Client.PutObjectRetention(
				t.Context(),
				locked.Bucket,
				name,
				minio.PutObjectRetentionOptions{VersionID: original.VersionID, GovernanceBypass: true},
			),
		)
		tm.app.Clock.Advance(25 * time.Hour)
		tm.app.RunJobPass(t, logicalBackupRetentionJobName)
		tm.app.RunJobPass(t, storageFileDeletionJobName)
		require.ElementsMatch(t, copies, listCopyFiles(t, tm, backup.Id))
		require.Equal(t, 204, requestLogicalBackupDeletion(t, tm.owner, backup.Id).StatusCode())
		require.Empty(t, listLogicalBackupIDs(t, tm.owner, database.databaseID))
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

func prepareSlowDeletion(
	t *testing.T,
	tm team,
	server restoreServer,
) (uuid.UUID, apptest.StorageNamespace, apptest.StorageNamespace, *apptest.SlowInspection) {
	t.Helper()
	source := newBackupSourceDatabase(t, tm, server)
	first := apptest.CreateLockedStorageNamespace(t, tm.owner, tm.workspace.Id)
	second := apptest.CreateLockedStorageNamespace(t, tm.owner, tm.workspace.Id)
	check := apptest.HoldFinalDeletionResponseUntilCancellation(t, tm.owner, first, second)
	saveStorageList(
		t,
		tm,
		source.databaseID,
		apiclient.BackupEncryptionNONE,
		apptest.ToStorageInputs(first.StorageID, second.StorageID),
	)
	backup := completeRestorableBackup(t, tm.owner, source.databaseID)
	deliverCopyUntil(t, tm, backup.Id, second.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
	return backup.Id, first, second, check
}
