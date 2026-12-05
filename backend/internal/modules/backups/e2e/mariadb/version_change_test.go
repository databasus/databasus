package mariadb

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestMariadbVersionChange(t *testing.T) {
	t.Parallel()

	mariadb1011Server := connectToMariadbServer(t, containers.StartMariadb(t, "mariadb:10.11"))
	mariadb114Server := connectToMariadbServer(t, containers.StartMariadb(t, "mariadb:11.4"))

	for _, versionSwitch := range []struct {
		name            string
		firstServer     enginetest.MysqlFamilyServer
		firstVersion    apiclient.MariadbVersion
		laterServer     enginetest.MysqlFamilyServer
		expectedVersion string
	}{
		{
			name:            "records 11.4 and restores the earlier backup onto 10.11 after an upgrade from 10.11",
			firstServer:     mariadb1011Server,
			firstVersion:    apiclient.MariadbVersionN1011,
			laterServer:     mariadb114Server,
			expectedVersion: "11.4",
		},
		{
			name:            "records 10.11 and restores the earlier backup onto 11.4 after a downgrade from 11.4",
			firstServer:     mariadb114Server,
			firstVersion:    apiclient.MariadbVersionN114,
			laterServer:     mariadb1011Server,
			expectedVersion: "10.11",
		},
	} {
		t.Run(versionSwitch.name, func(t *testing.T) {
			t.Parallel()
			proxy := containers.StartSwitchableProxy(t, versionSwitch.firstServer.Endpoint)
			settings := newMariadbSettings(versionSwitch.firstServer, versionSwitch.firstVersion)
			settings.Host = proxy.Endpoint.Host
			settings.Port = proxy.Endpoint.Port
			tm := enginetest.NewTeam(t)
			database := tm.CreateDatabase(t, settings)
			earlierBackup := tm.BackUp(t, database.Id, apiclient.BackupEncryptionNONE)

			proxy.SwitchTarget(versionSwitch.laterServer.Endpoint)
			laterBackup := tm.BackUp(t, database.Id, apiclient.BackupEncryptionNONE)

			assert.Equal(t, apiclient.LogicalBackupStatusCOMPLETED, laterBackup.Status)
			recordedSettings, err := tm.GetDatabase(t, database.Id).Settings.AsMariadbSettings()
			require.NoError(t, err)
			require.NotNil(t, recordedSettings.Version)
			assert.Equal(t, versionSwitch.expectedVersion, string(*recordedSettings.Version))

			restoredDatabaseName, restoredDB := versionSwitch.firstServer.CreateRestoreDatabase(t,
				"restored_mariadb_version_change")
			tm.Restore(t, earlierBackup.Id,
				toMariadbRestoreTarget(t, newMariadbTarget(versionSwitch.firstServer, restoredDatabaseName)))
			enginetest.VerifyMysqlFamilyRows(t, versionSwitch.firstServer.Admin, restoredDB)
		})
	}
}

func connectToMariadbServer(t *testing.T, endpoint containers.Endpoint) enginetest.MysqlFamilyServer {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MariadbRootPassword, "")
	server.CreateTestDataTable(t)

	return server
}
