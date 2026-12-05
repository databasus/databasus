package mysql

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestMysqlVersionChange(t *testing.T) {
	t.Parallel()

	mysql80Server := connectToMysqlServer(t, containers.StartMysql(t, "mysql:8.0"))
	mysql84Server := connectToMysqlServer(t, containers.StartMysql(t, "mysql:8.4"))

	t.Run("records 8.4 and backs up with its client after an upgrade from 8.0", func(t *testing.T) {
		t.Parallel()
		switched := newSwitchedMysqlDatabase(t, mysql80Server, apiclient.MysqlVersionN80)

		switched.proxy.SwitchTarget(mysql84Server.Endpoint)
		backup := switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

		assert.Equal(t, "8.4", switched.getRecordedVersion(t))
		restoredDatabaseName, restoredDB := mysql84Server.CreateRestoreDatabase(t, "restored_mysql_upgrade")
		switched.tm.Restore(t, backup.Id, toMysqlRestoreTarget(t, newMysqlTarget(mysql84Server, restoredDatabaseName)))
		enginetest.VerifyMysqlFamilyRows(t, mysql84Server.Admin, restoredDB)
	})

	t.Run("records 8.0 after a downgrade from 8.4 and refuses the 8.4 backup onto 8.0", func(t *testing.T) {
		t.Parallel()
		switched := newSwitchedMysqlDatabase(t, mysql84Server, apiclient.MysqlVersionN84)
		newerBackup := switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

		switched.proxy.SwitchTarget(mysql80Server.Endpoint)
		switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

		assert.Equal(t, "8.0", switched.getRecordedVersion(t))
		restoredDatabaseName, _ := mysql80Server.CreateRestoreDatabase(t, "restored_mysql_downgrade")
		response, err := switched.tm.Owner.Client.StartRestoreWithResponse(t.Context(), apiclient.RestoreStart{
			BackupId: newerBackup.Id,
			Target:   toMysqlRestoreTarget(t, newMysqlTarget(mysql80Server, restoredDatabaseName)),
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusBadRequest, response.StatusCode(), string(response.Body))
		assert.Contains(t, string(response.Body), "MySQL 8.4")
		assert.Contains(t, string(response.Body), "MySQL 8.0")
	})

	t.Run("fails the backup and keeps 8.0 when the address reaches a MariaDB 11.4 server", func(t *testing.T) {
		t.Parallel()
		mariadbServer := enginetest.ConnectToMysqlFamily(t, containers.StartMariadb(t, "mariadb:11.4"),
			containers.MariadbRootPassword, "")
		switched := newSwitchedMysqlDatabase(t, mysql80Server, apiclient.MysqlVersionN80)

		switched.proxy.SwitchTarget(mariadbServer.Endpoint)
		switched.tm.EnableBackups(t, switched.database.Id, switched.tm.StorageID, apiclient.BackupEncryptionNONE)
		failedBackup := switched.tm.WaitForBackupOutcome(t, switched.tm.StartBackup(t, switched.database.Id).Id)

		require.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)
		require.NotNil(t, failedBackup.FailMessage)
		assert.Contains(t, *failedBackup.FailMessage,
			"unsupported MySQL major version: 11 (supported: 5.x, 8.x, 9.x, 26.x)")
		assert.Equal(t, "8.0", switched.getRecordedVersion(t))
		assert.Empty(t, switched.tm.ListAuthorlessAuditMessages(t))
	})
}

// switchedMysqlDatabase is a database saved with the address of a proxy, behind which the test
// replaces one server by another. Every server holds the same test_data table.
type switchedMysqlDatabase struct {
	tm       enginetest.Team
	proxy    containers.SwitchableProxy
	database apiclient.Database
}

func connectToMysqlServer(t *testing.T, endpoint containers.Endpoint) enginetest.MysqlFamilyServer {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MysqlRootPassword, "")
	server.CreateTestDataTable(t)

	return server
}

func newSwitchedMysqlDatabase(
	t *testing.T,
	firstServer enginetest.MysqlFamilyServer,
	version apiclient.MysqlVersion,
) switchedMysqlDatabase {
	t.Helper()

	proxy := containers.StartSwitchableProxy(t, firstServer.Endpoint)
	settings := newMysqlSettings(firstServer, version)
	settings.Host = proxy.Endpoint.Host
	settings.Port = proxy.Endpoint.Port

	tm := enginetest.NewTeam(t)

	return switchedMysqlDatabase{tm: tm, proxy: proxy, database: tm.CreateDatabase(t, settings)}
}

func (d switchedMysqlDatabase) getRecordedVersion(t *testing.T) string {
	t.Helper()

	settings, err := d.tm.GetDatabase(t, d.database.Id).Settings.AsMysqlSettings()
	require.NoError(t, err)
	require.NotNil(t, settings.Version)

	return string(*settings.Version)
}
