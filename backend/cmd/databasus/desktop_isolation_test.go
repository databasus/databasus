package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/privatefiles"
	containers "databasus-backend/internal/lib/testcontainers"
)

func checkDesktopIsolation(t *testing.T) {
	t.Helper()
	t.Parallel()
	primary := newDesktopHost(t, false)
	secondary := newDesktopHost(t, true)
	primary.useProfileTelemetry()
	secondary.env = primary.env
	primary.install(t, "primary")
	secondary.install(t, "secondary")
	first := primary.registerAdmin(t)
	optOut := filepath.Join(primary.profile, ".env")
	require.NoError(t, os.WriteFile(optOut, []byte("IS_DISABLE_ANONYMOUS_TELEMETRY=true\n"), 0o600))
	second := secondary.registerAdmin(t)
	require.NotEqual(t, first.key, second.key)
	require.NotEqual(t, first.email, second.email)

	secondaryEnv := filepath.Join(secondary.profile, ".env")
	require.NoError(t, os.Mkdir(secondaryEnv, 0o700))
	secondary.checkConsole(t, second, first)
	require.NoError(t, os.Remove(secondaryEnv))
	require.Equal(t, first.key, readHostFile(t, first.keyPath))
	require.Equal(t, "IS_DISABLE_ANONYMOUS_TELEMETRY=true\n", string(readHostFile(t, optOut)))
	primary.checkConsole(t, first, second)
	primary.restartWithOptOut(t, first)
	require.Equal(t, second.key, readHostFile(t, second.keyPath))
	require.Equal(t, second.leftover, readHostFile(t, second.leftoverPath))

	require.NoError(t, os.Rename(optOut, secondaryEnv))
	secondary.restartWithOptOut(t, second)
	require.NoError(t, os.Mkdir(filepath.Dir(second.leftoverPath), 0o700))
	require.NoError(t, os.WriteFile(second.leftoverPath, second.leftover, 0o600))
	stop := primary.launch(t)
	require.Contains(t, stop(), "IS_DISABLE_ANONYMOUS_TELEMETRY=true")
	require.Equal(t, second.leftover, readHostFile(t, second.leftoverPath))

	temp := filepath.Join(primary.dataDirectory, "temp")
	require.NoError(t, os.Remove(temp))
	require.NoError(t, os.Symlink(filepath.Join(secondary.dataDirectory, "temp"), temp))
	_, err := privatefiles.NewTempDirectory(temp, "pgcreds_")
	require.ErrorIs(t, err, os.ErrPermission)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	journal := filepath.Join(secondary.dataDirectory, "instance-recovery", "journal.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(journal), 0o700))
	require.NoError(t, os.WriteFile(journal, []byte("unreadable journal sentinel"), 0o600))
	logPath := filepath.Join(secondary.dataDirectory, "databasus.log")
	logs := readHostFile(t, logPath)
	checkRefusal := func(diagnostic string) {
		t.Helper()
		for _, args := range [][]string{nil, {"--list-admins"}, {"--test-storage"}} {
			command := primary.commandContext(ctx, args...)

			if len(args) == 0 {
				attachLauncher(t, command)
			}

			output, err := command.CombinedOutput()
			require.Error(t, err)
			require.Contains(t, string(output), diagnostic)
			require.NotContains(t, string(output), "storage test passed")
			require.Equal(t, logs, readHostFile(t, logPath))
			require.Equal(t, "unreadable journal sentinel", string(readHostFile(t, journal)))
			require.Equal(t, second.key, readHostFile(t, second.keyPath))
			require.Equal(t, second.leftover, readHostFile(t, second.leftoverPath))
		}
	}
	checkRefusal("validate temporary directory")
	require.NoError(t, os.Rename(primary.dataDirectory, primary.dataDirectory+".original"))
	require.NoError(t, os.Symlink(secondary.dataDirectory, primary.dataDirectory))
	checkRefusal("validate Desktop data directory")
}

type profileState struct {
	email, keyPath, leftoverPath string
	key, leftover                []byte
}

func (h *desktopHost) registerAdmin(t *testing.T) profileState {
	t.Helper()
	stop := h.launch(t)
	_, email := h.signUp(t)
	logs := stop()
	require.Contains(t, logs, "IS_DISABLE_ANONYMOUS_TELEMETRY=true")
	require.Contains(t, logs, h.address)
	require.NoFileExists(t, filepath.Join(h.profile, ".env"))

	key := filepath.Join(h.dataDirectory, "secret.key")
	path := filepath.Join(h.dataDirectory, "temp", "crashed", "credential")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(email), 0o600))
	return profileState{email, key, path, readHostFile(t, key), []byte(email)}
}

func (h desktopHost) checkConsole(t *testing.T, selected, other profileState) {
	t.Helper()
	h.executable = binaryPath
	for _, flag := range []string{"--list-admins", "--test-storage"} {
		output, err := h.command(t, flag).CombinedOutput()
		require.NoError(t, err, string(output))
		require.NotContains(t, string(output), "anonymous telemetry disabled")
		if flag == "--list-admins" {
			require.Contains(t, string(output), selected.email)
			require.NotContains(t, string(output), other.email)
		}
		require.Equal(t, selected.leftover, readHostFile(t, selected.leftoverPath))
		require.Equal(t, other.leftover, readHostFile(t, other.leftoverPath))
	}
}

func (h *desktopHost) restartWithOptOut(t *testing.T, state profileState) {
	t.Helper()
	stop := h.launch(t)
	require.NoDirExists(t, filepath.Dir(state.leftoverPath))
	h.waitForSignIn(t, signInCredentials{email: state.email, password: targetRootPassword})
	require.NotContains(t, stop(), "IS_DISABLE_ANONYMOUS_TELEMETRY=true")
	require.Equal(t, state.key, readHostFile(t, state.keyPath))
}

func checkDesktopReaders(t *testing.T) {
	t.Helper()
	t.Parallel()

	host := newDesktopHost(t, true)
	host.install(t, "packaged")
	decoy := filepath.Join(host.workingDirectory, "sqlite-reader-binaries")
	require.NoError(t, os.MkdirAll(decoy, 0o700))
	for _, arch := range []string{"amd64", "arm64"} {
		path := filepath.Join(decoy, "databasus-sqlite-reader-linux-"+arch)
		require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\necho decoy >/tmp/desktop-reader\n"), 0o500))
	}
	stop := host.launch(t)
	team := host.createTeam(t)
	for _, arch := range []string{"amd64", "arm64"} {
		remote := containers.StartSqliteHost(t, containers.SqliteHostSpec{
			Distribution: containers.SqliteHostDebian, ReportedPlatform: "Linux " + arch,
		})
		settings := enginetest.NewDatabaseSettings(t, apiclient.SqliteSettings{
			FilePath: "/tmp/desktop.sqlite",
			SshConnection: apiclient.SshConnectionSettings{
				Host:     remote.Endpoint.Host,
				Port:     remote.Endpoint.Port,
				Username: containers.SqliteHostOwner,
				Password: new(containers.SqliteHostPassword),
				AuthType: apiclient.SshAuthTypePASSWORD,
			},
		})
		response, err := team.Owner.Client.TestDatabaseSettingsWithResponse(
			t.Context(),
			apiclient.DatabaseSettingsTarget{WorkspaceId: team.Workspace.Id, Settings: settings},
		)
		require.NoError(t, err)
		require.Equal(t, 200, response.StatusCode(), string(response.Body))
		require.Equal(t, fmt.Sprintf("packaged-%s\n", arch), string(remote.GetFile(t, "/tmp/desktop-reader")))
	}
	stop()
}
