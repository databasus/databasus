package migrations_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
	"databasus-backend/migrations"
)

const (
	physicalBackupCopiesMigrationName    = "20261130090000_store_physical_backups_in_several_storages.sql"
	physicalBackupCopiesMigrationVersion = 20261130090000
)

type migratedPhysicalCopy struct {
	StorageID        uuid.UUID
	ConfigStorageID  uuid.UUID
	FileName         string
	ManifestFileName string
	Status           string
	StoredAt         *time.Time
}

type physicalCatalogBeforeCopies struct {
	db                *gorm.DB
	databaseID        uuid.UUID
	configStorageID   uuid.UUID
	selectionID       uuid.UUID
	formerStorageID   uuid.UUID
	createdAt         time.Time
	backupsByStatus   map[string]uuid.UUID
	committedSegment  uuid.UUID
	claimedSegment    uuid.UUID
	formerSegment     uuid.UUID
	historyFile       uuid.UUID
	unlistedDatabase  uuid.UUID
	unlistedSegmentID uuid.UUID
}

func TestPhysicalBackupCopiesMigration(t *testing.T) {
	t.Parallel()

	t.Run("turns each completed and running backup into a copy in its storage", func(t *testing.T) {
		t.Parallel()
		fixture := seedPhysicalCatalogBeforeCopies(t)

		applyAllMigrations(t, fixture.db, physicalBackupCopiesMigrationName)

		completedCopies := listMigratedPhysicalCopies(t, fixture.db,
			"backups_physical_copies", "backup_id", fixture.backupsByStatus["COMPLETED"])
		require.Len(t, completedCopies, 1)
		assert.Equal(t, fixture.configStorageID, completedCopies[0].StorageID)
		assert.Equal(t, fixture.selectionID, completedCopies[0].ConfigStorageID)
		assert.Equal(t, "full-COMPLETED", completedCopies[0].FileName)
		assert.Equal(t, "full-COMPLETED.manifest", completedCopies[0].ManifestFileName)
		assert.Equal(t, "STORED", completedCopies[0].Status)
		require.NotNil(t, completedCopies[0].StoredAt)
		assert.True(t, fixture.createdAt.Add(time.Hour).Equal(*completedCopies[0].StoredAt))

		runningCopies := listMigratedPhysicalCopies(t, fixture.db,
			"backups_physical_copies", "backup_id", fixture.backupsByStatus["IN_PROGRESS"])
		require.Len(t, runningCopies, 1)
		assert.Equal(t, fixture.configStorageID, runningCopies[0].StorageID)
		assert.Equal(t, "full-IN_PROGRESS", runningCopies[0].FileName)
		assert.Equal(t, "full-IN_PROGRESS.manifest", runningCopies[0].ManifestFileName)
		assert.Equal(t, "PENDING", runningCopies[0].Status)
		assert.Nil(t, runningCopies[0].StoredAt)

		for _, endedStatus := range []string{"ERROR", "CANCELED"} {
			assert.Empty(t, listMigratedPhysicalCopies(t, fixture.db,
				"backups_physical_copies", "backup_id", fixture.backupsByStatus[endedStatus]), endedStatus)
		}
	})

	t.Run("turns committed WAL and history into stored copies and keeps claims without one", func(t *testing.T) {
		t.Parallel()
		fixture := seedPhysicalCatalogBeforeCopies(t)

		applyAllMigrations(t, fixture.db, physicalBackupCopiesMigrationName)

		segmentCopies := listMigratedPhysicalCopies(t, fixture.db,
			"backups_physical_wal_segment_copies", "wal_segment_id", fixture.committedSegment)
		require.Len(t, segmentCopies, 1)
		assert.Equal(t, fixture.configStorageID, segmentCopies[0].StorageID)
		assert.Equal(t, fixture.selectionID, segmentCopies[0].ConfigStorageID)
		assert.Equal(t, "wal-committed", segmentCopies[0].FileName)
		assert.Equal(t, "STORED", segmentCopies[0].Status)
		var committedAt time.Time
		require.NoError(t, fixture.db.WithContext(t.Context()).Raw(
			"SELECT committed_at FROM backups_physical_wal_segments WHERE id = ?", fixture.committedSegment,
		).Scan(&committedAt).Error)
		assert.True(t, fixture.createdAt.Equal(committedAt), committedAt)

		assert.Empty(t, listMigratedPhysicalCopies(t, fixture.db,
			"backups_physical_wal_segment_copies", "wal_segment_id", fixture.claimedSegment))
		assert.Equal(t, []uuid.UUID{fixture.claimedSegment}, listIDs(t, fixture.db,
			"SELECT id FROM backups_physical_wal_segments WHERE committed_at IS NULL"))

		historyCopies := listMigratedPhysicalCopies(t, fixture.db,
			"backups_physical_wal_history_file_copies", "wal_history_file_id", fixture.historyFile)
		require.Len(t, historyCopies, 1)
		assert.Equal(t, fixture.configStorageID, historyCopies[0].StorageID)
		assert.Equal(t, "history-2", historyCopies[0].FileName)
		assert.Equal(t, "STORED", historyCopies[0].Status)
	})

	t.Run("plans a copy in the config's storage of WAL stored outside it", func(t *testing.T) {
		t.Parallel()
		fixture := seedPhysicalCatalogBeforeCopies(t)

		applyAllMigrations(t, fixture.db, physicalBackupCopiesMigrationName)

		formerSegmentCopies := listMigratedPhysicalCopies(t, fixture.db,
			"backups_physical_wal_segment_copies", "wal_segment_id", fixture.formerSegment)
		require.Len(t, formerSegmentCopies, 2)
		copiesByStorage := map[uuid.UUID]migratedPhysicalCopy{}
		for _, segmentCopy := range formerSegmentCopies {
			copiesByStorage[segmentCopy.StorageID] = segmentCopy
		}

		formerCopy := copiesByStorage[fixture.formerStorageID]
		assert.Equal(t, "STORED", formerCopy.Status)
		assert.Equal(t, "wal-former", formerCopy.FileName)
		assert.NotEqual(t, fixture.selectionID, formerCopy.ConfigStorageID)

		plannedCopy := copiesByStorage[fixture.configStorageID]
		assert.Equal(t, "PENDING", plannedCopy.Status)
		assert.Equal(t, fixture.selectionID, plannedCopy.ConfigStorageID)
		assert.Empty(t, plannedCopy.FileName)
		assert.Nil(t, plannedCopy.StoredAt)
	})

	t.Run("keeps the stored copies of a config without a storage and plans none", func(t *testing.T) {
		t.Parallel()
		fixture := seedPhysicalCatalogBeforeCopies(t)

		applyAllMigrations(t, fixture.db, physicalBackupCopiesMigrationName)

		unlistedCopies := listMigratedPhysicalCopies(t, fixture.db,
			"backups_physical_wal_segment_copies", "wal_segment_id", fixture.unlistedSegmentID)
		require.Len(t, unlistedCopies, 1)
		assert.Equal(t, fixture.configStorageID, unlistedCopies[0].StorageID)
		assert.Equal(t, "STORED", unlistedCopies[0].Status)
		assert.Empty(t, listStrings(t, fixture.db,
			"SELECT id::text FROM backups_config_storages WHERE id = ?", unlistedCopies[0].ConfigStorageID))
	})

	t.Run("drops the storage columns and renames the generation to the history generation", func(t *testing.T) {
		t.Parallel()
		fixture := seedPhysicalCatalogBeforeCopies(t)
		execute(t, fixture.db, "UPDATE backups_configs SET storage_generation = 3 WHERE database_id = ?",
			fixture.databaseID)

		applyAllMigrations(t, fixture.db, physicalBackupCopiesMigrationName)

		for _, removedColumn := range []struct{ table, column string }{
			{table: "backups_physical", column: "storage_id"},
			{table: "backups_physical", column: "file_name"},
			{table: "backups_physical", column: "manifest_file_name"},
			{table: "backups_physical", column: "storage_generation"},
			{table: "backups_physical_wal_segments", column: "storage_id"},
			{table: "backups_physical_wal_segments", column: "file_name"},
			{table: "backups_physical_wal_history_files", column: "storage_id"},
			{table: "backups_physical_wal_history_files", column: "file_name"},
			{table: "backups_configs", column: "storage_generation"},
		} {
			assert.False(t, hasColumn(t, fixture.db, removedColumn.table, removedColumn.column), removedColumn)
		}

		assert.Equal(t, []string{"3"}, listStrings(t, fixture.db,
			"SELECT history_generation::text FROM backups_configs WHERE database_id = ?", fixture.databaseID))
		assert.True(t, hasColumn(t, fixture.db, "backups_physical", "history_generation"))
	})

	t.Run("refuses to delete a storage that holds a physical copy", func(t *testing.T) {
		t.Parallel()
		fixture := seedPhysicalCatalogBeforeCopies(t)

		applyAllMigrations(t, fixture.db, physicalBackupCopiesMigrationName)
		execute(t, fixture.db, "DELETE FROM backups_config_storages WHERE database_id = ?", fixture.databaseID)

		for _, storageID := range []uuid.UUID{fixture.configStorageID, fixture.formerStorageID} {
			deletion := fixture.db.WithContext(t.Context()).Exec("DELETE FROM storages WHERE id = ?", storageID)
			require.Error(t, deletion.Error, storageID)
			assert.True(t, database.IsForeignKeyViolation(deletion.Error), deletion.Error)
		}
	})

	t.Run("closes the write incidents of a storage removed from the list", func(t *testing.T) {
		t.Parallel()
		fixture := seedPhysicalCatalogBeforeCopies(t)

		applyAllMigrations(t, fixture.db, physicalBackupCopiesMigrationName)
		execute(t, fixture.db, `INSERT INTO backups_storage_write_incidents
			(config_storage_id, first_failed_at, last_failed_at) VALUES (?, ?, ?)`,
			fixture.selectionID, fixture.createdAt, fixture.createdAt)
		execute(t, fixture.db, "DELETE FROM backups_config_storages WHERE id = ?", fixture.selectionID)

		assert.Empty(t, listIDs(t, fixture.db, "SELECT config_storage_id FROM backups_storage_write_incidents"))
	})

	t.Run("refuses to roll back and keeps the copies", func(t *testing.T) {
		t.Parallel()
		fixture := seedPhysicalCatalogBeforeCopies(t)
		applyAllMigrations(t, fixture.db, physicalBackupCopiesMigrationName)
		sqlDB, err := fixture.db.DB()
		require.NoError(t, err)
		provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.Files,
			goose.WithDisableGlobalRegistry(true))
		require.NoError(t, err)

		_, err = provider.ApplyVersion(t.Context(), physicalBackupCopiesMigrationVersion, false)

		require.ErrorContains(t, err, "restore a pre-upgrade database backup")
		for _, copyTable := range []string{
			"backups_physical_copies",
			"backups_physical_wal_segment_copies",
			"backups_physical_wal_history_file_copies",
			"backups_storage_write_incidents",
		} {
			assert.True(t, fixture.db.Migrator().HasTable(copyTable), copyTable)
		}
	})
}

func seedPhysicalCatalogBeforeCopies(t *testing.T) physicalCatalogBeforeCopies {
	t.Helper()

	db := openDatabaseMigratedBefore(t, physicalBackupCopiesMigrationName)
	workspaceID := insertWorkspace(t, db)
	fixture := physicalCatalogBeforeCopies{
		db:               db,
		databaseID:       insertPhysicalDatabase(t, db, physicalHistorySeed{WorkspaceID: workspaceID, Version: "17"}),
		configStorageID:  insertStorage(t, db, workspaceID),
		formerStorageID:  insertStorage(t, db, workspaceID),
		createdAt:        time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC),
		backupsByStatus:  map[string]uuid.UUID{},
		unlistedDatabase: insertPhysicalDatabase(t, db, physicalHistorySeed{WorkspaceID: workspaceID, Version: "17"}),
	}

	execute(t, db, "INSERT INTO backups_configs (database_id, method) VALUES (?, 'PHYSICAL')", fixture.databaseID)
	execute(t, db, "INSERT INTO backups_configs (database_id, method) VALUES (?, 'PHYSICAL')",
		fixture.unlistedDatabase)
	fixture.selectionID = uuid.New()
	execute(t, db, "INSERT INTO backups_config_storages (id, database_id, storage_id, position) VALUES (?, ?, ?, 0)",
		fixture.selectionID, fixture.databaseID, fixture.configStorageID)

	for _, status := range []string{"COMPLETED", "IN_PROGRESS", "ERROR", "CANCELED"} {
		backupID := uuid.New()
		execute(t, db, `INSERT INTO backups_physical
			(id, database_id, storage_id, timeline_id, status, kind, file_name, start_lsn, stop_lsn, created_at,
			completed_at)
			VALUES (?, ?, ?, 1, ?, 'FULL', ?, '0/100', '0/200', ?, ?)`,
			backupID, fixture.databaseID, fixture.configStorageID, status, "full-"+status,
			fixture.createdAt, fixture.createdAt.Add(time.Hour))
		fixture.backupsByStatus[status] = backupID
	}

	fixture.committedSegment = insertSegmentBeforeCopies(t, db, segmentBeforeCopies{
		databaseID: fixture.databaseID, storageID: fixture.configStorageID, startLSN: "0/1000000",
		fileName: "wal-committed", receivedAt: fixture.createdAt,
	})
	fixture.claimedSegment = insertSegmentBeforeCopies(t, db, segmentBeforeCopies{
		databaseID: fixture.databaseID, storageID: fixture.configStorageID, startLSN: "0/2000000",
		receivedAt: fixture.createdAt,
	})
	fixture.formerSegment = insertSegmentBeforeCopies(t, db, segmentBeforeCopies{
		databaseID: fixture.databaseID, storageID: fixture.formerStorageID, startLSN: "0/3000000",
		fileName: "wal-former", receivedAt: fixture.createdAt,
	})
	fixture.unlistedSegmentID = insertSegmentBeforeCopies(t, db, segmentBeforeCopies{
		databaseID: fixture.unlistedDatabase, storageID: fixture.configStorageID, startLSN: "0/1000000",
		fileName: "wal-unlisted", receivedAt: fixture.createdAt,
	})

	fixture.historyFile = uuid.New()
	execute(t, db, `INSERT INTO backups_physical_wal_history_files
		(id, database_id, storage_id, timeline_id, file_name, history_filename)
		VALUES (?, ?, ?, 2, 'history-2', '00000002.history')`,
		fixture.historyFile, fixture.databaseID, fixture.configStorageID)

	return fixture
}

type segmentBeforeCopies struct {
	databaseID uuid.UUID
	storageID  uuid.UUID
	startLSN   string
	fileName   string
	receivedAt time.Time
}

// insertSegmentBeforeCopies leaves the segment a claim without a file when fileName is empty.
func insertSegmentBeforeCopies(t *testing.T, db *gorm.DB, segment segmentBeforeCopies) uuid.UUID {
	t.Helper()

	var fileName *string
	if segment.fileName != "" {
		fileName = &segment.fileName
	}

	segmentID := uuid.New()
	execute(t, db, `INSERT INTO backups_physical_wal_segments
		(id, database_id, storage_id, timeline_id, file_name, wal_filename, start_lsn, end_lsn, received_at)
		VALUES (?, ?, ?, 1, ?, ?, ?::pg_lsn, ?::pg_lsn + 16777216, ?)`,
		segmentID, segment.databaseID, segment.storageID, fileName, "wal-"+segmentID.String(),
		segment.startLSN, segment.startLSN, segment.receivedAt)

	return segmentID
}

func listMigratedPhysicalCopies(
	t *testing.T,
	db *gorm.DB,
	copyTable, artifactColumn string,
	artifactID uuid.UUID,
) []migratedPhysicalCopy {
	t.Helper()

	manifestColumn := "'' AS manifest_file_name"
	if copyTable == "backups_physical_copies" {
		manifestColumn = "manifest_file_name"
	}

	var copies []migratedPhysicalCopy
	require.NoError(t, db.WithContext(t.Context()).Raw(
		"SELECT storage_id, config_storage_id, file_name, "+manifestColumn+", status, stored_at FROM "+copyTable+
			" WHERE "+artifactColumn+" = ? ORDER BY created_at, id",
		artifactID,
	).Scan(&copies).Error)

	return copies
}
