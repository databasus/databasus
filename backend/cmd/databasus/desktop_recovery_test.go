package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/engines/postgresql/internaldb"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testdb"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/modules/instancebackups"
)

func checkDesktopRecovery(t *testing.T) {
	t.Helper()
	t.Parallel()

	host := newDesktopHost(t, true)
	host.version = "dev"
	host.install(t, "recovery")
	source := newRecoverySource(t)
	for name, content := range map[string][]byte{"RECOVERY_DUMP_PATH": source.archive, "RECOVERY_MASTER_KEY_PATH": source.masterKey} {
		path := filepath.Join(t.TempDir(), name)
		require.NoError(t, os.WriteFile(path, content, 0o600))
		host.env = append(host.env, name+"="+path)
	}
	decoy := newConnectionObserver(t)
	serviceFile := filepath.Join(t.TempDir(), "pg_service.conf")
	service := fmt.Sprintf("[decoy]\nhost=127.0.0.1\nport=%d\ndbname=postgres\nuser=postgres\n", decoy.port)
	require.NoError(t, os.WriteFile(serviceFile, []byte(service), 0o600))
	host.env = append(host.env, "PGSERVICE=decoy", "PGSERVICEFILE="+serviceFile, "PGHOSTADDR=127.0.0.1")
	keyPath := filepath.Join(host.dataDirectory, "secret.key")
	journalPath := filepath.Join(host.dataDirectory, "instance-recovery", "journal.json")
	stop := host.launch(t)
	team := host.createTeam(t)
	root, email := team.Owner.Client, team.Owner.Email
	waitForDesktopBackup(t, root, team.StorageID)
	require.FileExists(t, filepath.Join(host.markers, "pg_dump.internal"))
	key := readHostFile(t, keyPath)
	unconfirmed := host.prepareRecovery(t, root, source)
	stop()

	dsn := fmt.Sprintf(
		"postgres://postgres:desktop-test-secret@127.0.0.1:%d/databasus?sslmode=disable",
		host.postgresPort,
	)

	journal := instancebackups.NewRecoveryJournal(filepath.Dir(journalPath))
	prepared, err := journal.Read()
	require.NoError(t, err)
	require.NotNil(t, prepared.Operation)
	require.False(t, prepared.Operation.IsApplyAccepted)
	require.NotEmpty(t, prepared.Operation.StagingDatabase)
	operations := filepath.Join(filepath.Dir(journalPath), "operations")
	require.DirExists(t, filepath.Join(operations, unconfirmed.String()))

	stop = host.launch(t)
	require.NoDirExists(t, filepath.Join(operations, unconfirmed.String()))
	conn, err := pgx.Connect(t.Context(), dsn)
	require.NoError(t, err)
	var exists bool
	err = conn.QueryRow(t.Context(), "SELECT EXISTS (SELECT FROM pg_database WHERE datname=$1)", prepared.Operation.StagingDatabase).
		Scan(&exists)
	require.NoError(t, conn.Close(t.Context()))
	require.NoError(t, err)
	require.False(t, exists)
	root = host.waitForSignIn(t, signInCredentials{email: email, password: targetRootPassword})
	require.Equal(t, key, readHostFile(t, keyPath))
	require.Nil(t, getRecoveryStatus(t, root).Recovery)
	id := host.prepareRecovery(t, root, source)
	stop()

	// Model a crash after the journal records Apply and before publication begins.
	pending, err := journal.Read()
	require.NoError(t, err)
	require.NotNil(t, pending.Operation)
	pending.Operation.IsApplyAccepted = true
	require.NoError(t, journal.Write(pending))
	accepted := readHostFile(t, journalPath)

	inputs := map[string][]byte{}
	for _, name := range []string{"master.key", "archive.dbbackup"} {
		path := filepath.Join(operations, id.String(), name)
		inputs[path] = readHostFile(t, path)
	}
	accounts := listAccountRows(t, dsn)
	observer := newConnectionObserver(t)
	settingsPath := filepath.Join(host.profile, "desktop.json")
	profileSettings := readHostFile(t, settingsPath)
	writeDesktopSettings(t, host.profile, observer.port, 4005)
	for _, args := range [][]string{{"--new-password=rotated-password-456", "--email=" + email}, {"--list-admins"}} {
		output, err := host.command(t, args...).CombinedOutput()
		require.Error(t, err)
		require.Contains(t, string(output), "start the server alone to finish it")
		require.Equal(t, accounts, listAccountRows(t, dsn))
		require.Equal(t, accepted, readHostFile(t, journalPath))
		for path, content := range inputs {
			require.True(t, bytes.Equal(content, readHostFile(t, path)))
		}
		require.Equal(t, key, readHostFile(t, keyPath))
	}

	observer.requireNoConnections(t)
	require.NoError(t, os.WriteFile(settingsPath, profileSettings, 0o600))

	restoreMarker := filepath.Join(host.markers, "pg_restore.internal")
	checkPublished := func() *apiclient.ClientWithResponses {
		t.Helper()
		stop = host.launch(t)
		restored := host.waitForSignIn(t, signInCredentials{email: source.rootEmail, password: apptest.TestPassword})
		status := getRecoveryStatus(t, restored)
		require.NotNil(t, status.Recovery)
		require.Equal(t, id, status.Recovery.Id)
		require.Equal(t, apiclient.InstanceRecoveryStatusCOMPLETED, status.Recovery.Status)
		require.Equal(t, source.masterKey, readHostFile(t, keyPath))
		require.NoDirExists(t, filepath.Join(operations, id.String()))
		return restored
	}
	restored := checkPublished()

	// The next publication stops between the atomic database swap and the key replacement.
	source = newRecoverySource(t)
	id = host.prepareRecovery(t, restored, source)
	stop()
	pending, err = journal.Read()
	require.NoError(t, err)
	require.NotNil(t, pending.Operation)
	pending.Operation.IsApplyAccepted = true
	pending.Operation.Phase = "PUBLISHING"
	require.NoError(t, journal.Write(pending))
	cluster, err := internaldb.ParseConnection(dsn)
	require.NoError(t, err)
	maintenance := cluster.WithDatabase("postgres")
	require.NoError(t, internaldb.SwapDatabases(t.Context(), maintenance, internaldb.SwapSpec{
		Active:   cluster.Database,
		Staging:  pending.Operation.StagingDatabase,
		Previous: pending.Operation.PreviousDatabase,
	}))
	imports := readHostFile(t, restoreMarker)
	executeStatement(t, dsn, "CREATE TABLE after_publication (id int)")
	checkPublished()
	stop()
	executeStatement(t, dsn, "SELECT * FROM after_publication")
	published, err := journal.Read()
	require.NoError(t, err)
	require.Nil(t, published.Operation)
	require.Equal(t, pending.PublicationGeneration+1, published.PublicationGeneration)
	keyFile, err := os.Stat(keyPath)
	require.NoError(t, err)

	// Recreate the state after recording completion but before removing the old database and files.
	leftovers := published
	leftovers.Operation = pending.Operation
	leftovers.Operation.Phase = "COMPLETED"
	require.NoError(t, journal.Write(leftovers))
	executeStatement(t, dsn, "CREATE DATABASE "+pgx.Identifier{leftovers.Operation.PreviousDatabase}.Sanitize())
	require.NoError(t, os.MkdirAll(filepath.Join(operations, id.String()), 0o700))
	for range 2 {
		checkPublished()
		stop()
		current, err := journal.Read()
		require.NoError(t, err)
		require.Equal(t, published, current)
		currentKey, err := os.Stat(keyPath)
		require.NoError(t, err)
		require.True(t, os.SameFile(keyFile, currentKey))
		require.Equal(t, imports, readHostFile(t, restoreMarker))
		executeStatement(t, dsn, "SELECT * FROM after_publication")
		previous, err := internaldb.ListDatabases(t.Context(), maintenance, leftovers.Operation.PreviousDatabase)
		require.NoError(t, err)
		require.Empty(t, previous)
	}
	decoy.requireNoConnections(t)
}

func waitForDesktopBackup(
	t *testing.T,
	root *apiclient.ClientWithResponses,
	storageID uuid.UUID,
) apiclient.InstanceBackup {
	t.Helper()
	settings, err := root.GetInstanceBackupSettingsWithResponse(t.Context())
	require.NoError(t, err)
	require.NotNil(t, settings.JSON200)
	settings.JSON200.SelectedStorageIds = []uuid.UUID{storageID}
	updated, err := root.UpdateInstanceBackupSettingsWithResponse(t.Context(), *settings.JSON200)
	require.NoError(t, err)
	require.NotNil(t, updated.JSON200, string(updated.Body))

	// Reconciling the first storage schedules an internal backup.
	started, err := root.StartInstanceBackupWithResponse(t.Context())
	require.NoError(t, err)
	if started.StatusCode() != 202 {
		require.Equal(t, 409, started.StatusCode(), string(started.Body))
		require.Contains(t, string(started.Body), "already_running")
	}
	var completed apiclient.InstanceBackup
	testwait.Until(t, "internal database backup", func(ctx context.Context) error {
		backups, err := root.ListInstanceBackupsWithResponse(ctx, nil)
		if err != nil {
			return err
		}
		require.NotNil(t, backups.JSON200)
		for _, backup := range backups.JSON200.Items {
			if backup.Status == apiclient.InstanceBackupStatusValueCOMPLETED {
				completed = backup
				return nil
			}
		}
		return fmt.Errorf("waiting for internal dump")
	})

	return completed
}

func TestDesktopToServer(t *testing.T) {
	t.Setenv("APP_VERSION", "dev")
	t.Setenv("DATABASUS_INSTALLATION_METHOD", "")
	host := newDesktopHost(t, true)
	host.version = "dev"
	host.install(t, "desktop-transfer")
	stop := host.launch(t)
	team := host.createTeamInWorkspace(t, "Transferred "+uuid.NewString())
	root := team.Owner.Client
	workspace := team.Workspace
	original, err := root.GetInstanceSettingsWithResponse(t.Context())
	require.NoError(t, err)
	require.Contains(t, original.JSON200.InstallationType, "desktop-")
	backup := waitForDesktopBackup(t, root, team.StorageID)
	require.NotEmpty(t, backup.Copies)
	token, err := root.CreateInstanceBackupDownloadTokenWithResponse(t.Context(), backup.Id,
		apiclient.InstanceBackupDownloadTokenCreate{CopyId: backup.Copies[0].Id})
	require.NoError(t, err)
	require.NotNil(t, token.JSON201, string(token.Body))
	download, err := root.DownloadInstanceBackupWithResponse(
		t.Context(),
		&apiclient.DownloadInstanceBackupParams{Token: token.JSON201.Token},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, download.StatusCode())
	source := recoverySource{
		archive:   download.Body,
		masterKey: readHostFile(t, filepath.Join(host.dataDirectory, "secret.key")),
		rootEmail: team.Owner.Email,
	}
	stop()

	target := startRebuildingServer(t, newOperatorHost(t), testdb.Open(t))
	targetRoot, _ := target.signUp(t)
	recoveryID := target.prepareRecovery(t, targetRoot, source)
	accepted := applyTargetRecovery(t, targetRoot, recoveryID)
	require.Equal(t, http.StatusAccepted, accepted.StatusCode(), string(accepted.Body))
	restored := target.waitForSignIn(t, signInCredentials{email: source.rootEmail, password: targetRootPassword})
	workspaces, err := restored.ListWorkspacesWithResponse(t.Context(), nil)
	require.NoError(t, err)
	require.NotNil(t, workspaces.JSON200)
	var names []string
	for _, item := range workspaces.JSON200.Items {
		names = append(names, item.Name)
	}
	require.Contains(t, names, workspace.Name)
	options, err := target.newClient(t).GetSignInOptionsWithResponse(t.Context())
	require.NoError(t, err)
	settings, err := restored.GetInstanceSettingsWithResponse(t.Context())
	require.NoError(t, err)
	require.Equal(t, target.environment.Config.InstallationType, options.JSON200.InstallationType)
	require.Equal(t, options.JSON200.InstallationType, settings.JSON200.InstallationType)
	require.Contains(t, settings.JSON200.InstallationType, "server-")
}
