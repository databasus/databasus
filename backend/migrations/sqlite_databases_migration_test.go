package migrations_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"databasus-backend/migrations"
)

const (
	sqliteDatabasesMigrationName    = "20261203093700_add_sqlite_databases.sql"
	sqliteDatabasesMigrationVersion = 20261203093700
)

func TestSqliteDatabasesMigration(t *testing.T) {
	t.Parallel()

	t.Run("deletes the settings row with its database after the upgrade", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, sqliteDatabasesMigrationName)
		applyAllMigrations(t, db, sqliteDatabasesMigrationName)
		databaseID := insertSqliteDatabase(t, db)

		execute(t, db, "INSERT INTO databases_sqlite (database_id, file_path, ssh_host, ssh_username) "+
			"VALUES (?, '/srv/app.db', 'app.example.com', 'deploy')", databaseID)
		execute(t, db, "DELETE FROM databases WHERE id = ?", databaseID)

		assert.Zero(t, countSqliteSettingsRows(t, db, databaseID))
	})

	t.Run("refuses a settings row of a database of another type", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, sqliteDatabasesMigrationName)
		applyAllMigrations(t, db, sqliteDatabasesMigrationName)
		workspaceID := insertWorkspace(t, db)
		databaseID := insertMigratedDatabase(t, db, &workspaceID)

		err := db.WithContext(t.Context()).Exec("INSERT INTO databases_sqlite (database_id, file_path, ssh_host, "+
			"ssh_username) VALUES (?, '/srv/app.db', 'app.example.com', 'deploy')", databaseID).Error

		require.Error(t, err)
	})

	t.Run("drops the table after the rollback", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, sqliteDatabasesMigrationName)
		applyAllMigrations(t, db, sqliteDatabasesMigrationName)
		sqlDB, err := db.DB()
		require.NoError(t, err)
		provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.Files,
			goose.WithDisableGlobalRegistry(true))
		require.NoError(t, err)

		_, err = provider.ApplyVersion(t.Context(), sqliteDatabasesMigrationVersion, false)

		require.NoError(t, err)
		var tableCount int64
		require.NoError(t, db.WithContext(t.Context()).
			Raw("SELECT count(*) FROM information_schema.tables WHERE table_name = 'databases_sqlite'").
			Scan(&tableCount).Error)
		assert.Zero(t, tableCount)
	})
}

func insertSqliteDatabase(t *testing.T, db *gorm.DB) uuid.UUID {
	t.Helper()

	databaseID := uuid.New()
	execute(t, db, "INSERT INTO databases (id, name, type, workspace_id) VALUES (?, 'vaultwarden', 'SQLITE', ?)",
		databaseID, insertWorkspace(t, db))

	return databaseID
}

func countSqliteSettingsRows(t *testing.T, db *gorm.DB, databaseID uuid.UUID) int64 {
	t.Helper()

	var rowCount int64
	require.NoError(t, db.WithContext(t.Context()).
		Raw("SELECT count(*) FROM databases_sqlite WHERE database_id = ?", databaseID).Scan(&rowCount).Error)

	return rowCount
}
