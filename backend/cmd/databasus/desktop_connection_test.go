package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testdb"
)

func checkDesktopConnection(t *testing.T) {
	t.Helper()
	t.Parallel()

	host := newDesktopHost(t, false)
	host.install(t, "unavailable")
	proxy := containers.StartPostgresProxy(t, containers.Endpoint{Host: "127.0.0.1", Port: host.postgresPort})
	host.postgresPort = proxy.Endpoint.Port
	host.writeSettings(t)
	fallback := fmt.Sprintf(
		"postgres://postgres:desktop-test-secret@127.0.0.1:%d/databasus?sslmode=disable",
		host.postgresPort,
	)
	host.env = append(host.env, "DATABASE_DSN="+fallback, "ENV_MODE=production")
	settingsPath := filepath.Join(host.profile, "desktop.json")
	settings := string(readHostFile(t, settingsPath))
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	access := watchDirectory(t, host.profile)
	for _, args := range [][]string{nil, {"--list-admins"}, {"--test-storage"}} {
		output, err := host.commandContext(ctx, append([]string{"--desktop-profile="}, args...)...).CombinedOutput()
		require.Error(t, err)
		require.Contains(t, string(output), "cannot determine Desktop profile directory")
		require.Empty(t, access())
	}

	require.NoError(t, os.Remove(settingsPath))
	output, err := host.commandContext(ctx).CombinedOutput()
	require.Error(t, err)
	require.Contains(t, string(output), "read desktop.json")
	require.NotContains(t, string(output), "http server listening")
	require.NoFileExists(t, settingsPath)
	require.NoDirExists(t, host.dataDirectory)
	require.Empty(t, proxy.GetEvents())
	require.Contains(t, access(), "desktop.json")
	requireNoMigrationRan(t, fallback, binaryRun{output: string(output)})
	require.NotEmpty(t, proxy.GetEvents())

	host.args = []string{"--desktop-profile", host.profile}
	fallback = testdb.OpenEmpty(t)
	host.env = append(host.env, "DATABASE_DSN="+fallback)
	refused := newConnectionObserver(t)
	require.NoError(t, refused.Close())

	for _, failure := range []struct {
		settings   string
		diagnostic string
	}{
		{strings.Replace(settings, "desktop-test-secret", "wrong-profile-password", 1), "password authentication failed"},
		{strings.Replace(settings, fmt.Sprint(host.postgresPort), fmt.Sprint(refused.port), 1), "connection refused"},
		{"{", "desktop.json"},
	} {
		require.NoError(t, os.WriteFile(settingsPath, []byte(failure.settings), 0o600))
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		command := host.commandContext(ctx)
		output, err := command.CombinedOutput()
		cancel()
		require.Error(t, err)
		require.Contains(t, string(output), failure.diagnostic)
		requireNoMigrationRan(t, fallback, binaryRun{output: string(output)})
		for _, log := range []string{string(output), string(readHostFile(t, filepath.Join(host.dataDirectory, "databasus.log")))} {
			require.NotContains(t, log, "wrong-profile-password")
			require.NotContains(t, log, "desktop-test-secret")
			require.NotContains(t, log, fallback)
		}
	}
}

// A snapshot taken after a command misses reads and short-lived credential directories.
func watchDirectory(t *testing.T, path string) func() string {
	t.Helper()
	fd, err := unix.InotifyInit1(unix.IN_NONBLOCK | unix.IN_CLOEXEC)
	require.NoError(t, err)
	t.Cleanup(func() { _ = unix.Close(fd) })
	_, err = unix.InotifyAddWatch(fd, path, unix.IN_OPEN|unix.IN_CREATE|unix.IN_MODIFY|unix.IN_DELETE)
	require.NoError(t, err)
	return func() string {
		t.Helper()
		var events [16384]byte
		n, err := unix.Read(fd, events[:])
		if err == unix.EAGAIN {
			return ""
		}
		require.NoError(t, err)
		return string(events[:n])
	}
}
