package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite" // The driver of database/sql that opens the downloaded copies.

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	sqliteengine "databasus-backend/internal/engines/sqlite"
	"databasus-backend/internal/engines/sqlite/sqlitetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

// largeDatabaseRows makes a database of about 40 MB of random bytes, far more than the SSH window and
// the socket buffers between the reader and Databasus hold, so a paused transfer keeps the reader
// inside its read transaction.
const (
	largeDatabaseRows  = 80000
	pauseAfterBytes    = 512 * 1024
	databaseFileMode   = 0o640
	sqliteFileTestData = "sqlite-3.7.17-schema-format-1.db"
	applicationDataDir = "/srv/data"
)

var errReaderStillRunning = errors.New("the reader still runs on the server")

// sqliteServer is an SSH server that holds SQLite databases, with the reader builds a team needs to
// back them up.
type sqliteServer struct {
	host   containers.SqliteHost
	builds sqliteengine.ReaderBuilds
}

func startSqliteServer(t *testing.T, spec containers.SqliteHostSpec) sqliteServer {
	t.Helper()

	host := containers.StartSqliteHost(t, spec)
	return sqliteServer{host: host, builds: sqlitetest.BuildReaderBuilds(t, host)}
}

// startDebianServerWithSqlite3 starts a server where the application's account writes its databases
// with sqlite3 in applicationDataDir, which it owns, so SQLite can create the journal files there.
func startDebianServerWithSqlite3(t *testing.T) sqliteServer {
	t.Helper()

	server := startSqliteServer(t, containers.SqliteHostSpec{
		Distribution:       containers.SqliteHostDebian,
		IsSqlite3Installed: true,
		ReportedPlatform:   "",
		IsOwnerHomeNoexec:  false,
	})
	server.host.RunAsRoot(t, "mkdir -p "+applicationDataDir+
		" && chown "+containers.SqliteHostOwner+":"+containers.SqliteHostGroup+" "+applicationDataDir)

	return server
}

func (s sqliteServer) newTeam(t *testing.T) enginetest.Team {
	t.Helper()

	return enginetest.NewTeam(t, apptest.WithSqliteReaderBuildsDir(s.builds.Dir))
}

func (s sqliteServer) newSettings(databasePath string) apiclient.SqliteSettings {
	return newSqliteSettings(s.host.Endpoint, databasePath)
}

func newSqliteSettings(sshEndpoint containers.Endpoint, databasePath string) apiclient.SqliteSettings {
	return apiclient.SqliteSettings{
		SshConnection: apiclient.SshConnectionSettings{
			Host:                 sshEndpoint.Host,
			Port:                 sshEndpoint.Port,
			Username:             containers.SqliteHostOwner,
			AuthType:             apiclient.SshAuthTypePASSWORD,
			Password:             new(containers.SqliteHostPassword),
			PrivateKey:           nil,
			PrivateKeyPassphrase: nil,
		},
		FilePath: databasePath,
	}
}

func (s sqliteServer) putDatabase(t *testing.T, databasePath string, content []byte) {
	t.Helper()

	s.host.PutFile(t, content, databasePath, containers.SqliteHostOwner, databaseFileMode)
}

// putApplicationDatabase puts a database of largeDatabaseRows rows into applicationDataDir in the
// journal mode, with an empty table sequence the application writes during a backup.
func (s sqliteServer) putApplicationDatabase(t *testing.T, databaseName, journalMode string) string {
	t.Helper()

	databasePath := applicationDataDir + "/" + databaseName
	s.putDatabase(t, databasePath, sqlitetest.CreateDatabaseContent(t, largeDatabaseRows))
	s.requireSqlite(
		t,
		databasePath,
		"PRAGMA journal_mode = "+journalMode+"; CREATE TABLE sequence(n INTEGER PRIMARY KEY);",
	)

	return databasePath
}

// runSqlite runs statements through sqlite3 as the application's account, with a zero busy timeout, and
// returns the output and the exit code.
func (s sqliteServer) runSqlite(t *testing.T, databasePath, statements string) (string, int) {
	t.Helper()

	return s.host.RunAs(t, containers.SqliteHostOwner,
		"sqlite3 -cmd '.timeout 0' "+containers.QuoteShellWord(databasePath)+" "+containers.QuoteShellWord(statements))
}

func (s sqliteServer) requireSqlite(t *testing.T, databasePath, statements string) string {
	t.Helper()

	output, exitCode := s.runSqlite(t, databasePath, statements)
	require.Zero(t, exitCode, "sqlite3 failed: %s", output)

	return strings.TrimSpace(output)
}

func (s sqliteServer) isReaderRunning(t *testing.T) bool {
	t.Helper()

	return len(s.host.GetReaderProcesses(t)) > 0
}

func (s sqliteServer) waitUntilReaderExits(t *testing.T) {
	t.Helper()

	testwait.Until(t, "the reader exits on the server", func(context.Context) error {
		if s.isReaderRunning(t) {
			return errReaderStillRunning
		}

		return nil
	})
}

// openDownloadedDatabase writes the downloaded file and opens it, failing the test unless SQLite finds
// it intact.
func openDownloadedDatabase(t *testing.T, downloadedFile []byte) *sql.DB {
	t.Helper()

	copyPath := filepath.Join(t.TempDir(), "downloaded.db")
	require.NoError(t, os.WriteFile(copyPath, downloadedFile, 0o600))

	downloadedDatabase, err := sql.Open("sqlite", copyPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = downloadedDatabase.Close() })

	var integrity string
	require.NoError(t, downloadedDatabase.QueryRowContext(t.Context(), "PRAGMA integrity_check").Scan(&integrity))
	require.Equal(t, "ok", integrity)

	return downloadedDatabase
}

func queryInt(t *testing.T, database *sql.DB, query string) int {
	t.Helper()

	var value int
	require.NoError(t, database.QueryRowContext(t.Context(), query).Scan(&value))

	return value
}

func readTestDataFile(t *testing.T, fileName string) []byte {
	t.Helper()

	return readLocalFile(t, filepath.Join("..", "..", "..", "..", "engines", "sqlite", "reader", "testdata", fileName))
}

func readLocalFile(t *testing.T, path string) []byte {
	t.Helper()

	content, err := os.ReadFile(path)
	require.NoError(t, err)

	return content
}

func getFailMessage(backup apiclient.LogicalBackup) string {
	if backup.FailMessage == nil {
		return ""
	}

	return *backup.FailMessage
}
