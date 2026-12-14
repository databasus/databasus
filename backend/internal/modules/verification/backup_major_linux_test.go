package verification_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestLogicalVerificationBackupMajor(t *testing.T) {
	t.Parallel()

	claimCapacity := claimedCapacity{maxCPU: 8, maxConcurrentJobs: 2, maxDiskGb: 100}

	t.Run("assigns the backup's major to a manual verification after the database moved on", func(t *testing.T) {
		t.Parallel()
		team := newVerificationTeam(t)
		backup := team.backup(t)
		team.setBackupVersion(t, backup.Id, "17")
		agent := newClaimingAgent(t, team)

		started := team.start(t, backup.Id)

		assignment := requireAssignment(t, agent, claimCapacity)
		assert.Equal(t, started.Id, assignment.VerificationID)
		require.NotNil(t, assignment.Database.PostgresqlLogical)
		assert.Equal(t, "17", assignment.Database.PostgresqlLogical.Version)
	})

	t.Run("assigns the backup's major to an after-backup verification", func(t *testing.T) {
		t.Parallel()
		team := newVerificationTeam(t)
		team.enableSchedule(t, apiclient.VerificationScheduleTypeAFTERBACKUP)
		backup := team.backup(t)
		team.App.WaitForBackupRuns(t)
		team.setBackupVersion(t, backup.Id, "17")
		agent := newClaimingAgent(t, team)

		assignment := requireAssignment(t, agent, claimCapacity)

		require.NotNil(t, assignment.BackupID)
		assert.Equal(t, backup.Id, *assignment.BackupID)
		require.NotNil(t, assignment.Database.PostgresqlLogical)
		assert.Equal(t, "17", assignment.Database.PostgresqlLogical.Version)
	})

	t.Run("assigns the backup's major to a scheduled verification", func(t *testing.T) {
		t.Parallel()
		team := newVerificationTeam(t)
		backup := team.backup(t)
		team.setBackupVersion(t, backup.Id, "17")
		team.enableSchedule(t, apiclient.VerificationScheduleTypeINTERVAL)
		team.runScheduler(t)
		agent := newClaimingAgent(t, team)

		assignment := requireAssignment(t, agent, claimCapacity)

		require.NotNil(t, assignment.BackupID)
		assert.Equal(t, backup.Id, *assignment.BackupID)
		require.NotNil(t, assignment.Database.PostgresqlLogical)
		assert.Equal(t, "17", assignment.Database.PostgresqlLogical.Version)
	})

	t.Run("assigns the extension version with the backup's major to a TimescaleDB backup", func(t *testing.T) {
		t.Parallel()
		team := newVerificationTeam(t)
		backup := team.backup(t)
		team.App.ExecuteSQL(t, "UPDATE backups_logical SET database_version = '16', timescaledb_version = '2.13.0' "+
			"WHERE id = ?", backup.Id)
		agent := newClaimingAgent(t, team)

		team.start(t, backup.Id)

		assignment := requireAssignment(t, agent, claimCapacity)
		assert.Equal(t, "2.13.0", assignment.TimescaledbVersion)
		require.NotNil(t, assignment.Database.PostgresqlLogical)
		assert.Equal(t, "16", assignment.Database.PostgresqlLogical.Version)
	})

	t.Run("creates no verification when a MySQL backup completes", func(t *testing.T) {
		t.Parallel()
		team := enginetest.NewTeam(t)
		server := enginetest.ConnectToMysqlFamily(t, containers.StartMysql(t, "mysql:8.0"),
			containers.MysqlRootPassword, "")
		server.CreateTestDataTable(t)
		database := team.CreateDatabase(t, newMysqlSettings(server))
		// A MySQL database cannot save a verification config through the API, so the row that turns
		// after-backup verification on is written directly.
		team.App.ExecuteSQL(t, `INSERT INTO verification_configs (database_id, is_scheduled_verification_enabled,
			schedule_type, interval_type, after_backup_kinds, send_notifications_on)
			VALUES (?, true, 'AFTER_BACKUP', 'HOURLY', '{}', '{}')`, database.Id)

		team.BackUp(t, database.Id, apiclient.BackupEncryptionNONE)
		team.App.WaitForBackupRuns(t)

		assert.Empty(t, listVerificationsOf(t, team, database.Id))
	})
}

func (team verificationTeam) setBackupVersion(t *testing.T, backupID uuid.UUID, version string) {
	t.Helper()

	team.App.ExecuteSQL(t, "UPDATE backups_logical SET database_version = ? WHERE id = ?", version, backupID)
}

func newMysqlSettings(server enginetest.MysqlFamilyServer) apiclient.MysqlSettings {
	return apiclient.MysqlSettings{
		Type:          apiclient.MysqlSettingsTypeMYSQL,
		Host:          server.Endpoint.Host,
		Port:          server.Endpoint.Port,
		Username:      "root",
		Password:      new(server.RootPassword),
		Database:      new(containers.MysqlDatabase),
		Version:       nil,
		IsHttps:       false,
		ExcludeTables: []string{},
		IncludeTables: nil,
		Privileges:    nil,
		SshTunnel:     enginetest.NewDisabledSSHTunnelSettings(),
	}
}

func listVerificationsOf(t *testing.T, team enginetest.Team, databaseID uuid.UUID) []apiclient.Verification {
	t.Helper()

	response, err := team.Owner.Client.ListVerificationsWithResponse(
		t.Context(),
		&apiclient.ListVerificationsParams{DatabaseId: databaseID, Limit: new(100), After: nil},
	)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200, string(response.Body))

	return response.JSON200.Items
}
