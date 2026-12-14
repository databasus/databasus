package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

// pauseAfterBytes is far below the files a paused test reads, so the pause lands inside a file.
const pauseAfterBytes = 512 * 1024

var (
	errTransferNotPaused = errors.New("the transfer has not reached the pause")
	errNotConnectedYet   = errors.New("the backup has not connected yet")
)

// filesServer is an SSH server with SFTP whose owner account the backups sign in as. Each scenario
// works in its own directory under /srv, so the scenarios share one server.
type filesServer struct {
	host containers.SqliteHost
}

func startFilesServer(t *testing.T) filesServer {
	t.Helper()

	return filesServer{host: containers.StartSqliteHost(t, containers.SqliteHostSpec{
		Distribution:       containers.SqliteHostDebian,
		IsSqlite3Installed: false,
		ReportedPlatform:   "",
		IsOwnerHomeNoexec:  false,
	})}
}

func (s filesServer) makeScenarioDir(t *testing.T, name string) string {
	t.Helper()

	scenarioDir := "/srv/" + name + "-" + uuid.NewString()[:8]
	s.host.RunAsRoot(t, "mkdir -p "+scenarioDir)

	return scenarioDir
}

func newFilesSettings(sshEndpoint containers.Endpoint, paths []string) apiclient.FilesSettings {
	return apiclient.FilesSettings{
		SshConnection: apiclient.SshConnectionSettings{
			Host:                 sshEndpoint.Host,
			Port:                 sshEndpoint.Port,
			Username:             containers.SqliteHostOwner,
			AuthType:             apiclient.SshAuthTypePASSWORD,
			Password:             new(containers.SqliteHostPassword),
			PrivateKey:           nil,
			PrivateKeyPassphrase: nil,
		},
		Paths:             paths,
		ExclusionPatterns: []string{},
	}
}

func (s filesServer) newSettings(paths ...string) apiclient.FilesSettings {
	return newFilesSettings(s.host.Endpoint, paths)
}

// describeTreeOnServer lists the directories and the files below root with each file's size and
// SHA-256, relative to /, in the format describeExtractedTree uses.
func (s filesServer) describeTreeOnServer(t *testing.T, root string) []string {
	t.Helper()

	output := s.host.RunAsRoot(t, "cd / && find "+strings.TrimPrefix(root, "/")+
		` \( -type d -printf 'd %p\n' \) -o \( -type f -printf 'f %p %s ' -exec sh -c 'sha256sum < "$1" | cut -d" " -f1' _ {} \; \)`)

	return toSortedLines(output)
}

// describeExtractedTree lists what tar extracted below root as describeTreeOnServer does on the server.
func describeExtractedTree(t *testing.T, extractedDir, root string) []string {
	t.Helper()

	var lines []string

	err := filepath.WalkDir(
		filepath.Join(extractedDir, root),
		func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}

			relativePath, err := filepath.Rel(extractedDir, path)
			if err != nil {
				return err
			}

			relativePath = filepath.ToSlash(relativePath)

			if entry.IsDir() {
				lines = append(lines, "d "+relativePath)

				return nil
			}

			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}

			checksum := sha256.Sum256(content)
			lines = append(lines, "f "+relativePath+" "+strconv.Itoa(len(content))+" "+hex.EncodeToString(checksum[:]))

			return nil
		},
	)
	require.NoError(t, err)

	slices.Sort(lines)

	return lines
}

func toSortedLines(output string) []string {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	slices.Sort(lines)

	return lines
}

// extractTarGz runs tar -xzf on the downloaded archive, as a user does, and returns the directory.
func extractTarGz(t *testing.T, archive []byte) string {
	t.Helper()

	workDir := t.TempDir()
	archivePath := filepath.Join(workDir, "backup.tar.gz")
	require.NoError(t, os.WriteFile(archivePath, archive, 0o600))
	extractedDir := filepath.Join(workDir, "extracted")
	require.NoError(t, os.Mkdir(extractedDir, 0o700))

	tarOutput, err := exec.CommandContext(t.Context(), "tar", "-xzf", archivePath, "-C", extractedDir).CombinedOutput()
	require.NoError(t, err, string(tarOutput))

	return extractedDir
}

func startBackup(t *testing.T, tm enginetest.Team, databaseID uuid.UUID) apiclient.LogicalBackup {
	t.Helper()

	tm.EnableBackups(t, databaseID, tm.StorageID, apiclient.BackupEncryptionNONE)

	return tm.StartBackup(t, databaseID)
}

func enableRetryingBackups(t *testing.T, tm enginetest.Team, databaseID uuid.UUID) {
	t.Helper()

	readConfig := apptest.GetBackupConfig(t, tm.Owner, databaseID)
	logicalSettings, err := readConfig.Settings.AsLogicalBackupSettings()
	require.NoError(t, err)
	logicalSettings.IsRetryIfFailed = true
	logicalSettings.MaxFailedTriesCount = 3

	var retryingSettings apiclient.BackupSettings
	require.NoError(t, retryingSettings.FromLogicalBackupSettings(logicalSettings))

	response, err := tm.Owner.Client.UpdateBackupConfigWithResponse(t.Context(), databaseID,
		apiclient.BackupConfigInput{
			IsBackupsEnabled: true,
			Storages:         apptest.ToStorageInputs(tm.StorageID),
			Encryption:       apiclient.BackupEncryptionNONE,
			Settings:         retryingSettings,
		})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
}

func countBackups(t *testing.T, tm enginetest.Team, databaseID uuid.UUID) int {
	t.Helper()

	var backupCounts []int
	tm.App.QuerySQL(t, &backupCounts, "SELECT COUNT(*) FROM backups_logical WHERE database_id = ?", databaseID)
	require.Len(t, backupCounts, 1)

	return backupCounts[0]
}

func getFailMessage(backup apiclient.LogicalBackup) string {
	if backup.FailMessage == nil {
		return ""
	}

	return *backup.FailMessage
}

func getLastBackupErrorMessage(t *testing.T, tm enginetest.Team, databaseID uuid.UUID) *string {
	t.Helper()

	readDatabase, err := tm.Owner.Client.GetDatabaseWithResponse(t.Context(), databaseID)
	require.NoError(t, err)
	require.NotNil(t, readDatabase.JSON200, string(readDatabase.Body))

	return readDatabase.JSON200.LastBackupErrorMessage
}

// routeToEndpoint points the database's SSH connection at endpoint by SQL, because saving it through
// the API would test the connection there.
func routeToEndpoint(t *testing.T, tm enginetest.Team, databaseID uuid.UUID, endpoint containers.Endpoint) {
	t.Helper()

	tm.App.ExecuteSQL(t, "UPDATE databases_files SET ssh_host = ?, ssh_port = ? WHERE database_id = ?",
		endpoint.Host, endpoint.Port, databaseID)
}

func routeThroughPausingProxy(
	t *testing.T,
	tm enginetest.Team,
	server filesServer,
	databaseID uuid.UUID,
) containers.PausingProxy {
	t.Helper()

	proxy := containers.StartPausingProxy(t, server.host.Endpoint, pauseAfterBytes)
	routeToEndpoint(t, tm, databaseID, proxy.Endpoint)

	return proxy
}

func waitUntilPaused(t *testing.T, proxy containers.PausingProxy) {
	t.Helper()

	testwait.Until(t, "the backup reaches the pause of the proxy", func(context.Context) error {
		if !proxy.IsPaused() {
			return errTransferNotPaused
		}

		return nil
	})
}

// failureWebhook counts the notifications its notifier delivers, which accepts every category.
type failureWebhook struct {
	notifierID   uuid.UUID
	requestCount *atomic.Int64
}

func startFailureWebhook(t *testing.T, tm enginetest.Team) failureWebhook {
	t.Helper()

	requestCount := &atomic.Int64{}
	endpoint := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requestCount.Add(1)
		writer.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(endpoint.Close)

	var notifierSettings apiclient.NotifierSettings
	require.NoError(t, notifierSettings.FromWebhookNotifierSettings(apiclient.WebhookNotifierSettings{
		Type:               apiclient.WebhookNotifierSettingsTypeWEBHOOK,
		WebhookUrl:         endpoint.URL,
		WebhookMethod:      apiclient.WebhookNotifierSettingsWebhookMethodPOST,
		BodyTemplate:       nil,
		Headers:            []apiclient.WebhookHeader{},
		AcceptedCategories: []apiclient.NotificationCategory{apiclient.NotificationCategoryALL},
	}))
	notifier := apptest.CreateNotifier(t, tm.Owner, tm.Workspace.Id, notifierSettings)

	return failureWebhook{notifierID: notifier.Id, requestCount: requestCount}
}

func createDatabaseWithNotifier(
	t *testing.T,
	tm enginetest.Team,
	settings apiclient.FilesSettings,
	notifierID uuid.UUID,
) uuid.UUID {
	t.Helper()

	response, err := tm.Owner.Client.CreateDatabaseWithResponse(t.Context(), apiclient.DatabaseCreate{
		WorkspaceId: tm.Workspace.Id,
		Name:        "Files with a failure webhook",
		NotifierIds: []uuid.UUID{notifierID},
		Settings:    enginetest.NewDatabaseSettings(t, settings),
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, response.StatusCode(), string(response.Body))

	return response.JSON201.Id
}

// countingListener accepts TCP connections, counts them and never answers, as a server that accepted
// the connection and hangs, or a target that must not be reached.
type countingListener struct {
	endpoint        containers.Endpoint
	connectionCount *atomic.Int64
}

func startCountingListener(t *testing.T) countingListener {
	t.Helper()

	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	counted := countingListener{connectionCount: &atomic.Int64{}, endpoint: containers.Endpoint{}}

	go func() {
		for {
			connection, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}

			t.Cleanup(func() { _ = connection.Close() })
			counted.connectionCount.Add(1)
		}
	}()

	listenerAddress, isTCPAddress := listener.Addr().(*net.TCPAddr)
	require.True(t, isTCPAddress)
	counted.endpoint = containers.Endpoint{Host: "127.0.0.1", Port: listenerAddress.Port}

	return counted
}

func (l countingListener) waitForConnection(t *testing.T) {
	t.Helper()

	testwait.Until(t, "the backup connects to the SSH server", func(context.Context) error {
		if l.connectionCount.Load() == 0 {
			return errNotConnectedYet
		}

		return nil
	})
}

func newPostgresqlRestoreTarget(t *testing.T, endpoint containers.Endpoint) apiclient.RestoreTarget {
	t.Helper()

	var target apiclient.RestoreTarget
	require.NoError(t, target.FromPostgresqlRestoreTarget(apiclient.PostgresqlRestoreTarget{
		Type:                apiclient.PostgresqlRestoreTargetTypePOSTGRESLOGICAL,
		Host:                endpoint.Host,
		Port:                endpoint.Port,
		Username:            "postgres",
		Password:            new("password"),
		Database:            "restored",
		CpuCount:            1,
		IsExcludeExtensions: false,
		IsRestoreOwnership:  false,
		IsRestorePrivileges: false,
		SshTunnel:           enginetest.NewDisabledSSHTunnelSettings(),
		SslMode:             apiclient.PostgresqlSslModeDisable,
		SslClientCert:       nil,
		SslClientKey:        nil,
		SslRootCert:         nil,
	}))

	return target
}
