package migrations_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"databasus-backend/migrations"
)

const (
	logicalBackupCopiesMigrationName    = "20261127120000_store_logical_backups_in_several_storages.sql"
	logicalBackupCopiesMigrationVersion = 20261127120000
)

type migratedConfigStorage struct {
	ID        uuid.UUID
	StorageID uuid.UUID
	Position  int
}

type migratedLogicalCopy struct {
	BackupID        uuid.UUID
	StorageID       uuid.UUID
	ConfigStorageID uuid.UUID
	FileName        string
	Status          string
	StoredAt        *time.Time
}

func TestLogicalBackupCopiesMigration(t *testing.T) {
	t.Parallel()

	t.Run("turns the storage of a config into a list of one", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, logicalBackupCopiesMigrationName)
		workspaceID := insertWorkspace(t, db)
		storageID := insertStorage(t, db, workspaceID)
		configuredDatabaseID := insertMigratedDatabase(t, db, &workspaceID)
		unconfiguredDatabaseID := insertMigratedDatabase(t, db, &workspaceID)
		execute(t, db, "INSERT INTO backups_configs (database_id, method, storage_id) VALUES (?, 'LOGICAL', ?)",
			configuredDatabaseID, storageID)
		execute(t, db, "INSERT INTO backups_configs (database_id, method) VALUES (?, 'LOGICAL')",
			unconfiguredDatabaseID)

		applyAllMigrations(t, db, logicalBackupCopiesMigrationName)

		configuredStorages := listMigratedConfigStorages(t, db, configuredDatabaseID)
		require.Len(t, configuredStorages, 1)
		assert.Equal(t, storageID, configuredStorages[0].StorageID)
		assert.Equal(t, 0, configuredStorages[0].Position)
		assert.Empty(t, listMigratedConfigStorages(t, db, unconfiguredDatabaseID))
		assert.False(t, hasColumn(t, db, "backups_configs", "storage_id"))
	})

	t.Run("refuses to roll back and keeps the storage lists and copies", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, logicalBackupCopiesMigrationName)
		applyAllMigrations(t, db, logicalBackupCopiesMigrationName)
		sqlDB, err := db.DB()
		require.NoError(t, err)
		provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.Files,
			goose.WithDisableGlobalRegistry(true))
		require.NoError(t, err)

		_, err = provider.ApplyVersion(t.Context(), logicalBackupCopiesMigrationVersion, false)

		require.ErrorContains(t, err, "restore a pre-upgrade database backup")
		assert.True(t, db.Migrator().HasTable("backups_config_storages"))
		assert.True(t, db.Migrator().HasTable("backups_logical_copies"))
	})

	t.Run("turns each completed and running backup into one copy in its storage", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, logicalBackupCopiesMigrationName)
		workspaceID := insertWorkspace(t, db)
		configStorageID := insertStorage(t, db, workspaceID)
		formerStorageID := insertStorage(t, db, workspaceID)
		databaseID := insertMigratedDatabase(t, db, &workspaceID)
		execute(t, db, "INSERT INTO backups_configs (database_id, method, storage_id) VALUES (?, 'LOGICAL', ?)",
			databaseID, configStorageID)
		createdAt := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
		completedBackupID := insertMigratedLogicalBackup(t, db, databaseID, configStorageID, "COMPLETED", createdAt)
		formerStorageBackupID := insertMigratedLogicalBackup(t, db, databaseID, formerStorageID, "COMPLETED", createdAt)
		runningBackupID := insertMigratedLogicalBackup(t, db, databaseID, configStorageID, "IN_PROGRESS", createdAt)
		failedBackupID := insertMigratedLogicalBackup(t, db, databaseID, configStorageID, "FAILED", createdAt)
		canceledBackupID := insertMigratedLogicalBackup(t, db, databaseID, configStorageID, "CANCELED", createdAt)

		applyAllMigrations(t, db, logicalBackupCopiesMigrationName)

		configStorages := listMigratedConfigStorages(t, db, databaseID)
		require.Len(t, configStorages, 1)
		selectionID := configStorages[0].ID

		completedCopies := listMigratedLogicalCopies(t, db, completedBackupID)
		require.Len(t, completedCopies, 1)
		assert.Equal(t, configStorageID, completedCopies[0].StorageID)
		assert.Equal(t, selectionID, completedCopies[0].ConfigStorageID)
		assert.Equal(t, "backup-"+completedBackupID.String(), completedCopies[0].FileName)
		assert.Equal(t, "STORED", completedCopies[0].Status)
		require.NotNil(t, completedCopies[0].StoredAt)
		assert.True(t, createdAt.Equal(*completedCopies[0].StoredAt))

		formerStorageCopies := listMigratedLogicalCopies(t, db, formerStorageBackupID)
		require.Len(t, formerStorageCopies, 1)
		assert.Equal(t, formerStorageID, formerStorageCopies[0].StorageID)
		assert.Equal(t, "STORED", formerStorageCopies[0].Status)
		assert.NotEqual(t, selectionID, formerStorageCopies[0].ConfigStorageID)

		runningCopies := listMigratedLogicalCopies(t, db, runningBackupID)
		require.Len(t, runningCopies, 1)
		assert.Equal(t, "PENDING", runningCopies[0].Status)
		assert.Nil(t, runningCopies[0].StoredAt)

		assert.Empty(t, listMigratedLogicalCopies(t, db, failedBackupID))
		assert.Empty(t, listMigratedLogicalCopies(t, db, canceledBackupID))
		assert.False(t, hasColumn(t, db, "backups_logical", "storage_id"))
		assert.False(t, hasColumn(t, db, "backups_logical", "file_name"))
	})

	t.Run("refuses to delete a storage that holds a copy or is in a list", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, logicalBackupCopiesMigrationName)
		workspaceID := insertWorkspace(t, db)
		listedStorageID := insertStorage(t, db, workspaceID)
		copyStorageID := insertStorage(t, db, workspaceID)
		databaseID := insertMigratedDatabase(t, db, &workspaceID)
		execute(t, db, "INSERT INTO backups_configs (database_id, method, storage_id) VALUES (?, 'LOGICAL', ?)",
			databaseID, listedStorageID)
		insertMigratedLogicalBackup(t, db, databaseID, copyStorageID, "COMPLETED", time.Now().UTC())

		applyAllMigrations(t, db, logicalBackupCopiesMigrationName)

		for _, storageID := range []uuid.UUID{listedStorageID, copyStorageID} {
			err := db.WithContext(t.Context()).Exec("DELETE FROM storages WHERE id = ?", storageID).Error
			require.Error(t, err, storageID)
		}
	})
}

func insertMigratedLogicalBackup(
	t *testing.T,
	db *gorm.DB,
	databaseID, storageID uuid.UUID,
	status string,
	createdAt time.Time,
) uuid.UUID {
	t.Helper()

	backupID := uuid.New()
	execute(t, db, `INSERT INTO backups_logical (id, database_id, storage_id, status, file_name, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, backupID, databaseID, storageID, status, "backup-"+backupID.String(), createdAt)

	return backupID
}

func listMigratedConfigStorages(t *testing.T, db *gorm.DB, databaseID uuid.UUID) []migratedConfigStorage {
	t.Helper()

	var configStorages []migratedConfigStorage
	require.NoError(t, db.WithContext(t.Context()).Raw(
		"SELECT id, storage_id, position FROM backups_config_storages WHERE database_id = ? ORDER BY position",
		databaseID,
	).Scan(&configStorages).Error)

	return configStorages
}

func listMigratedLogicalCopies(t *testing.T, db *gorm.DB, backupID uuid.UUID) []migratedLogicalCopy {
	t.Helper()

	var copies []migratedLogicalCopy
	require.NoError(t, db.WithContext(t.Context()).Raw(
		`SELECT backup_id, storage_id, config_storage_id, file_name, status, stored_at
		FROM backups_logical_copies WHERE backup_id = ?`,
		backupID,
	).Scan(&copies).Error)

	return copies
}

func hasColumn(t *testing.T, db *gorm.DB, table, column string) bool {
	t.Helper()

	var count int
	require.NoError(t, db.WithContext(t.Context()).Raw(
		"SELECT count(*) FROM information_schema.columns WHERE table_name = ? AND column_name = ?",
		table, column,
	).Scan(&count).Error)

	return count > 0
}
