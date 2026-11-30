package migrations_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const everyStorageMigrationName = "20261126120000_instancebackups_every_storage.sql"

func TestInstanceBackupsEveryStorageMigration(t *testing.T) {
	t.Parallel()

	t.Run("backs up every storage and keeps the copy time when at most five storages exist", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, everyStorageMigrationName)
		workspaceID := insertWorkspace(t, db)
		selectedStorageID := insertStorage(t, db, workspaceID)
		insertStorage(t, db, workspaceID)
		insertStorage(t, db, workspaceID)
		lastCopyAt := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
		execute(t, db, `INSERT INTO instancebackups_destinations
			(storage_id, selection_generation, selected_at, last_successful_snapshot_at, outstanding_due_at, last_error)
			VALUES (?, 1, '2026-11-19T10:00:00Z', ?, '2026-11-20T11:00:00Z', 'disk is full')`,
			selectedStorageID, lastCopyAt)

		applyAllMigrations(t, db, everyStorageMigrationName)

		assert.Equal(t, []bool{true}, listBools(t, db,
			"SELECT should_back_up_every_storage FROM instancebackups_configs"))
		assert.Equal(t, []uuid.UUID{selectedStorageID}, listIDs(t, db,
			"SELECT storage_id FROM instancebackups_selected_storages"))
		assert.Empty(t, listIDs(t, db, "SELECT storage_id FROM instancebackups_excluded_storages"))

		var keptCopyTimes []time.Time
		require.NoError(t, db.WithContext(t.Context()).Raw(
			"SELECT last_successful_snapshot_at FROM instancebackups_destination_states WHERE storage_id = ?",
			selectedStorageID,
		).Scan(&keptCopyTimes).Error)
		require.Len(t, keptCopyTimes, 1)
		assert.True(t, lastCopyAt.Equal(keptCopyTimes[0]))
		assert.Equal(t, []bool{true}, listBools(t, db, `SELECT last_error = 'disk is full'
			AND outstanding_due_at = '2026-11-20T11:00:00Z' FROM instancebackups_destination_states`))
	})

	t.Run("keeps the manual selection when more than five storages exist", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, everyStorageMigrationName)
		workspaceID := insertWorkspace(t, db)
		storageIDs := make([]uuid.UUID, 0, 6)
		for range 6 {
			storageIDs = append(storageIDs, insertStorage(t, db, workspaceID))
		}
		insertMigratedDestination(t, db, storageIDs[0], 1)

		applyAllMigrations(t, db, everyStorageMigrationName)

		assert.Equal(t, []bool{false}, listBools(t, db,
			"SELECT should_back_up_every_storage FROM instancebackups_configs"))
		assert.Equal(t, []uuid.UUID{storageIDs[0]}, listIDs(t, db,
			"SELECT storage_id FROM instancebackups_selected_storages"))
	})

	t.Run("backs up every storage when the installation has no storage", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, everyStorageMigrationName)

		applyAllMigrations(t, db, everyStorageMigrationName)

		assert.Equal(t, []bool{true}, listBools(t, db,
			"SELECT should_back_up_every_storage FROM instancebackups_configs"))
	})

	t.Run("restores the selection when rolled back", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, everyStorageMigrationName)
		workspaceID := insertWorkspace(t, db)
		trackedStorageID := insertStorage(t, db, workspaceID)
		excludedSelectedStorageID := insertStorage(t, db, workspaceID)
		unselectedStorageID := insertStorage(t, db, workspaceID)
		applyAllMigrations(t, db, everyStorageMigrationName)
		execute(t, db, `INSERT INTO instancebackups_selected_storages (storage_id, selected_at)
			VALUES (?, now()), (?, now())`, trackedStorageID, excludedSelectedStorageID)
		execute(t, db, `INSERT INTO instancebackups_destination_states
			(storage_id, destination_generation, destination_since) VALUES (?, 1, now()), (?, 2, now())`,
			trackedStorageID, unselectedStorageID)
		execute(t, db, "UPDATE instancebackups_configs SET next_destination_generation = 3")

		rollBackMigration(t, db, 20261126120000)

		assert.ElementsMatch(t, []uuid.UUID{trackedStorageID, excludedSelectedStorageID}, listIDs(t, db,
			"SELECT storage_id FROM instancebackups_destinations"))
		assert.Equal(t, []uuid.UUID{excludedSelectedStorageID}, listIDs(t, db,
			"SELECT storage_id FROM instancebackups_destinations WHERE selection_generation = 3"))
		assert.Equal(t, []bool{true}, listBools(t, db,
			"SELECT next_selection_generation = 4 FROM instancebackups_configs"))
	})
}

func insertMigratedDestination(t *testing.T, db *gorm.DB, storageID uuid.UUID, generation int64) {
	t.Helper()

	execute(t, db, `INSERT INTO instancebackups_destinations (storage_id, selection_generation, selected_at)
		VALUES (?, ?, now())`, storageID, generation)
}
