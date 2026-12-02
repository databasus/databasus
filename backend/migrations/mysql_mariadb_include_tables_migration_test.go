package migrations_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

const mysqlMariadbIncludeTablesMigrationName = "20261201172431_add_mysql_mariadb_include_tables.sql"

func TestMysqlMariadbIncludeTablesMigration(t *testing.T) {
	t.Parallel()

	t.Run("gives existing MySQL and MariaDB databases an empty included list and keeps their exclusions",
		func(t *testing.T) {
			t.Parallel()
			db := openDatabaseMigratedBefore(t, mysqlMariadbIncludeTablesMigrationName)
			workspaceID := insertWorkspace(t, db)
			mysqlDatabaseID := insertMysqlFamilyDatabase(t, db, workspaceID, "MYSQL")
			mariadbDatabaseID := insertMysqlFamilyDatabase(t, db, workspaceID, "MARIADB")

			applyAllMigrations(t, db, mysqlMariadbIncludeTablesMigrationName)

			for _, migratedRow := range []struct {
				tableName  string
				databaseID uuid.UUID
			}{
				{tableName: "databases_mysql", databaseID: mysqlDatabaseID},
				{tableName: "databases_mariadb", databaseID: mariadbDatabaseID},
			} {
				assert.Empty(t, listStrings(t, db,
					"SELECT unnest(include_tables) FROM "+migratedRow.tableName+" WHERE database_id = ?",
					migratedRow.databaseID), migratedRow.tableName)
				assert.Equal(t, []string{"audit_log"}, listStrings(t, db,
					"SELECT unnest(exclude_tables) FROM "+migratedRow.tableName+" WHERE database_id = ?",
					migratedRow.databaseID), migratedRow.tableName)
			}
		})
}

// insertMysqlFamilyDatabase writes a MySQL or MariaDB database that excludes `audit_log`.
func insertMysqlFamilyDatabase(t *testing.T, db *gorm.DB, workspaceID uuid.UUID, databaseType string) uuid.UUID {
	t.Helper()

	settingsTableName := map[string]string{"MYSQL": "databases_mysql", "MARIADB": "databases_mariadb"}[databaseType]
	databaseID := uuid.New()
	execute(t, db, "INSERT INTO databases (id, name, type, workspace_id) VALUES (?, 'shop', ?, ?)",
		databaseID, databaseType, workspaceID)
	execute(t, db, `INSERT INTO `+settingsTableName+` (database_id, version, host, port, username, password,
		exclude_tables) VALUES (?, '8.0', 'db.example.com', 3306, 'backup', 'enc:p', '{audit_log}')`, databaseID)

	return databaseID
}
