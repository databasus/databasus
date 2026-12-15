package mysql

import (
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func getMysqlVersions() []struct {
	name    string
	version apiclient.MysqlVersion
	image   string
} {
	return []struct {
		name    string
		version apiclient.MysqlVersion
		image   string
	}{
		{"MySQL 5.7", apiclient.MysqlVersionN57, "mysql:5.7"},
		{"MySQL 8.0", apiclient.MysqlVersionN80, "mysql:8.0"},
		{"MySQL 8.4", apiclient.MysqlVersionN84, "mysql:8.4"},
		{"MySQL 9", apiclient.MysqlVersionN9, "mysql:9"},
		{"MySQL 26", apiclient.MysqlVersionN26, "mysql:26.7"},
	}
}

// TestBackupAndRestoreMysql boots each supported version once and runs every scenario against it,
// so only one server of the matrix is alive at a time.
//
//nolint:tparallel // Each version's scenarios share one server, and a version stops before the next starts.
func TestBackupAndRestoreMysql(t *testing.T) {
	t.Parallel()

	for _, mysqlVersion := range getMysqlVersions() {
		t.Run(mysqlVersion.name, func(t *testing.T) {
			getEndpoint := containers.NewVersionServer(t, mysqlVersion.image, containers.StartMysql)

			t.Run("restores the rows", func(t *testing.T) {
				testMysqlRowsRestored(t, getEndpoint(t), mysqlVersion.version, apiclient.BackupEncryptionNONE)
			})
			t.Run("restores the rows of an encrypted backup", func(t *testing.T) {
				testMysqlRowsRestored(t, getEndpoint(t), mysqlVersion.version, apiclient.BackupEncryptionENCRYPTED)
			})
			t.Run("leaves out an excluded table", func(t *testing.T) {
				testMysqlExcludedTableLeftOut(t, getEndpoint(t), mysqlVersion.version)
			})
			t.Run("restores the rows of a backup taken by a limited user", func(t *testing.T) {
				testMysqlLimitedUserBackupRestored(t, getEndpoint(t), mysqlVersion.version)
			})
			t.Run("restores escaped text, a procedure and a trigger", func(t *testing.T) {
				testMysqlNotesWithRoutinesRestored(t, getEndpoint(t), mysqlVersion.version)
			})
			t.Run("restores only the selected tables with the routines and events and keeps other target tables",
				func(t *testing.T) {
					testMysqlTableSelectionRestored(t, getEndpoint(t), mysqlVersion.version)
				})
			t.Run("fails the backup and names the table after an included table is dropped", func(t *testing.T) {
				testMysqlDroppedIncludedTableFailsBackup(t, getEndpoint(t), mysqlVersion.version)
			})
		})
	}
}

func TestBackupAndRestoreMysqlOverTls(t *testing.T) {
	t.Parallel()

	t.Run("restores the rows over a connection that requires TLS", func(t *testing.T) {
		t.Parallel()

		require.NoError(t, enginetest.RegisterSkipVerifyMysqlTLSConfig())

		endpoint := containers.StartMysqlSSL(t, "mysql:8.4")
		server := enginetest.ConnectToMysqlFamily(
			t,
			endpoint,
			containers.MysqlRootPassword,
			"tls="+enginetest.SkipVerifyMysqlTLSConfigName,
		)
		server.CreateTestDataTable(t)

		settings := server.NewMysqlSettings(apiclient.MysqlVersionN84)
		settings.IsHttps = true

		tm := enginetest.NewTeam(t)
		backup := tm.BackUp(t, tm.CreateDatabase(t, settings).Id, apiclient.BackupEncryptionNONE)

		restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mysql_ssl")
		target := server.NewMysqlTarget(restoredDatabaseName)
		target.IsHttps = true
		tm.Restore(t, backup.Id, toMysqlRestoreTarget(t, target))

		enginetest.VerifyMysqlFamilyRows(t, server.Admin, restoredDB)
	})
}

func TestBackupAndRestoreMysqlOverSshTunnel(t *testing.T) {
	t.Parallel()

	t.Run("restores the rows through the bastion", func(t *testing.T) {
		t.Parallel()

		topology := containers.StartMysqlBehindSSHBastion(t, "mysql:8.4")
		server := enginetest.ConnectToMysqlFamily(
			t,
			enginetest.OpenForwardedEndpoint(t, topology),
			containers.MysqlRootPassword,
			"",
		)
		server.CreateTestDataTable(t)

		bastionServer := enginetest.MysqlFamilyServer{
			Endpoint: topology.Database, RootPassword: containers.MysqlRootPassword,
			DSNOptions: "", Admin: nil,
		}
		settings := bastionServer.NewMysqlSettings(apiclient.MysqlVersionN84)
		settings.SshTunnel = enginetest.NewBastionSSHTunnelSettings(topology)

		tm := enginetest.NewTeam(t)
		backup := tm.BackUp(t, tm.CreateDatabase(t, settings).Id, apiclient.BackupEncryptionNONE)

		restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mysql_ssh_tunnel")
		target := bastionServer.NewMysqlTarget(restoredDatabaseName)
		target.SshTunnel = enginetest.NewBastionSSHTunnelSettings(topology)
		tm.Restore(t, backup.Id, toMysqlRestoreTarget(t, target))

		enginetest.VerifyMysqlFamilyRows(t, server.Admin, restoredDB)
	})
}

func TestBackupMysqlToFailingStorage(t *testing.T) {
	t.Parallel()

	t.Run("fails the backup without hanging when the upload fails", func(t *testing.T) {
		t.Parallel()

		server := enginetest.ConnectToMysqlFamily(
			t,
			containers.StartMysql(t, "mysql:8.0"),
			containers.MysqlRootPassword,
			"",
		)
		server.CreateTestDataTable(t)

		tm := enginetest.NewTeam(t)
		database := tm.CreateDatabase(t, server.NewMysqlSettings(apiclient.MysqlVersionN80))

		tm.RequireBackupFailsWithoutHanging(t, database.Id)
	})
}

func TestStartMysqlRestoreVersionCheck(t *testing.T) {
	t.Parallel()

	server := enginetest.ConnectToMysqlFamily(
		t,
		containers.StartMysql(t, "mysql:8.0"),
		containers.MysqlRootPassword,
		"",
	)
	server.CreateTestDataTable(t)

	tm := enginetest.NewTeam(t)
	database := tm.CreateDatabase(t, server.NewMysqlSettings(apiclient.MysqlVersionN80))
	backup := tm.BackUp(t, database.Id, apiclient.BackupEncryptionNONE)
	restoredDatabaseName, _ := server.CreateRestoreDatabase(t, "restored_mysql_version")

	tm.RequireRestoreVersionCheck(t, enginetest.RestoreVersionCheck{
		BackupID:      backup.Id,
		Target:        toMysqlRestoreTarget(t, server.NewMysqlTarget(restoredDatabaseName)),
		TargetVersion: "8.0",
		NewerVersion:  "99.0",
	})
}

func testMysqlRowsRestored(
	t *testing.T,
	endpoint containers.Endpoint,
	version apiclient.MysqlVersion,
	encryption apiclient.BackupEncryption,
) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MysqlRootPassword, "")
	server.CreateTestDataTable(t)

	tm := enginetest.NewTeam(t)
	backup := tm.BackUp(t, tm.CreateDatabase(t, server.NewMysqlSettings(version)).Id, encryption)

	assert.Equal(t, encryption, backup.Encryption)
	tm.RequireBackupSizeMatchesDownload(t, backup)

	restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mysql")
	tm.Restore(t, backup.Id, toMysqlRestoreTarget(t, server.NewMysqlTarget(restoredDatabaseName)))

	assert.Equal(t, 1, enginetest.CountMysqlFamilyTables(t, restoredDB, restoredDatabaseName, "test_data"),
		"test_data is restored")
	enginetest.VerifyMysqlFamilyRows(t, server.Admin, restoredDB)
}

func testMysqlExcludedTableLeftOut(t *testing.T, endpoint containers.Endpoint, version apiclient.MysqlVersion) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MysqlRootPassword, "")
	server.CreateTestDataTable(t)
	server.CreateExtraTable(t)

	settings := server.NewMysqlSettings(version)
	settings.ExcludeTables = []string{"\nextra_table"}

	tm := enginetest.NewTeam(t)
	backup := tm.BackUp(t, tm.CreateDatabase(t, settings).Id, apiclient.BackupEncryptionNONE)

	restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mysql_excl_tables")
	tm.Restore(t, backup.Id, toMysqlRestoreTarget(t, server.NewMysqlTarget(restoredDatabaseName)))

	assert.Equal(t, 1, enginetest.CountMysqlFamilyTables(t, restoredDB, restoredDatabaseName, "test_data"),
		"test_data is restored")
	assert.Equal(t, 0, enginetest.CountMysqlFamilyTables(t, restoredDB, restoredDatabaseName, "extra_table"),
		"the excluded extra_table is left out")
}

func testMysqlNotesWithRoutinesRestored(t *testing.T, endpoint containers.Endpoint, version apiclient.MysqlVersion) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MysqlRootPassword, "")
	server.CreateNotesWithRoutines(t)

	tm := enginetest.NewTeam(t)
	backup := tm.BackUp(t, tm.CreateDatabase(t, server.NewMysqlSettings(version)).Id, apiclient.BackupEncryptionNONE)

	restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mysql_notes")
	tm.Restore(t, backup.Id, toMysqlRestoreTarget(t, server.NewMysqlTarget(restoredDatabaseName)))

	enginetest.VerifyNotesWithRoutinesRestored(t, restoredDB)
}

func testMysqlLimitedUserBackupRestored(t *testing.T, endpoint containers.Endpoint, version apiclient.MysqlVersion) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MysqlRootPassword, "")
	server.CreateTestDataTable(t)

	tm := enginetest.NewTeam(t)
	database := tm.CreateDatabase(t, server.NewMysqlSettings(version))

	limitedUser := tm.CreateLimitedUser(t, database)
	assert.NotEmpty(t, limitedUser.Username)
	assert.NotEmpty(t, limitedUser.Password)

	settings, err := database.Settings.AsMysqlSettings()
	require.NoError(t, err)

	settings.Username = limitedUser.Username
	settings.Password = &limitedUser.Password

	limitedDatabase := tm.UpdateDatabaseSettings(t, database, settings)
	backup := tm.BackUp(t, limitedDatabase.Id, apiclient.BackupEncryptionNONE)

	restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mysql_readonly")
	tm.Restore(t, backup.Id, toMysqlRestoreTarget(t, server.NewMysqlTarget(restoredDatabaseName)))

	assert.Equal(t, 1, enginetest.CountMysqlFamilyTables(t, restoredDB, restoredDatabaseName, "test_data"),
		"test_data is restored")
	enginetest.VerifyMysqlFamilyRows(t, server.Admin, restoredDB)
}

func toMysqlRestoreTarget(t *testing.T, target apiclient.MysqlRestoreTarget) apiclient.RestoreTarget {
	t.Helper()

	var restoreTarget apiclient.RestoreTarget
	require.NoError(t, restoreTarget.FromMysqlRestoreTarget(target))

	return restoreTarget
}

func testMysqlTableSelectionRestored(t *testing.T, endpoint containers.Endpoint, version apiclient.MysqlVersion) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MysqlRootPassword, "")
	server.CreateTableSelectionObjects(t)

	settings := server.NewMysqlSettings(version)
	settings.IncludeTables = &[]string{
		enginetest.SelectionOrdersTable, enginetest.SelectionItemsTable, enginetest.SelectionPaymentsTable,
	}
	settings.ExcludeTables = []string{enginetest.SelectionPaymentsTable}

	tm := enginetest.NewTeam(t)
	backup := tm.BackUp(t, tm.CreateDatabase(t, settings).Id, apiclient.BackupEncryptionNONE)

	restoredDatabaseName, restoredDB := server.CreateTableSelectionTarget(t, "restored_mysql_selection")
	tm.Restore(t, backup.Id, toMysqlRestoreTarget(t, server.NewMysqlTarget(restoredDatabaseName)))

	enginetest.VerifyTableSelectionRestored(t, restoredDB, restoredDatabaseName)
}

func testMysqlDroppedIncludedTableFailsBackup(
	t *testing.T,
	endpoint containers.Endpoint,
	version apiclient.MysqlVersion,
) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MysqlRootPassword, "")
	server.CreateTableSelectionObjects(t)

	settings := server.NewMysqlSettings(version)
	settings.IncludeTables = &[]string{enginetest.SelectionOrdersTable}

	tm := enginetest.NewTeam(t)
	database := tm.CreateDatabase(t, settings)
	server.Execute(t, "DROP TABLE "+enginetest.SelectionOrdersTable)
	tm.EnableBackups(t, database.Id, tm.StorageID, apiclient.BackupEncryptionNONE)

	failedBackup := tm.WaitForBackupOutcome(t, tm.StartBackup(t, database.Id).Id)

	require.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)
	require.NotNil(t, failedBackup.FailMessage)
	assert.Contains(t, *failedBackup.FailMessage, enginetest.SelectionOrdersTable)
}
