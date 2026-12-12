package backups_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testwait"
)

var errCopyAttemptNotFinished = errors.New("no new copy attempt has finished")

//nolint:tparallel // The subtests share one source server.
func TestLogicalBackupStorageOutages(t *testing.T) {
	t.Parallel()
	server := startRestoreServer(t, "postgres:17")

	t.Run("writes the next dump into B and stores every copy in A after A returns when B is moved first",
		func(t *testing.T) {
			tm := newTeam(t)
			database := newOutageDatabase(t, tm, server)
			earlierBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
			database.storageA.MakeUnavailable(t, tm.owner)
			deliverCopyUntil(t, tm, earlierBackup.Id, database.storageB.StorageID,
				apiclient.LogicalBackupCopyStatusFAILING)

			saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
				apptest.ToStorageInputs(database.storageB.StorageID, database.storageA.StorageID))
			outageBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
			deliverCopyUntil(t, tm, outageBackup.Id, database.storageA.StorageID,
				apiclient.LogicalBackupCopyStatusFAILING)

			assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
				database.storageB.StorageID: apiclient.LogicalBackupCopyStatusSTORED,
				database.storageA.StorageID: apiclient.LogicalBackupCopyStatusFAILING,
			}, getCopyStatuses(t, tm.owner, outageBackup.Id))

			database.storageA.MakeAvailable(t, tm.owner)
			deliverCopyAfterBackoffUntil(t, tm, outageBackup.Id, database.storageA.StorageID,
				apiclient.LogicalBackupCopyStatusSTORED)
			deliverCopyAfterBackoffUntil(t, tm, earlierBackup.Id, database.storageB.StorageID,
				apiclient.LogicalBackupCopyStatusSTORED)

			for _, backupID := range []uuid.UUID{earlierBackup.Id, outageBackup.Id} {
				assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
					database.storageA.StorageID: apiclient.LogicalBackupCopyStatusSTORED,
					database.storageB.StorageID: apiclient.LogicalBackupCopyStatusSTORED,
				}, getCopyStatuses(t, tm.owner, backupID))
			}
			database.storageA.RequireFile(t,
				getStoredCopyFileName(t, tm, outageBackup.Id, database.storageA.StorageID))
		})

	t.Run("refuses to remove A while a dump writes into it and removes it with its backups after the dump fails",
		func(t *testing.T) {
			tm := newTeam(t)
			database := newOutageDatabase(t, tm, server)
			backupOnlyInA := completeRestorableBackup(t, tm.owner, database.databaseID)
			database.storageA.MakeUnavailable(t, tm.owner)
			release := server.lockItems(t, database.sourceName)
			runningBackup := startRestorableBackup(t, tm.owner, database.databaseID)
			server.waitUntilSessionWaitsOnLock(t, database.sourceName)

			refusedResponse := requestStorageListSave(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
				apptest.ToStorageInputs(database.storageB.StorageID))

			requireProblem(t, refusedResponse.StatusCode(), refusedResponse.Body, http.StatusConflict,
				apiclient.ProblemCodeInUse)

			release()
			waitForRestorableBackupStatus(t, tm.owner, runningBackup.Id, apiclient.LogicalBackupStatusFAILED)
			saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
				apptest.ToStorageInputs(database.storageB.StorageID))
			nextBackup := completeRestorableBackup(t, tm.owner, database.databaseID)

			listedBackupIDs := listLogicalBackupIDs(t, tm.owner, database.databaseID)
			assert.NotContains(t, listedBackupIDs, backupOnlyInA.Id)
			assert.Contains(t, listedBackupIDs, nextBackup.Id)
			assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
				database.storageB.StorageID: apiclient.LogicalBackupCopyStatusSTORED,
			}, getCopyStatuses(t, tm.owner, nextBackup.Id))
			database.storageB.RequireFile(t,
				getStoredCopyFileName(t, tm, nextBackup.Id, database.storageB.StorageID))
		})

	t.Run("sends one failure notification per failed scheduled dump and copies the next dump after A returns",
		func(t *testing.T) {
			tm := newTeam(t)
			database := newOutageDatabase(t, tm, server)
			savedConfig := updateBackupConfig(t, tm.owner, database.databaseID, apiclient.BackupConfigInput{
				IsBackupsEnabled: true,
				Storages: apptest.ToStorageInputs(database.storageA.StorageID,
					database.storageB.StorageID),
				Encryption: apiclient.BackupEncryptionNONE,
				Settings:   fromLogicalBackupSettings(t, newDailyBackupSettings()),
			})
			require.Equal(t, http.StatusOK, savedConfig.StatusCode(), string(savedConfig.Body))
			failureWebhook := attachFailureWebhook(t, tm, server, backupSourceDatabase{
				databaseID: database.databaseID,
				sourceName: database.sourceName,
				storageID:  database.storageA.StorageID,
			})
			firstSlot := getNextDailySlot()
			database.storageA.MakeUnavailable(t, tm.owner)

			for dayIndex := range 3 {
				tm.app.Clock.Set(firstSlot.AddDate(0, 0, dayIndex).Add(30 * time.Second))
				runSchedulerPassUntilBackupFails(t, tm, database.databaseID, dayIndex+1)
				tm.app.WaitForBackupRuns(t)
				tm.app.WaitForNotificationDeliveries(t)

				assert.Equal(t, int64(dayIndex+1), failureWebhook.getRequestCount())
			}

			database.storageA.MakeAvailable(t, tm.owner)
			tm.app.Clock.Set(firstSlot.AddDate(0, 0, 3).Add(30 * time.Second))
			tm.app.RunJobPass(t, logicalBackupSchedulerJobName)
			listedBackupIDs := listLogicalBackupIDs(t, tm.owner, database.databaseID)
			require.Len(t, listedBackupIDs, 4)
			waitForRestorableBackupStatus(t, tm.owner, listedBackupIDs[0], apiclient.LogicalBackupStatusCOMPLETED)
			deliverCopyUntil(t, tm, listedBackupIDs[0], database.storageB.StorageID,
				apiclient.LogicalBackupCopyStatusSTORED)
			tm.app.WaitForNotificationDeliveries(t)

			assert.Equal(t, int64(3), failureWebhook.getRequestCount())
		})

	t.Run("keeps the copy in B failing until A returns when both storages fail and B returns first",
		func(t *testing.T) {
			tm := newTeam(t)
			database := newOutageDatabase(t, tm, server)
			backupOnlyInA := completeRestorableBackup(t, tm.owner, database.databaseID)
			database.storageA.MakeUnavailable(t, tm.owner)
			database.storageB.MakeUnavailable(t, tm.owner)
			deliverCopyUntil(t, tm, backupOnlyInA.Id, database.storageB.StorageID,
				apiclient.LogicalBackupCopyStatusFAILING)
			failBackupStart(t, tm, database.databaseID)

			database.storageB.MakeAvailable(t, tm.owner)
			runNextCopyAttempt(t, tm, backupOnlyInA.Id, database.storageB.StorageID)

			assert.Equal(t, apiclient.LogicalBackupCopyStatusFAILING,
				getCopyStatuses(t, tm.owner, backupOnlyInA.Id)[database.storageB.StorageID])
			failBackupStart(t, tm, database.databaseID)

			database.storageA.MakeAvailable(t, tm.owner)
			deliverCopyAfterBackoffUntil(t, tm, backupOnlyInA.Id, database.storageB.StorageID,
				apiclient.LogicalBackupCopyStatusSTORED)
			nextBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
			deliverCopyUntil(t, tm, nextBackup.Id, database.storageB.StorageID,
				apiclient.LogicalBackupCopyStatusSTORED)

			assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
				database.storageA.StorageID: apiclient.LogicalBackupCopyStatusSTORED,
				database.storageB.StorageID: apiclient.LogicalBackupCopyStatusSTORED,
			}, getCopyStatuses(t, tm.owner, nextBackup.Id))
		})

	t.Run("deletes the partial copy in C and reads B on the next attempt when A fails in the middle of the read",
		func(t *testing.T) {
			tm := newTeam(t)
			database := newOutageDatabase(t, tm, server)
			truncatingA := database.storageA.RouteThroughTruncatingS3(t, tm.owner)
			storageCID := tm.createLocalStorage(t)
			copiedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
			deliverCopyUntil(t, tm, copiedBackup.Id, database.storageB.StorageID,
				apiclient.LogicalBackupCopyStatusSTORED)
			saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE, apptest.ToStorageInputs(
				database.storageA.StorageID, database.storageB.StorageID, storageCID,
			))

			truncatingA.TruncateNextRead(truncatedSourceBytes)
			deliverCopyUntil(t, tm, copiedBackup.Id, storageCID, apiclient.LogicalBackupCopyStatusFAILING)

			require.True(t, truncatingA.HasCut())
			partialFileNames := listPendingDeletionFileNames(t, tm, storageCID)
			require.Len(t, partialFileNames, 1)
			partial, err := os.ReadFile(tm.app.GetLocalStorageFilePath(partialFileNames[0]))
			require.NoError(t, err)
			source := readBucketObject(
				t,
				database.storageB,
				getStoredCopyFileName(t, tm, copiedBackup.Id, database.storageB.StorageID),
			)
			require.NotEmpty(t, partial)
			require.Less(t, len(partial), len(source))
			assert.Equal(t, source[:len(partial)], partial)
			waitUntilPendingDeletionsProcessed(t, tm, storageCID)
			assert.False(t, tm.app.IsLocalStorageFilePresent(t, partialFileNames[0]))

			deliverCopyAfterBackoffUntil(t, tm, copiedBackup.Id, storageCID, apiclient.LogicalBackupCopyStatusSTORED)

			copiedContent, err := os.ReadFile(tm.app.GetLocalStorageFilePath(
				getStoredCopyFileName(t, tm, copiedBackup.Id, storageCID),
			))
			require.NoError(t, err)
			assert.Equal(t, source, copiedContent)
		})
}

// truncatedSourceBytes is smaller than any dump, so the cut lands inside the body of the copied file.
const truncatedSourceBytes = 64

// outageDatabase backs up into the MinIO buckets A and B, so a test can take either storage down.
type outageDatabase struct {
	databaseID uuid.UUID
	sourceName string
	storageA   apptest.StorageNamespace
	storageB   apptest.StorageNamespace
}

func newOutageDatabase(t *testing.T, tm team, server restoreServer) outageDatabase {
	t.Helper()

	sourceName := server.createSourceDatabase(t)
	createdDatabase := apptest.CreateDatabase(t, tm.owner, tm.workspace.Id, server.newDatabaseSettings(t, sourceName))
	database := outageDatabase{
		databaseID: createdDatabase.Id,
		sourceName: sourceName,
		storageA:   apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id),
		storageB:   apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id),
	}

	saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
		apptest.ToStorageInputs(database.storageA.StorageID, database.storageB.StorageID))

	return database
}

func failBackupStart(t *testing.T, tm team, databaseID uuid.UUID) {
	t.Helper()

	startedBackup := startRestorableBackup(t, tm.owner, databaseID)
	waitForRestorableBackupStatus(t, tm.owner, startedBackup.Id, apiclient.LogicalBackupStatusFAILED)
}

// deliverCopyAfterBackoffUntil moves the clock past the longest retry delay before each pass, so a
// copy that failed before is due again.
func deliverCopyAfterBackoffUntil(
	t *testing.T,
	tm team,
	backupID uuid.UUID,
	storageID uuid.UUID,
	status apiclient.LogicalBackupCopyStatus,
) {
	t.Helper()

	testwait.Until(t, "the copy becomes "+string(status)+" after its retry delay", func(ctx context.Context) error {
		tm.app.Clock.Advance(2 * time.Hour)
		if err := tm.app.RunJobPassWithContext(ctx, logicalBackupCopyDeliveryJobName); err != nil {
			return err
		}

		currentStatus := getCopyStatuses(t, tm.owner, backupID)[storageID]
		if currentStatus != status {
			return fmt.Errorf("%w: %s", errCopyNotInStatus, currentStatus)
		}

		return nil
	})
}

// runNextCopyAttempt moves the clock past the retry delay and waits until one more attempt has ended.
func runNextCopyAttempt(t *testing.T, tm team, backupID, storageID uuid.UUID) {
	t.Helper()

	previousAttemptCount := getCopyAttemptCount(t, tm, backupID, storageID)
	tm.app.Clock.Advance(2 * time.Hour)

	testwait.Until(t, "one more copy attempt ends", func(ctx context.Context) error {
		if err := tm.app.RunJobPassWithContext(ctx, logicalBackupCopyDeliveryJobName); err != nil {
			return err
		}

		isCopying := countRows(t, tm,
			"SELECT count(*) FROM backups_logical_copies WHERE backup_id = ? AND storage_id = ? AND status = 'COPYING'",
			backupID, storageID) > 0
		if isCopying || getCopyAttemptCount(t, tm, backupID, storageID) <= previousAttemptCount {
			return errCopyAttemptNotFinished
		}

		return nil
	})
}

func getCopyAttemptCount(t *testing.T, tm team, backupID, storageID uuid.UUID) int {
	t.Helper()

	return countRows(t, tm,
		"SELECT attempt_count FROM backups_logical_copies WHERE backup_id = ? AND storage_id = ?",
		backupID, storageID)
}

func waitUntilPendingDeletionsProcessed(t *testing.T, tm team, storageID uuid.UUID) {
	t.Helper()

	testwait.Until(t, "the storage's pending file deletions are processed", func(ctx context.Context) error {
		if err := tm.app.RunJobPassWithContext(ctx, storageFileDeletionJobName); err != nil {
			return err
		}

		if fileNames := listPendingDeletionFileNames(t, tm, storageID); len(fileNames) > 0 {
			return fmt.Errorf("%w: %v", errCopyNotInStatus, fileNames)
		}

		return nil
	})
}
