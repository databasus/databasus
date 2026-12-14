package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testplatform"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/lib/toolstub"
)

func checkDesktopPort(t *testing.T) {
	testplatform.Require(t, "cmd/databasus")
	t.Helper()
	t.Parallel()

	host := newDesktopHost(t, true)
	host.version = "dev"
	host.shouldIncludePhysicalClients = true
	host.install(t, "port")
	realEndpoint := containers.Endpoint{Host: "127.0.0.1", Port: host.postgresPort}
	proxy := containers.StartPostgresProxy(t, realEndpoint)
	conn, err := pgx.Connect(
		t.Context(),
		fmt.Sprintf("postgres://postgres:desktop-test-secret@127.0.0.1:%d/postgres?sslmode=disable", host.postgresPort),
	)
	require.NoError(t, err)
	defer func() { _ = conn.Close(t.Context()) }()
	_, err = conn.Exec(t.Context(), "CREATE ROLE source_user LOGIN SUPERUSER PASSWORD 'source-test-password'")
	require.NoError(t, err)
	host.postgresPort = proxy.Endpoint.Port
	host.writeSettings(t)

	settings := enginetest.NewDatabaseSettings(t, apiclient.PostgresqlPhysicalSettings{
		Host:       "127.0.0.1",
		Port:       host.postgresPort,
		Username:   "source_user",
		Password:   new("source-test-password"),
		SslMode:    apiclient.PostgresqlSslModeDisable,
		SshTunnel:  enginetest.NewDisabledSSHTunnelSettings(),
		BackupType: apiclient.PhysicalBackupTypeFULL,
	})

	// The cluster is an external source to the installation that produces the archive.
	var databaseID uuid.UUID
	source := makeRecoverySource(t, func(owner apptest.Session, workspaceID, storageID uuid.UUID) {
		database := apptest.CreateDatabase(t, owner, workspaceID, settings)
		databaseID = database.Id
		var backup apiclient.BackupSettings
		require.NoError(t, backup.FromPhysicalBackupSettings(apiclient.PhysicalBackupSettings{
			Type: apiclient.PhysicalBackupSettingsTypePHYSICAL,
			FullBackupSchedule: apiclient.Schedule{
				Type:           apiclient.ScheduleTypeCRON,
				CronExpression: new("0 0 1 1 *"),
			},
			Retention: apiclient.PhysicalRetention{
				Policy: apiclient.PhysicalRetentionPolicyFULLBACKUPS,
				FullBackups: &apiclient.FullBackupsRetention{
					Policy: apiclient.FullBackupsRetentionPolicyLASTN,
					Count:  5,
				},
			},
			NotificationTriggers: []apiclient.NotificationTrigger{},
		}))
		response, err := owner.Client.UpdateBackupConfigWithResponse(
			t.Context(),
			databaseID,
			apiclient.BackupConfigInput{
				IsBackupsEnabled: true,
				Storages:         apptest.ToStorageInputs(storageID),
				Encryption:       apiclient.BackupEncryptionNONE,
				Settings:         backup,
			},
		)
		require.NoError(t, err)
		require.Equal(t, 200, response.StatusCode(), string(response.Body))
	})

	events := proxy.GetEvents()
	require.True(
		t,
		slices.ContainsFunc(
			events,
			func(event containers.PostgresProxyEvent) bool { return event.Username == "source_user" },
		),
	)
	checkedEvents := len(events)
	checkProtected := func() {
		t.Helper()
		var slots int
		require.NoError(t, conn.QueryRow(t.Context(), "SELECT count(*) FROM pg_replication_slots").Scan(&slots))
		require.Zero(t, slots)
		for _, event := range proxy.GetEvents()[checkedEvents:] {
			require.NotEqual(t, "source_user", event.Username)
			require.False(t, event.IsReplication)
		}
		for _, name := range []string{"pg_basebackup", "pg_receivewal", "pg_combinebackup", "pg_waldump", "pg_dump"} {
			require.NoFileExists(t, filepath.Join(host.markers, name))
		}
	}
	stop := host.launch(t)
	team := host.createTeam(t)
	client := team.Owner.Client
	created, err := client.CreateDatabaseWithResponse(t.Context(), apiclient.DatabaseCreate{
		WorkspaceId: team.Workspace.Id,
		Name:        "Internal cluster",
		NotifierIds: []uuid.UUID{},
		Settings:    settings,
	})
	require.NoError(t, err)
	require.Contains(t, string(created.Body), "internal PostgreSQL cluster")
	checked, err := client.TestDatabaseSettingsWithResponse(
		t.Context(),
		apiclient.DatabaseSettingsTarget{WorkspaceId: team.Workspace.Id, Settings: settings},
	)
	require.NoError(t, err)
	require.Contains(t, string(checked.Body), "internal PostgreSQL cluster")

	checkProtected()
	id := host.prepareRecovery(t, client, source)
	applied := applyTargetRecovery(t, client, id)
	require.Equal(t, 202, applied.StatusCode(), string(applied.Body))
	for attempt := range 2 {
		if attempt == 1 {
			stop = host.launch(t)
		}
		restored := host.waitForSignIn(t, signInCredentials{email: source.rootEmail, password: apptest.TestPassword})
		updated, err := restored.UpdateDatabaseWithResponse(t.Context(), databaseID, apiclient.DatabaseUpdate{
			Name:        "Blocked",
			NotifierIds: []uuid.UUID{},
			Settings:    settings,
		})
		require.NoError(t, err)
		require.Contains(t, string(updated.Body), "internal PostgreSQL cluster")
		backupID := checkSavedDesktopPort(t, restored, databaseID)
		require.Regexp(t, "internal PostgreSQL cluster.*backup_id="+backupID.String(), stop())
		checkProtected()
	}
}

func checkSavedDesktopPort(t *testing.T, client *apiclient.ClientWithResponses, id uuid.UUID) uuid.UUID {
	t.Helper()
	checked, err := client.TestDatabaseWithResponse(t.Context(), id)
	require.NoError(t, err)
	require.Contains(t, string(checked.Body), "internal PostgreSQL cluster")
	row := runPhysicalBackup(
		t,
		client,
		apiclient.PhysicalBackupStart{DatabaseId: id, Kind: apiclient.PhysicalBackupStartKindFULL},
	)
	require.Equal(t, apiclient.PhysicalBackupStatusERROR, row.Status)
	require.NotNil(t, row.FailMessage)
	return row.Id
}

func runPhysicalBackup(
	t *testing.T,
	client *apiclient.ClientWithResponses,
	request apiclient.PhysicalBackupStart,
) apiclient.PhysicalBackupListRow {
	t.Helper()
	params := &apiclient.ListPhysicalBackupsParams{DatabaseId: request.DatabaseId}
	before, err := client.ListPhysicalBackupsWithResponse(t.Context(), params)
	require.NoError(t, err)
	require.NotNil(t, before.JSON200)
	existing := map[uuid.UUID]bool{}
	for _, row := range before.JSON200.Items {
		existing[row.Id] = true
	}

	started, err := client.StartPhysicalBackupWithResponse(t.Context(), request)
	require.NoError(t, err)
	require.Equal(t, 202, started.StatusCode(), string(started.Body))
	var backup apiclient.PhysicalBackupListRow
	testwait.Until(t, "physical backup to finish", func(ctx context.Context) error {
		response, err := client.ListPhysicalBackupsWithResponse(ctx, params)
		if err != nil {
			return err
		}
		require.NotNil(t, response.JSON200, string(response.Body))
		for _, row := range response.JSON200.Items {
			if existing[row.Id] {
				continue
			}
			if row.Status == apiclient.PhysicalBackupStatusINPROGRESS {
				return fmt.Errorf("status %s", row.Status)
			}
			backup = row
			return nil
		}
		return fmt.Errorf("waiting for a new backup")
	})
	return backup
}

func checkDesktopManifest(t *testing.T) {
	testplatform.Require(t, "cmd/databasus")
	t.Helper()
	t.Parallel()
	host := newDesktopHost(t, true)
	host.version = "dev"
	host.shouldIncludePhysicalClients = true
	host.install(t, "manifest")
	endpoint := containers.StartPhysicalPostgres(t, "postgres:17")
	var id, storage uuid.UUID
	source := makeRecoverySource(t, func(owner apptest.Session, workspaceID, storageID uuid.UUID) {
		settings := enginetest.NewDatabaseSettings(t, apiclient.PostgresqlPhysicalSettings{
			Host:       endpoint.Host,
			Port:       endpoint.Port,
			Username:   containers.PostgresUsername,
			Password:   new(containers.PostgresPassword),
			SslMode:    apiclient.PostgresqlSslModeDisable,
			SshTunnel:  enginetest.NewDisabledSSHTunnelSettings(),
			BackupType: apiclient.PhysicalBackupTypeFULLINCREMENTAL,
		})
		id = apptest.CreateDatabase(t, owner, workspaceID, settings).Id
		storage = storageID
	})
	stop := host.launch(t)
	root, _ := host.signUp(t)
	applied := applyTargetRecovery(t, root, host.prepareRecovery(t, root, source))
	require.Equal(t, 202, applied.StatusCode(), string(applied.Body))
	client := host.waitForSignIn(t, signInCredentials{email: source.rootEmail, password: apptest.TestPassword})
	schedule := apiclient.Schedule{Type: apiclient.ScheduleTypeCRON, CronExpression: new("0 0 1 1 *")}
	var settings apiclient.BackupSettings
	require.NoError(t, settings.FromPhysicalBackupSettings(apiclient.PhysicalBackupSettings{
		Type:                      apiclient.PhysicalBackupSettingsTypePHYSICAL,
		FullBackupSchedule:        schedule,
		IncrementalBackupSchedule: &schedule,
		Retention: apiclient.PhysicalRetention{
			Policy:      apiclient.PhysicalRetentionPolicyCHAINS,
			ChainsCount: 5,
		},
		NotificationTriggers: []apiclient.NotificationTrigger{},
	}))
	response, err := client.UpdateBackupConfigWithResponse(t.Context(), id, apiclient.BackupConfigInput{
		IsBackupsEnabled: true,
		Storages:         apptest.ToStorageInputs(storage),
		Encryption:       apiclient.BackupEncryptionENCRYPTED,
		Settings:         settings,
	})
	require.NoError(t, err)
	require.Equal(t, 200, response.StatusCode(), string(response.Body))
	request := apiclient.PhysicalBackupStart{DatabaseId: id, Kind: apiclient.PhysicalBackupStartKindFULL}
	full := runPhysicalBackup(t, client, request)
	require.Equal(t, apiclient.PhysicalBackupStatusCOMPLETED, full.Status, full.FailMessage)

	bin := filepath.Join(host.clientRoot, "postgresql", "postgresql-17", "bin")
	require.NoError(t, os.Chmod(bin, 0o700))
	path := filepath.Join(bin, "pg_basebackup")
	require.NoError(t, os.Remove(path))
	marker := filepath.Join(host.markers, "manifest")
	require.NoError(t, toolstub.WriteExecutable(path, `#!/bin/sh
set -eu
for arg do
 case "$arg" in --incremental=*)
  file="${arg#*=}"
  grep -q PostgreSQL-Backup-Manifest-Version "$file"
  echo "$file" > '`+marker+`'
 esac
done
exit 1
`))
	request.Kind = apiclient.PhysicalBackupStartKindINCREMENTAL
	failed := runPhysicalBackup(t, client, request)
	require.Equal(t, apiclient.PhysicalBackupStatusERROR, failed.Status)
	manifest := strings.TrimSpace(string(readHostFile(t, marker)))
	require.Equal(t, "backup_manifest", filepath.Base(manifest))
	require.Equal(t, host.tempDir, filepath.Dir(filepath.Dir(manifest)))
	require.NoDirExists(t, filepath.Dir(manifest))

	require.NoError(t, os.Remove(path))
	events := watchDirectory(t, host.tempDir)
	failed = runPhysicalBackup(t, client, request)
	require.Equal(t, apiclient.PhysicalBackupStatusERROR, failed.Status)
	require.Contains(t, events(), "pgincr_")
	remaining, err := filepath.Glob(filepath.Join(host.tempDir, "pgincr_*"))
	require.NoError(t, err)
	require.Empty(t, remaining)
	require.Contains(t, stop(), "pg_basebackup binary not found")
}
