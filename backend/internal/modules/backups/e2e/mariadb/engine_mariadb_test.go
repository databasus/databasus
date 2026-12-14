package mariadb

import (
	"testing"

	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func getMariadbVersions() []struct {
	name                string
	version             apiclient.MariadbVersion
	image               string
	isRunningExclusions bool
} {
	return []struct {
		name                string
		version             apiclient.MariadbVersion
		image               string
		isRunningExclusions bool
	}{
		{"MariaDB 5.5", apiclient.MariadbVersionN55, "mariadb:5.5", false},
		{"MariaDB 10.1", apiclient.MariadbVersionN101, "mariadb:10.1", false},
		{"MariaDB 10.6", apiclient.MariadbVersionN106, "mariadb:10.6", false},
		{"MariaDB 10.11", apiclient.MariadbVersionN1011, "mariadb:10.11", true},
		{"MariaDB 11.1.2", apiclient.MariadbVersionN114, "mariadb:11.1.2", false},
		{"MariaDB 11.4", apiclient.MariadbVersionN114, "mariadb:11.4", true},
		{"MariaDB 11.8", apiclient.MariadbVersionN118, "mariadb:11.8", false},
		{"MariaDB 12.0", apiclient.MariadbVersionN120, "mariadb:12.0", false},
		{"MariaDB 13.0", apiclient.MariadbVersionN130, "mariadb:13.0", true},
	}
}

// TestBackupAndRestoreMariadb boots each supported version once and runs every scenario against it,
// so only one server of the matrix is alive at a time.
//
//nolint:tparallel // Each version's scenarios share one server, and a version stops before the next starts.
func TestBackupAndRestoreMariadb(t *testing.T) {
	t.Parallel()

	for _, mariadbVersion := range getMariadbVersions() {
		t.Run(mariadbVersion.name, func(t *testing.T) {
			getEndpoint := containers.NewVersionServer(t, mariadbVersion.image, containers.StartMariadb)
			if mariadbVersion.image == "mariadb:11.1.2" {
				t.Run(
					"preserves encrypted SQL when note directives contain spaces",
					func(t *testing.T) { testEncryptedMariadbRestore(t, getEndpoint(t)) },
				)
				t.Run(
					"reports an unknown variable when the dump body contains invalid SQL",
					func(t *testing.T) { testInvalidDump(t, getEndpoint(t)) },
				)
			}

			t.Run("restores the rows", func(t *testing.T) {
				testMariadbRowsRestored(t, getEndpoint(t), mariadbVersion.version, apiclient.BackupEncryptionNONE)
			})
			t.Run("restores the rows of an encrypted backup", func(t *testing.T) {
				testMariadbRowsRestored(t, getEndpoint(t), mariadbVersion.version, apiclient.BackupEncryptionENCRYPTED)
			})
			t.Run("restores the rows of a backup taken by a limited user", func(t *testing.T) {
				testMariadbLimitedUserBackupRestored(t, getEndpoint(t), mariadbVersion.version)
			})
			t.Run("restores escaped text, a procedure and a trigger", func(t *testing.T) {
				testMariadbNotesWithRoutinesRestored(t, getEndpoint(t), mariadbVersion.version)
			})
			t.Run("restores only the selected tables with the routines and events and keeps other target tables",
				func(t *testing.T) {
					testMariadbTableSelectionRestored(t, getEndpoint(t), mariadbVersion.version)
				})
			t.Run("fails the backup and names the table after an included table is dropped", func(t *testing.T) {
				testMariadbDroppedIncludedTableFailsBackup(t, getEndpoint(t), mariadbVersion.version)
			})

			if !mariadbVersion.isRunningExclusions {
				return
			}

			t.Run("leaves out an excluded table", func(t *testing.T) {
				testMariadbExcludedTableLeftOut(t, getEndpoint(t), mariadbVersion.version)
			})
			t.Run("leaves out the events when the dump excludes them", func(t *testing.T) {
				testMariadbExcludedEventsLeftOut(t, getEndpoint(t), mariadbVersion.version)
			})
		})
	}
}

func TestBackupAndRestoreMariadbOverTls(t *testing.T) {
	t.Parallel()

	t.Run("restores the rows over a connection that requires TLS", func(t *testing.T) {
		t.Parallel()

		require.NoError(t, enginetest.RegisterSkipVerifyMysqlTLSConfig())

		endpoint := containers.StartMariadbSSL(t, "mariadb:11.8")
		server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MariadbRootPassword,
			"tls="+enginetest.SkipVerifyMysqlTLSConfigName)
		server.CreateTestDataTable(t)

		settings := server.NewMariadbSettings(apiclient.MariadbVersionN118)
		settings.IsHttps = true

		tm := enginetest.NewTeam(t)
		backup := tm.BackUp(t, tm.CreateDatabase(t, settings).Id, apiclient.BackupEncryptionNONE)

		restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mariadb_ssl")
		target := server.NewMariadbTarget(restoredDatabaseName)
		target.IsHttps = true
		tm.Restore(t, backup.Id, toMariadbRestoreTarget(t, target))

		enginetest.VerifyMysqlFamilyRows(t, server.Admin, restoredDB)
	})
}

func TestBackupAndRestoreMariadbOverSshTunnel(t *testing.T) {
	t.Parallel()

	t.Run("restores the rows through the bastion", func(t *testing.T) {
		t.Parallel()

		topology := containers.StartMariadbBehindSSHBastion(t, "mariadb:11.4")
		server := enginetest.ConnectToMysqlFamily(
			t,
			enginetest.OpenForwardedEndpoint(t, topology),
			containers.MariadbRootPassword,
			"",
		)
		server.CreateTestDataTable(t)

		bastionServer := enginetest.MysqlFamilyServer{
			Endpoint: topology.Database, RootPassword: containers.MariadbRootPassword,
			DSNOptions: "", Admin: nil,
		}
		settings := bastionServer.NewMariadbSettings(apiclient.MariadbVersionN114)
		settings.SshTunnel = enginetest.NewBastionSSHTunnelSettings(topology)

		tm := enginetest.NewTeam(t)
		backup := tm.BackUp(t, tm.CreateDatabase(t, settings).Id, apiclient.BackupEncryptionNONE)

		restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mariadb_ssh_tunnel")
		target := bastionServer.NewMariadbTarget(restoredDatabaseName)
		target.SshTunnel = enginetest.NewBastionSSHTunnelSettings(topology)
		tm.Restore(t, backup.Id, toMariadbRestoreTarget(t, target))

		enginetest.VerifyMysqlFamilyRows(t, server.Admin, restoredDB)
	})
}

func TestBackupMariadbToFailingStorage(t *testing.T) {
	t.Parallel()

	t.Run("fails the backup without hanging when the upload fails", func(t *testing.T) {
		t.Parallel()

		server := enginetest.ConnectToMysqlFamily(
			t,
			containers.StartMariadb(t, "mariadb:10.11"),
			containers.MariadbRootPassword,
			"",
		)
		server.CreateTestDataTable(t)

		tm := enginetest.NewTeam(t)
		database := tm.CreateDatabase(t, server.NewMariadbSettings(apiclient.MariadbVersionN1011))

		tm.RequireBackupFailsWithoutHanging(t, database.Id)
	})
}

func TestStartMariadbRestoreVersionCheck(t *testing.T) {
	t.Parallel()

	server := enginetest.ConnectToMysqlFamily(
		t,
		containers.StartMariadb(t, "mariadb:10.11"),
		containers.MariadbRootPassword,
		"",
	)
	server.CreateTestDataTable(t)

	tm := enginetest.NewTeam(t)
	database := tm.CreateDatabase(t, server.NewMariadbSettings(apiclient.MariadbVersionN1011))
	backup := tm.BackUp(t, database.Id, apiclient.BackupEncryptionNONE)
	restoredDatabaseName, _ := server.CreateRestoreDatabase(t, "restored_mariadb_version")

	tm.RequireRestoreVersionCheck(t, enginetest.RestoreVersionCheck{
		BackupID:      backup.Id,
		Target:        toMariadbRestoreTarget(t, server.NewMariadbTarget(restoredDatabaseName)),
		TargetVersion: "10.11",
		NewerVersion:  "99.0",
	})
}

func testMariadbRowsRestored(
	t *testing.T,
	endpoint containers.Endpoint,
	version apiclient.MariadbVersion,
	encryption apiclient.BackupEncryption,
) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MariadbRootPassword, "")
	server.CreateTestDataTable(t)

	var payload []byte

	if version == apiclient.MariadbVersionN114 {
		payload = insertBinaryPayload(t, server)
	}

	tm := enginetest.NewTeam(t)
	backup := tm.BackUp(t, tm.CreateDatabase(t, server.NewMariadbSettings(version)).Id, encryption)

	assert.Equal(t, encryption, backup.Encryption)
	downloaded := tm.RequireBackupSizeMatchesDownload(t, backup)

	if payload != nil {
		dump := decodeDump(t, downloaded)

		for _, directive := range []string{saveNotes, resetNotes} {
			require.Contains(t, string(dump), "\n"+directive+"\n")
		}
	}

	restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mariadb")
	tm.Restore(t, backup.Id, toMariadbRestoreTarget(t, server.NewMariadbTarget(restoredDatabaseName)))

	assert.Equal(t, 1, enginetest.CountMysqlFamilyTables(t, restoredDB, restoredDatabaseName, "test_data"),
		"test_data is restored")
	enginetest.VerifyMysqlFamilyRows(t, server.Admin, restoredDB)

	if payload != nil {
		var restored []byte
		require.NoError(t, restoredDB.GetContext(t.Context(), &restored, "SELECT payload FROM binary_data"))
		assert.Equal(t, payload, restored)
		assert.Equal(t, downloaded, tm.DownloadBackup(t, backup.Id))
	}
}

func testMariadbNotesWithRoutinesRestored(
	t *testing.T,
	endpoint containers.Endpoint,
	version apiclient.MariadbVersion,
) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MariadbRootPassword, "")
	server.CreateNotesWithRoutines(t)

	tm := enginetest.NewTeam(t)
	backup := tm.BackUp(t, tm.CreateDatabase(t, server.NewMariadbSettings(version)).Id, apiclient.BackupEncryptionNONE)

	restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mariadb_notes")
	tm.Restore(t, backup.Id, toMariadbRestoreTarget(t, server.NewMariadbTarget(restoredDatabaseName)))

	enginetest.VerifyNotesWithRoutinesRestored(t, restoredDB)
}

func testMariadbLimitedUserBackupRestored(
	t *testing.T,
	endpoint containers.Endpoint,
	version apiclient.MariadbVersion,
) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MariadbRootPassword, "")
	server.CreateTestDataTable(t)

	tm := enginetest.NewTeam(t)
	database := tm.CreateDatabase(t, server.NewMariadbSettings(version))

	limitedUser := tm.CreateLimitedUser(t, database)
	assert.NotEmpty(t, limitedUser.Username)
	assert.NotEmpty(t, limitedUser.Password)

	settings, err := database.Settings.AsMariadbSettings()
	require.NoError(t, err)

	settings.Username = limitedUser.Username
	settings.Password = &limitedUser.Password

	limitedDatabase := tm.UpdateDatabaseSettings(t, database, settings)
	backup := tm.BackUp(t, limitedDatabase.Id, apiclient.BackupEncryptionNONE)

	restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mariadb_readonly")
	tm.Restore(t, backup.Id, toMariadbRestoreTarget(t, server.NewMariadbTarget(restoredDatabaseName)))

	assert.Equal(t, 1, enginetest.CountMysqlFamilyTables(t, restoredDB, restoredDatabaseName, "test_data"),
		"test_data is restored")
	enginetest.VerifyMysqlFamilyRows(t, server.Admin, restoredDB)
}

func testMariadbExcludedTableLeftOut(t *testing.T, endpoint containers.Endpoint, version apiclient.MariadbVersion) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MariadbRootPassword, "")
	server.CreateTestDataTable(t)
	server.CreateExtraTable(t)

	settings := server.NewMariadbSettings(version)
	settings.ExcludeTables = []string{"\nextra_table"}

	tm := enginetest.NewTeam(t)
	backup := tm.BackUp(t, tm.CreateDatabase(t, settings).Id, apiclient.BackupEncryptionNONE)

	restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mariadb_excl_tables")
	tm.Restore(t, backup.Id, toMariadbRestoreTarget(t, server.NewMariadbTarget(restoredDatabaseName)))

	assert.Equal(t, 1, enginetest.CountMysqlFamilyTables(t, restoredDB, restoredDatabaseName, "test_data"),
		"test_data is restored")
	assert.Equal(t, 0, enginetest.CountMysqlFamilyTables(t, restoredDB, restoredDatabaseName, "extra_table"),
		"the excluded extra_table is left out")
}

func testMariadbExcludedEventsLeftOut(t *testing.T, endpoint containers.Endpoint, version apiclient.MariadbVersion) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MariadbRootPassword, "")
	server.CreateTestDataTable(t)
	server.Execute(t, `
		CREATE EVENT IF NOT EXISTS test_event
		ON SCHEDULE EVERY 1 DAY
		DO BEGIN
			INSERT INTO test_data (name, value) VALUES ('event_test', 999);
		END`)
	server.CleanUp(t, "DROP EVENT IF EXISTS test_event")

	settings := server.NewMariadbSettings(version)
	settings.IsExcludeEvents = true

	tm := enginetest.NewTeam(t)
	backup := tm.BackUp(t, tm.CreateDatabase(t, settings).Id, apiclient.BackupEncryptionNONE)

	restoredDatabaseName, restoredDB := server.CreateRestoreDatabase(t, "restored_mariadb_no_events")
	tm.Restore(t, backup.Id, toMariadbRestoreTarget(t, server.NewMariadbTarget(restoredDatabaseName)))

	assert.Equal(t, 1, enginetest.CountMysqlFamilyTables(t, restoredDB, restoredDatabaseName, "test_data"),
		"test_data is restored")
	enginetest.VerifyMysqlFamilyRows(t, server.Admin, restoredDB)

	var eventCount int
	require.NoError(t, restoredDB.GetContext(t.Context(), &eventCount,
		"SELECT COUNT(*) FROM information_schema.events WHERE event_schema = ? AND event_name = 'test_event'",
		restoredDatabaseName))
	assert.Equal(t, 0, eventCount, "test_event is left out when the dump excludes events")
}

func toMariadbRestoreTarget(t *testing.T, target apiclient.MariadbRestoreTarget) apiclient.RestoreTarget {
	t.Helper()

	var restoreTarget apiclient.RestoreTarget
	require.NoError(t, restoreTarget.FromMariadbRestoreTarget(target))

	return restoreTarget
}

func testMariadbTableSelectionRestored(t *testing.T, endpoint containers.Endpoint, version apiclient.MariadbVersion) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MariadbRootPassword, "")
	server.CreateTableSelectionObjects(t)

	settings := server.NewMariadbSettings(version)
	settings.IncludeTables = &[]string{
		enginetest.SelectionOrdersTable, enginetest.SelectionItemsTable, enginetest.SelectionPaymentsTable,
	}
	settings.ExcludeTables = []string{enginetest.SelectionPaymentsTable}

	tm := enginetest.NewTeam(t)
	backup := tm.BackUp(t, tm.CreateDatabase(t, settings).Id, apiclient.BackupEncryptionNONE)

	restoredDatabaseName, restoredDB := server.CreateTableSelectionTarget(t, "restored_mariadb_selection")
	tm.Restore(t, backup.Id, toMariadbRestoreTarget(t, server.NewMariadbTarget(restoredDatabaseName)))

	enginetest.VerifyTableSelectionRestored(t, restoredDB, restoredDatabaseName)
}

func testMariadbDroppedIncludedTableFailsBackup(
	t *testing.T,
	endpoint containers.Endpoint,
	version apiclient.MariadbVersion,
) {
	t.Helper()

	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MariadbRootPassword, "")
	server.CreateTableSelectionObjects(t)

	settings := server.NewMariadbSettings(version)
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

const (
	saveNotes  = "/*M!100616 SET @OLD_NOTE_VERBOSITY=@@NOTE_VERBOSITY, NOTE_VERBOSITY=0 */;"
	resetNotes = "/*M!100616 SET NOTE_VERBOSITY=@OLD_NOTE_VERBOSITY */;"
)

func insertBinaryPayload(t *testing.T, server enginetest.MysqlFamilyServer) []byte {
	t.Helper()
	server.Execute(t, "CREATE TABLE binary_data (payload BLOB)")
	server.CleanUp(t, "DROP TABLE binary_data")

	payload := make([]byte, 256)
	for index := range payload {
		payload[index] = byte(index)
	}
	payload = append(payload, saveNotes+"\r\n"+resetNotes...)

	_, err := server.Admin.ExecContext(t.Context(), "INSERT INTO binary_data VALUES (?)", payload)
	require.NoError(t, err)

	var source []byte
	require.NoError(t, server.Admin.GetContext(t.Context(), &source, "SELECT payload FROM binary_data"))
	require.Equal(t, payload, source)

	return payload
}

func testInvalidDump(t *testing.T, endpoint containers.Endpoint) {
	t.Helper()
	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MariadbRootPassword, "")
	server.CreateTestDataTable(t)
	tm := enginetest.NewTeam(t)
	backup := tm.BackUp(
		t,
		tm.CreateDatabase(t, server.NewMariadbSettings(apiclient.MariadbVersionN114)).Id,
		apiclient.BackupEncryptionNONE,
	)

	encoder, err := zstd.NewWriter(nil)
	require.NoError(t, err)
	defer func() { require.NoError(t, encoder.Close()) }()
	tm.App.DamageLocalBackup(
		t,
		backup.Id,
		encoder.EncodeAll([]byte("SELECT 1;\nSET unknown_restore_setting=0;\n"), nil),
	)

	databaseName, _ := server.CreateRestoreDatabase(t, "invalid_body")

	target := toMariadbRestoreTarget(t, server.NewMariadbTarget(databaseName))
	restore := tm.RestoreAndWait(t, backup.Id, target)

	require.Equal(t, apiclient.RestoreStatusFAILED, restore.Status)
	require.NotNil(t, restore.FailMessage)
	assert.Contains(t, *restore.FailMessage, "1193")
	assert.Contains(t, *restore.FailMessage, "unknown_restore_setting")
}

func decodeDump(t *testing.T, compressed []byte) []byte {
	t.Helper()
	decoder, err := zstd.NewReader(nil)
	require.NoError(t, err)
	defer decoder.Close()

	dump, err := decoder.DecodeAll(compressed, nil)
	require.NoError(t, err)

	return dump
}
