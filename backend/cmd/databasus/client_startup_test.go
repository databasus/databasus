package main

import (
	"cmp"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/bundles"
	"databasus-backend/internal/engines/clienttools"
	"databasus-backend/internal/lib/toolstub"
)

type clientInstallation struct {
	checks    clientChecks
	root      string
	isDesktop bool
	beforeRun string
}

// Tests can replace or delete a wrapper without copying or modifying the shipped clients.
func installClients(t *testing.T, installation clientInstallation) {
	t.Helper()
	realRoot := getRealClientToolsRoot(t)
	var wrappers toolstub.Installation
	for _, bundle := range bundles.GetRequirements(installation.root, installation.isDesktop) {
		require.NoError(t, os.MkdirAll(bundle.BinDir, 0o700))
		relative, err := filepath.Rel(installation.root, bundle.BinDir)
		require.NoError(t, err)
		for _, command := range bundle.RequiredCommands {
			path := clienttools.GetExecutablePath(bundle.BinDir, command)
			client := clienttools.GetExecutablePath(filepath.Join(realRoot, relative), command)
			if runtime.GOOS == "windows" {
				spec := toolstub.Spec{
					Forward:        client,
					DesktopMarkers: installation.checks.markers,
					DesktopTemp:    installation.checks.tempDir,
				}

				if _, err := os.Stat(client); errors.Is(err, os.ErrNotExist) && bundle.Engine == "postgresql" {
					spec.Forward = ""
					spec.Output = fmt.Sprintf("%s (PostgreSQL) %s.0\n", command, bundle.ReleaseLine)
				}

				wrappers.Write(t, path, spec)
				continue
			}
			script := fmt.Sprintf(
				"#!/bin/sh\nset -eu\n%s\nexec '%s' \"$@\"\n",
				installation.beforeRun,
				strings.ReplaceAll(client, "'", "'\\''"),
			)
			require.NoError(t, toolstub.WriteExecutable(path, script))
			if installation.isDesktop {
				require.NoError(t, os.Chmod(path, 0o500))
			}
		}
	}
}

func checkStartupClients(t *testing.T) {
	t.Helper()
	t.Parallel()
	for _, mode := range []string{"Desktop", "Docker"} {
		t.Run("refuses broken clients with "+mode, func(t *testing.T) {
			t.Parallel()
			isDesktop := mode == "Desktop"
			host := newOperatorHost(t)
			root := host.getClientToolsRoot(t)
			executable := filepath.Join(filepath.Dir(host.workingDirectory), "databasus")
			require.NoError(t, os.Link(binaryPath, executable))
			installClients(t, clientInstallation{root: root, isDesktop: isDesktop})

			replacement := t.TempDir()
			mark := filepath.Join(replacement, "invoked")
			require.NoError(
				t,
				toolstub.WriteExecutable(
					filepath.Join(replacement, "pg_restore"),
					"#!/bin/sh\ntouch '"+mark+"'\necho 'pg_restore (PostgreSQL) 17.1'\n",
				),
			)
			control := exec.CommandContext(t.Context(), "sh", "-c", "pg_restore --version")
			control.Env = append(control.Environ(), "PATH="+replacement+":/usr/bin")
			require.NoError(t, control.Run())
			require.NoError(t, os.Remove(mark))
			for _, failure := range []struct{ path, script, diagnostic, version string }{
				{"postgresql/postgresql-17/bin/pg_restore", "", "not found", "17"},
				{"postgresql/postgresql-17/bin/pg_restore", "exit 1", "cannot run", "17"},
				{"postgresql/postgresql-17/bin/pg_restore", "echo 'pg_restore (PostgreSQL) 16.1'", "16.1", "17"},
				{"mysql/mysql-5.7/bin/mysqldump", "", "not found", "5.7"},
				{"mysql/mysql-8.0/bin/mysql", "exit 1", "cannot run", "8.0"},
				{"mariadb/mariadb-10.6/bin/mariadb-dump", "echo '11.4.3-MariaDB'", "11.4.3", "10.6"},
				{"mongodb/bin/mongorestore", "", "not found", ""},
				{"mongodb/bin/mongodump", "exit 1", "cannot run", ""},
				{"postgresql/postgresql-17/bin/pg_receivewal", "", "not found", "17"},
				{"", "", "client tools could not be found", ""},
			} {
				if isDesktop && strings.HasSuffix(failure.path, "pg_receivewal") ||
					runtime.GOARCH == "arm64" && strings.Contains(failure.path, "mysql-5.7") {
					continue
				}
				path := filepath.Join(root, failure.path)
				require.NoError(t, os.Rename(path, path+".absent"))
				if failure.script != "" {
					require.NoError(t, toolstub.WriteExecutable(path, "#!/bin/sh\n"+failure.script+"\n"))
				}
				observer := newConnectionObserver(t)
				command := exec.CommandContext(t.Context(), executable)
				var status strings.Builder
				command.Stderr = &status
				command.Dir = host.workingDirectory
				command.Env = []string{"PATH=" + replacement + ":/usr/bin", "IS_DISABLE_ANONYMOUS_TELEMETRY=true"}

				if isDesktop {
					writeDesktopSettings(t, filepath.Dir(executable), observer.port, 4105)
					command.Args = append(command.Args, "--desktop-profile", filepath.Dir(executable))
					attachLauncher(t, command)
				} else {
					command.Env = append(
						command.Env,
						"DATABASUS_INSTALLATION=docker",
						"ENV_MODE=production",
						fmt.Sprintf("DATABASE_DSN=postgres://postgres@127.0.0.1:%d/databasus", observer.port),
					)
				}

				output, err := command.Output()
				require.Error(t, err)

				require.Contains(t, string(output), failure.diagnostic)

				if isDesktop && failure.path != "" {
					engine, _, _ := strings.Cut(failure.path, "/")
					tool := engine + " " + cmp.Or(failure.version, "tools") + " " + filepath.Base(path)

					require.Equal(t, "desktop: clients "+tool+"\n", status.String())
				}

				if failure.version != "" {
					require.Contains(t, string(output), "version="+failure.version)
				}
				if failure.path != "" {
					require.Contains(t, string(output), filepath.Base(path))
				}
				require.NotContains(t, string(output), "running database migrations")
				require.NoFileExists(t, mark)
				observer.requireNoConnections(t)
				require.NoError(t, observer.Close())
				require.NoError(t, os.Rename(path+".absent", path))
			}
		})
	}
}

type connectionObserver struct {
	*net.TCPListener
	port int
}

func (o connectionObserver) requireNoConnections(t *testing.T) {
	t.Helper()
	require.NoError(t, o.SetDeadline(time.Now().Add(20*time.Millisecond)))
	connection, err := o.Accept()
	if err == nil {
		_ = connection.Close()
		t.Fatalf("unexpected connection to %s", o.Addr())
	}
	require.ErrorIs(t, err, os.ErrDeadlineExceeded)
}

func newConnectionObserver(t *testing.T) connectionObserver {
	t.Helper()
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	var dialer net.Dialer
	probe, err := dialer.DialContext(t.Context(), "tcp", listener.Addr().String())
	require.NoError(t, err)
	connection, err := listener.Accept()
	require.NoError(t, err)
	require.NoError(t, connection.Close())
	require.NoError(t, probe.Close())
	address, ok := listener.Addr().(*net.TCPAddr)
	require.True(t, ok)
	return connectionObserver{listener, address.Port}
}

func writeDesktopSettings(t *testing.T, profile string, postgresPort, backendPort int) {
	t.Helper()
	require.NoError(t, os.MkdirAll(profile, 0o700))
	settings := fmt.Sprintf(
		`{"postgresPort":%d,"backendPort":%d,"postgresPassword":"desktop-test-secret"}`,
		postgresPort,
		backendPort,
	)
	require.NoError(t, os.WriteFile(filepath.Join(profile, "desktop.json"), []byte(settings), 0o600))
}

func checkUnsupportedTarget(t *testing.T) {
	t.Helper()
	t.Parallel()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("runs a Linux 386 executable on the x64 test host")
	}

	dir := t.TempDir()
	binary := filepath.Join(dir, "databasus")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".")
	build.Env = append(build.Environ(), "GOFLAGS=", "GOOS=linux", "GOARCH=386", "CGO_ENABLED=0")
	output, err := build.CombinedOutput()
	require.NoError(t, err, string(output))

	marker := filepath.Join(dir, "invoked")
	root := filepath.Join(dir, "assets", "tools", "x64")
	installClients(t, clientInstallation{root: root, isDesktop: true, beforeRun: "touch '" + marker + "'"})

	observer := newConnectionObserver(t)
	profile := t.TempDir()
	writeDesktopSettings(t, profile, observer.port, 4105)
	command := exec.CommandContext(t.Context(), binary, "--desktop-profile", profile)
	command.Dir = dir
	command.Env = []string{"IS_DISABLE_ANONYMOUS_TELEMETRY=true", "PATH=/usr/bin:/bin"}
	attachLauncher(t, command)

	output, err = command.CombinedOutput()
	require.Error(t, err)
	require.Contains(t, string(output), "linux/386")
	require.NoFileExists(t, marker)
	observer.requireNoConnections(t)
}
