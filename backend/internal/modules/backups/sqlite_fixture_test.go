package backups_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	sqliteengine "databasus-backend/internal/engines/sqlite"
	"databasus-backend/internal/engines/sqlite/sqlitetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

const sqliteSourcePath = "/srv/app.db"

// sqliteSource is a server holding one SQLite database at sqliteSourcePath, and the reader builds a
// team needs to back it up.
type sqliteSource struct {
	host            containers.SqliteHost
	builds          sqliteengine.ReaderBuilds
	databaseContent []byte
}

func startSqliteSource(t *testing.T) sqliteSource {
	t.Helper()

	host := containers.StartSqliteHost(t, containers.SqliteHostSpec{
		Distribution:       containers.SqliteHostDebian,
		IsSqlite3Installed: false,
		ReportedPlatform:   "",
		IsOwnerHomeNoexec:  false,
	})
	builds := sqlitetest.BuildReaderBuilds(t, host)
	databaseContent := sqlitetest.CreateDatabaseContent(t, 1000)
	host.PutFile(t, databaseContent, sqliteSourcePath, containers.SqliteHostOwner, 0o640)

	return sqliteSource{host: host, builds: builds, databaseContent: databaseContent}
}

func newSqliteTeam(t *testing.T, source sqliteSource) team {
	t.Helper()

	return newTeam(t, apptest.WithSqliteReaderBuildsDir(source.builds.Dir))
}

func (tm team) createSqliteDatabase(t *testing.T, source sqliteSource) uuid.UUID {
	t.Helper()

	var settings apiclient.DatabaseSettings
	require.NoError(t, settings.FromSqliteSettings(apiclient.SqliteSettings{
		Type: apiclient.SqliteSettingsTypeSQLITE,
		SshConnection: apiclient.SshConnectionSettings{
			Host:                 source.host.Endpoint.Host,
			Port:                 source.host.Endpoint.Port,
			Username:             containers.SqliteHostOwner,
			AuthType:             apiclient.SshAuthTypePASSWORD,
			Password:             new(containers.SqliteHostPassword),
			PrivateKey:           nil,
			PrivateKeyPassphrase: nil,
		},
		FilePath: sqliteSourcePath,
	}))

	return apptest.CreateDatabase(t, tm.owner, tm.workspace.Id, settings).Id
}

// completeSqliteBackup backs the source's database up into a local storage with the encryption and
// waits until the backup completes.
func completeSqliteBackup(
	t *testing.T,
	tm team,
	source sqliteSource,
	encryption apiclient.BackupEncryption,
) apiclient.LogicalBackup {
	t.Helper()

	databaseID := tm.createSqliteDatabase(t, source)
	saveLogicalBackupSettings(t, tm.owner, databaseID, tm.createLocalStorage(t), newLogicalBackupSettings(), encryption)

	return completeRestorableBackup(t, tm.owner, databaseID)
}
