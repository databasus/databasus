package files_test

import (
	"archive/tar"
	"bytes"
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/files"
	"databasus-backend/internal/lib/sftpsession"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

const megabyte = 1 << 20

func TestScan(t *testing.T) {
	t.Parallel()

	t.Run("counts what a backup holds out of the total when a node_modules is excluded", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, `set -e
			mkdir -p /srv/app/node_modules
			for i in $(seq 1 10); do head -c 1048576 /dev/zero > /srv/app/file-$i; done
			for i in $(seq 1 90); do head -c 1048576 /dev/zero > /srv/app/node_modules/module-$i; done`)

		progress := runScan(t, ownerSettings(host, []string{"/srv/app"}, []string{"node_modules", ".svn"}))

		assert.Equal(t, files.EntrySums{Files: 10, Directories: 1, Bytes: 10 * megabyte}, progress.Included)
		assert.Equal(t, files.EntrySums{Files: 100, Directories: 2, Bytes: 100 * megabyte}, progress.Total)
		assert.Equal(t, []files.EntrySums{
			{Files: 90, Directories: 1, Bytes: 90 * megabyte},
			{Files: 0, Directories: 0, Bytes: 0},
		}, progress.ExcludedByPattern)
		assert.Empty(t, progress.CurrentDirectory)
	})

	t.Run("charges a directory to the first pattern when two patterns match it", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, "mkdir -p /srv/app/cache && head -c 5242880 /dev/zero > /srv/app/cache/blob")

		progress := runScan(t, ownerSettings(host, []string{"/srv/app"}, []string{"cache", "/srv/app/cache"}))

		assert.Equal(t, []files.EntrySums{
			{Files: 1, Directories: 1, Bytes: 5 * megabyte},
			{Files: 0, Directories: 0, Bytes: 0},
		}, progress.ExcludedByPattern)
	})

	t.Run("charges a file to the pattern of its directory when the directory is excluded", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, `set -e
			mkdir -p /srv/app/logs
			head -c 5242880 /dev/zero > /srv/app/logs/a.log
			head -c 1048576 /dev/zero > /srv/app/b.log`)

		progress := runScan(t, ownerSettings(host, []string{"/srv/app"}, []string{"*.log", "/srv/app/logs"}))

		assert.Equal(t, []files.EntrySums{
			{Files: 1, Directories: 0, Bytes: 1 * megabyte},
			{Files: 1, Directories: 1, Bytes: 5 * megabyte},
		}, progress.ExcludedByPattern)
	})

	t.Run("reports an unreadable file and a skipped socket when both are included", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, `set -e
			mkdir -p /srv/app/config
			printf 'k' > /srv/app/config/master.key && chmod 600 /srv/app/config/master.key
			mkfifo /srv/app/pipe`)
		host.MakeSocket(t, "/srv/app/app.sock", containers.SqliteHostOwner)

		progress := runScan(t, ownerSettings(host, []string{"/srv/app"}, nil))

		assert.Equal(t, int64(1), progress.UnreadableCount)
		assert.Equal(t, []string{"/srv/app/config/master.key"}, progress.FirstUnreadablePaths)
		assert.Equal(t, int64(1), progress.SkippedSockets)
		assert.Equal(t, int64(1), progress.SkippedFifos)
	})

	t.Run(
		"reports nothing unreadable when the unreadable entries are inside an excluded directory",
		func(t *testing.T) {
			t.Parallel()
			host := startFilesHost(t)
			host.RunAsRoot(t, `set -e
			mkdir -p /srv/app/node_modules/x /srv/app/node_modules/locked
			head -c 1048576 /dev/zero > /srv/app/node_modules/x/secret && chmod 600 /srv/app/node_modules/x/secret
			chmod 700 /srv/app/node_modules/locked`)

			progress := runScan(t, ownerSettings(host, []string{"/srv/app"}, []string{"node_modules"}))

			assert.Zero(t, progress.UnreadableCount)
			assert.Equal(
				t,
				files.EntrySums{Files: 1, Directories: 3, Bytes: 1 * megabyte},
				progress.ExcludedByPattern[0],
			)
		},
	)

	t.Run("fails naming the path when a listed path is missing", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, "mkdir -p /srv/app")

		err := files.NewScan(ownerSettings(host, []string{"/srv/app", "/srv/missing"}, nil)).
			Run(t.Context(), slog.New(slog.DiscardHandler))

		require.ErrorIs(t, err, files.ErrListedPathMissing)
		assert.Contains(t, err.Error(), "/srv/missing")
	})

	t.Run("fails naming the path without waiting when a listed path is a fifo", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, "mkdir -p /srv/app && mkfifo /srv/app/pipe")

		err := files.NewScan(ownerSettings(host, []string{"/srv/app/pipe"}, nil)).
			Run(t.Context(), slog.New(slog.DiscardHandler))

		require.ErrorIs(t, err, files.ErrListedPathSpecial)
		assert.Contains(t, err.Error(), "/srv/app/pipe")
	})

	t.Run("shows growing counters and the directory being read while the walk runs", func(t *testing.T) {
		t.Parallel()
		host := startLargeTreeHost(t)
		proxy := containers.StartPausingProxy(t, host.Endpoint, 256*1024)
		scan, scanErr, _ := startScanThrough(t, host, proxy)

		waitUntilPaused(t, proxy)
		pausedProgress := scan.GetProgress()
		proxy.Resume()

		require.NoError(t, receiveWithin(t, scanErr))
		finalProgress := scan.GetProgress()
		assert.NotEmpty(t, pausedProgress.CurrentDirectory)
		assert.Positive(t, pausedProgress.Total.Directories)
		assert.LessOrEqual(t, pausedProgress.Total.Files, finalProgress.Total.Files)
		assert.LessOrEqual(t, pausedProgress.Total.Directories, finalProgress.Total.Directories)
		assert.Equal(t, int64(10000), finalProgress.Total.Files)
	})

	t.Run("stops the walk and closes the session when the context is cancelled", func(t *testing.T) {
		t.Parallel()
		host := startLargeTreeHost(t)
		proxy := containers.StartPausingProxy(t, host.Endpoint, 256*1024)
		_, scanErr, cancelScan := startScanThrough(t, host, proxy)

		waitUntilPaused(t, proxy)
		cancelScan()

		require.ErrorIs(t, receiveWithin(t, scanErr), context.Canceled)
		proxy.Resume()
		testwait.Until(t, "the server ended the SFTP session", func(context.Context) error {
			if _, exitCode := host.RunAs(t, "root", "pgrep -u owner sshd"); exitCode == 0 {
				return errNotYet
			}

			return nil
		})
	})

	t.Run("fails naming the lost connection when the server goes away during the walk", func(t *testing.T) {
		t.Parallel()
		host := startLargeTreeHost(t)
		proxy := containers.StartPausingProxy(t, host.Endpoint, 256*1024)
		_, scanErr, _ := startScanThrough(t, host, proxy)

		waitUntilPaused(t, proxy)
		stopTimeout := time.Duration(0)
		require.NoError(t, host.Container.Stop(t.Context(), &stopTimeout))
		proxy.Resume()

		require.ErrorIs(t, receiveWithin(t, scanErr), sftpsession.ErrConnectionLost)
	})

	t.Run("agrees with the archive on what is included when both run on one tree", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, `set -e
			mkdir -p /srv/app/a/b /srv/app/node_modules/m /srv/app/empty
			printf '12345' > /srv/app/a/one && printf '123' > /srv/app/a/b/two
			printf 'xx' > /srv/app/debug.log && printf 'm' > /srv/app/node_modules/m/i.js
			ln -s a/one /srv/app/link
			mkfifo /srv/app/pipe`)
		settings := ownerSettings(host, []string{"/srv/app"}, []string{"node_modules", "*.log"})

		progress := runScan(t, settings)
		var archive bytes.Buffer
		archivedBytes, err := archiveTo(t, settings, &archive)
		require.NoError(t, err)

		var archivedFiles, archivedDirectories int64
		for _, entry := range readArchive(t, archive.Bytes()) {
			switch entry.header.Typeflag {
			case tar.TypeReg:
				archivedFiles++
			case tar.TypeDir:
				archivedDirectories++
			}
		}
		assert.Equal(t, files.EntrySums{Files: archivedFiles, Directories: archivedDirectories, Bytes: archivedBytes},
			progress.Included)
	})
}

func runScan(t *testing.T, settings files.Settings) files.ScanProgress {
	t.Helper()

	scan := files.NewScan(settings)
	require.NoError(t, scan.Run(t.Context(), slog.New(slog.DiscardHandler)))

	return scan.GetProgress()
}

// startLargeTreeHost holds 500 directories of 20 files each, so a walk takes many listings.
func startLargeTreeHost(t *testing.T) containers.SqliteHost {
	t.Helper()

	host := startFilesHost(t)
	host.RunAsRoot(t, `set -e
		for d in $(seq 1 500); do mkdir -p /srv/big/d$d && cd /srv/big/d$d && touch $(seq -f 'file-%g' 1 20); done`)

	return host
}

// startScanThrough runs a scan of /srv/big through the proxy and returns its result channel and a
// function that cancels it.
func startScanThrough(
	t *testing.T,
	host containers.SqliteHost,
	proxy containers.PausingProxy,
) (*files.Scan, <-chan error, context.CancelFunc) {
	t.Helper()

	settings := ownerSettings(host, []string{"/srv/big"}, nil)
	settings.SSH.Host, settings.SSH.Port = proxy.Endpoint.Host, proxy.Endpoint.Port
	scan := files.NewScan(settings)
	scanErr := make(chan error, 1)
	scanCtx, cancelScan := context.WithCancel(t.Context())
	t.Cleanup(cancelScan)

	go func() {
		scanErr <- scan.Run(scanCtx, slog.New(slog.DiscardHandler))
	}()

	return scan, scanErr, cancelScan
}
