package backups_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

const filesSourceContent = "the uploaded attachment"

func startFilesSource(t *testing.T) containers.SqliteHost {
	t.Helper()

	host := containers.StartSqliteHost(t, containers.SqliteHostSpec{
		Distribution:       containers.SqliteHostDebian,
		IsSqlite3Installed: false,
		ReportedPlatform:   "",
		IsOwnerHomeNoexec:  false,
	})
	host.RunAsRoot(t, "mkdir -p /srv/app/attachments && printf '"+filesSourceContent+"' > /srv/app/attachments/a.txt")

	return host
}

func (tm team) createFilesDatabase(t *testing.T, host containers.SqliteHost) uuid.UUID {
	t.Helper()

	var settings apiclient.DatabaseSettings
	require.NoError(t, settings.FromFilesSettings(apiclient.FilesSettings{
		Type: apiclient.FilesSettingsTypeFILES,
		SshConnection: apiclient.SshConnectionSettings{
			Host:                 host.Endpoint.Host,
			Port:                 host.Endpoint.Port,
			Username:             containers.SqliteHostOwner,
			AuthType:             apiclient.SshAuthTypePASSWORD,
			Password:             new(containers.SqliteHostPassword),
			PrivateKey:           nil,
			PrivateKeyPassphrase: nil,
		},
		Paths:             []string{"/srv/app"},
		ExclusionPatterns: []string{},
	}))

	return apptest.CreateDatabase(t, tm.owner, tm.workspace.Id, settings).Id
}

func completeFilesBackup(
	t *testing.T,
	tm team,
	host containers.SqliteHost,
	encryption apiclient.BackupEncryption,
) apiclient.LogicalBackup {
	t.Helper()

	databaseID := tm.createFilesDatabase(t, host)
	saveLogicalBackupSettings(t, tm.owner, databaseID, tm.createLocalStorage(t), newLogicalBackupSettings(), encryption)

	return completeRestorableBackup(t, tm.owner, databaseID)
}
