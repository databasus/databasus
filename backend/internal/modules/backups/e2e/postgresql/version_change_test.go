package postgresql

import (
	"context"
	"errors"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	pgshared "databasus-backend/internal/engines/postgresql/shared"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

var errVersionQueryNotReached = errors.New("the backup has not asked for the server version yet")

func TestPostgresqlVersionChange(t *testing.T) {
	t.Parallel()

	postgresql18Server := connectToPostgresql(
		t,
		containers.StartPostgres(t, "postgres:18.0"),
		postgresqlPlainConnection,
	)
	otherPostgresql18Server := connectToPostgresql(t, containers.StartPostgres(t, "postgres:18"),
		postgresqlPlainConnection)
	postgresql19Server := connectToPostgresql(t, containers.StartPostgres(t, "postgres:19"), postgresqlPlainConnection)

	t.Run("records 19 and restores the backup onto 19 after an upgrade from 18", func(t *testing.T) {
		t.Parallel()
		switched := newSwitchedPostgresqlDatabase(t, postgresql18Server, postgresql19Server)

		switched.switchTo(postgresql19Server)
		backup := switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

		assert.Equal(t, "19", switched.getRecordedVersion(t))
		switched.requireRestoredMatchesSourceTable(t, backup, postgresql19Server)
	})

	t.Run("records 18 and restores the backup onto 18 after a downgrade from 19", func(t *testing.T) {
		t.Parallel()
		switched := newSwitchedPostgresqlDatabase(t, postgresql19Server, postgresql18Server)

		switched.switchTo(postgresql18Server)
		backup := switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

		assert.Equal(t, "18", switched.getRecordedVersion(t))
		switched.requireRestoredMatchesSourceTable(t, backup, postgresql18Server)
	})

	t.Run("restores an earlier 18 backup onto 18 after the upgrade to 19", func(t *testing.T) {
		t.Parallel()
		switched := newSwitchedPostgresqlDatabase(t, postgresql18Server, postgresql19Server)
		earlierBackup := switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

		switched.switchTo(postgresql19Server)
		switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

		switched.requireRestoredMatchesSourceTable(t, earlierBackup, postgresql18Server)
	})

	t.Run("writes one audit event without an author for the upgrade and none for the next backup", func(t *testing.T) {
		t.Parallel()
		switched := newSwitchedPostgresqlDatabase(t, postgresql18Server, postgresql19Server)

		switched.switchTo(postgresql19Server)
		switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)
		switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

		assert.Equal(t, []string{
			`Server version of database "` + switched.database.Name + `" changed from 18 to 19`,
		}, switched.tm.ListAuthorlessAuditMessages(t))
	})

	t.Run(
		"keeps 18 and writes no audit event after a minor update from 18.0 to a later 18 release",
		func(t *testing.T) {
			t.Parallel()
			switched := newSwitchedPostgresqlDatabase(t, postgresql18Server, otherPostgresql18Server)

			switched.switchTo(otherPostgresql18Server)
			switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

			assert.Equal(t, "18", switched.getRecordedVersion(t))
			assert.Empty(t, switched.tm.ListAuthorlessAuditMessages(t))
		},
	)

	t.Run("fails the backup and keeps 13 when the address reaches an unsupported 11 server", func(t *testing.T) {
		t.Parallel()
		postgresql13Server := connectToPostgresql(t, containers.StartPostgres(t, "postgres:13"),
			postgresqlPlainConnection)
		postgresql11Server := connectToPostgresql(t, containers.StartPostgres(t, "postgres:11"),
			postgresqlPlainConnection)
		switched := newSwitchedPostgresqlDatabase(t, postgresql13Server, postgresql11Server)

		switched.switchTo(postgresql11Server)
		switched.tm.EnableBackups(t, switched.database.Id, switched.tm.StorageID, apiclient.BackupEncryptionNONE)
		failedBackup := switched.tm.WaitForBackupOutcome(t, switched.tm.StartBackup(t, switched.database.Id).Id)

		require.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)
		require.NotNil(t, failedBackup.FailMessage)
		assert.Contains(t, *failedBackup.FailMessage, "PostgreSQL 11")
		assert.Contains(t, *failedBackup.FailMessage, pgshared.GetSupportedVersionRange())
		assert.Equal(t, "13", switched.getRecordedVersion(t))
		assert.Empty(t, switched.tm.ListAuthorlessAuditMessages(t))
	})

	t.Run("keeps the user's 17 server when the user saves it while the backup detects 19", func(t *testing.T) {
		t.Parallel()
		postgresql17Server := connectToPostgresql(t, containers.StartPostgres(t, "postgres:17"),
			postgresqlPlainConnection)
		switched := newSwitchedPostgresqlDatabase(t, postgresql18Server, postgresql19Server)
		userSettings := postgresql17Server.createSourceDatabaseSettings(t, switched.tableName)

		switched.switchTo(postgresql19Server)
		backup := switched.startBackupAndSaveDuringDetection(t, userSettings)

		assert.Equal(t, apiclient.LogicalBackupStatusCOMPLETED, backup.Status)
		assert.Equal(t, "17", switched.getRecordedVersion(t))
		assert.Equal(t, postgresql17Server.endpoint.Port, switched.getRecordedSettings(t).Port)
	})

	t.Run("records 19 and then 18 when the user saves another 18 server while the backup detects 19",
		func(t *testing.T) {
			t.Parallel()
			switched := newSwitchedPostgresqlDatabase(t, postgresql18Server, postgresql19Server)
			userSettings := otherPostgresql18Server.createSourceDatabaseSettings(t, switched.tableName)

			switched.switchTo(postgresql19Server)
			switched.startBackupAndSaveDuringDetection(t, userSettings)

			assert.Equal(t, "19", switched.getRecordedVersion(t))
			assert.Equal(t, otherPostgresql18Server.endpoint.Port, switched.getRecordedSettings(t).Port)

			nextBackup := switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

			assert.Equal(t, apiclient.LogicalBackupStatusCOMPLETED, nextBackup.Status)
			assert.Equal(t, "18", switched.getRecordedVersion(t))
		})
}

// switchedPostgresqlDatabase is a database saved with the address of a proxy, behind which the test
// replaces one PostgreSQL server by another. Every server holds a source database of the same name
// with the same table.
type switchedPostgresqlDatabase struct {
	tm           enginetest.Team
	proxy        *containers.PostgresProxy
	database     apiclient.Database
	databaseName string
	tableName    string
}

func newSwitchedPostgresqlDatabase(
	t *testing.T,
	firstServer postgresqlServer,
	laterServer postgresqlServer,
) switchedPostgresqlDatabase {
	t.Helper()

	databaseName := "source_" + enginetest.NewUniqueSuffix()
	tableName := "orders_" + enginetest.NewUniqueSuffix()

	for _, server := range []postgresqlServer{firstServer, laterServer} {
		server.createSourceDatabase(t, databaseName, tableName)
	}

	proxy := containers.StartPostgresProxy(t, firstServer.endpoint)
	settings := firstServer.newSettings()
	settings.Host = proxy.Endpoint.Host
	settings.Port = proxy.Endpoint.Port
	settings.Database = &databaseName

	tm := enginetest.NewTeam(t)

	return switchedPostgresqlDatabase{
		tm:           tm,
		proxy:        proxy,
		database:     tm.CreateDatabase(t, settings),
		databaseName: databaseName,
		tableName:    tableName,
	}
}

func (d switchedPostgresqlDatabase) switchTo(server postgresqlServer) {
	d.proxy.Route(containers.PostgresProxyRoute{
		SQLDestination:         server.endpoint,
		ReplicationDestination: server.endpoint,
	})
}

func (d switchedPostgresqlDatabase) getRecordedSettings(t *testing.T) apiclient.PostgresqlLogicalSettings {
	t.Helper()

	settings, err := d.tm.GetDatabase(t, d.database.Id).Settings.AsPostgresqlLogicalSettings()
	require.NoError(t, err)

	return settings
}

func (d switchedPostgresqlDatabase) getRecordedVersion(t *testing.T) string {
	t.Helper()

	settings := d.getRecordedSettings(t)
	require.NotNil(t, settings.Version)

	return string(*settings.Version)
}

func (d switchedPostgresqlDatabase) requireRestoredMatchesSourceTable(
	t *testing.T,
	backup apiclient.LogicalBackup,
	server postgresqlServer,
) {
	t.Helper()

	restoredDatabaseName, restoredDB := server.createRestoreDatabase(t, "restored_version_change")
	d.tm.Restore(t, backup.Id, toPostgresqlRestoreTarget(t, server.newTarget(restoredDatabaseName)))

	verifyPostgresqlRows(t, server.open(t, d.databaseName), restoredDB, d.tableName)
}

func (d switchedPostgresqlDatabase) startBackupAndSaveDuringDetection(
	t *testing.T,
	userSettings apiclient.PostgresqlLogicalSettings,
) apiclient.LogicalBackup {
	t.Helper()

	d.tm.EnableBackups(t, d.database.Id, d.tm.StorageID, apiclient.BackupEncryptionNONE)
	barrier := d.proxy.HoldCommand("SELECT version()")
	startedBackup := d.tm.StartBackup(t, d.database.Id)

	testwait.Until(t, "the backup asks for the server version", func(context.Context) error {
		select {
		case <-barrier.Reached:
			return nil
		default:
			return errVersionQueryNotReached
		}
	})

	d.tm.UpdateDatabaseSettings(t, d.database, userSettings)
	close(barrier.Release)

	return d.tm.WaitForBackupOutcome(t, startedBackup.Id)
}

func (s postgresqlServer) createSourceDatabase(t *testing.T, databaseName, tableName string) *sqlx.DB {
	t.Helper()

	s.execute(t, "CREATE DATABASE "+databaseName)
	s.cleanUp(t, "DROP DATABASE IF EXISTS "+databaseName+" WITH (FORCE)")

	sourceDB := s.open(t, databaseName)
	_, err := sourceDB.ExecContext(t.Context(), createAndFillPostgresqlTableQuery(tableName))
	require.NoError(t, err)

	return sourceDB
}

func (s postgresqlServer) createSourceDatabaseSettings(
	t *testing.T,
	tableName string,
) apiclient.PostgresqlLogicalSettings {
	t.Helper()

	databaseName := "user_source_" + enginetest.NewUniqueSuffix()
	s.createSourceDatabase(t, databaseName, tableName)

	settings := s.newSettings()
	settings.Database = &databaseName

	return settings
}
