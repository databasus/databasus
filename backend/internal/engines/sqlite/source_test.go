package sqlite_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"

	"databasus-backend/internal/engines/sqlite"
	"databasus-backend/internal/engines/sqlite/sqlitetest"
	"databasus-backend/internal/lib/sshclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

const testDatabasePath = "/srv/app.db"

func TestSqliteSource(t *testing.T) {
	t.Parallel()

	for _, distribution := range []containers.SqliteHostDistribution{containers.SqliteHostDebian, containers.SqliteHostAlpine} {
		t.Run(string(distribution), func(t *testing.T) {
			t.Parallel()
			host := containers.StartSqliteHost(t, containers.SqliteHostSpec{
				Distribution:       distribution,
				IsSqlite3Installed: false,
				ReportedPlatform:   "",
				IsOwnerHomeNoexec:  false,
			})
			builds := sqlitetest.BuildReaderBuilds(t, host)
			databaseContent := sqlitetest.CreateDatabaseContent(t, 100)
			host.PutFile(t, databaseContent, testDatabasePath, containers.SqliteHostOwner, 0o640)

			testSourceOnHost(t, host, builds, databaseContent)
		})
	}
}

func testSourceOnHost(t *testing.T, host containers.SqliteHost, builds sqlite.ReaderBuilds, databaseContent []byte) {
	t.Helper()

	t.Run("checks the database without sqlite3 on the server", func(t *testing.T) {
		t.Parallel()
		settings := newPasswordSettings(host, containers.SqliteHostOwner, testDatabasePath)

		_, sqlite3Status := host.RunAs(t, "root", "command -v sqlite3")
		require.NotZero(t, sqlite3Status, "the server must not have sqlite3")

		require.NoError(t, sqlite.NewSource(settings, builds).TestConnection(t.Context(), newTestLogger()))
	})

	t.Run("copies the database byte for byte and counts its size", func(t *testing.T) {
		t.Parallel()
		settings := newPasswordSettings(host, containers.SqliteHostOwner, testDatabasePath)
		var storedCopy bytes.Buffer

		rawSizeBytes, err := sqlite.NewSource(settings, builds).Copy(t.Context(), newTestLogger(), &storedCopy)

		require.NoError(t, err)
		assert.Equal(t, int64(len(databaseContent)), rawSizeBytes)
		assert.Equal(t, databaseContent, decodeCopy(t, storedCopy.Bytes()))
	})

	t.Run("checks the database with a private key", func(t *testing.T) {
		t.Parallel()
		settings := newPasswordSettings(host, containers.SqliteHostOwner, testDatabasePath)
		settings.SSH.AuthType = sshclient.AuthTypePrivateKey
		settings.SSH.Password = ""
		settings.SSH.PrivateKey = readBastionKey(t, "test_key")

		require.NoError(t, sqlite.NewSource(settings, builds).TestConnection(t.Context(), newTestLogger()))
	})

	t.Run("checks the database with a private key protected by a passphrase", func(t *testing.T) {
		t.Parallel()
		settings := newPasswordSettings(host, containers.SqliteHostOwner, testDatabasePath)
		settings.SSH.AuthType = sshclient.AuthTypePrivateKey
		settings.SSH.Password = ""
		settings.SSH.PrivateKey = readBastionKey(t, "test_key_passphrase")
		settings.SSH.PrivateKeyPassphrase = "testpassphrase"

		require.NoError(t, sqlite.NewSource(settings, builds).TestConnection(t.Context(), newTestLogger()))
	})

	t.Run("reports BAD_CREDENTIALS with a wrong password", func(t *testing.T) {
		t.Parallel()
		settings := newPasswordSettings(host, containers.SqliteHostOwner, testDatabasePath)
		settings.SSH.Password = "wrong-password"

		err := sqlite.NewSource(settings, builds).TestConnection(t.Context(), newTestLogger())

		assertConnectionFailure(t, err, sqlite.ConnectionFailureBadCredentials)
	})

	t.Run("reports FILE_NOT_FOUND with the path when the file is missing", func(t *testing.T) {
		t.Parallel()
		settings := newPasswordSettings(host, containers.SqliteHostOwner, "/srv/missing.db")

		err := sqlite.NewSource(settings, builds).TestConnection(t.Context(), newTestLogger())

		assertConnectionFailure(t, err, sqlite.ConnectionFailureFileNotFound)
		assert.Contains(t, err.Error(), "/srv/missing.db")
	})

	t.Run("reports FILE_NOT_READABLE with permission denied and the path without read permission", func(t *testing.T) {
		t.Parallel()
		settings := newPasswordSettings(host, containers.SqliteHostOutsider, testDatabasePath)

		err := sqlite.NewSource(settings, builds).TestConnection(t.Context(), newTestLogger())

		assertConnectionFailure(t, err, sqlite.ConnectionFailureFileNotReadable)
		assert.Contains(t, err.Error(), "cannot read "+testDatabasePath+": permission denied")
	})

	t.Run("reports NOT_SQLITE_DATABASE for a text file", func(t *testing.T) {
		t.Parallel()
		host.PutFile(t, []byte("not a database\n"), "/srv/notes.txt", containers.SqliteHostOwner, 0o640)
		settings := newPasswordSettings(host, containers.SqliteHostOwner, "/srv/notes.txt")

		err := sqlite.NewSource(settings, builds).TestConnection(t.Context(), newTestLogger())

		assertConnectionFailure(t, err, sqlite.ConnectionFailureNotSqliteDatabase)
	})

	t.Run("runs no command from a path that holds shell syntax", func(t *testing.T) {
		t.Parallel()
		settings := newPasswordSettings(host, containers.SqliteHostOwner, "/srv/app.db; touch /tmp/pwned")

		err := sqlite.NewSource(settings, builds).TestConnection(t.Context(), newTestLogger())

		assertConnectionFailure(t, err, sqlite.ConnectionFailureFileNotFound)
		_, pwnedStatus := host.RunAs(t, "root", "test -e /tmp/pwned")
		assert.NotZero(t, pwnedStatus, "a command from the path ran on the server")
	})

	t.Run("copies a database whose path holds spaces and quotes", func(t *testing.T) {
		t.Parallel()
		quotedPath := `/srv/it's "my" app.db`
		host.PutFile(t, databaseContent, quotedPath, containers.SqliteHostOwner, 0o640)
		settings := newPasswordSettings(host, containers.SqliteHostOwner, quotedPath)
		var storedCopy bytes.Buffer

		_, err := sqlite.NewSource(settings, builds).Copy(t.Context(), newTestLogger(), &storedCopy)

		require.NoError(t, err)
		assert.Equal(t, databaseContent, decodeCopy(t, storedCopy.Bytes()))
	})
}

// The scenarios check the home directory of one account for what an operation left behind, so they
// run one after another.
func TestSqliteSourceCleanup(t *testing.T) {
	t.Parallel()

	for _, distribution := range []containers.SqliteHostDistribution{containers.SqliteHostDebian, containers.SqliteHostAlpine} {
		t.Run(string(distribution), func(t *testing.T) {
			t.Parallel()
			host := containers.StartSqliteHost(t, containers.SqliteHostSpec{
				Distribution:       distribution,
				IsSqlite3Installed: false,
				ReportedPlatform:   "",
				IsOwnerHomeNoexec:  false,
			})
			builds := sqlitetest.BuildReaderBuilds(t, host)
			databaseContent := sqlitetest.CreateDatabaseContent(t, 60000)
			host.PutFile(t, databaseContent, testDatabasePath, containers.SqliteHostOwner, 0o640)
			settings := newPasswordSettings(host, containers.SqliteHostGroupMember, testDatabasePath)

			testCleanupOnHost(t, host, builds, settings)
		})
	}
}

func testCleanupOnHost(t *testing.T, host containers.SqliteHost, builds sqlite.ReaderBuilds, settings sqlite.Settings) {
	t.Helper()

	t.Run("leaves nothing behind after a check and a copy", func(t *testing.T) {
		require.NoError(t, sqlite.NewSource(settings, builds).TestConnection(t.Context(), newTestLogger()))
		_, err := sqlite.NewSource(settings, builds).Copy(t.Context(), newTestLogger(), io.Discard)
		require.NoError(t, err)

		assertNothingLeftBehind(t, host)
	})

	t.Run("leaves nothing behind after a copy is cancelled", func(t *testing.T) {
		copyCtx, cancelCopy := context.WithCancel(t.Context())
		blockedOutput := newBlockingWriter(copyCtx)
		copyErr := make(chan error, 1)

		go func() {
			_, err := sqlite.NewSource(settings, builds).Copy(copyCtx, newTestLogger(), blockedOutput)
			copyErr <- err
		}()

		<-blockedOutput.hasWritten
		cancelCopy()

		require.ErrorIs(t, <-copyErr, context.Canceled)
		waitForNothingLeftBehind(t, host)
	})

	t.Run("leaves nothing behind after the network goes silent during a copy", func(t *testing.T) {
		proxy, isStalled := containers.StartStallableProxy(t, host.Endpoint)
		stalledSettings := settings
		stalledSettings.SSH.Host = proxy.Host
		stalledSettings.SSH.Port = proxy.Port
		copyCtx, cancelCopy := context.WithCancel(t.Context())
		blockedOutput := newBlockingWriter(copyCtx)
		copyErr := make(chan error, 1)

		go func() {
			_, err := sqlite.NewSource(stalledSettings, builds).Copy(copyCtx, newTestLogger(), blockedOutput)
			copyErr <- err
		}()

		<-blockedOutput.hasWritten
		isStalled.Store(true)

		waitForNothingLeftBehind(t, host)

		cancelCopy()
		require.Error(t, <-copyErr)
	})

	t.Run("removes a directory a session left more than a day ago", func(t *testing.T) {
		staleDir := "/home/" + containers.SqliteHostGroupMember + "/.databasus-stale"
		freshDir := "/home/" + containers.SqliteHostGroupMember + "/.databasus-fresh"
		dayBeforeYesterday := time.Now().UTC().Add(-48 * time.Hour).Format("2006-01-02 15:04:05")
		host.RunAsRoot(t, "mkdir "+staleDir+" "+freshDir+
			" && touch -d '"+dayBeforeYesterday+"' "+staleDir+
			" && chown "+containers.SqliteHostGroupMember+" "+staleDir+" "+freshDir)

		require.NoError(t, sqlite.NewSource(settings, builds).TestConnection(t.Context(), newTestLogger()))

		homeEntries := host.ListHomeEntries(t, containers.SqliteHostGroupMember)
		assert.NotContains(t, homeEntries, ".databasus-stale")
		assert.Contains(t, homeEntries, ".databasus-fresh")
		host.RunAsRoot(t, "rmdir "+freshDir)
	})

	t.Run("fails with the name of a missing build and leaves nothing behind", func(t *testing.T) {
		emptyBuilds := sqlite.ReaderBuilds{Dir: t.TempDir()}

		err := sqlite.NewSource(settings, emptyBuilds).TestConnection(t.Context(), newTestLogger())

		require.ErrorIs(t, err, sqlite.ErrReaderBuildMissing)
		assert.Contains(t, err.Error(), sqlite.GetReaderBuildFileName(getTestArchitecture()))
		waitForNothingLeftBehind(t, host)
	})

	t.Run("finds a readable file without delivering anything to the server", func(t *testing.T) {
		homeEntriesBefore := host.ListHomeEntries(t, containers.SqliteHostGroupMember)

		require.NoError(t, sqlite.NewSource(settings, builds).CheckFileReachable(t.Context(), newTestLogger()))

		assert.Equal(t, homeEntriesBefore, host.ListHomeEntries(t, containers.SqliteHostGroupMember))
	})

	t.Run("finds no file after it is removed", func(t *testing.T) {
		removedPath := "/srv/removed.db"
		host.PutFile(t, []byte("content"), removedPath, containers.SqliteHostOwner, 0o640)
		host.RunAsRoot(t, "rm "+removedPath)
		removedSettings := settings
		removedSettings.FilePath = removedPath

		err := sqlite.NewSource(removedSettings, builds).CheckFileReachable(t.Context(), newTestLogger())

		require.ErrorIs(t, err, sqlite.ErrFileNotReachable)
	})
}

func TestSqliteSourceRefusal(t *testing.T) {
	t.Parallel()

	t.Run("reports HOST_PLATFORM_UNSUPPORTED when the server is not Linux", func(t *testing.T) {
		t.Parallel()
		host := containers.StartSqliteHost(t, containers.SqliteHostSpec{
			Distribution:       containers.SqliteHostDebian,
			IsSqlite3Installed: false,
			ReportedPlatform:   "FreeBSD amd64",
			IsOwnerHomeNoexec:  false,
		})
		builds := sqlitetest.BuildReaderBuilds(t, host)
		settings := newPasswordSettings(host, containers.SqliteHostOwner, testDatabasePath)

		err := sqlite.NewSource(settings, builds).TestConnection(t.Context(), newTestLogger())

		assertConnectionFailure(t, err, sqlite.ConnectionFailureHostPlatformUnsupported)
		assert.Contains(t, err.Error(), "FreeBSD amd64")
		assert.NoError(t, findLeftovers(t, host, containers.SqliteHostOwner))
	})

	t.Run("reports READER_NOT_STARTED when the home directory is mounted noexec", func(t *testing.T) {
		t.Parallel()
		host := containers.StartSqliteHost(t, containers.SqliteHostSpec{
			Distribution:       containers.SqliteHostDebian,
			IsSqlite3Installed: false,
			ReportedPlatform:   "",
			IsOwnerHomeNoexec:  true,
		})
		builds := sqlitetest.BuildReaderBuilds(t, host)
		host.PutFile(t, sqlitetest.CreateDatabaseContent(t, 10), testDatabasePath, containers.SqliteHostOwner, 0o640)
		settings := newPasswordSettings(host, containers.SqliteHostOwner, testDatabasePath)

		err := sqlite.NewSource(settings, builds).TestConnection(t.Context(), newTestLogger())

		assertConnectionFailure(t, err, sqlite.ConnectionFailureReaderNotStarted)
		assert.NoError(t, findLeftovers(t, host, containers.SqliteHostOwner))
	})

	t.Run("reports CONNECTION_FAILED when nothing listens on the port", func(t *testing.T) {
		t.Parallel()
		settings := sqlite.Settings{
			SSH: sshclient.Settings{
				Host:                 "127.0.0.1",
				Port:                 getClosedPort(t),
				Username:             containers.SqliteHostOwner,
				AuthType:             sshclient.AuthTypePassword,
				Password:             containers.SqliteHostPassword,
				PrivateKey:           "",
				PrivateKeyPassphrase: "",
			},
			FilePath: testDatabasePath,
		}

		err := sqlite.NewSource(settings, sqlite.ReaderBuilds{Dir: t.TempDir()}).
			TestConnection(t.Context(), newTestLogger())

		assertConnectionFailure(t, err, sqlite.ConnectionFailureConnectionFailed)
	})
}

func assertConnectionFailure(t *testing.T, err error, expectedFailure sqlite.ConnectionFailure) {
	t.Helper()

	connectionErr, isConnectionError := errors.AsType[*sqlite.ConnectionError](err)
	require.True(t, isConnectionError, "the error is not a classified connection error: %v", err)
	assert.Equal(t, expectedFailure, connectionErr.Failure, "error: %v", err)
}

func assertNothingLeftBehind(t *testing.T, host containers.SqliteHost) {
	t.Helper()

	assert.NoError(t, findLeftovers(t, host, containers.SqliteHostGroupMember))
}

// waitForNothingLeftBehind waits for the server to notice an ended session: the reader exits on the
// end of its stdin, and the shell then removes its directory.
func waitForNothingLeftBehind(t *testing.T, host containers.SqliteHost) {
	t.Helper()

	testwait.Until(t, "the server removes the reader and its directory", func(context.Context) error {
		return findLeftovers(t, host, containers.SqliteHostGroupMember)
	})
}

// findLeftovers looks for a directory of the reader in the user's home and for a running reader.
func findLeftovers(t *testing.T, host containers.SqliteHost, user string) error {
	t.Helper()

	var leftovers []string

	for _, homeEntry := range host.ListHomeEntries(t, user) {
		if strings.HasPrefix(homeEntry, ".databasus-") {
			leftovers = append(leftovers, homeEntry)
		}
	}

	leftovers = append(leftovers, host.GetReaderProcesses(t)...)

	if len(leftovers) > 0 {
		return errors.New("left behind: " + strings.Join(leftovers, ", "))
	}

	return nil
}

func getTestArchitecture() sqlite.Architecture {
	return sqlite.Architecture(runtime.GOARCH)
}

func newPasswordSettings(host containers.SqliteHost, user, filePath string) sqlite.Settings {
	return sqlite.Settings{
		SSH: sshclient.Settings{
			Host:                 host.Endpoint.Host,
			Port:                 host.Endpoint.Port,
			Username:             user,
			AuthType:             sshclient.AuthTypePassword,
			Password:             containers.SqliteHostPassword,
			PrivateKey:           "",
			PrivateKeyPassphrase: "",
		},
		FilePath: filePath,
	}
}

func readBastionKey(t *testing.T, keyFileName string) string {
	t.Helper()

	key, err := os.ReadFile(filepath.Join(containers.GetSSHBastionTestdataDir(t), keyFileName))
	require.NoError(t, err)

	return string(key)
}

func decodeCopy(t *testing.T, storedCopy []byte) []byte {
	t.Helper()

	decoder, err := zstd.NewReader(bytes.NewReader(storedCopy))
	require.NoError(t, err)
	defer decoder.Close()

	decodedCopy, err := io.ReadAll(decoder)
	require.NoError(t, err)

	return decodedCopy
}

func getClosedPort(t *testing.T) int {
	t.Helper()

	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	_, port, err := net.SplitHostPort(listener.Addr().String())
	require.NoError(t, err)
	require.NoError(t, listener.Close())

	closedPort, err := strconv.Atoi(port)
	require.NoError(t, err)

	return closedPort
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// blockingWriter stands for a storage that stopped taking data: its first write blocks until the
// operation ends.
type blockingWriter struct {
	ctx        context.Context
	hasWritten chan struct{}
	once       sync.Once
}

func newBlockingWriter(ctx context.Context) *blockingWriter {
	return &blockingWriter{ctx: ctx, hasWritten: make(chan struct{}), once: sync.Once{}}
}

func (w *blockingWriter) Write([]byte) (int, error) {
	w.once.Do(func() { close(w.hasWritten) })
	<-w.ctx.Done()

	return 0, w.ctx.Err()
}
