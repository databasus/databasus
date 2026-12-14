package sqlite_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/sqlite"
	"databasus-backend/internal/engines/sqlite/sqlitetest"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

const (
	groupInheritingDataDir = "/srv/shared"
	privateDataDir         = "/srv/private"
	writerInsertedRows     = 50
	initialDatabaseRows    = 100
	expectedCopiedRows     = initialDatabaseRows + writerInsertedRows
	walFileSuffixOnHost    = "-wal"
	shmFileSuffixOnHost    = "-shm"
	writerReadySuffix      = ".ready"
	writerScriptSuffix     = ".sql"
	databaseModeOnHost     = 0o644
)

// SQLite creates -wal and -shm with the primary group of the application, so they share the group of
// the database only in a directory with the setgid bit.
func TestReaderPermissions(t *testing.T) {
	t.Parallel()

	host := containers.StartSqliteHost(t, containers.SqliteHostSpec{
		Distribution:       containers.SqliteHostDebian,
		IsSqlite3Installed: true,
		ReportedPlatform:   "",
		IsOwnerHomeNoexec:  false,
	})
	builds := sqlitetest.BuildReaderBuilds(t, host)
	createDataDir(t, host, groupInheritingDataDir, "2755")
	createDataDir(t, host, privateDataDir, "755")

	testCases := []struct {
		name            string
		user            string
		dataDir         string
		walMode         int64
		shmMode         int64
		expectedFailure sqlite.ConnectionFailure
		// unreadableSuffix names the file the error must name, when only one of them is unreadable.
		unreadableSuffix string
	}{
		{"copies as the owner", containers.SqliteHostOwner, privateDataDir, 0o640, 0o640, "", ""},
		{
			"copies as a group member with write access to -shm",
			containers.SqliteHostGroupMember, groupInheritingDataDir, 0o660, 0o660, "", "",
		},
		{
			"copies as a group member with read-only -wal and -shm",
			containers.SqliteHostGroupMember, groupInheritingDataDir, 0o640, 0o640, "", "",
		},
		{
			"reports WAL_SHM_NOT_ACCESSIBLE for a group member when -wal and -shm have the group of the application",
			containers.SqliteHostGroupMember,
			privateDataDir,
			0o640,
			0o640,
			sqlite.ConnectionFailureWalShmNotAccessible,
			"",
		},
		{
			"copies as an outsider with read-only -wal and -shm",
			containers.SqliteHostOutsider, privateDataDir, 0o644, 0o644, "", "",
		},
		{
			"reports WAL_SHM_NOT_ACCESSIBLE for an outsider without read access to -wal",
			containers.SqliteHostOutsider, privateDataDir, 0o640, 0o644, sqlite.ConnectionFailureWalShmNotAccessible,
			walFileSuffixOnHost,
		},
		{
			"reports WAL_SHM_NOT_ACCESSIBLE for an outsider without read access to -shm",
			containers.SqliteHostOutsider, privateDataDir, 0o644, 0o640, sqlite.ConnectionFailureWalShmNotAccessible,
			shmFileSuffixOnHost,
		},
	}

	for caseIndex, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			databasePath := testCase.dataDir + "/case-" + strconv.Itoa(caseIndex) + ".db"
			host.PutFile(t, sqlitetest.CreateDatabaseContent(t, initialDatabaseRows), databasePath,
				containers.SqliteHostOwner, databaseModeOnHost)
			startWalWriter(t, host, databasePath)
			host.RunAsRoot(t, "chmod "+strconv.FormatInt(testCase.walMode, 8)+" "+databasePath+walFileSuffixOnHost+
				" && chmod "+strconv.FormatInt(testCase.shmMode, 8)+" "+databasePath+shmFileSuffixOnHost)
			settings := newPasswordSettings(host, testCase.user, databasePath)
			var storedCopy bytes.Buffer

			_, err := sqlite.NewSource(settings, builds).Copy(t.Context(), newTestLogger(), &storedCopy)

			if testCase.expectedFailure != "" {
				assertConnectionFailure(t, err, testCase.expectedFailure)
				assert.Contains(t, err.Error(), databasePath+testCase.unreadableSuffix)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, expectedCopiedRows, countCopiedRows(t, decodeCopy(t, storedCopy.Bytes())))
		})
	}
}

// createDataDir makes a directory where only the owner creates files, as an application's data
// directory is.
func createDataDir(t *testing.T, host containers.SqliteHost, dataDir, mode string) {
	t.Helper()

	host.RunAsRoot(t, "mkdir -p "+dataDir+
		" && chown "+containers.SqliteHostOwner+":"+containers.SqliteHostGroup+" "+dataDir+
		" && chmod "+mode+" "+dataDir)
}

// startWalWriter keeps an application connection open in WAL mode with changes only in -wal, the
// way a running application holds its database.
func startWalWriter(t *testing.T, host containers.SqliteHost, databasePath string) {
	t.Helper()

	readyPath := databasePath + writerReadySuffix
	writerScript := "PRAGMA journal_mode=WAL;\n" +
		"PRAGMA wal_autocheckpoint=0;\n" +
		"WITH RECURSIVE sequence(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM sequence WHERE n < " +
		strconv.Itoa(writerInsertedRows) + ") INSERT INTO items(padding) SELECT randomblob(500) FROM sequence;\n" +
		".shell touch " + readyPath + "\n"

	scriptPath := databasePath + writerScriptSuffix
	host.PutFile(t, []byte(writerScript), scriptPath, containers.SqliteHostOwner, 0o644)
	host.RunAs(t, containers.SqliteHostOwner,
		`nohup sh -c "{ cat `+scriptPath+`; sleep 3600; } | sqlite3 `+databasePath+`" >/dev/null 2>&1 &`)

	testwait.Until(t, "the application holds the database in WAL mode", func(context.Context) error {
		if _, status := host.RunAs(t, "root", "test -e "+readyPath); status != 0 {
			return errors.New("the writer has not committed yet")
		}

		return nil
	})
}

func countCopiedRows(t *testing.T, copiedDatabase []byte) int {
	t.Helper()

	copyPath := filepath.Join(t.TempDir(), "copy.db")
	require.NoError(t, os.WriteFile(copyPath, copiedDatabase, 0o600))

	openedCopy, err := sql.Open("sqlite", copyPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = openedCopy.Close() })

	var integrity string
	require.NoError(t, openedCopy.QueryRowContext(t.Context(), "PRAGMA integrity_check").Scan(&integrity))
	require.Equal(t, "ok", integrity)

	var rowCount int
	require.NoError(t, openedCopy.QueryRowContext(t.Context(), "SELECT count(*) FROM items").Scan(&rowCount))

	return rowCount
}
