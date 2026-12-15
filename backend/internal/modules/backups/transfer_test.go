package backups_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testplatform"
)

func TestTransferDatabase(t *testing.T) {
	t.Parallel()

	t.Run("moves the database and its storage when no other database uses the storage", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		targetWorkspace := tm.createWorkspace(t)
		databaseID := tm.insertLogicalDatabase(t)
		storageID := tm.createLocalStorage(t)
		saveLogicalBackupConfig(t, tm.owner, databaseID, storageID)
		backup := insertLogicalBackupInStorage(t, tm, databaseID, storageID, "COMPLETED")

		response := requestDatabaseTransfer(t, tm.owner, databaseID,
			newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t)))

		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Equal(t, []uuid.UUID{databaseID}, listWorkspaceDatabaseIDs(t, tm.owner, targetWorkspace.Id))
		assert.Equal(t, []uuid.UUID{storageID}, listWorkspaceStorageIDs(t, tm.owner, targetWorkspace.Id))
		assert.Empty(t, listWorkspaceDatabaseIDs(t, tm.owner, tm.workspace.Id))
		assert.Empty(t, listWorkspaceStorageIDs(t, tm.owner, tm.workspace.Id))
		assert.Equal(t, &storageID, apptest.GetPrimaryStorageID(apptest.GetBackupConfig(t, tm.owner, databaseID)))
		assert.Contains(t, listLogicalBackupIDs(t, tm.owner, databaseID), backup.id)
		assert.True(t, tm.app.IsLocalStorageFilePresent(t, backup.fileName))

		tm.app.Clock.Advance(time.Hour)
		tm.app.RunJobPass(t, storageFileDeletionJobName)
		assert.Contains(t, listLogicalBackupIDs(t, tm.owner, databaseID), backup.id)
		assert.True(t, tm.app.IsLocalStorageFilePresent(t, backup.fileName))
	})

	t.Run("moves the database with every storage of its list and keeps the list and the copies", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		targetWorkspace := tm.createWorkspace(t)
		databaseID := tm.insertLogicalDatabase(t)
		firstStorageID := tm.createLocalStorage(t)
		secondStorageID := tm.createLocalStorage(t)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(firstStorageID, secondStorageID))
		backupID := insertCopiedBackup(t, tm, databaseID, 1,
			seededCopy{storageID: firstStorageID, status: apiclient.LogicalBackupCopyStatusSTORED},
			seededCopy{storageID: secondStorageID, status: apiclient.LogicalBackupCopyStatusSTORED})
		storedFileNames := listStoredCopyFileNames(t, tm, backupID)

		response := requestDatabaseTransfer(t, tm.owner, databaseID,
			newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t)))

		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Equal(t, []uuid.UUID{databaseID}, listWorkspaceDatabaseIDs(t, tm.owner, targetWorkspace.Id))
		assert.ElementsMatch(t, []uuid.UUID{firstStorageID, secondStorageID},
			listWorkspaceStorageIDs(t, tm.owner, targetWorkspace.Id))
		assert.Empty(t, listWorkspaceStorageIDs(t, tm.owner, tm.workspace.Id))
		assert.Equal(t, []uuid.UUID{firstStorageID, secondStorageID},
			apptest.GetStorageIDs(apptest.GetBackupConfig(t, tm.owner, databaseID)))
		assert.Contains(t, listLogicalBackupIDs(t, tm.owner, databaseID), backupID)
		assert.Equal(t, storedFileNames, listStoredCopyFileNames(t, tm, backupID))
		assert.Len(t, storedFileNames, 2)
	})

	t.Run("removes the old catalog and files when switching to the target storage",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			targetWorkspace := tm.createWorkspace(t)
			databaseID := tm.insertLogicalDatabase(t)
			sourceStorageID := tm.createLocalStorage(t)
			targetStorageID := tm.app.CreateLocalStorage(t, tm.owner, targetWorkspace.Id)
			saveLogicalBackupConfig(t, tm.owner, databaseID, sourceStorageID)
			removedBackup := insertLogicalBackupInStorage(t, tm, databaseID, sourceStorageID, "COMPLETED")

			response := requestDatabaseTransfer(t, tm.owner, databaseID,
				newDatabaseTransfer(t, targetWorkspace.Id, newStorageSwitchedOnTransfer(t, targetStorageID)))

			require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
			assert.Equal(t, []uuid.UUID{databaseID}, listWorkspaceDatabaseIDs(t, tm.owner, targetWorkspace.Id))
			assert.Equal(t, []uuid.UUID{sourceStorageID}, listWorkspaceStorageIDs(t, tm.owner, tm.workspace.Id))
			assert.Equal(
				t,
				&targetStorageID,
				apptest.GetPrimaryStorageID(apptest.GetBackupConfig(t, tm.owner, databaseID)),
			)
			assert.Zero(t, countRows(
				t,
				tm,
				"SELECT COUNT(*) FROM backups_logical_copies WHERE backup_id = ? AND storage_id = ?",
				removedBackup.id,
				sourceStorageID,
			))
			tm.app.RunJobPass(t, storageFileDeletionJobName)
			assert.False(t, tm.app.IsLocalStorageFilePresent(t, removedBackup.fileName))
		})

	t.Run("queues the old files of every listed storage for deletion when switching with one unavailable",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			targetWorkspace := tm.createWorkspace(t)
			databaseID := tm.insertLogicalDatabase(t)
			unavailableBucket := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)
			secondStorageID := tm.createLocalStorage(t)
			targetStorageID := tm.app.CreateLocalStorage(t, tm.owner, targetWorkspace.Id)
			saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
				apptest.ToStorageInputs(unavailableBucket.StorageID, secondStorageID))
			removedBackupID := insertCopiedBackup(t, tm, databaseID, 1,
				seededCopy{storageID: unavailableBucket.StorageID, status: apiclient.LogicalBackupCopyStatusSTORED},
				seededCopy{storageID: secondStorageID, status: apiclient.LogicalBackupCopyStatusSTORED})
			removedFiles := listStoredCopyFiles(t, tm, removedBackupID)
			require.Len(t, removedFiles, 2)
			unavailableBucket.MakeUnavailable(t, tm.owner)

			response := requestDatabaseTransfer(t, tm.owner, databaseID,
				newDatabaseTransfer(t, targetWorkspace.Id, newStorageSwitchedOnTransfer(t, targetStorageID)))

			require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
			assert.Equal(t, []uuid.UUID{targetStorageID},
				apptest.GetStorageIDs(apptest.GetBackupConfig(t, tm.owner, databaseID)))
			assert.NotContains(t, listLogicalBackupIDs(t, tm.owner, databaseID), removedBackupID)
			for _, removedFile := range removedFiles {
				assert.Equal(t, 1, countRows(t, tm,
					"SELECT count(*) FROM storages_pending_file_deletions WHERE storage_id = ? AND file_name = ?",
					removedFile.StorageID, removedFile.FileName), "the file in storage %s", removedFile.StorageID)
			}
		})

	t.Run("writes no file into a secondary storage whose copy was pending when switching", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		targetWorkspace := tm.createWorkspace(t)
		databaseID := tm.insertLogicalDatabase(t)
		primaryStorageID := tm.createLocalStorage(t)
		secondaryBucket := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)
		targetStorageID := tm.app.CreateLocalStorage(t, tm.owner, targetWorkspace.Id)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
			apptest.ToStorageInputs(primaryStorageID, secondaryBucket.StorageID))
		backupID := insertCopiedBackup(t, tm, databaseID, 1,
			seededCopy{storageID: primaryStorageID, status: apiclient.LogicalBackupCopyStatusSTORED})
		insertDueCopyForSelection(t, tm, backupID, databaseID, secondaryBucket.StorageID)

		response := requestDatabaseTransfer(t, tm.owner, databaseID,
			newDatabaseTransfer(t, targetWorkspace.Id, newStorageSwitchedOnTransfer(t, targetStorageID)))
		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)

		assert.Zero(t, countRows(t, tm,
			"SELECT count(*) FROM backups_logical_copies WHERE storage_id = ?", secondaryBucket.StorageID))
		assert.Empty(t, listBucketObjectNames(t, secondaryBucket))
	})

	t.Run("saves the default config with the target storage when the config was never saved", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		targetWorkspace := tm.createWorkspace(t)
		databaseID := tm.insertLogicalDatabase(t)
		targetStorageID := tm.app.CreateLocalStorage(t, tm.owner, targetWorkspace.Id)
		defaultConfig := apptest.GetBackupConfig(t, tm.owner, databaseID)

		response := requestDatabaseTransfer(t, tm.owner, databaseID,
			newDatabaseTransfer(t, targetWorkspace.Id, newStorageSwitchedOnTransfer(t, targetStorageID)))

		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Equal(t, []uuid.UUID{databaseID}, listWorkspaceDatabaseIDs(t, tm.owner, targetWorkspace.Id))

		switchedConfig := apptest.GetBackupConfig(t, tm.owner, databaseID)
		assert.Equal(t, []uuid.UUID{targetStorageID}, apptest.GetStorageIDs(switchedConfig))
		assert.Equal(t, string(apiclient.LogicalBackupSettingsTypeLOGICAL), getSettingsType(t, switchedConfig))
		assert.Equal(t, getLogicalSettings(t, defaultConfig), getLogicalSettings(t, switchedConfig))
		assert.Equal(t, []uuid.UUID{databaseID}, listWorkspaceConfigDatabaseIDs(t, tm.owner, targetWorkspace.Id))
	})

	t.Run("moves only the notifiers that no other database uses when moving notifiers", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		targetWorkspace := tm.createWorkspace(t)
		databaseID := tm.insertLogicalDatabase(t)
		neighbourDatabaseID := tm.insertLogicalDatabase(t)
		targetStorageID := tm.app.CreateLocalStorage(t, tm.owner, targetWorkspace.Id)
		ownNotifier := createTransferWebhookNotifier(t, tm.owner, tm.workspace.Id)
		sharedNotifier := createTransferWebhookNotifier(t, tm.owner, tm.workspace.Id)
		tm.app.AttachNotifierToDatabase(t, apptest.NotifierAttachment{
			DatabaseID: databaseID,
			NotifierID: ownNotifier.Id,
		})
		tm.app.AttachNotifierToDatabase(t, apptest.NotifierAttachment{
			DatabaseID: databaseID,
			NotifierID: sharedNotifier.Id,
		})
		tm.app.AttachNotifierToDatabase(t, apptest.NotifierAttachment{
			DatabaseID: neighbourDatabaseID,
			NotifierID: sharedNotifier.Id,
		})

		transfer := newDatabaseTransfer(t, targetWorkspace.Id, newStorageSwitchedOnTransfer(t, targetStorageID))
		transfer.IsMovingNotifiers = true
		response := requestDatabaseTransfer(t, tm.owner, databaseID, transfer)

		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Equal(t, []uuid.UUID{ownNotifier.Id}, listWorkspaceNotifierIDs(t, tm.owner, targetWorkspace.Id))
		assert.Equal(t, []uuid.UUID{sharedNotifier.Id}, listWorkspaceNotifierIDs(t, tm.owner, tm.workspace.Id))
		assert.Equal(t, []uuid.UUID{neighbourDatabaseID}, listWorkspaceDatabaseIDs(t, tm.owner, tm.workspace.Id))
	})

	t.Run("replaces the database's notifiers with notifiers of the target workspace", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		targetWorkspace := tm.createWorkspace(t)
		databaseID := tm.insertLogicalDatabase(t)
		targetStorageID := tm.app.CreateLocalStorage(t, tm.owner, targetWorkspace.Id)
		sourceNotifier := createTransferWebhookNotifier(t, tm.owner, tm.workspace.Id)
		targetNotifier := createTransferWebhookNotifier(t, tm.owner, targetWorkspace.Id)
		tm.app.AttachNotifierToDatabase(t, apptest.NotifierAttachment{
			DatabaseID: databaseID,
			NotifierID: sourceNotifier.Id,
		})

		transfer := newDatabaseTransfer(t, targetWorkspace.Id, newStorageSwitchedOnTransfer(t, targetStorageID))
		transfer.TargetNotifierIds = &[]uuid.UUID{targetNotifier.Id}
		response := requestDatabaseTransfer(t, tm.owner, databaseID, transfer)

		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Equal(t, []uuid.UUID{targetNotifier.Id}, listAttachedNotifierIDsOfDatabase(t, tm, databaseID))
		assert.Equal(t, []uuid.UUID{sourceNotifier.Id}, listWorkspaceNotifierIDs(t, tm.owner, tm.workspace.Id))
	})

	t.Run("returns 400 invalid_request and moves nothing when a replacing notifier does not exist",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			targetWorkspace := tm.createWorkspace(t)
			databaseID := tm.insertLogicalDatabase(t)
			storageID := tm.createLocalStorage(t)
			saveLogicalBackupConfig(t, tm.owner, databaseID, storageID)

			transfer := newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t))
			transfer.TargetNotifierIds = &[]uuid.UUID{uuid.New()}
			response := requestDatabaseTransfer(t, tm.owner, databaseID, transfer)

			requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
				apiclient.ProblemCodeInvalidRequest)
			requireNothingTransferred(t, tm, targetWorkspace.Id, databaseID, storageID)
		})

	t.Run("returns 400 invalid_request and moves nothing when a replacing notifier is outside the target",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			targetWorkspace := tm.createWorkspace(t)
			databaseID := tm.insertLogicalDatabase(t)
			storageID := tm.createLocalStorage(t)
			saveLogicalBackupConfig(t, tm.owner, databaseID, storageID)
			sourceNotifier := createTransferWebhookNotifier(t, tm.owner, tm.workspace.Id)

			transfer := newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t))
			transfer.TargetNotifierIds = &[]uuid.UUID{sourceNotifier.Id}
			response := requestDatabaseTransfer(t, tm.owner, databaseID, transfer)

			requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
				apiclient.ProblemCodeInvalidRequest)
			requireNothingTransferred(t, tm, targetWorkspace.Id, databaseID, storageID)
		})

	t.Run("returns 409 in_use and moves nothing when another database backs up into the storage",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			targetWorkspace := tm.createWorkspace(t)
			databaseID := tm.insertLogicalDatabase(t)
			neighbourDatabaseID := tm.insertLogicalDatabase(t)
			storageID := tm.createLocalStorage(t)
			saveLogicalBackupConfig(t, tm.owner, databaseID, storageID)
			saveLogicalBackupConfig(t, tm.owner, neighbourDatabaseID, storageID)

			response := requestDatabaseTransfer(t, tm.owner, databaseID,
				newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t)))

			requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict, apiclient.ProblemCodeInUse)
			assert.ElementsMatch(t, []uuid.UUID{databaseID, neighbourDatabaseID},
				listWorkspaceDatabaseIDs(t, tm.owner, tm.workspace.Id))
			assert.Equal(t, []uuid.UUID{storageID}, listWorkspaceStorageIDs(t, tm.owner, tm.workspace.Id))
			assert.Empty(t, listWorkspaceDatabaseIDs(t, tm.owner, targetWorkspace.Id))
			assert.Empty(t, listWorkspaceStorageIDs(t, tm.owner, targetWorkspace.Id))
		})

	t.Run("returns 409 in_use and moves nothing when the second listed storage is shared",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			targetWorkspace := tm.createWorkspace(t)
			databaseID := tm.insertLogicalDatabase(t)
			neighbourDatabaseID := tm.insertLogicalDatabase(t)
			ownStorageID := tm.createLocalStorage(t)
			sharedStorageID := tm.createLocalStorage(t)
			saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
				apptest.ToStorageInputs(ownStorageID, sharedStorageID))
			saveLogicalBackupConfig(t, tm.owner, neighbourDatabaseID, sharedStorageID)

			response := requestDatabaseTransfer(t, tm.owner, databaseID,
				newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t)))

			requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict, apiclient.ProblemCodeInUse)
			requireListNotTransferred(t, tm, targetWorkspace.Id, databaseID, []uuid.UUID{ownStorageID, sharedStorageID})
		})

	t.Run(
		"returns 409 in_use and moves nothing when the second listed storage holds only a copy of a database without a list",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			targetWorkspace := tm.createWorkspace(t)
			databaseID := tm.insertLogicalDatabase(t)
			neighbourDatabaseID := tm.insertLogicalDatabase(t)
			ownStorageID := tm.createLocalStorage(t)
			copyHoldingStorageID := tm.createLocalStorage(t)
			neighbourStorageID := tm.createLocalStorage(t)
			saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
				apptest.ToStorageInputs(ownStorageID, copyHoldingStorageID))
			saveLogicalBackupConfig(t, tm.owner, neighbourDatabaseID, neighbourStorageID)
			insertCopiedBackup(t, tm, neighbourDatabaseID, 1,
				seededCopy{storageID: neighbourStorageID, status: apiclient.LogicalBackupCopyStatusSTORED},
				seededCopy{storageID: copyHoldingStorageID, status: apiclient.LogicalBackupCopyStatusSTORED})
			clearedConfig := saveStorageList(t, tm, neighbourDatabaseID, apiclient.BackupEncryptionNONE,
				[]apiclient.BackupConfigStorageInput{})
			require.Empty(t, clearedConfig.Storages)

			response := requestDatabaseTransfer(t, tm.owner, databaseID,
				newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t)))

			requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict, apiclient.ProblemCodeInUse)
			requireListNotTransferred(t, tm, targetWorkspace.Id, databaseID,
				[]uuid.UUID{ownStorageID, copyHoldingStorageID})
			assert.Contains(t, listWorkspaceStorageIDs(t, tm.owner, tm.workspace.Id), neighbourStorageID)
		},
	)

	t.Run("returns 409 in_use and moves nothing when a listed storage holds a copy of another database's backup",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			targetWorkspace := tm.createWorkspace(t)
			databaseID := tm.insertLogicalDatabase(t)
			neighbourDatabaseID := tm.insertLogicalDatabase(t)
			storageID := tm.createLocalStorage(t)
			neighbourStorageID := tm.createLocalStorage(t)
			saveLogicalBackupConfig(t, tm.owner, databaseID, storageID)
			saveLogicalBackupConfig(t, tm.owner, neighbourDatabaseID, neighbourStorageID)
			neighbourBackupID := insertCopiedBackup(t, tm, neighbourDatabaseID, 1,
				seededCopy{storageID: neighbourStorageID, status: apiclient.LogicalBackupCopyStatusSTORED})
			tm.app.InsertLogicalBackupCopy(t, apptest.LogicalBackupCopyRow{
				BackupID:  neighbourBackupID,
				StorageID: storageID,
				Status:    apiclient.LogicalBackupCopyStatusPENDING,
			})

			response := requestDatabaseTransfer(t, tm.owner, databaseID,
				newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t)))

			requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict, apiclient.ProblemCodeInUse)
			assert.Empty(t, listWorkspaceDatabaseIDs(t, tm.owner, targetWorkspace.Id))
			assert.Empty(t, listWorkspaceStorageIDs(t, tm.owner, targetWorkspace.Id))
		})

	t.Run(
		"returns 409 in_use and moves nothing when the second listed storage holds a pending physical copy of a database with a cleared list",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			targetWorkspace := tm.createWorkspace(t)
			databaseID := tm.insertLogicalDatabase(t)
			ownStorageID := tm.createLocalStorage(t)
			copyHoldingStorageID := tm.createLocalStorage(t)
			physicalStorageID := tm.createLocalStorage(t)
			saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE,
				apptest.ToStorageInputs(ownStorageID, copyHoldingStorageID))
			physicalDatabaseID := tm.app.InsertPhysicalDatabase(t, tm.workspace.Id)
			apptest.SaveBackupConfigWithStorages(t, tm.owner, physicalDatabaseID, physicalStorageID)
			segment := tm.app.InsertPhysicalWalSegment(t, apptest.PhysicalWalSegmentSeed{
				DatabaseID: physicalDatabaseID, StorageID: physicalStorageID, TimelineID: 1,
				FileName: new("wal-" + uuid.NewString()), WalFilename: "000000010000000000000001",
				StartLSN: physicalSegmentLSN(1), EndLSN: physicalSegmentLSN(2),
			})
			tm.app.InsertPendingPhysicalWalSegmentCopy(t, apptest.PhysicalArtifactCopySeed{
				ArtifactID: segment.ID, DatabaseID: physicalDatabaseID, StorageID: copyHoldingStorageID, FileName: "",
			})
			clearedConfig := apptest.SaveBackupConfigWithStorages(t, tm.owner, physicalDatabaseID)
			require.Empty(t, clearedConfig.Storages)
			require.Equal(t, 1, countRows(t, tm, `SELECT COUNT(*) FROM backups_physical_wal_segment_copies
				WHERE wal_segment_id = ? AND storage_id = ? AND status = 'PENDING'`, segment.ID, copyHoldingStorageID))

			response := requestDatabaseTransfer(t, tm.owner, databaseID,
				newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t)))

			requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict, apiclient.ProblemCodeInUse)
			requireListNotTransferred(t, tm, targetWorkspace.Id, databaseID,
				[]uuid.UUID{ownStorageID, copyHoldingStorageID})
			assert.Equal(t, 1, countRows(t, tm, `SELECT COUNT(*) FROM backups_physical_wal_segment_copies
				WHERE wal_segment_id = ? AND storage_id = ? AND status = 'PENDING'`, segment.ID, copyHoldingStorageID))
		},
	)

	t.Run("deletes every physical artifact and requests a full in the target storage when switching",
		func(t *testing.T) {
			testplatform.Require(t, "internal/modules/backups")
			t.Parallel()

			physical := newPhysicalStorageList(t)
			physical.seedStoredChain(t, 1)
			targetWorkspace := physical.tm.createWorkspace(t)
			targetStorageID := physical.tm.app.CreateLocalStorage(t, physical.tm.owner, targetWorkspace.Id)

			response := requestDatabaseTransfer(t, physical.tm.owner, physical.DatabaseID,
				newDatabaseTransfer(t, targetWorkspace.Id, newStorageSwitchedOnTransfer(t, targetStorageID)))

			require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
			assert.Equal(t, []uuid.UUID{physical.DatabaseID},
				listWorkspaceDatabaseIDs(t, physical.tm.owner, targetWorkspace.Id))
			assert.Equal(t, []uuid.UUID{targetStorageID},
				apptest.GetStorageIDs(apptest.GetBackupConfig(t, physical.tm.owner, physical.DatabaseID)))
			assert.Zero(t, physical.countArtifacts(t))
			assert.Zero(t, physical.countAllCopies(t))
			assert.Equal(t, 1, countRows(t, physical.tm, `SELECT COUNT(*) FROM backups_configs_physical
				WHERE database_id = ? AND force_full_requested_at IS NOT NULL`, physical.DatabaseID))
		})

	t.Run("returns 409 in_use and changes nothing when switching while a restore set of the database downloads",
		func(t *testing.T) {
			t.Parallel()

			physical := newPhysicalStorageList(t)
			physical.seedStoredChain(t, 2)
			physical.holdRestoreStream(t)
			artifactCount := physical.countArtifacts(t)
			copyCount := physical.countAllCopies(t)
			targetWorkspace := physical.tm.createWorkspace(t)
			targetStorageID := physical.tm.app.CreateLocalStorage(t, physical.tm.owner, targetWorkspace.Id)

			response := requestDatabaseTransfer(t, physical.tm.owner, physical.DatabaseID,
				newDatabaseTransfer(t, targetWorkspace.Id, newStorageSwitchedOnTransfer(t, targetStorageID)))

			requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict, apiclient.ProblemCodeInUse)
			assert.Equal(t, []uuid.UUID{physical.DatabaseID},
				listWorkspaceDatabaseIDs(t, physical.tm.owner, physical.tm.workspace.Id))
			assert.Empty(t, listWorkspaceDatabaseIDs(t, physical.tm.owner, targetWorkspace.Id))
			assert.Equal(t, []uuid.UUID{physical.StorageID},
				apptest.GetStorageIDs(apptest.GetBackupConfig(t, physical.tm.owner, physical.DatabaseID)))
			assert.Equal(t, artifactCount, physical.countArtifacts(t))
			assert.Equal(t, copyCount, physical.countAllCopies(t))
		})

	t.Run("returns 409 in_use and changes nothing when switching while a logical backup of the database is restored",
		func(t *testing.T) {
			t.Parallel()

			server := startRestoreServer(t, "postgres:17")
			tm := newTeam(t)
			database := newBackedUpDatabase(t, tm, server)
			secondStorageID := tm.createLocalStorage(t)
			saveStorageList(t, tm, database.databaseID, apiclient.BackupEncryptionNONE,
				apptest.ToStorageInputs(database.storageID, secondStorageID))
			startBlockedRestore(t, tm.owner, server, database.backup.Id)
			backupIDs := listLogicalBackupIDs(t, tm.owner, database.databaseID)
			storedFiles := listStoredCopyFiles(t, tm, database.backup.Id)
			targetWorkspace := tm.createWorkspace(t)
			targetStorageID := tm.app.CreateLocalStorage(t, tm.owner, targetWorkspace.Id)

			response := requestDatabaseTransfer(t, tm.owner, database.databaseID,
				newDatabaseTransfer(t, targetWorkspace.Id, newStorageSwitchedOnTransfer(t, targetStorageID)))

			requireProblem(t, response.StatusCode(), response.Body, http.StatusConflict, apiclient.ProblemCodeInUse)
			assert.Contains(t, listWorkspaceDatabaseIDs(t, tm.owner, tm.workspace.Id), database.databaseID)
			assert.Empty(t, listWorkspaceDatabaseIDs(t, tm.owner, targetWorkspace.Id))
			assert.Equal(t, []uuid.UUID{database.storageID, secondStorageID},
				apptest.GetStorageIDs(apptest.GetBackupConfig(t, tm.owner, database.databaseID)))
			assert.Equal(t, backupIDs, listLogicalBackupIDs(t, tm.owner, database.databaseID))
			assert.Equal(t, storedFiles, listStoredCopyFiles(t, tm, database.backup.Id))
			assert.Zero(t, countRows(t, tm,
				"SELECT count(*) FROM storages_pending_file_deletions WHERE cleanup_database_id = ?",
				database.databaseID))
		})

	t.Run("returns 400 invalid_request and moves nothing when moving the storage of a config without one",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			targetWorkspace := tm.createWorkspace(t)
			databaseID := tm.insertLogicalDatabase(t)

			response := requestDatabaseTransfer(t, tm.owner, databaseID,
				newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t)))

			requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
				apiclient.ProblemCodeInvalidRequest)
			assert.Equal(t, []uuid.UUID{databaseID}, listWorkspaceDatabaseIDs(t, tm.owner, tm.workspace.Id))
			assert.Empty(t, listWorkspaceDatabaseIDs(t, tm.owner, targetWorkspace.Id))
		})

	t.Run("returns 400 invalid_request and moves nothing when the target storage is outside the target",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			targetWorkspace := tm.createWorkspace(t)
			databaseID := tm.insertLogicalDatabase(t)
			storageID := tm.createLocalStorage(t)
			saveLogicalBackupConfig(t, tm.owner, databaseID, storageID)

			response := requestDatabaseTransfer(t, tm.owner, databaseID,
				newDatabaseTransfer(t, targetWorkspace.Id, newStorageSwitchedOnTransfer(t, storageID)))

			requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
				apiclient.ProblemCodeInvalidRequest)
			requireNothingTransferred(t, tm, targetWorkspace.Id, databaseID, storageID)
		})
}

func TestTransferDatabasePermissions(t *testing.T) {
	t.Parallel()

	t.Run("moves the database when the user is a member of both workspaces", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		member := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER)
		targetWorkspace := tm.createWorkspace(t)
		apptest.AddWorkspaceMember(t, tm.owner, targetWorkspace.Id, member.Email,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER)
		databaseID := tm.insertLogicalDatabase(t)
		storageID := tm.createLocalStorage(t)
		saveLogicalBackupConfig(t, member, databaseID, storageID)

		response := requestDatabaseTransfer(t, member, databaseID,
			newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t)))

		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Equal(t, []uuid.UUID{databaseID}, listWorkspaceDatabaseIDs(t, tm.owner, targetWorkspace.Id))
	})

	t.Run("returns 403 permission_denied when the user is a viewer of the source workspace", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		viewer := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)
		targetWorkspace := tm.createWorkspace(t)
		apptest.AddWorkspaceMember(t, tm.owner, targetWorkspace.Id, viewer.Email,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER)
		databaseID := tm.insertLogicalDatabase(t)
		storageID := tm.createLocalStorage(t)
		saveLogicalBackupConfig(t, tm.owner, databaseID, storageID)

		response := requestDatabaseTransfer(t, viewer, databaseID,
			newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t)))

		requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
		requireNothingTransferred(t, tm, targetWorkspace.Id, databaseID, storageID)
	})

	t.Run("returns 403 permission_denied when the user is a viewer of the target workspace", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		member := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER)
		targetWorkspace := tm.createWorkspace(t)
		apptest.AddWorkspaceMember(t, tm.owner, targetWorkspace.Id, member.Email,
			apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)
		databaseID := tm.insertLogicalDatabase(t)
		storageID := tm.createLocalStorage(t)
		saveLogicalBackupConfig(t, tm.owner, databaseID, storageID)

		response := requestDatabaseTransfer(t, member, databaseID,
			newDatabaseTransfer(t, targetWorkspace.Id, newStorageMovedWithDatabase(t)))

		requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
		requireNothingTransferred(t, tm, targetWorkspace.Id, databaseID, storageID)
	})

	t.Run("answers a target workspace of another team exactly as a workspace that does not exist",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			otherOwner := tm.app.CreateNonAdminUser(t, tm.admin)
			otherTeamWorkspace := apptest.CreateWorkspace(t, otherOwner, "Other team "+uuid.NewString()[:8])
			missingWorkspaceID := uuid.New()
			databaseID := tm.insertLogicalDatabase(t)
			storageID := tm.createLocalStorage(t)
			saveLogicalBackupConfig(t, tm.owner, databaseID, storageID)

			otherTeamResponse := requestDatabaseTransfer(t, tm.owner, databaseID,
				newDatabaseTransfer(t, otherTeamWorkspace.Id, newStorageMovedWithDatabase(t)))
			missingResponse := requestDatabaseTransfer(t, tm.owner, databaseID,
				newDatabaseTransfer(t, missingWorkspaceID, newStorageMovedWithDatabase(t)))

			requireProblem(t, otherTeamResponse.StatusCode(), otherTeamResponse.Body, http.StatusNotFound,
				apiclient.ProblemCodeNotFound)
			requireProblem(t, missingResponse.StatusCode(), missingResponse.Body, http.StatusNotFound,
				apiclient.ProblemCodeNotFound)
			assert.Equal(t,
				normalizeTransferProblem(t, missingResponse.Body, missingWorkspaceID),
				normalizeTransferProblem(t, otherTeamResponse.Body, otherTeamWorkspace.Id))
			requireNothingTransferred(t, tm, otherTeamWorkspace.Id, databaseID, storageID)
		})
}

func TestTransferDatabaseOutsideSourceWorkspace(t *testing.T) {
	t.Parallel()

	t.Run("answers a database of another team exactly as a database that does not exist", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		stranger := tm.app.CreateNonAdminUser(t, tm.admin)
		strangerWorkspace := apptest.CreateWorkspace(t, stranger, "Stranger "+uuid.NewString()[:8])
		databaseID := tm.insertLogicalDatabase(t)
		storageID := tm.createLocalStorage(t)
		saveLogicalBackupConfig(t, tm.owner, databaseID, storageID)
		missingDatabaseID := uuid.New()

		strangerResponse := requestDatabaseTransfer(t, stranger, databaseID,
			newDatabaseTransfer(t, strangerWorkspace.Id, newStorageMovedWithDatabase(t)))
		missingResponse := requestDatabaseTransfer(t, stranger, missingDatabaseID,
			newDatabaseTransfer(t, strangerWorkspace.Id, newStorageMovedWithDatabase(t)))

		requireProblem(t, strangerResponse.StatusCode(), strangerResponse.Body, http.StatusNotFound,
			apiclient.ProblemCodeNotFound)
		requireProblem(t, missingResponse.StatusCode(), missingResponse.Body, http.StatusNotFound,
			apiclient.ProblemCodeNotFound)
		assert.JSONEq(t, string(missingResponse.Body), string(strangerResponse.Body))
		requireNothingTransferred(t, tm, strangerWorkspace.Id, databaseID, storageID)
	})
}

func requestDatabaseTransfer(
	t *testing.T,
	session apptest.Session,
	databaseID uuid.UUID,
	transfer apiclient.DatabaseTransfer,
) *apiclient.TransferDatabaseResponse {
	t.Helper()

	response, err := session.Client.TransferDatabaseWithResponse(t.Context(), databaseID, transfer)
	require.NoError(t, err)

	return response
}

func newDatabaseTransfer(
	t *testing.T,
	targetWorkspaceID uuid.UUID,
	storage apiclient.DatabaseTransferStorage,
) apiclient.DatabaseTransfer {
	t.Helper()

	return apiclient.DatabaseTransfer{
		TargetWorkspaceId: targetWorkspaceID,
		Storage:           storage,
		IsMovingNotifiers: false,
		TargetNotifierIds: nil,
	}
}

func newStorageMovedWithDatabase(t *testing.T) apiclient.DatabaseTransferStorage {
	t.Helper()

	var storage apiclient.DatabaseTransferStorage
	require.NoError(t, storage.FromStorageMovedWithDatabase(apiclient.StorageMovedWithDatabase{
		Type: apiclient.StorageMovedWithDatabaseTypeMOVEWITHDATABASE,
	}))

	return storage
}

func newStorageSwitchedOnTransfer(t *testing.T, targetStorageID uuid.UUID) apiclient.DatabaseTransferStorage {
	t.Helper()

	var storage apiclient.DatabaseTransferStorage
	require.NoError(t, storage.FromStorageSwitchedOnTransfer(apiclient.StorageSwitchedOnTransfer{
		Type:      apiclient.StorageSwitchedOnTransferTypeSWITCHTOSTORAGE,
		StorageId: targetStorageID,
	}))

	return storage
}

func createTransferWebhookNotifier(t *testing.T, session apptest.Session, workspaceID uuid.UUID) apiclient.Notifier {
	t.Helper()

	var settings apiclient.NotifierSettings
	require.NoError(t, settings.FromWebhookNotifierSettings(apiclient.WebhookNotifierSettings{
		Type:               apiclient.WebhookNotifierSettingsTypeWEBHOOK,
		WebhookUrl:         "https://hooks.example.com",
		WebhookMethod:      apiclient.WebhookNotifierSettingsWebhookMethodPOST,
		BodyTemplate:       nil,
		Headers:            []apiclient.WebhookHeader{},
		AcceptedCategories: []apiclient.NotificationCategory{apiclient.NotificationCategoryALL},
	}))

	return apptest.CreateNotifier(t, session, workspaceID, settings)
}

func requireNothingTransferred(
	t *testing.T,
	tm team,
	targetWorkspaceID uuid.UUID,
	databaseID uuid.UUID,
	storageID uuid.UUID,
) {
	t.Helper()

	assert.Equal(t, []uuid.UUID{databaseID}, listWorkspaceDatabaseIDs(t, tm.owner, tm.workspace.Id))
	assert.Equal(t, []uuid.UUID{storageID}, listWorkspaceStorageIDs(t, tm.owner, tm.workspace.Id))
	assert.Zero(t, countRows(t, tm, "SELECT COUNT(*) FROM databases WHERE workspace_id = ?", targetWorkspaceID))
	assert.Zero(t, countRows(t, tm, "SELECT COUNT(*) FROM storages WHERE workspace_id = ?", targetWorkspaceID))
	assert.Equal(t, &storageID, apptest.GetPrimaryStorageID(apptest.GetBackupConfig(t, tm.owner, databaseID)))
}

func listWorkspaceDatabaseIDs(t *testing.T, session apptest.Session, workspaceID uuid.UUID) []uuid.UUID {
	t.Helper()

	response, err := session.Client.ListDatabasesWithResponse(t.Context(), &apiclient.ListDatabasesParams{
		WorkspaceId: workspaceID,
		NotifierId:  nil,
		Limit:       nil,
		After:       nil,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	databaseIDs := make([]uuid.UUID, 0, len(response.JSON200.Items))
	for _, listedDatabase := range response.JSON200.Items {
		databaseIDs = append(databaseIDs, listedDatabase.Id)
	}

	return databaseIDs
}

func listWorkspaceStorageIDs(t *testing.T, session apptest.Session, workspaceID uuid.UUID) []uuid.UUID {
	t.Helper()

	response, err := session.Client.ListStoragesWithResponse(t.Context(), &apiclient.ListStoragesParams{
		WorkspaceId: workspaceID,
		Limit:       nil,
		After:       nil,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	storageIDs := make([]uuid.UUID, 0, len(response.JSON200.Items))
	for _, listedStorage := range response.JSON200.Items {
		storageIDs = append(storageIDs, listedStorage.Id)
	}

	return storageIDs
}

func listWorkspaceNotifierIDs(t *testing.T, session apptest.Session, workspaceID uuid.UUID) []uuid.UUID {
	t.Helper()

	response, err := session.Client.ListNotifiersWithResponse(t.Context(), &apiclient.ListNotifiersParams{
		WorkspaceId: workspaceID,
		Limit:       nil,
		After:       nil,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	notifierIDs := make([]uuid.UUID, 0, len(response.JSON200.Items))
	for _, listedNotifier := range response.JSON200.Items {
		notifierIDs = append(notifierIDs, listedNotifier.Id)
	}

	return notifierIDs
}

func listAttachedNotifierIDsOfDatabase(t *testing.T, tm team, databaseID uuid.UUID) []uuid.UUID {
	t.Helper()

	var notifierIDs []uuid.UUID
	tm.app.QuerySQL(t, &notifierIDs, "SELECT notifier_id FROM databases_notifiers WHERE database_id = ?", databaseID)

	return notifierIDs
}

func normalizeTransferProblem(t *testing.T, body []byte, workspaceID uuid.UUID) map[string]any {
	t.Helper()

	var problem map[string]any
	require.NoError(t, json.Unmarshal([]byte(strings.ReplaceAll(string(body), workspaceID.String(), "")), &problem))

	return problem
}

func requireListNotTransferred(
	t *testing.T,
	tm team,
	targetWorkspaceID uuid.UUID,
	databaseID uuid.UUID,
	listedStorageIDs []uuid.UUID,
) {
	t.Helper()

	assert.Contains(t, listWorkspaceDatabaseIDs(t, tm.owner, tm.workspace.Id), databaseID)
	sourceStorageIDs := listWorkspaceStorageIDs(t, tm.owner, tm.workspace.Id)
	for _, listedStorageID := range listedStorageIDs {
		assert.Contains(t, sourceStorageIDs, listedStorageID)
	}
	assert.Zero(t, countRows(t, tm, "SELECT COUNT(*) FROM databases WHERE workspace_id = ?", targetWorkspaceID))
	assert.Zero(t, countRows(t, tm, "SELECT COUNT(*) FROM storages WHERE workspace_id = ?", targetWorkspaceID))
	assert.Equal(t, listedStorageIDs, apptest.GetStorageIDs(apptest.GetBackupConfig(t, tm.owner, databaseID)))
}

type storedCopyFile struct {
	StorageID uuid.UUID
	FileName  string
}

func listStoredCopyFiles(t *testing.T, tm team, backupID uuid.UUID) []storedCopyFile {
	t.Helper()

	var storedFiles []storedCopyFile
	tm.app.QuerySQL(t, &storedFiles,
		"SELECT storage_id, file_name FROM backups_logical_copies WHERE backup_id = ? AND status = 'STORED'",
		backupID)

	return storedFiles
}

// The copy job claims it at once: it belongs to the current selection of the storage and has
// waited since long ago.
func insertDueCopyForSelection(t *testing.T, tm team, backupID, databaseID, storageID uuid.UUID) {
	t.Helper()

	tm.app.ExecuteSQL(t, `INSERT INTO backups_logical_copies
		(backup_id, storage_id, config_storage_id, file_name, status, next_attempt_at)
		SELECT ?, storage_id, id, '', 'PENDING', '2000-01-01'
		FROM backups_config_storages WHERE database_id = ? AND storage_id = ?`,
		backupID, databaseID, storageID)
	require.Equal(t, 1, countRows(t, tm,
		"SELECT count(*) FROM backups_logical_copies WHERE backup_id = ? AND storage_id = ?", backupID, storageID))
}

func listBucketObjectNames(t *testing.T, bucket apptest.StorageNamespace) []string {
	t.Helper()

	objectNames := []string{}
	for object := range bucket.Client.ListObjects(t.Context(), bucket.Bucket, minio.ListObjectsOptions{Recursive: true}) {
		require.NoError(t, object.Err)
		objectNames = append(objectNames, object.Key)
	}

	return objectNames
}
