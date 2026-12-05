package migrations_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"databasus-backend/migrations"
)

const (
	filesDatabasesMigrationName    = "20261204190037_add_files_databases.sql"
	filesDatabasesMigrationVersion = 20261204190037
)

func TestFilesDatabasesMigration(t *testing.T) {
	t.Parallel()

	t.Run("deletes the settings row with its database after the upgrade", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, filesDatabasesMigrationName)
		applyAllMigrations(t, db, filesDatabasesMigrationName)
		databaseID := insertFilesDatabase(t, db)

		require.NoError(
			t,
			insertFilesSettings(
				t,
				db,
				databaseID,
				toNumberedArrayLiteral("/srv/app", 1),
				toNumberedArrayLiteral("cache", 0),
			),
		)
		execute(t, db, "DELETE FROM databases WHERE id = ?", databaseID)

		var rowCount int64
		require.NoError(t, db.WithContext(t.Context()).
			Raw("SELECT count(*) FROM databases_files WHERE database_id = ?", databaseID).Scan(&rowCount).Error)
		assert.Zero(t, rowCount)
	})

	t.Run("accepts 50 paths and 100 patterns when the lists are full", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, filesDatabasesMigrationName)
		applyAllMigrations(t, db, filesDatabasesMigrationName)

		err := insertFilesSettings(
			t,
			db,
			insertFilesDatabase(t, db),
			toNumberedArrayLiteral("/srv/app", 50),
			toNumberedArrayLiteral("cache", 100),
		)

		require.NoError(t, err)
	})

	refusedCases := []struct {
		name     string
		paths    string
		patterns string
	}{
		{
			"refuses a settings row when it lists no paths",
			toNumberedArrayLiteral("/srv/app", 0),
			toNumberedArrayLiteral("cache", 0),
		},
		{
			"refuses a settings row when it lists 51 paths",
			toNumberedArrayLiteral("/srv/app", 51),
			toNumberedArrayLiteral("cache", 0),
		},
		{
			"refuses a settings row when it lists 101 patterns",
			toNumberedArrayLiteral("/srv/app", 1),
			toNumberedArrayLiteral("cache", 101),
		},
	}

	for _, refusedCase := range refusedCases {
		t.Run(refusedCase.name, func(t *testing.T) {
			t.Parallel()
			db := openDatabaseMigratedBefore(t, filesDatabasesMigrationName)
			applyAllMigrations(t, db, filesDatabasesMigrationName)

			err := insertFilesSettings(t, db, insertFilesDatabase(t, db), refusedCase.paths, refusedCase.patterns)

			require.Error(t, err)
		})
	}

	t.Run("refuses a settings row of a database of another type", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, filesDatabasesMigrationName)
		applyAllMigrations(t, db, filesDatabasesMigrationName)
		workspaceID := insertWorkspace(t, db)
		databaseID := insertMigratedDatabase(t, db, &workspaceID)

		err := insertFilesSettings(
			t,
			db,
			databaseID,
			toNumberedArrayLiteral("/srv/app", 1),
			toNumberedArrayLiteral("cache", 0),
		)

		require.Error(t, err)
	})

	t.Run("drops the table after the rollback", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, filesDatabasesMigrationName)
		applyAllMigrations(t, db, filesDatabasesMigrationName)
		sqlDB, err := db.DB()
		require.NoError(t, err)
		provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations.Files,
			goose.WithDisableGlobalRegistry(true))
		require.NoError(t, err)

		_, err = provider.ApplyVersion(t.Context(), filesDatabasesMigrationVersion, false)

		require.NoError(t, err)
		var tableCount int64
		require.NoError(t, db.WithContext(t.Context()).
			Raw("SELECT count(*) FROM information_schema.tables WHERE table_name = 'databases_files'").
			Scan(&tableCount).Error)
		assert.Zero(t, tableCount)
	})
}

func insertFilesDatabase(t *testing.T, db *gorm.DB) uuid.UUID {
	t.Helper()

	databaseID := uuid.New()
	execute(t, db, "INSERT INTO databases (id, name, type, workspace_id) VALUES (?, 'vaultwarden files', 'FILES', ?)",
		databaseID, insertWorkspace(t, db))

	return databaseID
}

func insertFilesSettings(t *testing.T, db *gorm.DB, databaseID uuid.UUID, paths, patterns string) error {
	t.Helper()

	return db.WithContext(t.Context()).Exec("INSERT INTO databases_files "+
		"(database_id, paths, exclusion_patterns, ssh_host, ssh_username) "+
		"VALUES (?, ?::text[], ?::text[], 'app.example.com', 'deploy')", databaseID, paths, patterns).Error
}

func toNumberedArrayLiteral(prefix string, count int) string {
	values := make([]string, 0, count)
	for index := range count {
		values = append(values, fmt.Sprintf("%q", fmt.Sprintf("%s%d", prefix, index)))
	}

	return "{" + strings.Join(values, ",") + "}"
}
