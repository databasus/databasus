package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/bundles"
	"databasus-backend/internal/engines/clienttools"
)

func requireClientProbes(t *testing.T, host *desktopHost) {
	t.Helper()
	var required, probed []string
	for _, bundle := range bundles.GetRequirements(host.clientRoot, true) {
		for _, command := range bundle.RequiredCommands {
			executable := clienttools.GetExecutablePath(bundle.BinDir, command)
			relative := strings.TrimPrefix(executable, filepath.Dir(host.clientRoot)+string(filepath.Separator))
			required = append(required, filepath.ToSlash(relative))
		}
	}

	markers, err := filepath.Glob(filepath.Join(host.markers, "*.version"))
	require.NoError(t, err)

	for _, marker := range markers {
		probed = append(probed, strings.Split(strings.TrimSpace(string(readHostFile(t, marker))), "\n")...)
	}

	require.ElementsMatch(t, required, probed)
}

func checkDesktopHealth(t *testing.T) {
	t.Helper()
	t.Parallel()

	host := newDesktopHost(t, false)
	host.install(t, "health")
	stop := host.launch(t)

	requireClientProbes(t, host)

	_, port, err := net.SplitHostPort(host.address)
	require.NoError(t, err)
	interfaces, err := net.InterfaceAddrs()
	require.NoError(t, err)
	for _, address := range interfaces {
		ip, _, err := net.ParseCIDR(address.String())
		require.NoError(t, err)
		if ip.IsLoopback() || ip.To4() == nil {
			continue
		}
		dialer := net.Dialer{Timeout: time.Second}
		connection, err := dialer.DialContext(t.Context(), "tcp", net.JoinHostPort(ip.String(), port))
		if err == nil {
			_ = connection.Close()
			t.Fatal("the desktop HTTP port accepted a non-loopback connection")
		}
	}
	client := host.newClient(t)
	for _, relative := range []string{"postgresql/postgresql-17/bin/pg_restore", "mysql/mysql-8.0/bin/mysql", "mariadb/mariadb-10.6/bin/mariadb-dump", "mongodb/bin/mongorestore"} {
		path := clienttools.GetExecutablePath(host.clientRoot, relative)
		require.NoError(t, os.Chmod(filepath.Dir(path), 0o700))
		require.NoError(t, os.Rename(path, path+".away"))

		health, err := client.GetInstanceHealthWithResponse(t.Context())
		require.NoError(t, err)
		require.Equal(t, 503, health.StatusCode(), relative)
		requireClientProbes(t, host)
		require.Contains(t, string(health.Body), "CLIENT_TOOLS")
		require.Contains(t, string(health.Body), "TOOLS_UNUSABLE")
		require.NotContains(t, string(health.Body), host.clientRoot)
		require.NoError(t, os.Rename(path+".away", path))
		require.NoError(t, os.Chmod(filepath.Dir(path), 0o500))
		health, err = client.GetInstanceHealthWithResponse(t.Context())
		require.NoError(t, err)
		require.Equal(t, 200, health.StatusCode(), string(health.Body))
		requireClientProbes(t, host)
	}
	stop()

	listener := newConnectionObserver(t)
	writeDesktopSettings(t, host.profile, host.postgresPort, listener.port)
	command := host.command(t)
	attachLauncher(t, command)

	output, err := command.CombinedOutput()
	require.Error(t, err)
	require.Contains(t, string(output), listener.Addr().String())
	require.NotContains(t, string(output), "http server listening")
}

func checkDesktopWarnings(t *testing.T) {
	t.Helper()
	t.Parallel()

	var requests atomic.Int32
	collector := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests.Add(1) }))
	defer collector.Close()
	for _, content := range []string{"", "OTHER=private-marker-two\nKEY='private-marker-one", "IS_DISABLE_ANONYMOUS_TELEMETRY=private-marker", "PROFILE_ONLY=private-marker"} {
		host := newDesktopHost(t, true)
		host.useProfileTelemetry()
		host.env = append(host.env, "OPEN_TELEMETRY_URL="+collector.URL)
		host.install(t, "settings")
		path := filepath.Join(host.profile, ".env")
		logPath := filepath.Join(host.dataDirectory, "databasus.log")

		if content == "" {
			require.NoError(t, os.Mkdir(path, 0o700))
			_, err := os.ReadFile(path)
			require.Error(t, err)
		} else {
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		}
		if content == "PROFILE_ONLY=private-marker" {
			host.env = append(host.env, "IS_DISABLE_ANONYMOUS_TELEMETRY=private-marker")
		}

		stop := host.launch(t)

		for _, log := range []string{stop(), string(readHostFile(t, logPath))} {
			require.Contains(t, log, "anonymous telemetry disabled")
			require.Contains(t, log, "WARN")
			require.NotContains(t, log, "private-marker")
			require.NotContains(t, log, "IS_DISABLE_ANONYMOUS_TELEMETRY=true")
		}
		require.NoFileExists(t, filepath.Join(host.dataDirectory, "instance.json"))

	}
	require.Zero(t, requests.Load())
}
