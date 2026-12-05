package backuping_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestPhysicalBackupSourceClusterAdoption(t *testing.T) {
	t.Parallel()

	t.Run("refuses a save with SYSTEM_IDENTIFIER_MISMATCH after a switch from 17 to 18 before any backup",
		func(t *testing.T) {
			t.Parallel()

			team := newClusterSwitchTeam(t)
			team.switchTo(t, "postgres:18")

			response := team.saveDatabase(t)

			require.Equal(t, http.StatusBadRequest, response.StatusCode(), "%s", response.Body)
			var problem apiclient.Problem
			require.NoError(t, json.Unmarshal(response.Body, &problem), "%s", response.Body)
			assert.Equal(t, apiclient.ProblemCodeDatabaseConnectionFailed, problem.Code)
			assert.Contains(t, problem.Detail, string(pgshared.ConnErrSystemIdentifierMismatch))
			assert.Equal(t, apiclient.PostgresqlVersionN17, team.getSavedVersion(t))
		})

	t.Run("breaks a due incremental with SOURCE_CLUSTER_CHANGED and completes the requested full "+
		"after a switch from 17 to 18", func(t *testing.T) {
		t.Parallel()

		team := newClusterSwitchTeam(t)
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)
		team.setSchedules(t, false)
		team.shiftBackupsIntoPast(t, 5*time.Hour)
		team.switchTo(t, "postgres:18")

		incremental := team.runAutomaticBackup(t)

		require.Equal(t, "INCREMENTAL", incremental.Type)
		require.Equal(t, "CHAIN_BROKEN", incremental.Status)
		team.assertTerminalDetails(t, incremental, "SOURCE_CLUSTER_CHANGED")
		assert.Zero(t, team.countBackupsWithReason(t, "SYSTEM_IDENTIFIER_MISMATCH"))
		assert.True(t, team.hasFullBackupRequest(t))
		team.assertSourceClusterVersions(t, "17", "18")

		requestedFull := team.runRequestedBackup(t)

		require.Equal(t, "FULL", requestedFull.Type)
		require.Equal(t, "COMPLETED", requestedFull.Status, "%v", requestedFull.FailMessage)
		team.assertBelongsToCurrentSourceCluster(t, requestedFull)
		assert.Equal(t, apiclient.PostgresqlVersionN18, team.getSavedVersion(t))

		team.shiftBackupsIntoPast(t, 5*time.Hour)
		nextIncremental := team.runAutomaticBackup(t)

		require.Equal(t, "INCREMENTAL", nextIncremental.Type)
		assert.Equal(t, "COMPLETED", nextIncremental.Status, "%v", nextIncremental.FailMessage)
		require.NotNil(t, nextIncremental.RootFullBackupID)
		assert.Equal(t, requestedFull.ID, *nextIncremental.RootFullBackupID)
	})

	t.Run("adopts the 18 cluster in the preflight of a manual full after a switch from 17 to 18",
		func(t *testing.T) {
			t.Parallel()

			team := newClusterSwitchTeam(t)
			previousFull := team.runBackup(t, "full")
			require.Equal(t, "COMPLETED", previousFull.Status)
			team.switchTo(t, "postgres:18")

			adoptingFull := team.runBackup(t, "full")

			require.Equal(t, "CHAIN_BROKEN", adoptingFull.Status)
			team.assertTerminalDetails(t, adoptingFull, "SOURCE_CLUSTER_CHANGED")
			team.assertSourceClusterVersions(t, "17", "18")
			assert.Equal(t, apiclient.PostgresqlVersionN18, team.getSavedVersion(t))

			requestedFull := team.runRequestedBackup(t)

			require.Equal(t, "FULL", requestedFull.Type)
			require.Equal(t, "COMPLETED", requestedFull.Status, "%v", requestedFull.FailMessage)
			team.assertBelongsToCurrentSourceCluster(t, requestedFull)
			team.assertNoRunningBackup(t)
		})

	t.Run("records a full whose stream fails while the address switches to 18 as SOURCE_CLUSTER_CHANGED "+
		"and adopts the cluster", func(t *testing.T) {
		t.Parallel()

		team := newClusterSwitchTeam(t)
		transferGate := team.proxy.HoldTransfer(t, containers.SlowestPostgresTransferRate)
		earlierBackupIDs := team.startBackup(t, "full")
		waitForHeldTransfer(t, transferGate)

		team.switchTo(t, "postgres:18")
		transferGate.Release()
		interruptedFull := team.waitForNewTerminalBackup(t, earlierBackupIDs)

		require.Equal(t, "CHAIN_BROKEN", interruptedFull.Status, "%v", interruptedFull.FailMessage)
		team.assertTerminalDetails(t, interruptedFull, "SOURCE_CLUSTER_CHANGED")
		team.assertSourceClusterVersions(t, "17", "18")
		assert.Equal(t, apiclient.PostgresqlVersionN18, team.getSavedVersion(t))

		requestedFull := team.runRequestedBackup(t)

		require.Equal(t, "COMPLETED", requestedFull.Status, "%v", requestedFull.FailMessage)
		team.assertBelongsToCurrentSourceCluster(t, requestedFull)
	})

	t.Run("breaks a full under the 17 cluster with SOURCE_CLUSTER_CHANGED when the 18 cluster is adopted "+
		"between the start and the preflight", func(t *testing.T) {
		t.Parallel()

		team := newClusterSwitchTeam(t)
		team.switchTo(t, "postgres:18")
		team.adoptPostgres18OnNextBackupStart(t)

		startedFull := team.runBackup(t, "full")

		require.Equal(t, "CHAIN_BROKEN", startedFull.Status, "%v", startedFull.FailMessage)
		team.assertTerminalDetails(t, startedFull, "SOURCE_CLUSTER_CHANGED")
		team.assertSourceClusterVersions(t, "17", "18")
		assert.Equal(t, "17", team.getBackupSourceClusterVersion(t, startedFull))
		assert.Zero(t, team.countCompletedBackupsOfVersion(t, "17"))

		nextFull := team.runBackup(t, "full")

		require.Equal(t, "COMPLETED", nextFull.Status, "%v", nextFull.FailMessage)
		team.assertBelongsToCurrentSourceCluster(t, nextFull)
		assert.Equal(t, "18", team.getBackupSourceClusterVersion(t, nextFull))
	})

	t.Run("breaks a full with SYSTEM_IDENTIFIER_MISMATCH naming 16 and the supported range, pauses scheduling "+
		"and keeps the source cluster after a switch to 16", func(t *testing.T) {
		t.Parallel()

		team := newClusterSwitchTeam(t)
		refusedFull := team.pauseOnPostgres16(t)

		require.NotNil(t, refusedFull.FailMessage)
		assert.Contains(t, *refusedFull.FailMessage, "system_identifier mismatch")
		assert.Contains(t, *refusedFull.FailMessage, fmt.Sprintf(
			"the connected cluster runs PostgreSQL 16, and physical backups support %s",
			pgshared.GetPhysicalBackupVersionRange(),
		))
		team.assertSourceClusterVersions(t, "17")
		assert.Equal(t, apiclient.PostgresqlVersionN17, team.getSavedVersion(t))
		assert.False(t, team.hasFullBackupRequest(t))

		team.assertNoScheduledBackup(t)
	})

	t.Run("adopts an 18 cluster in the preflight of a manual full and resumes scheduling "+
		"after a switch from 16 to 18", func(t *testing.T) {
		t.Parallel()

		team := newClusterSwitchTeam(t)
		team.pauseOnPostgres16(t)
		team.switchTo(t, "postgres:18")

		adoptingFull := team.runBackup(t, "full")

		require.Equal(t, "CHAIN_BROKEN", adoptingFull.Status, "%v", adoptingFull.FailMessage)
		team.assertTerminalDetails(t, adoptingFull, "SOURCE_CLUSTER_CHANGED")
		team.assertSourceClusterVersions(t, "17", "18")

		requestedFull := team.runRequestedBackup(t)

		require.Equal(t, "FULL", requestedFull.Type)
		require.Equal(t, "COMPLETED", requestedFull.Status, "%v", requestedFull.FailMessage)
		team.assertBelongsToCurrentSourceCluster(t, requestedFull)

		team.shiftBackupsIntoPast(t, 5*time.Hour)
		scheduledIncremental := team.runAutomaticBackup(t)

		require.Equal(t, "INCREMENTAL", scheduledIncremental.Type)
		assert.Equal(t, "COMPLETED", scheduledIncremental.Status, "%v", scheduledIncremental.FailMessage)
	})
}

// clusterSwitchTeam backs up a PostgreSQL 17 source through a proxy, so a test can make the
// database's address reach another cluster the way an upgrade behind the same address does.
type clusterSwitchTeam struct {
	*backupTeam
	proxy *containers.PostgresProxy
}

func newClusterSwitchTeam(t *testing.T) *clusterSwitchTeam {
	t.Helper()

	proxy := containers.StartPostgresProxy(t, containers.StartPhysicalPostgres(t, "postgres:17"))
	team := newBackupTeam(t, backupTeamSpec{SourceEndpoint: &proxy.Endpoint})

	return &clusterSwitchTeam{backupTeam: team, proxy: proxy}
}

func (team *clusterSwitchTeam) switchTo(t *testing.T, image string) {
	t.Helper()

	server := containers.StartPhysicalPostgres(t, image)
	team.proxy.Route(containers.PostgresProxyRoute{SQLDestination: server, ReplicationDestination: server})
	team.proxy.CutConnections()
}

// adoptPostgres18OnNextBackupStart commits an adoption of the cluster behind the address in the
// transaction that starts the next backup, so the adoption lands after the backup's row was stamped
// with the 17 cluster and before its preflight runs. It writes what a winning adoption writes.
func (team *clusterSwitchTeam) adoptPostgres18OnNextBackupStart(t *testing.T) {
	t.Helper()

	var systemIdentifier string
	require.NoError(t, team.openSource(t).
		QueryRow(t.Context(), "SELECT system_identifier::text FROM pg_control_system()").
		Scan(&systemIdentifier))
	_, err := strconv.ParseUint(systemIdentifier, 10, 64)
	require.NoError(t, err)

	team.App.ExecuteSQL(t, fmt.Sprintf(`CREATE FUNCTION adopt_postgres_18_on_backup_start() RETURNS trigger AS $$
		BEGIN
			IF EXISTS (SELECT 1 FROM backups_physical_source_clusters
				WHERE id = NEW.source_cluster_id AND closed_at IS NULL AND postgresql_version = '17') THEN
				UPDATE backups_physical_source_clusters SET closed_at = clock_timestamp()
					WHERE id = NEW.source_cluster_id;
				INSERT INTO backups_physical_source_clusters
					(database_id, system_identifier, postgresql_version, wal_segment_size_bytes, adopted_at)
					VALUES (NEW.database_id, '%[1]s', '18', 16777216, clock_timestamp());
				UPDATE databases_postgresql_physical
					SET system_identifier = '%[1]s', version = '18', wal_segment_size_bytes = 16777216
					WHERE database_id = NEW.database_id;
			END IF;
			RETURN NULL;
		END $$ LANGUAGE plpgsql`, systemIdentifier))
	team.App.ExecuteSQL(t, `CREATE TRIGGER adopt_postgres_18_on_backup_start AFTER INSERT ON backups_physical
		FOR EACH ROW EXECUTE FUNCTION adopt_postgres_18_on_backup_start()`)
}

func (team *clusterSwitchTeam) getBackupSourceClusterVersion(t *testing.T, backup backupRow) string {
	t.Helper()

	var versions []string
	team.App.QuerySQL(
		t,
		&versions,
		`SELECT source_cluster.postgresql_version FROM backups_physical backup
		JOIN backups_physical_source_clusters source_cluster ON source_cluster.id=backup.source_cluster_id
		WHERE backup.id=?`,
		backup.ID,
	)
	require.Len(t, versions, 1)

	return versions[0]
}

func (team *clusterSwitchTeam) countCompletedBackupsOfVersion(t *testing.T, version string) int64 {
	t.Helper()

	var backupCount int64
	team.App.QuerySQL(
		t,
		&backupCount,
		`SELECT count(*) FROM backups_physical backup
		JOIN backups_physical_source_clusters source_cluster ON source_cluster.id=backup.source_cluster_id
		WHERE backup.database_id=? AND backup.status='COMPLETED' AND source_cluster.postgresql_version=?`,
		team.Database.Id,
		version,
	)

	return backupCount
}

// pauseOnPostgres16 completes a FULL of the 17 cluster, switches the address to a 16 server and
// returns the refused FULL. The backups move into the past, so only the pause keeps the hourly
// incremental from being due.
func (team *clusterSwitchTeam) pauseOnPostgres16(t *testing.T) backupRow {
	t.Helper()

	full := team.runBackup(t, "full")
	require.Equal(t, "COMPLETED", full.Status)
	team.setSchedules(t, false)
	team.switchTo(t, "postgres:16")

	refusedFull := team.runBackup(t, "full")
	require.Equal(t, "CHAIN_BROKEN", refusedFull.Status)
	team.assertTerminalDetails(t, refusedFull, "SYSTEM_IDENTIFIER_MISMATCH")
	team.shiftBackupsIntoPast(t, 5*time.Hour)

	return refusedFull
}

func waitForHeldTransfer(t *testing.T, transferGate *containers.PostgresTransferGate) {
	t.Helper()

	select {
	case <-transferGate.Reached:
	case <-t.Context().Done():
		t.Fatal("pg_basebackup did not start its transfer")
	}
}

func (team *clusterSwitchTeam) saveDatabase(t *testing.T) *apiclient.UpdateDatabaseResponse {
	t.Helper()

	response, err := team.Owner.Client.UpdateDatabaseWithResponse(
		t.Context(),
		team.Database.Id,
		apiclient.DatabaseUpdate{
			Name:        team.Database.Name,
			NotifierIds: team.Database.NotifierIds,
			Settings:    team.Database.Settings,
		},
	)
	require.NoError(t, err)

	return response
}

func (team *clusterSwitchTeam) getSavedVersion(t *testing.T) apiclient.PostgresqlVersion {
	t.Helper()

	response, err := team.Owner.Client.GetDatabaseWithResponse(t.Context(), team.Database.Id)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)
	physicalSettings, err := response.JSON200.Settings.AsPostgresqlPhysicalSettings()
	require.NoError(t, err)
	require.NotNil(t, physicalSettings.Version)

	return *physicalSettings.Version
}

// runRequestedBackup runs the backup request job, which starts the FULL an adoption requested.
func (team *clusterSwitchTeam) runRequestedBackup(t *testing.T) backupRow {
	t.Helper()

	earlierBackupIDs := map[uuid.UUID]bool{}
	for _, backup := range team.listBackups(t) {
		earlierBackupIDs[backup.ID] = true
	}

	team.App.RunJobPass(t, backupRequestJob)

	return team.waitForNewTerminalBackup(t, earlierBackupIDs)
}

// shiftBackupsIntoPast moves every backup of the database back by the same amount, so the schedule
// sees them as old while their order, which decides whether a mismatch is resolved, stays the same.
func (team *clusterSwitchTeam) shiftBackupsIntoPast(t *testing.T, shift time.Duration) {
	t.Helper()

	team.App.ExecuteSQL(
		t,
		"UPDATE backups_physical SET created_at=created_at-?::interval, completed_at=completed_at-?::interval "+
			"WHERE database_id=?",
		shift.String(),
		shift.String(),
		team.Database.Id,
	)
}

func (team *clusterSwitchTeam) countBackupsWithReason(t *testing.T, reason string) int64 {
	t.Helper()

	var backupCount int64
	team.App.QuerySQL(
		t,
		&backupCount,
		"SELECT count(*) FROM backups_physical WHERE database_id=? AND error_reason=?",
		team.Database.Id,
		reason,
	)

	return backupCount
}

// assertSourceClusterVersions checks the database's source clusters in the order they were adopted:
// only the last one is current.
func (team *clusterSwitchTeam) assertSourceClusterVersions(t *testing.T, expectedVersions ...string) {
	t.Helper()

	var sourceClusters []struct {
		PostgresqlVersion string
		IsCurrent         bool
	}
	team.App.QuerySQL(
		t,
		&sourceClusters,
		`SELECT postgresql_version, closed_at IS NULL AS is_current
		FROM backups_physical_source_clusters WHERE database_id=? ORDER BY adopted_at`,
		team.Database.Id,
	)

	require.Len(t, sourceClusters, len(expectedVersions))
	for index, sourceCluster := range sourceClusters {
		assert.Equal(t, expectedVersions[index], sourceCluster.PostgresqlVersion)
		assert.Equal(t, index == len(expectedVersions)-1, sourceCluster.IsCurrent)
	}
}

func (team *clusterSwitchTeam) assertBelongsToCurrentSourceCluster(t *testing.T, backup backupRow) {
	t.Helper()

	var currentClusterBackups int64
	team.App.QuerySQL(
		t,
		&currentClusterBackups,
		`SELECT count(*) FROM backups_physical backup
		JOIN backups_physical_source_clusters source_cluster ON source_cluster.id=backup.source_cluster_id
		WHERE backup.id=? AND source_cluster.closed_at IS NULL`,
		backup.ID,
	)

	assert.Equal(t, int64(1), currentClusterBackups)
}
