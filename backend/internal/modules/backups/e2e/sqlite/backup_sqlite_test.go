package sqlite

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/sqlite/sqlitetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

// The Debian server has GNU tools and the Alpine server has busybox; neither has sqlite3. Each
// distribution's scenarios share its server.
func TestBackupSqlite(t *testing.T) {
	t.Parallel()

	for _, distribution := range []containers.SqliteHostDistribution{
		containers.SqliteHostDebian,
		containers.SqliteHostAlpine,
	} {
		t.Run(string(distribution), func(t *testing.T) {
			t.Parallel()

			server := startSqliteServer(t, containers.SqliteHostSpec{
				Distribution:       distribution,
				IsSqlite3Installed: false,
				ReportedPlatform:   "",
				IsOwnerHomeNoexec:  false,
			})

			for _, storageEncryption := range []apiclient.BackupEncryption{
				apiclient.BackupEncryptionNONE,
				apiclient.BackupEncryptionENCRYPTED,
			} {
				t.Run("downloads the database file itself when storage is "+string(storageEncryption),
					func(t *testing.T) {
						databasePath := "/srv/plain-" + string(storageEncryption) + ".db"
						databaseContent := sqlitetest.CreateDatabaseContent(t, 1000)
						server.putDatabase(t, databasePath, databaseContent)
						tm := server.newTeam(t)

						backup := tm.BackUp(t, tm.CreateDatabase(t, server.newSettings(databasePath)).Id,
							storageEncryption)

						downloadedFile := tm.DownloadBackup(t, backup.Id)
						assert.Equal(t, databaseContent, downloadedFile)
						assert.Equal(t, 1000, queryInt(t, openDownloadedDatabase(t, downloadedFile),
							"SELECT count(*) FROM items"))
					})
			}

			t.Run("copies a database SQLite 3.7.17 wrote in schema format 1", func(t *testing.T) {
				const databasePath = "/srv/legacy.db"
				legacyContent := readTestDataFile(t, sqliteFileTestData)
				server.putDatabase(t, databasePath, legacyContent)
				tm := server.newTeam(t)

				backup := tm.BackUp(t, tm.CreateDatabase(t, server.newSettings(databasePath)).Id,
					apiclient.BackupEncryptionNONE)

				downloadedFile := tm.DownloadBackup(t, backup.Id)
				assert.Equal(t, legacyContent, downloadedFile)
				downloadedDatabase := openDownloadedDatabase(t, downloadedFile)
				assert.Equal(t, 100, queryInt(t, downloadedDatabase, "SELECT count(*) FROM items"))
			})

			t.Run("keeps user_version, application_id, the page size, rowids and the FTS5 index", func(t *testing.T) {
				const databasePath = "/srv/application.db"
				server.putDatabase(t, databasePath, createApplicationDatabase(t))
				tm := server.newTeam(t)

				backup := tm.BackUp(t, tm.CreateDatabase(t, server.newSettings(databasePath)).Id,
					apiclient.BackupEncryptionNONE)

				downloadedDatabase := openDownloadedDatabase(t, tm.DownloadBackup(t, backup.Id))
				assert.Equal(t, 42, queryInt(t, downloadedDatabase, "PRAGMA user_version"))
				assert.Equal(t, 1234, queryInt(t, downloadedDatabase, "PRAGMA application_id"))
				assert.Equal(t, 8192, queryInt(t, downloadedDatabase, "PRAGMA page_size"))
				assert.Equal(t, []int{2, 4, 5}, queryRowids(t, downloadedDatabase))
				assert.Equal(t, 2, queryInt(t, downloadedDatabase,
					"SELECT count(*) FROM documents WHERE documents MATCH 'backup'"))
			})
		})
	}
}

// createApplicationDatabase writes a database with what a rebuild from a dump would lose: the
// application's schema version and ID, a page size other than the default, rowids of a table without
// a primary key after deletions, and an FTS5 index.
func createApplicationDatabase(t *testing.T) []byte {
	t.Helper()

	databasePath := filepath.Join(t.TempDir(), "application.db")
	applicationDatabase, err := sql.Open("sqlite", databasePath)
	require.NoError(t, err)

	for _, statement := range []string{
		"PRAGMA page_size = 8192",
		"PRAGMA application_id = 1234",
		"PRAGMA user_version = 42",
		"CREATE TABLE notes(body TEXT)",
		"INSERT INTO notes(body) VALUES ('one'), ('two'), ('three'), ('four'), ('five')",
		"DELETE FROM notes WHERE body IN ('one', 'three')",
		"CREATE VIRTUAL TABLE documents USING fts5(body)",
		"INSERT INTO documents(body) VALUES ('nightly backup'), ('restore drill'), ('backup retention')",
	} {
		_, err = applicationDatabase.ExecContext(t.Context(), statement)
		require.NoError(t, err, statement)
	}

	require.NoError(t, applicationDatabase.Close())

	return readLocalFile(t, databasePath)
}

func queryRowids(t *testing.T, database *sql.DB) []int {
	t.Helper()

	rows, err := database.QueryContext(t.Context(), "SELECT rowid FROM notes ORDER BY rowid")
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()

	var rowids []int

	for rows.Next() {
		var rowid int
		require.NoError(t, rows.Scan(&rowid))
		rowids = append(rowids, rowid)
	}

	require.NoError(t, rows.Err())

	return rowids
}
