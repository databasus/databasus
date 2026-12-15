package backuping_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
)

func TestPhysicalInitialBackup(t *testing.T) {
	t.Parallel()

	t.Run("starts one full without a manual request when an enabled configuration has never run", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		team.setSchedules(t, false)

		team.App.RunJobPass(t, "backups_physical_scheduler")
		team.App.WaitForBackupRuns(t)
		team.App.RunJobPass(t, backupRequestJob)
		team.App.RunJobPass(t, "backups_physical_scheduler")
		team.App.WaitForBackupRuns(t)

		listedBackups := team.listBackups(t)
		require.Len(t, listedBackups, 1)
		assert.Equal(t, "FULL", listedBackups[0].Type)
		assert.Equal(t, "COMPLETED", listedBackups[0].Status)
		assert.False(t, team.hasFullBackupRequest(t))
	})

	t.Run("completes a scheduled full when the source lost its slot WAL limit after the save", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		team.setSchedules(t, false)
		containers.SetSlotWalKeepSize(t, team.Source, "-1")

		team.App.RunJobPass(t, "backups_physical_scheduler")
		team.App.WaitForBackupRuns(t)
		team.App.RunJobPass(t, backupRequestJob)
		team.App.RunJobPass(t, "backups_physical_scheduler")
		team.App.WaitForBackupRuns(t)

		listedBackups := team.listBackups(t)
		require.Len(t, listedBackups, 1)
		assert.Equal(t, "FULL", listedBackups[0].Type)
		assert.Equal(t, "COMPLETED", listedBackups[0].Status)
	})

	t.Run("puts the first full of a new PostgreSQL 18 database into its only source cluster", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{Image: "postgres:18"})

		fullBackup := team.runBackup(t, "full")

		require.Equal(t, "COMPLETED", fullBackup.Status)
		var sourceClusters []struct {
			ID                uuid.UUID
			SystemIdentifier  *string
			PostgresqlVersion string
			IsCurrent         bool
		}
		team.App.QuerySQL(t, &sourceClusters, `SELECT id, system_identifier, postgresql_version,
			closed_at IS NULL AS is_current FROM backups_physical_source_clusters WHERE database_id = ?`,
			team.Database.Id)
		require.Len(t, sourceClusters, 1)
		assert.Equal(t, "18", sourceClusters[0].PostgresqlVersion)
		assert.True(t, sourceClusters[0].IsCurrent)
		var savedSystemIdentifiers []string
		team.App.QuerySQL(t, &savedSystemIdentifiers,
			"SELECT system_identifier FROM databases_postgresql_physical WHERE database_id = ?", team.Database.Id)
		require.Len(t, savedSystemIdentifiers, 1)
		require.NotNil(t, sourceClusters[0].SystemIdentifier)
		assert.Equal(t, savedSystemIdentifiers[0], *sourceClusters[0].SystemIdentifier)
		var backupSourceClusterIDs []uuid.UUID
		team.App.QuerySQL(t, &backupSourceClusterIDs,
			"SELECT source_cluster_id FROM backups_physical WHERE id = ?", fullBackup.ID)
		assert.Equal(t, []uuid.UUID{sourceClusters[0].ID}, backupSourceClusterIDs)
	})

	t.Run("extends the second full when AUTO queues it during the scheduled initial full", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		team.setSchedules(t, false)
		releaseStorage := holdStorageWrites(t, team)
		team.App.RunJobPass(t, "backups_physical_scheduler")
		initialBackups := team.listBackups(t)
		require.Len(t, initialBackups, 1)
		require.Equal(t, "IN_PROGRESS", initialBackups[0].Status)

		team.trigger(t, "auto")
		team.App.RunJobPass(t, backupRequestJob)

		assert.Len(t, team.listBackups(t), 1)
		require.True(t, team.hasFullBackupRequest(t))

		releaseStorage()
		team.App.WaitForBackupRuns(t)
		team.App.Clock.Advance(time.Second)
		team.App.RunJobPass(t, backupRequestJob)
		team.App.WaitForBackupRuns(t)

		listedBackups := team.listBackups(t)
		require.Len(t, listedBackups, 2)
		assert.NotEqual(t, initialBackups[0].ID, listedBackups[0].ID)
		for _, backup := range listedBackups {
			assert.Equal(t, "FULL", backup.Type)
			assert.Equal(t, "COMPLETED", backup.Status)
		}
		assert.False(t, team.hasFullBackupRequest(t))

		team.App.Clock.Advance(time.Second)
		incrementalBackup := team.runBackup(t, "incremental")
		require.Equal(t, "COMPLETED", incrementalBackup.Status)
		require.NotNil(t, incrementalBackup.RootFullBackupID)
		assert.Equal(t, listedBackups[0].ID, *incrementalBackup.RootFullBackupID)
		assert.NotEqual(t, initialBackups[0].ID, *incrementalBackup.RootFullBackupID)
	})
}
