package migrations_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const logicalBackupDatabaseVersionMigrationName = "20261204183510_store_logical_backup_database_version.sql"

type versionedEngineDatabase struct {
	databaseType      string
	settingsStatement string
	recordedVersion   string
}

type migratedLogicalBackupRow struct {
	Status          string
	BackupSizeMb    float64
	CreatedAt       time.Time
	DatabaseVersion string
}

func TestLogicalBackupDatabaseVersionMigration(t *testing.T) {
	t.Parallel()

	t.Run("gives each backup its database's recorded version and keeps the backup as it was", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, logicalBackupDatabaseVersionMigrationName)
		workspaceID := insertWorkspace(t, db)
		storageID := insertStorage(t, db, workspaceID)
		createdAt := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

		engineDatabases := []versionedEngineDatabase{
			{
				databaseType: "POSTGRES_LOGICAL",
				settingsStatement: `INSERT INTO databases_postgresql_logical (database_id, version, host, port,
					username, password) VALUES (?, '17', 'db.example.com', 5432, 'backup', 'enc:p')`,
				recordedVersion: "17",
			},
			{
				databaseType: "MYSQL",
				settingsStatement: `INSERT INTO databases_mysql (database_id, version, host, port, username, password)
					VALUES (?, '8.4', 'db.example.com', 3306, 'backup', 'enc:p')`,
				recordedVersion: "8.4",
			},
			{
				databaseType: "MARIADB",
				settingsStatement: `INSERT INTO databases_mariadb (database_id, version, host, port, username,
					password) VALUES (?, '11.4', 'db.example.com', 3306, 'backup', 'enc:p')`,
				recordedVersion: "11.4",
			},
			{
				databaseType: "MONGODB",
				settingsStatement: `INSERT INTO databases_mongodb (database_id, version, host, port, username,
					password, database, auth_database) VALUES (?, '7', 'db.example.com', 27017, 'backup', 'enc:p',
					'orders', 'admin')`,
				recordedVersion: "7",
			},
			{
				databaseType: "SQLITE",
				settingsStatement: `INSERT INTO databases_sqlite (database_id, file_path, ssh_host, ssh_username)
					VALUES (?, '/srv/app.db', 'app.example.com', 'deploy')`,
				recordedVersion: "",
			},
		}

		backupIDByType := map[string]uuid.UUID{}
		for _, engineDatabase := range engineDatabases {
			databaseID := insertVersionedEngineDatabase(t, db, workspaceID, engineDatabase)
			backupIDByType[engineDatabase.databaseType] = insertStoredLogicalBackup(t, db, databaseID, storageID,
				createdAt)
		}

		applyAllMigrations(t, db, logicalBackupDatabaseVersionMigrationName)

		for _, engineDatabase := range engineDatabases {
			backupID := backupIDByType[engineDatabase.databaseType]
			migratedBackup := getMigratedLogicalBackupRow(t, db, backupID)
			assert.Equal(t, engineDatabase.recordedVersion, migratedBackup.DatabaseVersion,
				engineDatabase.databaseType)
			assert.Equal(t, "COMPLETED", migratedBackup.Status, engineDatabase.databaseType)
			assert.InDelta(t, 12.5, migratedBackup.BackupSizeMb, 0, engineDatabase.databaseType)
			assert.True(t, createdAt.Equal(migratedBackup.CreatedAt), engineDatabase.databaseType)
			assert.Equal(t, []string{"backup-" + backupID.String()}, listStrings(t, db,
				"SELECT file_name FROM backups_logical_copies WHERE backup_id = ? AND status = 'STORED'", backupID),
				engineDatabase.databaseType)
		}
	})
}

func insertVersionedEngineDatabase(
	t *testing.T,
	db *gorm.DB,
	workspaceID uuid.UUID,
	engineDatabase versionedEngineDatabase,
) uuid.UUID {
	t.Helper()

	databaseID := uuid.New()
	execute(t, db, "INSERT INTO databases (id, name, type, workspace_id) VALUES (?, 'orders', ?, ?)",
		databaseID, engineDatabase.databaseType, workspaceID)
	execute(t, db, engineDatabase.settingsStatement, databaseID)

	return databaseID
}

func insertStoredLogicalBackup(
	t *testing.T,
	db *gorm.DB,
	databaseID, storageID uuid.UUID,
	createdAt time.Time,
) uuid.UUID {
	t.Helper()

	backupID := uuid.New()
	execute(t, db, `INSERT INTO backups_logical (id, database_id, status, backup_size_mb, created_at)
		VALUES (?, ?, 'COMPLETED', 12.5, ?)`, backupID, databaseID, createdAt)
	execute(t, db, `INSERT INTO backups_logical_copies (backup_id, storage_id, config_storage_id, file_name, status,
		stored_at) VALUES (?, ?, ?, ?, 'STORED', ?)`,
		backupID, storageID, uuid.New(), "backup-"+backupID.String(), createdAt)

	return backupID
}

func getMigratedLogicalBackupRow(t *testing.T, db *gorm.DB, backupID uuid.UUID) migratedLogicalBackupRow {
	t.Helper()

	var migratedBackup migratedLogicalBackupRow
	require.NoError(t, db.WithContext(t.Context()).Raw(
		"SELECT status, backup_size_mb, created_at, database_version FROM backups_logical WHERE id = ?", backupID,
	).Scan(&migratedBackup).Error)

	return migratedBackup
}
