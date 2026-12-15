package backups_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testwait"
)

//nolint:tparallel // The subtests share one source server.
func TestLogicalBackupCopy(t *testing.T) {
	t.Parallel()
	server := startRestoreServer(t, "postgres:17")

	t.Run("lists the primary copy as pending while the backup runs and plans the others after it completes",
		func(t *testing.T) {
			tm := newTeam(t)
			database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
			release := server.lockItems(t, database.sourceName)
			runningBackup := startRestorableBackup(t, tm.owner, database.databaseID)
			server.waitUntilSessionWaitsOnLock(t, database.sourceName)

			assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
				database.primaryStorageID: apiclient.LogicalBackupCopyStatusPENDING,
			}, getCopyStatuses(t, tm.owner, runningBackup.Id))

			release()
			waitForRestorableBackupStatus(t, tm.owner, runningBackup.Id, apiclient.LogicalBackupStatusCOMPLETED)

			assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
				database.primaryStorageID: apiclient.LogicalBackupCopyStatusSTORED,
				database.bucket.StorageID: apiclient.LogicalBackupCopyStatusPENDING,
			}, getCopyStatuses(t, tm.owner, runningBackup.Id))
		})

	t.Run("returns the copies of a completed backup in list order from the backup list", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)

		listed, err := tm.owner.Client.ListLogicalBackupsWithResponse(t.Context(),
			&apiclient.ListLogicalBackupsParams{DatabaseId: database.databaseID})
		require.NoError(t, err)
		require.NotNil(t, listed.JSON200, string(listed.Body))
		require.Len(t, listed.JSON200.Items, 1)

		listedBackup := listed.JSON200.Items[0]
		assert.Equal(t, completedBackup.Id, listedBackup.Id)
		require.Len(t, listedBackup.Copies, 2)
		assert.Equal(t, database.primaryStorageID, listedBackup.Copies[0].StorageId)
		assert.Equal(t, apiclient.LogicalBackupCopyStatusSTORED, listedBackup.Copies[0].Status)
		assert.Equal(t, database.bucket.StorageID, listedBackup.Copies[1].StorageId)
		assert.Equal(t, apiclient.LogicalBackupCopyStatusPENDING, listedBackup.Copies[1].Status)
	})

	t.Run("fails the backup with the primary storage error and writes nothing into the other storage",
		func(t *testing.T) {
			tm := newTeam(t)
			sourceName := server.createSourceDatabase(t)
			createdDatabase := apptest.CreateDatabase(t, tm.owner, tm.workspace.Id,
				server.newDatabaseSettings(t, sourceName))
			primaryBucket := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)
			secondBucket := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)
			primaryBucket.MakeUnavailable(t, tm.owner)
			saveStorageList(t, tm, createdDatabase.Id, apiclient.BackupEncryptionNONE,
				apptest.ToStorageInputs(primaryBucket.StorageID, secondBucket.StorageID))

			startedBackup := startRestorableBackup(t, tm.owner, createdDatabase.Id)
			failedBackup := waitForRestorableBackupStatus(t, tm.owner, startedBackup.Id,
				apiclient.LogicalBackupStatusFAILED)
			tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)

			require.NotNil(t, failedBackup.FailMessage)
			assert.NotEmpty(t, *failedBackup.FailMessage)
			assert.Empty(t, requestLogicalBackup(t, tm.owner, failedBackup.Id).JSON200.Copies)
			assert.Zero(t, countCopyRows(t, tm, failedBackup.Id))
			assert.Empty(t, listBucketObjects(t, secondBucket))
		})

	t.Run("copies the same bytes into the second storage after the backup completes", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionENCRYPTED)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)

		deliverCopyUntil(t, tm, completedBackup.Id, database.bucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)

		primaryContent, err := os.ReadFile(tm.app.GetLocalStorageFilePath(
			getStoredCopyFileName(t, tm, completedBackup.Id, database.primaryStorageID),
		))
		require.NoError(t, err)
		copiedContent := readBucketObject(t, database.bucket,
			getStoredCopyFileName(t, tm, completedBackup.Id, database.bucket.StorageID))
		assert.Equal(t, primaryContent, copiedContent)
		assert.Equal(t, []uuid.UUID{database.primaryStorageID, database.bucket.StorageID},
			apptest.GetCopyStorageIDs(*requestLogicalBackup(t, tm.owner, completedBackup.Id).JSON200))
	})

	t.Run("keeps the copy failing through its retries and stores it once the storage returns", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		database.bucket.MakeUnavailable(t, tm.owner)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)

		deliverCopyUntil(t, tm, completedBackup.Id, database.bucket.StorageID, apiclient.LogicalBackupCopyStatusFAILING)
		tm.app.Clock.Advance(2 * time.Minute)
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
		assert.Equal(t, apiclient.LogicalBackupCopyStatusFAILING,
			getCopyStatuses(t, tm.owner, completedBackup.Id)[database.bucket.StorageID])

		database.bucket.MakeAvailable(t, tm.owner)
		testwait.Until(t, "the copy is stored after the storage returns", func(ctx context.Context) error {
			tm.app.Clock.Advance(2 * time.Hour)
			if err := tm.app.RunJobPassWithContext(ctx, logicalBackupCopyDeliveryJobName); err != nil {
				return err
			}

			currentStatus := getCopyStatuses(t, tm.owner, completedBackup.Id)[database.bucket.StorageID]
			if currentStatus != apiclient.LogicalBackupCopyStatusSTORED {
				return fmt.Errorf("%w: %s", errCopyNotInStatus, currentStatus)
			}

			return nil
		})
		database.bucket.RequireFile(t, getStoredCopyFileName(t, tm, completedBackup.Id, database.bucket.StorageID))
	})

	t.Run("stops the copy and deletes its file when the storage leaves the list during copying", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		heldUpload := database.bucket.HoldNextUpload(t, tm.owner, "")
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
		<-heldUpload.Started

		saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(database.primaryStorageID))
		heldUpload.Release()
		<-heldUpload.Finished

		assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
			database.primaryStorageID: apiclient.LogicalBackupCopyStatusSTORED,
		}, getCopyStatuses(t, tm.owner, completedBackup.Id))
		testwait.Until(t, "the written copy is deleted", func(ctx context.Context) error {
			if err := tm.app.RunJobPassWithContext(ctx, storageFileDeletionJobName); err != nil {
				return err
			}

			if objectNames := listBucketObjects(t, database.bucket); len(objectNames) > 0 {
				return fmt.Errorf("%w: %v", errCopyNotInStatus, objectNames)
			}

			return nil
		})
	})

	t.Run("returns the copy to pending when the list is cleared during copying", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		heldUpload := database.bucket.HoldNextUpload(t, tm.owner, "")
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
		<-heldUpload.Started

		saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			[]apiclient.BackupConfigStorageInput{})
		heldUpload.Release()
		<-heldUpload.Finished

		testwait.Until(t, "the stopped copy is released", func(context.Context) error {
			isCopying := countRows(t, tm,
				"SELECT count(*) FROM backups_logical_copies WHERE backup_id = ? AND status = 'COPYING'",
				completedBackup.Id) > 0
			if isCopying {
				return errCopyNotInStatus
			}

			return nil
		})
		assert.Equal(t, apiclient.LogicalBackupCopyStatusPENDING,
			getCopyStatuses(t, tm.owner, completedBackup.Id)[database.bucket.StorageID])

		stoppedAttemptFileNames := listPendingDeletionFileNames(t, tm, database.bucket.StorageID)
		require.Len(t, stoppedAttemptFileNames, 1)
		tm.app.Clock.Advance(time.Minute)
		testwait.Until(t, "the stopped attempt's file is deleted", func(ctx context.Context) error {
			if err := tm.app.RunJobPassWithContext(ctx, storageFileDeletionJobName); err != nil {
				return err
			}

			if fileNames := listPendingDeletionFileNames(t, tm, database.bucket.StorageID); len(fileNames) > 0 {
				return fmt.Errorf("%w: %v", errCopyNotInStatus, fileNames)
			}

			return nil
		})
		assert.Empty(t, listBucketObjects(t, database.bucket))

		saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE, database.listInputs())
		deliverCopyUntil(t, tm, completedBackup.Id, database.bucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)

		storedCopyObjectNames := listBucketObjects(t, database.bucket)
		require.Len(t, storedCopyObjectNames, 1)
		assert.NotEqual(t, stoppedAttemptFileNames[0], storedCopyObjectNames[0])
	})

	t.Run("writes no file into a storage removed from the list before its copy started", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)

		saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(database.primaryStorageID))
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)

		assert.Equal(t, 1, countCopyRows(t, tm, completedBackup.Id))
		assert.Empty(t, listBucketObjects(t, database.bucket))
	})

	t.Run("finishes the same upload when protection blocks deletion", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		primary := apptest.CreateLockedStorageNamespace(t, tm.owner, tm.workspace.Id)
		saveStorageList(
			t,
			tm,
			database.databaseID,
			apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(primary.StorageID, database.bucket.StorageID),
		)
		backup := completeRestorableBackup(t, tm.owner, database.databaseID)
		primary.SetLegalHold(t, getStoredCopyFileName(t, tm, backup.Id, primary.StorageID), minio.LegalHoldEnabled)
		upload := database.bucket.HoldNextUpload(t, tm.owner, "")
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
		name := <-upload.Started

		require.Equal(t, 409, requestLogicalBackupDeletion(t, tm.owner, backup.Id).StatusCode())
		upload.Release()
		tm.app.WaitForBackupRuns(t)
		require.Equal(t, name, getStoredCopyFileName(t, tm, backup.Id, database.bucket.StorageID))
		copies := listCopyFiles(t, tm, backup.Id)
		require.Len(t, copies, 2)
		require.Empty(t, listPendingDeletionsOfCopyFiles(t, tm, copies))
	})

	for _, removal := range []string{"manual deletion", "retention"} {
		t.Run("keeps a locked unfinished file queued after "+removal, func(t *testing.T) {
			tm := newTeam(t)
			source := newBackupSourceDatabase(t, tm, server)
			bucket := apptest.CreateLockedStorageNamespace(t, tm.owner, tm.workspace.Id)
			written := make(chan string, 1)
			canceled := make(chan struct{})
			proxy := httputil.NewSingleHostReverseProxy(bucket.Client.EndpointURL())
			proxy.ModifyResponse = func(response *http.Response) error {
				request := response.Request
				if request.Method == http.MethodPut && response.StatusCode == http.StatusOK {
					written <- path.Base(request.URL.Path)
					select {
					case <-request.Context().Done():
						close(canceled)
					case <-t.Context().Done():
					}
				}
				return nil
			}
			endpoint := httptest.NewServer(proxy)
			t.Cleanup(endpoint.Close)
			bucket.SetEndpoint(t, tm.owner, endpoint.URL)
			saveRetainedStorageList(
				t,
				tm,
				source.databaseID,
				keepingOneDayRetention(),
				apptest.ToStorageInputs(source.storageID, bucket.StorageID),
			)
			backup := completeRestorableBackup(t, tm.owner, source.databaseID)
			tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
			var name string
			testwait.Until(t, "MinIO accepts the unfinished copy", func(context.Context) error {
				select {
				case name = <-written:
					return nil
				default:
					return errCopyNotInStatus
				}
			})
			bucket.SetLegalHold(t, name, minio.LegalHoldEnabled)

			if removal == "retention" {
				tm.app.Clock.Advance(25 * time.Hour)
				tm.app.RunJobPass(t, logicalBackupRetentionJobName)
			} else {
				require.Equal(
					t,
					http.StatusNoContent,
					requestLogicalBackupDeletion(t, tm.owner, backup.Id).StatusCode(),
				)
			}
			testwait.Until(t, "deletion cancels the unfinished copy", func(context.Context) error {
				select {
				case <-canceled:
					return nil
				default:
					return errUploadNotCanceled
				}
			})
			tm.app.WaitForBackupRuns(t)
			require.Empty(t, listLogicalBackupIDs(t, tm.owner, source.databaseID))
			tm.app.RunJobPass(t, storageFileDeletionJobName)
			require.Equal(t, []string{name}, listPendingDeletionFileNames(t, tm, bucket.StorageID))
			bucket.RequireFile(t, name)

			bucket.SetLegalHold(t, name, minio.LegalHoldDisabled)
			tm.app.Clock.Advance(time.Hour)
			tm.app.RunJobPass(t, storageFileDeletionJobName)
			require.Empty(t, listPendingDeletionFileNames(t, tm, bucket.StorageID))
			bucket.RequireFileAbsent(t, name)
		})
	}

	t.Run("deletes the backup and stops its copy when the backup is deleted during copying", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		heldUpload := database.bucket.HoldNextUpload(t, tm.owner, "")
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
		<-heldUpload.Started

		response := requestLogicalBackupDeletion(t, tm.owner, completedBackup.Id)
		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		waitUntilUploadCanceled(t, heldUpload)
		<-heldUpload.Finished

		assert.Zero(t, countCopyRows(t, tm, completedBackup.Id))
		testwait.Until(t, "the backup's files are deleted", func(ctx context.Context) error {
			if err := tm.app.RunJobPassWithContext(ctx, storageFileDeletionJobName); err != nil {
				return err
			}

			if objectNames := listBucketObjects(t, database.bucket); len(objectNames) > 0 {
				return fmt.Errorf("%w: %v", errCopyNotInStatus, objectNames)
			}

			return nil
		})
	})

	t.Run("copies the existing completed backups into an added storage", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		addedBucket := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)

		saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			append(database.listInputs(), apptest.ToStorageInputs(addedBucket.StorageID)...))

		deliverCopyUntil(t, tm, completedBackup.Id, addedBucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
	})

	t.Run("plans no second copy when the list is saved again with the same storages", func(t *testing.T) {
		tm := newTeam(t)
		sourceName := server.createSourceDatabase(t)
		createdDatabase := apptest.CreateDatabase(
			t,
			tm.owner,
			tm.workspace.Id,
			server.newDatabaseSettings(t, sourceName),
		)
		primaryStorageID := tm.createLocalStorage(t)
		selectedStorageID := tm.createLocalStorage(t)
		saveStorageList(t, tm, createdDatabase.Id, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(primaryStorageID))
		completedBackup := completeRestorableBackup(t, tm.owner, createdDatabase.Id)
		saveStorageList(t, tm, createdDatabase.Id, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(primaryStorageID, selectedStorageID))

		saveStorageList(t, tm, createdDatabase.Id, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(primaryStorageID, selectedStorageID))

		assert.Equal(t, 2, countCopyRows(t, tm, completedBackup.Id))
	})

	t.Run("stores the copy in a working storage while another storage of the list keeps failing", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		brokenBucket := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)
		brokenBucket.MakeUnavailable(t, tm.owner)
		saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			append(database.listInputs(), apptest.ToStorageInputs(brokenBucket.StorageID)...))
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)

		deliverCopyUntil(t, tm, completedBackup.Id, brokenBucket.StorageID, apiclient.LogicalBackupCopyStatusFAILING)
		deliverCopyUntil(t, tm, completedBackup.Id, database.bucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)

		assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
			database.primaryStorageID: apiclient.LogicalBackupCopyStatusSTORED,
			database.bucket.StorageID: apiclient.LogicalBackupCopyStatusSTORED,
			brokenBucket.StorageID:    apiclient.LogicalBackupCopyStatusFAILING,
		}, getCopyStatuses(t, tm.owner, completedBackup.Id))
		database.bucket.RequireFile(t, getStoredCopyFileName(t, tm, completedBackup.Id, database.bucket.StorageID))
	})
}

//nolint:tparallel // The subtests share one source server.
func TestLogicalBackupCopyRead(t *testing.T) {
	t.Parallel()
	server := startRestoreServer(t, "postgres:17")

	t.Run("restores the rows from the second copy when the primary storage is unavailable", func(t *testing.T) {
		tm := newTeam(t)
		sourceName := server.createSourceDatabase(t)
		createdDatabase := apptest.CreateDatabase(
			t,
			tm.owner,
			tm.workspace.Id,
			server.newDatabaseSettings(t, sourceName),
		)
		primaryBucket := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)
		secondStorageID := tm.createLocalStorage(t)
		saveStorageList(t, tm, createdDatabase.Id, apiclient.BackupEncryptionENCRYPTED,
			apptest.ToStorageInputs(primaryBucket.StorageID, secondStorageID))
		completedBackup := completeRestorableBackup(t, tm.owner, createdDatabase.Id)
		deliverCopyUntil(t, tm, completedBackup.Id, secondStorageID, apiclient.LogicalBackupCopyStatusSTORED)
		primaryBucket.MakeUnavailable(t, tm.owner)
		targetSpec := server.newTargetSpec(t)

		startedRestore := requireStartedRestore(t, tm.owner, completedBackup.Id, server.newRestoreTarget(t, targetSpec))
		waitForRestoreStatus(t, tm.owner, startedRestore.Id, apiclient.RestoreStatusCOMPLETED)

		assert.Equal(t, 3, server.countItems(t, targetSpec.databaseName))
	})

	t.Run("restores from the storage the reordered list names first", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		deliverCopyUntil(t, tm, completedBackup.Id, database.bucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
		saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(database.bucket.StorageID, database.primaryStorageID))
		// The former primary copy stays stored but no longer holds a dump, so a restore that read it
		// first would fail.
		require.NoError(t, os.WriteFile(tm.app.GetLocalStorageFilePath(
			getStoredCopyFileName(t, tm, completedBackup.Id, database.primaryStorageID),
		), []byte("not a dump"), 0o600))
		targetSpec := server.newTargetSpec(t)

		startedRestore := requireStartedRestore(t, tm.owner, completedBackup.Id, server.newRestoreTarget(t, targetSpec))
		waitForRestoreStatus(t, tm.owner, startedRestore.Id, apiclient.RestoreStatusCOMPLETED)

		assert.Equal(t, 3, server.countItems(t, targetSpec.databaseName))
		assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
			database.primaryStorageID: apiclient.LogicalBackupCopyStatusSTORED,
			database.bucket.StorageID: apiclient.LogicalBackupCopyStatusSTORED,
		}, getCopyStatuses(t, tm.owner, completedBackup.Id))
	})

	t.Run("downloads the second copy when the primary copy's file is gone", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		deliverCopyUntil(t, tm, completedBackup.Id, database.bucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
		copiedContent := readBucketObject(t, database.bucket,
			getStoredCopyFileName(t, tm, completedBackup.Id, database.bucket.StorageID))
		tm.app.RemoveLocalBackupFile(t, completedBackup.Id)

		downloadedContent := downloadBackupFile(t, tm, completedBackup.Id,
			issueDownloadToken(t, tm.owner, completedBackup.Id).Token)

		assert.Equal(t, copiedContent, downloadedContent)
	})
}

//nolint:tparallel // The subtests share one source server.
func TestLogicalBackupCopyAfterRestart(t *testing.T) {
	t.Parallel()
	server := startRestoreServer(t, "postgres:17")

	for _, registered := range []bool{false, true} {
		name := "keeps an unregistered empty target after restart"
		if registered {
			name = "reclaims a registered partial target after restart"
		}
		t.Run(name, func(t *testing.T) {
			tm := newTeam(t, apptest.WithStorageWriteBarriers())
			primary, secondary := tm.createLocalStorage(t), tm.createLocalStorage(t)
			databaseID := createSubPathSourceDatabase(t, tm, server, primary)
			saveStorageList(
				t,
				tm,
				databaseID,
				apiclient.BackupEncryptionNONE,
				apptest.ToStorageInputs(primary, secondary),
			)
			backup := completeRestorableBackup(t, tm.owner, databaseID)
			primaryName := getStoredCopyFileName(t, tm, backup.Id, primary)

			old := tm.app.SeedInterruptedCopy(t, apptest.InterruptedCopy{
				Job: logicalBackupCopyDeliveryJobName, StorageID: secondary, IsRegistered: registered,
			})
			tm.app.ExecuteSQL(
				t,
				"UPDATE backups_logical_copies SET status='COPYING',next_attempt_at=now()-interval '1 day',last_failed_at=NULL,last_error=NULL WHERE backup_id=? AND storage_id=?",
				backup.Id,
				secondary,
			)
			tm.app.RestartModules(t)
			assert.Equal(
				t,
				1,
				countRows(
					t,
					tm,
					"SELECT count(*) FROM backups_logical_copies WHERE backup_id=? AND storage_id=? AND status='PENDING'",
					backup.Id,
					secondary,
				),
			)
			deliverCopyUntil(t, tm, backup.Id, secondary, apiclient.LogicalBackupCopyStatusSTORED)
			require.FileExists(t, tm.app.GetLocalStorageFilePath(old))
			fresh := getStoredCopyFileName(t, tm, backup.Id, secondary)
			require.NotEqual(t, old, fresh)
			tm.app.Clock.Advance(time.Minute)
			tm.app.RunJobPass(t, storageFileDeletionJobName)
			assert.Equal(t, !registered, tm.app.IsLocalStorageFilePresent(t, old))
			assert.True(t, tm.app.IsLocalStorageFilePresent(t, primaryName))
			assert.True(t, tm.app.IsLocalStorageFilePresent(t, fresh))
		})
	}
	t.Run("returns a running copy to pending and copies it again after a restart", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		heldUpload := database.bucket.HoldNextUpload(t, tm.owner, "")
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
		unfinishedFileName := <-heldUpload.Started

		tm.app.RestartModules(t)
		heldUpload.Release()
		<-heldUpload.Finished

		assert.Zero(t, countRows(t, tm,
			"SELECT count(*) FROM backups_logical_copies WHERE backup_id = ? AND status = 'COPYING'",
			completedBackup.Id))
		deliverCopyUntil(t, tm, completedBackup.Id, database.bucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
		storedFileName := getStoredCopyFileName(t, tm, completedBackup.Id, database.bucket.StorageID)
		assert.NotEqual(t, unfinishedFileName, storedFileName)
		testwait.Until(t, "the unfinished copy file is deleted", func(ctx context.Context) error {
			if err := tm.app.RunJobPassWithContext(ctx, storageFileDeletionJobName); err != nil {
				return err
			}

			if objectNames := listBucketObjects(t, database.bucket); slices.Contains(objectNames, unfinishedFileName) {
				return fmt.Errorf("%w: %v", errCopyNotInStatus, objectNames)
			}

			return nil
		})
		database.bucket.RequireFile(t, storedFileName)
	})
}

//nolint:tparallel // The subtests share one source server.
func TestLogicalBackupCopyErrorRedaction(t *testing.T) {
	t.Parallel()
	server := startRestoreServer(t, "postgres:17")

	t.Run("keeps a signed address of a provider error out of the API and the log", func(t *testing.T) {
		const signature = "copySignatureValue"

		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		signingProvider := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
			response.Header().Set("Content-Type", "application/xml")
			response.WriteHeader(http.StatusForbidden)
			_, _ = response.Write([]byte(`<Error><Code>AccessDenied</Code><Message>denied ` +
				`https://bucket.example.com/backup?X-Amz-Signature=` + signature + `</Message></Error>`))
		}))
		t.Cleanup(signingProvider.Close)
		database.bucket.SetEndpoint(t, tm.owner, signingProvider.URL)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)

		deliverCopyUntil(t, tm, completedBackup.Id, database.bucket.StorageID, apiclient.LogicalBackupCopyStatusFAILING)

		response := requestLogicalBackup(t, tm.owner, completedBackup.Id)
		assert.NotContains(t, string(response.Body), signature)
		var lastErrors []string
		tm.app.QuerySQL(t, &lastErrors,
			"SELECT COALESCE(last_error, '') FROM backups_logical_copies WHERE backup_id = ? AND storage_id = ?",
			completedBackup.Id, database.bucket.StorageID)
		require.Len(t, lastErrors, 1)
		assert.NotEmpty(t, lastErrors[0])
		assert.NotContains(t, lastErrors[0], signature)
		testwait.Until(t, "the copy failure is logged", func(context.Context) error {
			if !strings.Contains(readApplicationLogs(t, tm), "logical backup copy failed") {
				return errLogRecordNotWritten
			}

			return nil
		})
		assert.NotContains(t, readApplicationLogs(t, tm), signature)
	})
}
