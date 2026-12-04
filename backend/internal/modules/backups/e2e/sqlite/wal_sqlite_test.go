package sqlite

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

const (
	walJournalMode      = "WAL"
	rollbackJournalMode = "DELETE"
	walOnlyRows         = 50
	// openingStatement reads the database, which opens it, as a running application has.
	openingStatement = "SELECT count(*) FROM sequence;"
)

var (
	errApplicationNotReady = errors.New("the application has not committed yet")
	errTransferNotPaused   = errors.New("the transfer has not reached the pause")
	errTooFewWrites        = errors.New("the application has written too few rows")
)

//nolint:tparallel // The scenarios share one server.
func TestBackupSqliteInWalMode(t *testing.T) {
	t.Parallel()

	server := startDebianServerWithSqlite3(t)

	t.Run("copies the transactions that are only in the -wal file", func(t *testing.T) {
		databasePath := server.putApplicationDatabase(t, "wal-only.db", walJournalMode)
		server.keepApplicationConnected(t, databasePath, "PRAGMA wal_autocheckpoint = 0;\n"+
			"WITH RECURSIVE numbers(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM numbers WHERE n < "+
			strconv.Itoa(walOnlyRows)+") INSERT INTO sequence(n) SELECT n FROM numbers;")
		tm := server.newTeam(t)

		backup := tm.BackUp(t, tm.CreateDatabase(t, server.newSettings(databasePath)).Id,
			apiclient.BackupEncryptionNONE)

		downloadedDatabase := openDownloadedDatabase(t, tm.DownloadBackup(t, backup.Id))
		assert.Equal(t, walOnlyRows, queryInt(t, downloadedDatabase, "SELECT count(*) FROM sequence"))
	})

	t.Run("copies a gapless prefix of the rows an application writes during the backup", func(t *testing.T) {
		databasePath := server.putApplicationDatabase(t, "busy.db", walJournalMode)
		server.keepApplicationConnected(t, databasePath, openingStatement)
		stopWriting := server.startSequenceWriter(t, databasePath)
		rowsBeforeBackup := server.waitForSequenceRows(t, databasePath, 20)
		tm := server.newTeam(t)

		backup := tm.BackUp(t, tm.CreateDatabase(t, server.newSettings(databasePath)).Id,
			apiclient.BackupEncryptionNONE)
		rowsAfterBackup := server.countSequenceRows(t, databasePath)
		stopWriting()

		downloadedDatabase := openDownloadedDatabase(t, tm.DownloadBackup(t, backup.Id))
		copiedRows := queryInt(t, downloadedDatabase, "SELECT count(*) FROM sequence")
		assert.Equal(t, copiedRows, queryInt(t, downloadedDatabase, "SELECT coalesce(max(n), 0) FROM sequence"))
		assert.GreaterOrEqual(t, copiedRows, rowsBeforeBackup)
		assert.LessOrEqual(t, copiedRows, rowsAfterBackup)
	})

	t.Run("lets the application commit with a zero busy timeout while the backup reads", func(t *testing.T) {
		databasePath := server.putApplicationDatabase(t, "concurrent.db", walJournalMode)
		server.keepApplicationConnected(t, databasePath, openingStatement)
		tm := server.newTeam(t)
		databaseID := tm.CreateDatabase(t, server.newSettings(databasePath)).Id
		proxy := routeThroughPausingProxy(t, tm, server, databaseID)
		tm.EnableBackups(t, databaseID, tm.StorageID, apiclient.BackupEncryptionNONE)
		startedBackup := tm.StartBackup(t, databaseID)
		waitUntilPaused(t, proxy)
		require.True(t, server.isReaderRunning(t))

		output, exitCode := server.runSqlite(t, databasePath,
			"BEGIN IMMEDIATE; INSERT INTO sequence(n) VALUES (1); COMMIT;")

		assert.Zero(t, exitCode, output)
		proxy.Resume()
		completedBackup := tm.WaitForBackupOutcome(t, startedBackup.Id)
		require.Equal(t, apiclient.LogicalBackupStatusCOMPLETED, completedBackup.Status,
			getFailMessage(completedBackup))
		downloadedDatabase := openDownloadedDatabase(t, tm.DownloadBackup(t, completedBackup.Id))
		assert.Zero(t, queryInt(t, downloadedDatabase, "SELECT count(*) FROM sequence"))
	})
}

// keepApplicationConnected runs statements in a sqlite3 session that stays open until the test ends,
// as a running application holds its database open, and waits until they ran. While it is open the
// database in WAL mode keeps its -wal file.
func (s sqliteServer) keepApplicationConnected(t *testing.T, databasePath, statements string) {
	t.Helper()

	readyPath := databasePath + ".ready"
	scriptPath := databasePath + ".sql"
	s.host.PutFile(
		t,
		[]byte(statements+"\n.shell touch "+readyPath+"\n"),
		scriptPath,
		containers.SqliteHostOwner,
		0o644,
	)
	s.host.RunAs(t, containers.SqliteHostOwner,
		`nohup sh -c "{ cat `+scriptPath+`; sleep 3600; } | sqlite3 `+databasePath+`" >/dev/null 2>&1 &`)

	testwait.Until(t, "the application holds its database open", func(context.Context) error {
		if _, exitCode := s.host.RunAs(t, "root", "test -e "+readyPath); exitCode != 0 {
			return errApplicationNotReady
		}

		return nil
	})
}

// startSequenceWriter inserts the numbers 1, 2, 3 and on into the table sequence, one transaction
// each, until the returned stop.
func (s sqliteServer) startSequenceWriter(t *testing.T, databasePath string) func() {
	t.Helper()

	stopPath := databasePath + ".stop"
	writerScript := "i=0; while [ ! -e " + stopPath + " ]; do i=$((i+1)); " +
		"sqlite3 -cmd '.timeout 10000' " + databasePath + " \"INSERT INTO sequence(n) VALUES ($i);\" || exit 1; done"
	scriptPath := databasePath + ".sh"
	s.host.PutFile(t, []byte(writerScript), scriptPath, containers.SqliteHostOwner, 0o755)
	s.host.RunAs(t, containers.SqliteHostOwner, "nohup sh "+scriptPath+" >/dev/null 2>&1 &")

	return func() { s.host.RunAsRoot(t, "touch "+stopPath) }
}

func (s sqliteServer) countSequenceRows(t *testing.T, databasePath string) int {
	t.Helper()

	output, exitCode := s.host.RunAs(t, containers.SqliteHostOwner,
		"sqlite3 -cmd '.timeout 10000' "+databasePath+" 'SELECT count(*) FROM sequence;'")
	require.Zero(t, exitCode, output)

	rowCount, err := strconv.Atoi(strings.TrimSpace(output))
	require.NoError(t, err, output)

	return rowCount
}

func (s sqliteServer) waitForSequenceRows(t *testing.T, databasePath string, minimumRows int) int {
	t.Helper()

	var rowCount int

	testwait.Until(t, "the application writes its first rows", func(context.Context) error {
		rowCount = s.countSequenceRows(t, databasePath)
		if rowCount < minimumRows {
			return errTooFewWrites
		}

		return nil
	})

	return rowCount
}

// routeThroughPausingProxy points the database at a proxy by SQL, because saving it through the API
// would test the connection through the proxy and spend its bytes before the pause.
func routeThroughPausingProxy(
	t *testing.T,
	tm enginetest.Team,
	server sqliteServer,
	databaseID uuid.UUID,
) containers.PausingProxy {
	t.Helper()

	proxy := containers.StartPausingProxy(t, server.host.Endpoint, pauseAfterBytes)
	tm.App.ExecuteSQL(t, "UPDATE databases_sqlite SET ssh_host = ?, ssh_port = ? WHERE database_id = ?",
		proxy.Endpoint.Host, proxy.Endpoint.Port, databaseID)

	return proxy
}

func waitUntilPaused(t *testing.T, proxy containers.PausingProxy) {
	t.Helper()

	testwait.Until(t, "the copy reaches the pause of the proxy", func(context.Context) error {
		if !proxy.IsPaused() {
			return errTransferNotPaused
		}

		return nil
	})
}
