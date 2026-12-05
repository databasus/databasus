package files_test

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/files"
	"databasus-backend/internal/lib/sftpsession"
	"databasus-backend/internal/lib/sshclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

func TestTestConnection(t *testing.T) {
	t.Parallel()

	t.Run("passes when the user signs in with a password, a key or a key with a passphrase", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, "mkdir -p /srv/app && printf 'a' > /srv/app/a")
		passwordSettings := ownerSettings(host, []string{"/srv/app"}, nil)
		keySettings := withKey(t, passwordSettings, "test_key", "")
		protectedKeySettings := withKey(t, passwordSettings, "test_key_passphrase", "testpassphrase")

		for _, settings := range []files.Settings{passwordSettings, keySettings, protectedKeySettings} {
			require.NoError(t, testConnection(t, settings))
		}
	})

	t.Run("reports BAD_CREDENTIALS when the password is wrong", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		settings := ownerSettings(host, []string{"/srv"}, nil)
		settings.SSH.Password = "wrong-password"

		requireConnectionFailure(t, testConnection(t, settings), files.ConnectionFailureBadCredentials)
	})

	t.Run("reports SFTP_UNAVAILABLE when the server has no sftp subsystem", func(t *testing.T) {
		t.Parallel()
		host := containers.StartSqliteHostWithoutSftp(t)

		requireConnectionFailure(t, testConnection(t, ownerSettings(host, []string{"/srv"}, nil)),
			files.ConnectionFailureSftpUnavailable)
	})

	t.Run("reports FILE_NOT_FOUND naming the path when one listed path is missing", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, "mkdir -p /etc/nginx")

		err := testConnection(t, ownerSettings(host, []string{"/etc/nginx", "/srv/missing"}, nil))

		requireConnectionFailure(t, err, files.ConnectionFailureFileNotFound)
		assert.Contains(t, err.Error(), "/srv/missing")
	})

	t.Run("reports FILE_NOT_READABLE naming the path when the user cannot list a directory", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, "mkdir -p /srv/app && chown owner:app /srv/app && chmod 750 /srv/app")
		settings := ownerSettings(host, []string{"/srv/app"}, nil)
		settings.SSH.Username = containers.SqliteHostOutsider

		err := testConnection(t, settings)

		requireConnectionFailure(t, err, files.ConnectionFailureFileNotReadable)
		assert.Contains(t, err.Error(), "/srv/app")
	})

	t.Run("reports FILE_NOT_READABLE without waiting when the listed path is a fifo", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, "mkdir -p /srv/app && mkfifo /srv/app/pipe")

		err := testConnection(t, ownerSettings(host, []string{"/srv/app/pipe"}, nil))

		requireConnectionFailure(t, err, files.ConnectionFailureFileNotReadable)
		assert.Contains(t, err.Error(), "/srv/app/pipe")
	})

	t.Run("passes when a file deep inside the directory is unreadable", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(
			t,
			"mkdir -p /srv/app/a/b/c && printf 's' > /srv/app/a/b/c/secret && chmod 600 /srv/app/a/b/c/secret",
		)

		require.NoError(t, testConnection(t, ownerSettings(host, []string{"/srv/app"}, nil)))
	})

	t.Run("reports FILE_NOT_FOUND and runs nothing when a path holds a shell command", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, "mkdir -p /srv/app")

		err := testConnection(t, ownerSettings(host, []string{"/srv/app; touch /tmp/pwned"}, nil))

		requireConnectionFailure(t, err, files.ConnectionFailureFileNotFound)
		_, exitCode := host.RunAs(t, "root", "test -e /tmp/pwned")
		assert.NotZero(t, exitCode, "the path ran a command on the server")
	})

	t.Run("tests and archives the directory when its path holds spaces and quotes", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, `mkdir -p "/srv/my app/'data'" && printf 'q' > "/srv/my app/'data'/file.txt"`)
		settings := ownerSettings(host, []string{"/srv/my app/'data'"}, nil)

		require.NoError(t, testConnection(t, settings))
		assert.Contains(t, readArchive(t, archiveOrFail(t, settings)), "srv/my app/'data'/file.txt")
	})
}

func TestCheckPathsExist(t *testing.T) {
	t.Parallel()

	t.Run("passes when every path exists and fails after a directory is deleted", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, "mkdir -p /srv/app /srv/uploads && printf 'c' > /srv/config.yml")
		settings := ownerSettings(host, []string{"/srv/app", "/srv/uploads", "/srv/config.yml"}, nil)

		require.NoError(t, checkPathsExist(t, settings))

		host.RunAsRoot(t, "rm -r /srv/uploads")

		err := checkPathsExist(t, settings)
		requireConnectionFailure(t, err, files.ConnectionFailureFileNotFound)
		assert.Contains(t, err.Error(), "/srv/uploads")
	})
}

func TestArchiveInterruption(t *testing.T) {
	t.Parallel()

	t.Run("returns the cancellation at once when the context ends during a backup", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.PutFile(t, randomBytes(t, 8<<20), "/srv/app/big.bin", containers.SqliteHostOwner, 0o644)
		proxy := containers.StartPausingProxy(t, host.Endpoint, 1<<20)
		settings := ownerSettings(host, []string{"/srv/app"}, nil)
		settings.SSH.Host, settings.SSH.Port = proxy.Endpoint.Host, proxy.Endpoint.Port
		archiveCtx, cancelArchive := context.WithCancel(t.Context())
		archiveErr := make(chan error, 1)

		go func() {
			_, err := files.NewSource(settings).Archive(archiveCtx, slog.New(slog.DiscardHandler), &bytes.Buffer{})
			archiveErr <- err
		}()

		waitUntilPaused(t, proxy)
		cancelArchive()

		require.ErrorIs(t, receiveWithin(t, archiveErr), context.Canceled)
	})

	t.Run("fails naming the lost connection when the server goes away during a backup", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.PutFile(t, randomBytes(t, 8<<20), "/srv/app/big.bin", containers.SqliteHostOwner, 0o644)
		stopTimeout := time.Duration(0)
		output := &thresholdWriter{threshold: 1 << 20, onThreshold: func() {
			require.NoError(t, host.Container.Stop(context.WithoutCancel(t.Context()), &stopTimeout))
		}}

		_, err := archiveTo(t, ownerSettings(host, []string{"/srv/app"}, nil), output)

		require.ErrorIs(t, err, sftpsession.ErrConnectionLost)
		assert.Contains(t, err.Error(), "connection was lost")
	})
}

func TestReadOnlyAccess(t *testing.T) {
	t.Parallel()

	t.Run("leaves the server unchanged after a test, a backup, a scan and a healthcheck", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, `set -e
			mkdir -p /srv/app/data /srv/app/empty
			printf 'a' > /srv/app/data/a && printf 'b' > /srv/app/b
			ln -s data/a /srv/app/link
			chown -R owner:app /srv/app`)
		settings := ownerSettings(host, []string{"/srv/app"}, []string{"*.log"})
		snapshotBefore := snapshotServer(t, host)

		require.NoError(t, testConnection(t, settings))
		archiveOrFail(t, settings)
		require.NoError(t, files.NewScan(settings).Run(t.Context(), slog.New(slog.DiscardHandler)))
		require.NoError(t, checkPathsExist(t, settings))

		assert.Equal(t, snapshotBefore, snapshotServer(t, host))
	})
}

// snapshotServer describes the owner's home and the listed tree with names, content, modes and
// modification times, and lists every directory the owner may write to with its entries.
func snapshotServer(t *testing.T, host containers.SqliteHost) string {
	t.Helper()

	writableDirectories, exitCode := host.RunAs(t, containers.SqliteHostOwner,
		"find / -xdev -type d -writable 2>/dev/null | grep -v '^/proc' | sort")
	require.NotEmpty(t, writableDirectories, "exit code %d", exitCode)

	var snapshot strings.Builder

	snapshot.WriteString(host.RunAsRoot(t, "find /home/owner /srv/app -printf '%p|%y|%m|%T@|%s|%l\\n' | sort"))
	snapshot.WriteString(host.RunAsRoot(t, "find /home/owner /srv/app -type f -exec md5sum {} + | sort"))

	for directory := range strings.FieldsSeq(writableDirectories) {
		snapshot.WriteString(directory + ": ")
		snapshot.WriteString(host.RunAsRoot(t, "ls -A "+containers.QuoteShellWord(directory)))
	}

	return snapshot.String()
}

func testConnection(t *testing.T, settings files.Settings) error {
	t.Helper()

	return files.NewSource(settings).TestConnection(t.Context(), slog.New(slog.DiscardHandler))
}

func checkPathsExist(t *testing.T, settings files.Settings) error {
	t.Helper()

	return files.NewSource(settings).CheckPathsExist(t.Context(), slog.New(slog.DiscardHandler))
}

func requireConnectionFailure(t *testing.T, err error, expectedFailure files.ConnectionFailure) {
	t.Helper()

	var connectionErr *files.ConnectionError
	require.ErrorAs(t, err, &connectionErr)
	assert.Equal(t, expectedFailure, connectionErr.Failure)
}

func withKey(t *testing.T, settings files.Settings, keyFileName, passphrase string) files.Settings {
	t.Helper()

	key, err := os.ReadFile(filepath.Join(containers.GetSSHBastionTestdataDir(t), keyFileName))
	require.NoError(t, err)

	settings.SSH.AuthType = sshclient.AuthTypePrivateKey
	settings.SSH.Password = ""
	settings.SSH.PrivateKey = string(key)
	settings.SSH.PrivateKeyPassphrase = passphrase

	return settings
}

func waitUntilPaused(t *testing.T, proxy containers.PausingProxy) {
	t.Helper()

	testwait.Until(t, "the proxy paused the transfer", func(context.Context) error {
		if !proxy.IsPaused() {
			return errNotYet
		}

		return nil
	})
}

func receiveWithin(t *testing.T, operationErrors <-chan error) error {
	t.Helper()

	var operationErr error

	testwait.Until(t, "the operation returned after it was stopped", func(context.Context) error {
		select {
		case err := <-operationErrors:
			operationErr = err

			return nil
		default:
			return errNotYet
		}
	})

	return operationErr
}
