package catalog_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestChangePhysicalBackupStorage(t *testing.T) {
	t.Parallel()
	t.Run("keeps a promoted timeline's wal while its history is pending when a full survives", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		secondStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 1, Offset: 0x28})
		catalog.insertSecondCopies(t, secondStorageID, full.ID)
		pendingHistoryWal := []*apptest.PhysicalWalSegmentSeed{}
		for _, segment := range []int{3, 4} {
			wal := catalog.seedCascadeWal(t, cascadeWalSpec{Segment: segment, TimelineID: 2})
			catalog.insertSecondWalCopy(t, secondStorageID, wal.ID)
			pendingHistoryWal = append(pendingHistoryWal, wal)
		}

		catalog.saveStorageConfig(t, secondStorageID)

		catalog.assertFullPresent(t, full.ID)
		for _, wal := range pendingHistoryWal {
			catalog.assertWalPresent(t, wal.ID)
		}
	})

	t.Run("removes the old chain and schedules its files for deletion when storage changes", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		newStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		catalog.saveStorageConfig(t, catalog.StorageID)
		full, incremental, wal := seedOneOfEachType(t, catalog)

		catalog.saveStorageConfig(t, newStorageID)
		assert.Empty(t, getBackups(t, catalog, "").Backups)

		pending := catalog.pendingFiles(t, catalog.StorageID)
		for _, name := range []string{*full.FileName, *incremental.FileName, *wal.FileName} {
			assert.Contains(t, pending, name)
		}
	})
	t.Run("releases and removes a running full when storage changes", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		newStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		catalog.saveStorageConfig(t, catalog.StorageID)
		full := catalog.insertFull(
			t,
			newInProgressFull(
				inProgressFullSpec{DatabaseID: catalog.DatabaseID, StorageID: catalog.StorageID, TimelineID: 1},
			),
		)

		catalog.saveStorageConfig(t, newStorageID)
		assert.Nil(t, catalog.getRunningBackupID(t))
		catalog.assertFullGone(t, full.ID)
		assert.Empty(t, getBackups(t, catalog, "").Backups)
	})
	t.Run("keeps the chain when storage stays the same", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		catalog.saveStorageConfig(t, catalog.StorageID)
		full, incremental, wal := seedOneOfEachType(t, catalog)

		catalog.saveStorageConfig(t, catalog.StorageID)

		catalog.assertFullPresent(t, full.ID)
		catalog.assertIncrementalPresent(t, incremental.ID)
		catalog.assertWalPresent(t, wal.ID)
		assert.Empty(t, catalog.pendingFiles(t, catalog.StorageID))
	})
	t.Run("keeps the config and chain unchanged when recording cleanup fails and applies the change when it is "+
		"submitted again", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		catalog.saveStorageConfig(t, catalog.StorageID)
		full, incremental, wal := seedOneOfEachType(t, catalog)
		targetStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		catalog.App.RefuseStorageFileDeletions(t)
		backupConfig := apptest.GetBackupConfig(t, catalog.Owner, catalog.DatabaseID)
		switchToTarget := apiclient.BackupConfigInput{
			IsBackupsEnabled: true,
			Storages:         apptest.ToStorageInputs(targetStorageID),
			Encryption:       backupConfig.Encryption,
			Settings:         backupConfig.Settings,
		}

		refused, err := catalog.Owner.Client.UpdateBackupConfigWithResponse(t.Context(), catalog.DatabaseID,
			switchToTarget)
		require.NoError(t, err)
		require.Equal(t, http.StatusInternalServerError, refused.StatusCode(), "%s", refused.Body)

		assert.Equal(
			t,
			&catalog.StorageID,
			apptest.GetPrimaryStorageID(apptest.GetBackupConfig(t, catalog.Owner, catalog.DatabaseID)),
		)
		catalog.assertFullPresent(t, full.ID)
		catalog.assertIncrementalPresent(t, incremental.ID)
		catalog.assertWalPresent(t, wal.ID)
		assert.Empty(t, catalog.pendingFiles(t, catalog.StorageID))

		catalog.App.AcceptStorageFileDeletions(t)
		retried, err := catalog.Owner.Client.UpdateBackupConfigWithResponse(t.Context(), catalog.DatabaseID,
			switchToTarget)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, retried.StatusCode(), "%s", retried.Body)

		catalog.assertSwitchedAwayFrom(t, targetStorageID,
			oldChain{Full: full, Incremental: incremental, Wal: wal})
	})
}

// oldChain is the history a storage change leaves only in the old storage.
type oldChain struct {
	Full        *apptest.PhysicalFullBackupSeed
	Incremental *apptest.PhysicalIncrementalBackupSeed
	Wal         *apptest.PhysicalWalSegmentSeed
}

// assertSwitchedAwayFrom checks that the target is the whole list, the chain kept only in the old
// storage left the catalog and its files are requested for deletion from the old storage.
func (catalog *catalogFixture) assertSwitchedAwayFrom(t *testing.T, targetStorageID uuid.UUID, chain oldChain) {
	t.Helper()

	assert.Equal(t, []uuid.UUID{targetStorageID},
		apptest.GetStorageIDs(apptest.GetBackupConfig(t, catalog.Owner, catalog.DatabaseID)))
	catalog.assertFullGone(t, chain.Full.ID)
	catalog.assertIncrementalGone(t, chain.Incremental.ID)
	catalog.assertWalGone(t, chain.Wal.ID)
	pending := catalog.pendingFiles(t, catalog.StorageID)
	for _, fileName := range []string{*chain.Full.FileName, *chain.Incremental.FileName, *chain.Wal.FileName} {
		assert.Contains(t, pending, fileName)
	}
}

func (catalog *catalogFixture) saveStorageConfig(t *testing.T, storageID uuid.UUID) {
	t.Helper()
	response := catalog.saveStorageSelection(t, &storageID)
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)
}

func (catalog *catalogFixture) saveStorageSelection(
	t *testing.T,
	storageID *uuid.UUID,
) *apiclient.UpdateBackupConfigResponse {
	t.Helper()
	return catalog.saveStorageInputs(t, apptest.ToOptionalStorageInputs(storageID))
}

// saveStorageList saves the storages in their order, the first being the primary one.
func (catalog *catalogFixture) saveStorageList(t *testing.T, storageIDs ...uuid.UUID) {
	t.Helper()
	response := catalog.saveStorageInputs(t, apptest.ToStorageInputs(storageIDs...))
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)
}

func (catalog *catalogFixture) saveStorageInputs(
	t *testing.T,
	storageInputs []apiclient.BackupConfigStorageInput,
) *apiclient.UpdateBackupConfigResponse {
	t.Helper()
	config := apptest.GetBackupConfig(t, catalog.Owner, catalog.DatabaseID)
	settings, err := config.Settings.AsPhysicalBackupSettings()
	require.NoError(t, err)
	configureRetentionSchedule(&settings)
	var backupSettings apiclient.BackupSettings
	require.NoError(t, backupSettings.FromPhysicalBackupSettings(settings))

	response, err := catalog.Owner.Client.UpdateBackupConfigWithResponse(
		t.Context(),
		catalog.DatabaseID,
		apiclient.BackupConfigInput{
			IsBackupsEnabled: true,
			Storages:         storageInputs,
			Encryption:       apiclient.BackupEncryptionNONE,
			Settings:         backupSettings,
		},
	)
	require.NoError(t, err)
	return response
}

func TestReassignUnfinishedPhysicalFiles(t *testing.T) {
	t.Parallel()
	for _, isTransfer := range []bool{false, true} {
		scenario := "captures only the last selected storage after clearing and restarting"
		if isTransfer {
			scenario = "captures only the last selected storage after clearing and restarting before transfer"
		}
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			secondStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
			catalog.saveStorageConfig(t, secondStorageID)

			oldFile := catalog.DatabaseID.String() + "-late-first-storage"
			unfinishedFile := catalog.DatabaseID.String() + "-unfinished-second-storage"
			catalog.App.WriteUnpublishedFile(t, catalog.StorageID, oldFile)
			catalog.App.WriteUnpublishedFile(t, secondStorageID, unfinishedFile)

			cleared := catalog.saveStorageSelection(t, nil)
			require.Equal(t, http.StatusOK, cleared.StatusCode(), "%s", cleared.Body)
			catalog.App.RestartModules(t)
			assert.Nil(t, apptest.GetPrimaryStorageID(apptest.GetBackupConfig(t, catalog.Owner, catalog.DatabaseID)))

			var operation apiclient.BackupConfig
			if isTransfer {
				workspace := apptest.CreateWorkspace(t, catalog.Owner, "Reassigned unfinished physical files")
				targetStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, workspace.Id)
				operation = apptest.TransferToStorage(t, catalog.Owner, apptest.StorageSwitchTransfer{
					DatabaseID: catalog.DatabaseID, WorkspaceID: workspace.Id, StorageID: targetStorageID,
				})
			} else {
				targetStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
				assigned := catalog.saveStorageSelection(t, &targetStorageID)
				require.Equal(t, http.StatusOK, assigned.StatusCode(), "%s", assigned.Body)
				require.NotNil(t, assigned.JSON200)
				operation = *assigned.JSON200
			}

			assert.EqualValues(t, 1, operation.Cleanup.PendingFileCount)

			var capturedFiles []struct {
				StorageID uuid.UUID
				FileName  string
			}
			catalog.App.QuerySQL(
				t,
				&capturedFiles,
				`SELECT storage_id,file_name FROM storages_pending_file_deletions WHERE cleanup_database_id=?`,
				catalog.DatabaseID,
			)
			require.Len(t, capturedFiles, 1)
			assert.Equal(t, secondStorageID, capturedFiles[0].StorageID)
			assert.Equal(t, unfinishedFile, capturedFiles[0].FileName)
			assert.Contains(t, catalog.pendingFiles(t, catalog.StorageID), oldFile)
		})
	}
}

func (catalog *catalogFixture) pendingFiles(t *testing.T, storageID uuid.UUID) []string {
	t.Helper()
	var names []string
	catalog.App.QuerySQL(
		t,
		&names,
		"SELECT file_name FROM storages_pending_file_deletions WHERE storage_id = ?",
		storageID,
	)
	return names
}

func TestRollbackReassignedPhysicalStorage(t *testing.T) {
	t.Parallel()
	t.Run("preserves all retained history when reassignment cleanup cannot be saved and reassigns it when "+
		"submitted again", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		catalog.saveStorageConfig(t, catalog.StorageID)
		full, incremental, wal := seedOneOfEachType(t, catalog)

		backupConfig := apptest.GetBackupConfig(t, catalog.Owner, catalog.DatabaseID)
		cleared, err := catalog.Owner.Client.UpdateBackupConfigWithResponse(
			t.Context(),
			catalog.DatabaseID,
			apiclient.BackupConfigInput{
				IsBackupsEnabled: true,
				Encryption:       backupConfig.Encryption,
				Settings:         backupConfig.Settings,
			},
		)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, cleared.StatusCode(), "%s", cleared.Body)

		catalog.App.RefuseStorageFileDeletions(t)
		targetStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		assignTarget := apiclient.BackupConfigInput{
			IsBackupsEnabled: true,
			Storages:         apptest.ToStorageInputs(targetStorageID),
			Encryption:       backupConfig.Encryption,
			Settings:         backupConfig.Settings,
		}
		assigned, err := catalog.Owner.Client.UpdateBackupConfigWithResponse(t.Context(), catalog.DatabaseID,
			assignTarget)
		require.NoError(t, err)
		require.Equal(t, http.StatusInternalServerError, assigned.StatusCode(), "%s", assigned.Body)

		assert.Nil(t, apptest.GetPrimaryStorageID(apptest.GetBackupConfig(t, catalog.Owner, catalog.DatabaseID)))
		catalog.assertFullPresent(t, full.ID)
		catalog.assertIncrementalPresent(t, incremental.ID)
		catalog.assertWalPresent(t, wal.ID)
		assert.Empty(t, catalog.pendingFiles(t, catalog.StorageID))

		catalog.App.AcceptStorageFileDeletions(t)
		retried, err := catalog.Owner.Client.UpdateBackupConfigWithResponse(t.Context(), catalog.DatabaseID,
			assignTarget)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, retried.StatusCode(), "%s", retried.Body)

		catalog.assertSwitchedAwayFrom(t, targetStorageID,
			oldChain{Full: full, Incremental: incremental, Wal: wal})
	})
}
