package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	"databasus-backend/internal/engines/clienttools"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

type desktopHost struct {
	shouldIncludePhysicalClients bool
	operatorHost
	profile, executable, systemTemp, clientRoot string
	clientChecks
	serverAPI
	version      string
	postgresPort int
	env, args    []string
}

func newDesktopHost(t *testing.T, explicit bool) *desktopHost {
	t.Helper()
	cluster := containers.StartDesktopPostgres(t, "desktop-test-secret")
	require.Equal(t, "127.0.0.1", cluster.Host)
	host := &desktopHost{
		operatorHost: newOperatorHost(t),
		version:      "desktop-build",
		systemTemp:   t.TempDir(),
		postgresPort: cluster.Port,
		serverAPI:    serverAPI{getFreeAddress(t)},
	}
	home := filepath.Join(t.TempDir(), "user profile 漢")
	host.profile = filepath.Join(home, "databasus")
	if explicit {
		host.profile = filepath.Join(t.TempDir(), "custom profile 漢")
		host.args = []string{"--desktop-profile", host.profile}
	}
	host.dataDirectory = filepath.Join(host.profile, "databasus-data")
	host.env = []string{
		"XDG_DATA_HOME=" + home,
		"HTTPS_PROXY=http://127.0.0.1:0",
		"IS_DISABLE_ANONYMOUS_TELEMETRY=true",
		"PATH=/usr/bin:/bin",
		"SMTP_PORT=invalid",
		"ENV_MODE=development",
		"DATABASE_DSN=invalid",
		"TMPDIR=" + host.systemTemp,
	}
	if runtime.GOOS == "windows" {
		host.env = append(host.env, "LOCALAPPDATA="+home, "TEMP="+host.systemTemp, "TMP="+host.systemTemp, "PATH=")
		if !explicit {
			host.profile = filepath.Join(home, "Databasus")
			host.dataDirectory = filepath.Join(host.profile, "databasus-data")
		}
	}
	host.writeSettings(t)
	require.NoError(
		t,
		os.WriteFile(
			filepath.Join(host.workingDirectory, ".env"),
			[]byte("DATABASUS_INSTALLATION=docker\nIS_DISABLE_ANONYMOUS_TELEMETRY=true\n"),
			0o600,
		),
	)
	return host
}

func (h *desktopHost) writeSettings(t *testing.T) {
	t.Helper()
	writeDesktopSettings(t, h.profile, h.postgresPort, int(netip.MustParseAddrPort(h.address).Port()))
}

func (h *desktopHost) useProfileTelemetry() {
	h.env = slices.DeleteFunc(
		h.env,
		func(variable string) bool { return strings.HasPrefix(variable, "IS_DISABLE_ANONYMOUS_TELEMETRY=") },
	)
}

func (h *desktopHost) install(t *testing.T, label string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "application "+label)
	h.clientChecks = clientChecks{markers: t.TempDir(), tempDir: filepath.Join(h.dataDirectory, "temp")}
	readers := filepath.Join(dir, "sqlite-reader-binaries")
	require.NoError(t, os.MkdirAll(readers, 0o700))
	for _, arch := range []string{"amd64", "arm64"} {
		require.NoError(
			t,
			os.WriteFile(
				filepath.Join(readers, "databasus-sqlite-reader-linux-"+arch),
				[]byte("#!/bin/sh\necho "+label+"-"+arch+" > /tmp/desktop-reader\nexit 1\n"),
				0o500,
			),
		)
	}
	decoy := filepath.Join(h.workingDirectory, "ui", "build")
	require.NoError(t, os.MkdirAll(decoy, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(decoy, "index.html"), []byte("wrong installation"), 0o600))

	ui := filepath.Join(dir, "ui", "build")
	require.NoError(t, os.MkdirAll(ui, 0o700))
	for _, name := range []string{"index.html", "release.txt"} {
		require.NoError(t, os.WriteFile(filepath.Join(ui, name), []byte(label), 0o400))
	}
	path := clienttools.GetExecutablePath(dir, "databasus")
	require.NoError(t, os.Link(binaryPath, path))
	h.executable = path
	if runtime.GOOS != "windows" {
		h.executable = filepath.Join(t.TempDir(), "launcher")
		require.NoError(t, os.Symlink(path, h.executable))
	}
	h.clientRoot = filepath.Join(dir, "assets", "tools", filepath.Base(getRealClientToolsRoot(t)))
	installClients(t, clientInstallation{
		root:      h.clientRoot,
		isDesktop: !h.shouldIncludePhysicalClients,
		beforeRun: h.wrapper(desktopChecks), checks: h.clientChecks,
	})
	require.NoError(t, filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			t.Cleanup(func() { _ = os.Chmod(path, 0o700) })
			return os.Chmod(path, 0o500)
		}
		return nil
	}))
}

type clientChecks struct {
	markers, tempDir string
}

const desktopChecks = `if env | grep -q '^PROFILE_ONLY='; then exit 90; fi
case "$mark $*" in
 */pg_restore*--single-transaction*|*/pg_dump*--snapshot=*)
 mark="$mark.internal"
 test "$PGPASSWORD" = desktop-test-secret
 if env | grep -q '^PGHOSTADDR=\|^PGSERVICE=\|^PGSERVICEFILE='; then exit 92; fi;;
 *) if env | grep -q desktop-test-secret; then exit 90; fi;;
esac
case "$*" in *desktop-test-secret*) exit 91;; esac
`

func (checks clientChecks) wrapper(beforeRun string) string {
	return fmt.Sprintf(`mark='%s'/"${0##*/}"
%s
if [ "$1" = --version ]; then
 echo "${0##*/tools/}" >> "$mark.version"
else
 credential=""
 case "$1" in --defaults-file=*) credential="$(echo "$1" | cut -d= -f2-)";; esac
 if [ -n "${PGPASSFILE:-}" ]; then credential="$PGPASSFILE"; fi
 if [ -n "$credential" ]; then
  directory="$(dirname "$credential")"
  test "$(dirname "$directory")" = '%s'
  test "$(stat -c %%u "$directory")" = "$(id -u)"
  test "$(stat -c %%u "$credential")" = "$(id -u)"
  test "$(stat -c %%a "$directory")" = 700
  test "$(stat -c %%a "$credential")" = 600
  echo "$credential" >> "$mark.files"
  if [ -n "${PGSSLCERT:-}" ]; then
   for cert in "$PGSSLCERT" "$PGSSLKEY" "$PGSSLROOTCERT"; do
    test "$(dirname "$cert")" = "$directory"
    test "$(stat -c %%a "$cert")" = 600
    test -s "$cert"
    echo "$cert" >> "$mark.files"
   done
   echo checked > "$mark.tls"
  fi
 fi
 echo called >> "$mark"
fi
`, checks.markers, beforeRun, checks.tempDir)
}

func (h *desktopHost) command(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()
	return h.commandContext(t.Context(), args...)
}

func (h *desktopHost) commandContext(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, h.executable, append(h.args, args...)...)
	cmd.Env = slices.Concat(h.env, []string{"APP_VERSION=" + h.version})
	cmd.Env = slices.DeleteFunc(cmd.Env, func(variable string) bool {
		name, _, _ := strings.Cut(variable, "=")
		return strings.EqualFold(name, "DATABASUS_INSTALLATION")
	})
	cmd.Dir = h.workingDirectory
	return cmd
}

func attachLauncher(t *testing.T, command *exec.Cmd) io.WriteCloser {
	t.Helper()
	command.Env = append(command.Env, "DATABASUS_DESKTOP_LAUNCH=1")
	pipe, err := command.StdinPipe()
	require.NoError(t, err)

	_, err = pipe.Write([]byte("D"))
	require.NoError(t, err)

	return pipe
}

func (h *desktopHost) launch(t *testing.T) func() string {
	t.Helper()
	cmd := h.command(t)
	control := attachLauncher(t, cmd)

	logPath := filepath.Join(t.TempDir(), "startup.log")
	file, err := os.Create(logPath)
	require.NoError(t, err)
	cmd.Stdout = file
	cmd.Stderr = file
	startErr := cmd.Start()
	require.NoError(t, file.Close())
	require.NoError(t, startErr)
	done := make(chan struct{})
	var waitErr error
	go func() { waitErr = cmd.Wait(); close(done) }()
	stop := sync.OnceValue(func() string {
		select {
		case <-done:
		default:
			if err := control.Close(); err != nil {
				t.Errorf("stop desktop: %v", err)
			}
		}
		select {
		case <-done:
		case <-time.After(20 * time.Second):
			_ = cmd.Process.Kill()
			<-done
			t.Error("desktop did not stop")
		}
		logs := string(readHostFile(t, logPath))
		if waitErr != nil {
			t.Errorf("server exited: %v: %s", waitErr, logs)
		}
		require.NotContains(t, logs, "desktop-test-secret")
		return logs
	})
	t.Cleanup(func() { stop() })
	client := h.newClient(t)
	testwait.Until(t, "the packaged server reports its version", func(ctx context.Context) error {
		select {
		case <-done:
			t.Fatal("backend stopped during startup")
		default:
		}
		logs, err := os.ReadFile(logPath)
		if err != nil || !strings.Contains(string(logs), "ready "+h.address) {
			return fmt.Errorf("waiting for listener")
		}
		response, err := client.GetVersionWithResponse(ctx)
		if err != nil {
			return err
		}
		require.NotNil(t, response.JSON200)
		require.Equal(t, h.version, response.JSON200.Version)
		return nil
	})
	return stop
}

func (server serverAPI) createTeam(t *testing.T) enginetest.Team {
	t.Helper()
	return server.createTeamInWorkspace(t, "Desktop workspace")
}

func (server serverAPI) createTeamInWorkspace(t *testing.T, name string) enginetest.Team {
	t.Helper()
	client, email := server.signUp(t)
	owner := apptest.Session{Client: client, Email: email}
	workspace := apptest.CreateWorkspace(t, owner, name)
	var settings apiclient.StorageSettings
	require.NoError(
		t,
		settings.FromLocalStorageSettings(
			apiclient.LocalStorageSettings{Type: apiclient.LocalStorageSettingsTypeLOCAL},
		),
	)
	storage := apptest.CreateStorage(t, owner, workspace.Id, settings)
	return enginetest.Team{Owner: owner, Workspace: workspace, StorageID: storage.Id}
}

func (h *desktopHost) checkUI(t *testing.T, label string) {
	t.Helper()
	for _, path := range []string{"/", "/release.txt", "/settings/general", "/api/v1/no-such-route"} {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+h.address+path, nil)
		require.NoError(t, err)
		response, err := http.DefaultClient.Do(request)
		require.NoError(t, err)
		body, err := io.ReadAll(response.Body)
		require.NoError(t, response.Body.Close())
		require.NoError(t, err)
		if strings.HasPrefix(path, "/api/") {
			require.Equal(t, 404, response.StatusCode)
			continue
		}
		require.Equal(t, label, string(body))
	}
}

func checkDesktopLauncher(t *testing.T) {
	t.Parallel()

	host := newOperatorHost(t)
	profile := filepath.Dir(host.workingDirectory)
	executable := clienttools.GetExecutablePath(profile, "databasus")
	require.NoError(t, os.Link(binaryPath, executable))
	installClients(t, clientInstallation{root: host.getClientToolsRoot(t), isDesktop: true})

	observer := newConnectionObserver(t)
	writeDesktopSettings(t, profile, observer.port, 4105)

	for _, hasLaunchEnvironmentVariable := range []bool{false, true} {
		command := exec.CommandContext(t.Context(), executable, "--desktop-profile", profile)

		if hasLaunchEnvironmentVariable {
			command.Env = []string{"DATABASUS_DESKTOP_LAUNCH=1"}
		} else {
			attachLauncher(t, command)
			command.Env = []string{}
		}

		output, err := command.CombinedOutput()
		require.Error(t, err)

		require.Contains(t, string(output), "Open Desktop through")
		observer.requireNoConnections(t)
	}
}

func TestDesktopProfile(t *testing.T) {
	t.Parallel()

	t.Run("restores every logical engine with packaged clients", checkDesktopBackups)
	t.Run("protects the profile port after recovery", checkDesktopPort)
	t.Run("cleans up the parent manifest after client failure", checkDesktopManifest)
	t.Run("resumes only a confirmed recovery", checkDesktopRecovery)
	t.Run("refuses startup without the launcher", checkDesktopLauncher)
	t.Run("refuses a failed profile connection", checkDesktopConnection)
	t.Run("isolates the default and explicit profiles across restarts and console commands", checkDesktopIsolation)
	t.Run("sends the remote reader", checkDesktopReaders)
	t.Run("detects missing clients while serving", checkDesktopHealth)
	t.Run("disables reporting on profile errors", checkDesktopWarnings)
}
