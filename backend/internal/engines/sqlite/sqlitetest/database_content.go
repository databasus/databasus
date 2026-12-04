package sqlitetest

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite" // The driver of database/sql that writes the test database.
)

// CreateDatabaseContent writes a table items of rowCount rows of random bytes in rollback journal
// mode, so the file is the whole database and a copy must equal it byte for byte.
func CreateDatabaseContent(t *testing.T, rowCount int) []byte {
	t.Helper()

	databasePath := filepath.Join(t.TempDir(), "app.db")

	createdDatabase, err := sql.Open("sqlite", databasePath)
	require.NoError(t, err)

	_, err = createdDatabase.ExecContext(t.Context(), "CREATE TABLE items(id INTEGER PRIMARY KEY, padding BLOB)")
	require.NoError(t, err)

	_, err = createdDatabase.ExecContext(t.Context(),
		"WITH RECURSIVE sequence(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM sequence WHERE n < ?) "+
			"INSERT INTO items(padding) SELECT randomblob(500) FROM sequence", rowCount)
	require.NoError(t, err)
	require.NoError(t, createdDatabase.Close())

	content, err := os.ReadFile(databasePath)
	require.NoError(t, err)

	return content
}
