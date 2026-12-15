package backups_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testplatform"
	"databasus-backend/internal/lib/testwait"
)

// Tests write copies directly for states the API reaches only after real copying and real outages.
type seededCopy struct {
	storageID uuid.UUID
	status    apiclient.LogicalBackupCopyStatus
}

func insertCopiedBackup(t *testing.T, tm team, databaseID uuid.UUID, sizeMb float64, copies ...seededCopy) uuid.UUID {
	t.Helper()

	backupID := uuid.New()
	tm.app.ExecuteSQL(
		t,
		"INSERT INTO backups_logical (id, database_id, status, backup_size_mb) VALUES (?, ?, 'COMPLETED', ?)",
		backupID,
		databaseID,
		sizeMb,
	)

	for _, backupCopy := range copies {
		fileName := "copy-" + uuid.NewString()

		switch backupCopy.status {
		case apiclient.LogicalBackupCopyStatusSTORED:
			tm.app.WriteUnpublishedFile(t, backupCopy.storageID, fileName)
			tm.app.ExecuteSQL(t, "DELETE FROM storages_pending_file_deletions WHERE storage_id = ? AND file_name = ?",
				backupCopy.storageID, fileName)
			tm.app.ExecuteSQL(t, `INSERT INTO backups_logical_copies
				(backup_id, storage_id, config_storage_id, file_name, status, stored_at)
				VALUES (?, ?, ?, ?, 'STORED', now())`, backupID, backupCopy.storageID, uuid.New(), fileName)
		case apiclient.LogicalBackupCopyStatusPENDING:
			tm.app.ExecuteSQL(t, `INSERT INTO backups_logical_copies
				(backup_id, storage_id, config_storage_id, file_name, status, next_attempt_at)
				VALUES (?, ?, ?, '', 'PENDING', now() + interval '1 day')`, backupID, backupCopy.storageID, uuid.New())
		case apiclient.LogicalBackupCopyStatusFAILING:
			tm.app.ExecuteSQL(t, `INSERT INTO backups_logical_copies
				(backup_id, storage_id, config_storage_id, file_name, status, next_attempt_at, last_failed_at, last_error)
				VALUES (?, ?, ?, '', 'PENDING', now() + interval '1 day', now(), 'refused')`,
				backupID, backupCopy.storageID, uuid.New())
		}
	}

	return backupID
}

func listStoredCopyFileNames(t *testing.T, tm team, backupID uuid.UUID) []string {
	t.Helper()

	var fileNames []string
	tm.app.QuerySQL(t, &fileNames,
		"SELECT file_name FROM backups_logical_copies WHERE backup_id = ? AND status = 'STORED' ORDER BY file_name",
		backupID)

	return fileNames
}

func countPendingFileDeletionsOf(t *testing.T, tm team, fileNames []string) int {
	t.Helper()

	return countRows(t, tm, "SELECT count(*) FROM storages_pending_file_deletions WHERE file_name IN ?", fileNames)
}

func requestStorageRemovalImpact(
	t *testing.T,
	session apptest.Session,
	databaseID uuid.UUID,
	storageIDs ...uuid.UUID,
) *apiclient.GetBackupConfigStorageRemovalImpactResponse {
	t.Helper()

	response, err := session.Client.GetBackupConfigStorageRemovalImpactWithResponse(t.Context(), databaseID,
		&apiclient.GetBackupConfigStorageRemovalImpactParams{StorageId: storageIDs})
	require.NoError(t, err)

	return response
}

func TestChangeLogicalBackupStorageList(t *testing.T) {
	t.Parallel()

	t.Run("deletes the copies in a dropped storage and the backups stored only there", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)
		keptStorageID := tm.createLocalStorage(t)
		droppedStorageID := tm.createLocalStorage(t)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(keptStorageID, droppedStorageID))
		copiedBackupID := insertCopiedBackup(t, tm, databaseID, 1,
			seededCopy{storageID: keptStorageID, status: apiclient.LogicalBackupCopyStatusSTORED},
			seededCopy{storageID: droppedStorageID, status: apiclient.LogicalBackupCopyStatusSTORED})
		soleCopyBackupID := insertCopiedBackup(t, tm, databaseID, 1,
			seededCopy{storageID: droppedStorageID, status: apiclient.LogicalBackupCopyStatusSTORED})
		droppedFileNames := append(
			listStoredCopyFileNames(t, tm, soleCopyBackupID),
			getStoredCopyFileName(t, tm, copiedBackupID, droppedStorageID),
		)

		savedConfig := saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(keptStorageID))

		assert.Equal(t, []uuid.UUID{keptStorageID}, apptest.GetStorageIDs(savedConfig))
		assert.Equal(t, []uuid.UUID{copiedBackupID}, listLogicalBackupIDs(t, tm.owner, databaseID))
		assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
			keptStorageID: apiclient.LogicalBackupCopyStatusSTORED,
		}, getCopyStatuses(t, tm.owner, copiedBackupID))
		assert.Equal(t, 2, countPendingFileDeletionsOf(t, tm, droppedFileNames))

		tm.app.RunJobPass(t, storageFileDeletionJobName)
		for _, droppedFileName := range droppedFileNames {
			assert.False(t, tm.app.IsLocalStorageFilePresent(t, droppedFileName))
		}
	})

	t.Run("keeps the order of the saved list and makes its first storage the primary one", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)
		firstStorageID := tm.createLocalStorage(t)
		secondStorageID := tm.createLocalStorage(t)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(firstStorageID, secondStorageID))

		reorderedConfig := saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(secondStorageID, firstStorageID))

		assert.Equal(t, []uuid.UUID{secondStorageID, firstStorageID}, apptest.GetStorageIDs(reorderedConfig))
		assert.Equal(t, []uuid.UUID{secondStorageID, firstStorageID},
			apptest.GetStorageIDs(apptest.GetBackupConfig(t, tm.owner, databaseID)))
	})

	t.Run("returns 400 when the list names one storage twice", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)
		storageID := tm.createLocalStorage(t)

		response := requestStorageListSave(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(storageID, storageID))

		requireInvalidField(t, response.StatusCode(), response.Body, "storages")
	})

	t.Run("keeps every copy when the list is cleared", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)
		storageID := tm.createLocalStorage(t)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE, apptest.ToStorageInputs(storageID))
		backupID := insertCopiedBackup(t, tm, databaseID, 1,
			seededCopy{storageID: storageID, status: apiclient.LogicalBackupCopyStatusSTORED})

		clearedConfig := saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			[]apiclient.BackupConfigStorageInput{})

		assert.Empty(t, clearedConfig.Storages)
		assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
			storageID: apiclient.LogicalBackupCopyStatusSTORED,
		}, getCopyStatuses(t, tm.owner, backupID))
	})

	t.Run("deletes the copies kept after a clear when another storage is assigned", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)
		clearedStorageID := tm.createLocalStorage(t)
		assignedStorageID := tm.createLocalStorage(t)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(clearedStorageID))
		soleCopyBackupID := insertCopiedBackup(t, tm, databaseID, 1,
			seededCopy{storageID: clearedStorageID, status: apiclient.LogicalBackupCopyStatusSTORED})
		copiedBackupID := insertCopiedBackup(t, tm, databaseID, 1,
			seededCopy{storageID: clearedStorageID, status: apiclient.LogicalBackupCopyStatusSTORED},
			seededCopy{storageID: assignedStorageID, status: apiclient.LogicalBackupCopyStatusSTORED})
		clearedFileNames := append(
			listStoredCopyFileNames(t, tm, soleCopyBackupID),
			getStoredCopyFileName(t, tm, copiedBackupID, clearedStorageID),
		)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE, []apiclient.BackupConfigStorageInput{})

		assignedConfig := saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(assignedStorageID))

		assert.Equal(t, []uuid.UUID{assignedStorageID}, apptest.GetStorageIDs(assignedConfig))
		assert.Equal(t, []uuid.UUID{copiedBackupID}, listLogicalBackupIDs(t, tm.owner, databaseID))
		assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
			assignedStorageID: apiclient.LogicalBackupCopyStatusSTORED,
		}, getCopyStatuses(t, tm.owner, copiedBackupID))
		assert.Equal(t, 2, countPendingFileDeletionsOf(t, tm, clearedFileNames))

		tm.app.RunJobPass(t, storageFileDeletionJobName)
		for _, clearedFileName := range clearedFileNames {
			assert.False(t, tm.app.IsLocalStorageFilePresent(t, clearedFileName))
		}
	})
}

//nolint:tparallel // The subtests share one source server.
func TestChangeLogicalBackupStorageListDuringBackup(t *testing.T) {
	t.Parallel()
	server := startRestoreServer(t, "postgres:17")

	t.Run("rejects a replaced logical destination before registration", func(t *testing.T) {
		tm := newTeam(t, apptest.WithStorageWriteBarriers())
		peer := tm
		peer.app = tm.app.StartConcurrentInstance(t)
		peer.owner.Client = peer.app.NewSessionClient(t, tm.owner.Token)
		primary, target := tm.createLocalStorage(t), tm.createLocalStorage(t)
		databaseID := createSubPathSourceDatabase(t, tm, server, primary)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE, apptest.ToStorageInputs(primary, target))
		backup := completeRestorableBackup(t, tm.owner, databaseID)
		barrier := tm.app.HoldLocalWrites(t, apptest.BeforeRegistration, "")
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
		name := barrier.Wait(t)
		require.True(t, tm.app.IsLocalStorageFilePresent(t, name))

		saveStorageList(t, peer, databaseID, apiclient.BackupEncryptionNONE, apptest.ToStorageInputs(primary))
		saveStorageList(t, peer, databaseID, apiclient.BackupEncryptionNONE, apptest.ToStorageInputs(primary, target))
		barrier.Release()
		tm.app.WaitForBackupRuns(t)

		assert.False(t, barrier.HasRegistered(name))
		assert.False(t, tm.app.IsLocalStorageFilePresent(t, name))
		assert.Zero(t, countRows(t, tm, "SELECT count(*) FROM storages_pending_file_deletions WHERE file_name=?", name))
		assert.Zero(t, countRows(t, tm, "SELECT count(*) FROM backups_storage_write_incidents"))
		deliverCopyUntil(t, tm, backup.Id, target, apiclient.LogicalBackupCopyStatusSTORED)
		assert.NotEqual(t, name, getStoredCopyFileName(t, tm, backup.Id, target))
	})

	t.Run("waits for registration and drops the running copy before its stream ends", func(t *testing.T) {
		tm := newTeam(t, apptest.WithStorageWriteBarriers())
		peer := tm.app.StartConcurrentInstance(t)
		client := peer.NewSessionClient(t, tm.owner.Token)
		primary, target := tm.createLocalStorage(t), tm.createLocalStorage(t)
		databaseID := createSubPathSourceDatabase(t, tm, server, primary)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE, apptest.ToStorageInputs(primary, target))
		backup := completeRestorableBackup(t, tm.owner, databaseID)
		barrier := tm.app.BeginSQLTransaction(t)
		barrier.ExecuteSQL(t, "SELECT pg_advisory_xact_lock(492013)")
		tm.app.ExecuteSQL(t, `CREATE FUNCTION hold_registration() RETURNS trigger AS $$ BEGIN
 PERFORM pg_advisory_xact_lock(492013); RETURN NEW; END $$ LANGUAGE plpgsql`)
		tm.app.ExecuteSQL(
			t,
			"CREATE TRIGGER hold_registration BEFORE INSERT ON storages_pending_file_deletions FOR EACH ROW EXECUTE FUNCTION hold_registration()",
		)
		stream := tm.app.HoldLocalWrites(t, apptest.AfterRegistration, "")
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
		waitForLock := func(minimum int) {
			testwait.Until(t, "the save and upload reach the controlled locks", func(context.Context) error {
				count := countRows(
					t,
					tm,
					"SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock'",
				)
				if count < minimum {
					return fmt.Errorf("%d blocked queries", count)
				}
				return nil
			})
		}
		waitForLock(1)
		config := apptest.GetBackupConfig(t, tm.owner, databaseID)
		input := apiclient.BackupConfigInput{
			IsBackupsEnabled: true,
			Storages:         apptest.ToStorageInputs(primary),
			Encryption:       config.Encryption,
			Settings:         config.Settings,
		}
		finished := make(chan error, 1)
		go func() {
			response, err := client.UpdateBackupConfigWithResponse(t.Context(), databaseID, input)
			if err == nil && response.StatusCode() != http.StatusOK {
				err = fmt.Errorf("save failed: %s", response.Body)
			}
			finished <- err
		}()
		waitForLock(2)
		barrier.Commit(t)
		name := stream.Wait(t)
		require.NoError(t, <-finished)
		assert.Zero(t, tm.app.CountLogicalBackupCopies(t, backup.Id, target))
		require.True(t, tm.app.IsLocalStorageFilePresent(t, name))
		stream.Release()
		tm.app.WaitForBackupRuns(t)
		assert.Zero(t, tm.app.CountLogicalBackupCopies(t, backup.Id, target))
		tm.app.Clock.Advance(time.Minute)
		tm.app.RunJobPass(t, storageFileDeletionJobName)
		assert.False(t, tm.app.IsLocalStorageFilePresent(t, name))
	})
	t.Run("returns 409 in_use when a running backup writes into the dropped storage", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		release := server.lockItems(t, database.sourceName)
		runningBackup := startRestorableBackup(t, tm.owner, database.databaseID)
		server.waitUntilSessionWaitsOnLock(t, database.sourceName)

		response := requestStorageListSave(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(database.bucket.StorageID))

		requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict, apiclient.ProblemCodeInUse)
		assert.Equal(t, []uuid.UUID{database.primaryStorageID, database.bucket.StorageID},
			apptest.GetStorageIDs(apptest.GetBackupConfig(t, tm.owner, database.databaseID)))
		release()
		waitForRestorableBackupStatus(t, tm.owner, runningBackup.Id, apiclient.LogicalBackupStatusCOMPLETED)
	})

	t.Run("lets a running backup complete when a secondary storage leaves the list", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		release := server.lockItems(t, database.sourceName)
		runningBackup := startRestorableBackup(t, tm.owner, database.databaseID)
		server.waitUntilSessionWaitsOnLock(t, database.sourceName)

		saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(database.primaryStorageID))
		release()
		waitForRestorableBackupStatus(t, tm.owner, runningBackup.Id, apiclient.LogicalBackupStatusCOMPLETED)

		assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
			database.primaryStorageID: apiclient.LogicalBackupCopyStatusSTORED,
		}, getCopyStatuses(t, tm.owner, runningBackup.Id))
	})

	t.Run("plans a copy in a storage added while a backup runs into the primary storage", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(database.primaryStorageID))
		release := server.lockItems(t, database.sourceName)
		runningBackup := startRestorableBackup(t, tm.owner, database.databaseID)
		server.waitUntilSessionWaitsOnLock(t, database.sourceName)

		response := requestStorageListSave(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			database.listInputs())
		release()

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		waitForRestorableBackupStatus(t, tm.owner, runningBackup.Id, apiclient.LogicalBackupStatusCOMPLETED)
		assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
			database.primaryStorageID: apiclient.LogicalBackupCopyStatusSTORED,
			database.bucket.StorageID: apiclient.LogicalBackupCopyStatusPENDING,
		}, getCopyStatuses(t, tm.owner, runningBackup.Id))
	})

	t.Run("restores a backup from its stored copy after the list is cleared", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			[]apiclient.BackupConfigStorageInput{})
		targetSpec := server.newTargetSpec(t)

		startedRestore := requireStartedRestore(t, tm.owner, completedBackup.Id, server.newRestoreTarget(t, targetSpec))
		waitForRestoreStatus(t, tm.owner, startedRestore.Id, apiclient.RestoreStatusCOMPLETED)

		assert.Equal(t, 3, server.countItems(t, targetSpec.databaseName))
	})

	t.Run("writes a new backup into the first storage of a reordered list", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(database.bucket.StorageID, database.primaryStorageID))

		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)

		assert.Equal(t, apiclient.LogicalBackupCopyStatusSTORED,
			getCopyStatuses(t, tm.owner, completedBackup.Id)[database.bucket.StorageID])
		assert.Equal(t, apiclient.LogicalBackupCopyStatusPENDING,
			getCopyStatuses(t, tm.owner, completedBackup.Id)[database.primaryStorageID])
	})

	t.Run("deletes the copies in a dropped primary storage and writes the next backup into the new first storage",
		func(t *testing.T) {
			tm := newTeam(t)
			database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
			thirdStorageID := tm.createLocalStorage(t)
			saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
				apptest.ToStorageInputs(database.primaryStorageID, database.bucket.StorageID, thirdStorageID))
			copiedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
			deliverCopyUntil(t, tm, copiedBackup.Id, database.bucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
			droppedFileName := getStoredCopyFileName(t, tm, copiedBackup.Id, database.primaryStorageID)

			savedConfig := saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
				apptest.ToStorageInputs(database.bucket.StorageID, thirdStorageID))
			nextBackup := completeRestorableBackup(t, tm.owner, database.databaseID)

			assert.Equal(t, []uuid.UUID{database.bucket.StorageID, thirdStorageID}, apptest.GetStorageIDs(savedConfig))
			assert.Equal(t, 1, countPendingFileDeletionsOf(t, tm, []string{droppedFileName}))
			assert.ElementsMatch(t, []uuid.UUID{copiedBackup.Id, nextBackup.Id},
				listLogicalBackupIDs(t, tm.owner, database.databaseID))
			copiedBackupStatuses := getCopyStatuses(t, tm.owner, copiedBackup.Id)
			assert.NotContains(t, copiedBackupStatuses, database.primaryStorageID)
			assert.Equal(t, apiclient.LogicalBackupCopyStatusSTORED, copiedBackupStatuses[database.bucket.StorageID])
			assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
				database.bucket.StorageID: apiclient.LogicalBackupCopyStatusSTORED,
				thirdStorageID:            apiclient.LogicalBackupCopyStatusPENDING,
			}, getCopyStatuses(t, tm.owner, nextBackup.Id))
		})
}

func TestBackupConfigStorageSync(t *testing.T) {
	t.Parallel()

	t.Run("counts the completed backups by the status of their copy in each storage", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)
		primaryStorageID := tm.createLocalStorage(t)
		secondStorageID := tm.createLocalStorage(t)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(primaryStorageID, secondStorageID))
		insertCopiedBackup(t, tm, databaseID, 1,
			seededCopy{storageID: primaryStorageID, status: apiclient.LogicalBackupCopyStatusSTORED},
			seededCopy{storageID: secondStorageID, status: apiclient.LogicalBackupCopyStatusPENDING})
		insertCopiedBackup(t, tm, databaseID, 1,
			seededCopy{storageID: primaryStorageID, status: apiclient.LogicalBackupCopyStatusSTORED},
			seededCopy{storageID: secondStorageID, status: apiclient.LogicalBackupCopyStatusFAILING})
		insertLogicalBackupRecord(t, tm, databaseID, primaryStorageID, apiclient.LogicalBackupStatusFAILED,
			tm.app.Clock.Now())

		readConfig := apptest.GetBackupConfig(t, tm.owner, databaseID)

		require.Len(t, readConfig.Storages, 2)
		require.NotNil(t, readConfig.CompletedBackupCount)
		assert.Equal(t, int64(2), *readConfig.CompletedBackupCount)
		assert.Equal(t, &apiclient.BackupStorageSync{
			StoredBackupCount: 2, PendingBackupCount: 0, FailingBackupCount: 0,
		}, readConfig.Storages[0].Sync)
		assert.Equal(t, &apiclient.BackupStorageSync{
			StoredBackupCount: 0, PendingBackupCount: 1, FailingBackupCount: 1,
		}, readConfig.Storages[1].Sync)
	})

	t.Run("counts the completed full and incremental backups of a physical config by their copy in each storage",
		func(t *testing.T) {
			testplatform.Require(t, "internal/modules/backups")
			t.Parallel()
			removal := newPhysicalRemovalImpact(t)
			chain := removal.seedChainInPrimary(t, 9)
			removal.list.seedFailedFull(t)
			removal.addSecondaryStorage(t)
			storedIDs := []uuid.UUID{
				chain.FullID,
				chain.IncrementalIDs[0],
				chain.IncrementalIDs[1],
				chain.IncrementalIDs[2],
			}
			removal.list.tm.app.ExecuteSQL(t, `UPDATE backups_physical_copies SET status = 'STORED', stored_at = NOW()
				WHERE storage_id = ? AND backup_id IN ?`, removal.secondaryStorageID, storedIDs)
			removal.list.tm.app.ExecuteSQL(t, `UPDATE backups_physical_copies SET last_failed_at = NOW()
				WHERE storage_id = ? AND backup_id = ?`, removal.secondaryStorageID, chain.IncrementalIDs[3])

			readConfig := apptest.GetBackupConfig(t, removal.list.tm.owner, removal.list.DatabaseID)

			require.Len(t, readConfig.Storages, 2)
			require.NotNil(t, readConfig.CompletedBackupCount)
			assert.Equal(t, int64(10), *readConfig.CompletedBackupCount)
			assert.Equal(t, &apiclient.BackupStorageSync{
				StoredBackupCount: 10, PendingBackupCount: 0, FailingBackupCount: 0,
			}, readConfig.Storages[0].Sync)
			assert.Equal(t, &apiclient.BackupStorageSync{
				StoredBackupCount: 4, PendingBackupCount: 5, FailingBackupCount: 1,
			}, readConfig.Storages[1].Sync)
		})

	t.Run("returns 404 without copy counts when the physical database belongs to another workspace",
		func(t *testing.T) {
			testplatform.Require(t, "internal/modules/backups")
			t.Parallel()
			removal := newPhysicalRemovalImpact(t)
			removal.seedChainInPrimary(t, 1)
			removal.addSecondaryStorage(t)
			stranger := removal.list.tm.app.CreateNonAdminUser(t, removal.list.tm.admin)

			response, err := stranger.Client.GetBackupConfigWithResponse(t.Context(), removal.list.DatabaseID)
			require.NoError(t, err)

			requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
			assert.Nil(t, response.JSON200)
			assert.NotContains(t, string(response.Body), "storedBackupCount")
		})
}

func TestStorageRemovalImpact(t *testing.T) {
	t.Parallel()

	t.Run("counts the completed backups whose every stored copy lies in the named storages", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)
		firstStorageID := tm.createLocalStorage(t)
		secondStorageID := tm.createLocalStorage(t)
		thirdStorageID := tm.createLocalStorage(t)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(firstStorageID, secondStorageID, thirdStorageID))
		insertCopiedBackup(t, tm, databaseID, 1,
			seededCopy{storageID: firstStorageID, status: apiclient.LogicalBackupCopyStatusSTORED},
			seededCopy{storageID: secondStorageID, status: apiclient.LogicalBackupCopyStatusSTORED})
		insertCopiedBackup(t, tm, databaseID, 1,
			seededCopy{storageID: secondStorageID, status: apiclient.LogicalBackupCopyStatusSTORED},
			seededCopy{storageID: thirdStorageID, status: apiclient.LogicalBackupCopyStatusSTORED})

		bothResponse := requestStorageRemovalImpact(t, tm.owner, databaseID, secondStorageID, thirdStorageID)
		secondOnlyResponse := requestStorageRemovalImpact(t, tm.owner, databaseID, secondStorageID)

		require.Equal(t, http.StatusOK, bothResponse.StatusCode(), string(bothResponse.Body))
		assert.Equal(t, int64(1), bothResponse.JSON200.BackupsToDeleteCount)
		require.Equal(t, http.StatusOK, secondOnlyResponse.StatusCode(), string(secondOnlyResponse.Body))
		assert.Zero(t, secondOnlyResponse.JSON200.BackupsToDeleteCount)
	})

	t.Run("returns 404 when the database belongs to another workspace", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)
		storageID := tm.createLocalStorage(t)
		stranger := tm.app.CreateNonAdminUser(t, tm.admin)

		response := requestStorageRemovalImpact(t, stranger, databaseID, storageID)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
	})

	t.Run("returns 400 invalid_request when no storage is named", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)

		response := requestStorageRemovalImpact(t, tm.owner, databaseID)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest)
	})

	t.Run("returns 401 without a session", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)
		storageID := tm.createLocalStorage(t)

		response, err := tm.app.NewClient(t).GetBackupConfigStorageRemovalImpactWithResponse(t.Context(), databaseID,
			&apiclient.GetBackupConfigStorageRemovalImpactParams{StorageId: []uuid.UUID{storageID}})
		require.NoError(t, err)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)
	})
}

func TestLogicalBackupUsageByCopies(t *testing.T) {
	t.Parallel()

	t.Run("keeps counting a stored copy after the storage list is cleared", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)
		storageID := tm.createLocalStorage(t)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE, apptest.ToStorageInputs(storageID))
		insertCopiedBackup(t, tm, databaseID, 100,
			seededCopy{storageID: storageID, status: apiclient.LogicalBackupCopyStatusSTORED})

		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE, apptest.ToStorageInputs())

		assert.InDelta(t, 100, getStorageUsage(t, tm.owner, storageID), 0)
		assert.InDelta(
			t,
			100,
			getLogicalBackupPage(t, tm.owner, newLogicalBackupListParams(databaseID)).TotalUsageMb,
			0,
		)
	})

	t.Run("counts only stored copies and drops the copies of a storage removed from the list", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)
		firstStorageID := tm.createLocalStorage(t)
		secondStorageID := tm.createLocalStorage(t)
		failingStorageID := tm.createLocalStorage(t)
		pendingStorageID := tm.createLocalStorage(t)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(firstStorageID, secondStorageID, failingStorageID, pendingStorageID))
		backupID := insertCopiedBackup(t, tm, databaseID, 100,
			seededCopy{storageID: firstStorageID, status: apiclient.LogicalBackupCopyStatusSTORED},
			seededCopy{storageID: secondStorageID, status: apiclient.LogicalBackupCopyStatusSTORED},
			seededCopy{storageID: failingStorageID, status: apiclient.LogicalBackupCopyStatusFAILING},
			seededCopy{storageID: pendingStorageID, status: apiclient.LogicalBackupCopyStatusPENDING})
		secondStorageFileName := getStoredCopyFileName(t, tm, backupID, secondStorageID)

		assert.InDelta(
			t,
			200,
			getLogicalBackupPage(t, tm.owner, newLogicalBackupListParams(databaseID)).TotalUsageMb,
			0,
		)
		assert.InDelta(t, 100, getStorageUsage(t, tm.owner, firstStorageID), 0)
		assert.InDelta(t, 100, getStorageUsage(t, tm.owner, secondStorageID), 0)
		assert.Zero(t, getStorageUsage(t, tm.owner, failingStorageID))
		assert.Zero(t, getStorageUsage(t, tm.owner, pendingStorageID))

		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(firstStorageID, failingStorageID, pendingStorageID))

		assert.InDelta(
			t,
			100,
			getLogicalBackupPage(t, tm.owner, newLogicalBackupListParams(databaseID)).TotalUsageMb,
			0,
		)
		assert.InDelta(t, 100, getStorageUsage(t, tm.owner, firstStorageID), 0)
		assert.Equal(t, 1, countPendingFileDeletionsOf(t, tm, []string{secondStorageFileName}))
		assert.Zero(t, getStorageUsage(t, tm.owner, secondStorageID))
	})
}
