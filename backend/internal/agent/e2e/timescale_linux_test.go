package e2e_test

import (
	"strings"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

const (
	standardSource = "timescale/timescaledb:2.32.0-pg16"
	haSource       = "timescale/timescaledb-ha:pg16.16-ts2.32.0"
	haTarget       = "timescale/timescaledb-ha@sha256:e5b552176abcb6a570466197bb9ea400a4f33fbf63e81a302a96a97726774fe7"
)

const gpsStatements = `CREATE EXTENSION IF NOT EXISTS timescaledb;
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS timescaledb_toolkit;
CREATE TABLE gps (recorded timestamptz NOT NULL, location geography(Point,4326), speed double precision);
SELECT create_hypertable('gps','recorded');
CREATE INDEX gps_location ON gps USING gist(location);
INSERT INTO gps SELECT '2024-01-01'::timestamptz + n * interval '1 day',
 ST_SetSRID(ST_MakePoint(n, 2*n),4326)::geography, n FROM generate_series(1,20) n;
CREATE VIEW speed_summary AS SELECT average(stats_agg(speed)) AS mean_speed FROM gps;
DO $$ BEGIN
 IF current_setting('server_version_num')::int / 10000 <> 16 OR
 (SELECT extversion FROM pg_extension WHERE extname='timescaledb') IS DISTINCT FROM '2.32.0'
 OR (SELECT mean_speed FROM speed_summary) IS DISTINCT FROM 10.5 THEN
 RAISE EXCEPTION 'unexpected source version or GPS aggregate';
 END IF;
END $$;`

func TestTimescaleBackupMajor(t *testing.T) {
	t.Parallel()
	t.Run("uses the PostgreSQL 16 HA digest after the database moves to PostgreSQL 17", func(t *testing.T) {
		t.Parallel()
		team := enginetest.NewTeam(t, apptest.WithAgentBinariesDir(currentBinaryDirectory))
		source := containers.StartTimescaleDB(t, haSource)
		database := team.CreateDatabase(t, seedSourceWithStatements(t, source, gpsStatements))
		backup := team.BackUp(t, database.Id, apiclient.BackupEncryptionENCRYPTED)

		upgraded := containers.StartTimescaleDB(t, timescaleImage)
		current := team.UpdateDatabaseSettings(t, database, seedSource(t, upgraded, true))
		settings, err := current.Settings.AsPostgresqlLogicalSettings()
		require.NoError(t, err)
		require.NotNil(t, settings.Version)
		require.Equal(t, apiclient.PostgresqlVersion("17"), *settings.Version)

		id := team.App.EnqueueVerification(t, team.Owner, backup.Id)
		verifyTimescaleRows(t, heldRestore{team: team, verificationID: id}, "gps")
	})
}

func verifyAutomaticTimescale(t *testing.T, schedule apiclient.VerificationScheduleType) {
	t.Helper()
	team := enginetest.NewTeam(t, apptest.WithAgentBinariesDir(currentBinaryDirectory))
	image, statements, tableName := haSource, gpsStatements, "gps"
	trigger := apiclient.VerificationTriggerAFTERBACKUP
	if schedule == apiclient.VerificationScheduleTypeINTERVAL {
		image = standardSource
		tableName = "readings"
		trigger = apiclient.VerificationTriggerSCHEDULED
		statements = `CREATE EXTENSION IF NOT EXISTS timescaledb;
 DO $$ BEGIN
 IF EXISTS (SELECT FROM pg_extension WHERE extname IN ('postgis','timescaledb_toolkit')) THEN
 RAISE EXCEPTION 'unexpected extension on standard source';
 END IF;
 END $$;
 CREATE TABLE readings (recorded timestamptz NOT NULL, reading int);
 SELECT create_hypertable('readings','recorded');
 INSERT INTO readings SELECT '2024-01-01'::timestamptz+n*interval '1 day',n FROM generate_series(1,20) n;`
	}

	endpoint := containers.StartTimescaleDB(t, image)
	database := team.CreateDatabase(t, seedSourceWithStatements(t, endpoint, statements))
	saved, err := team.Owner.Client.UpdateVerificationConfigWithResponse(
		t.Context(),
		database.Id,
		apiclient.VerificationConfigInput{
			IsAutomaticVerificationEnabled: true,
			ScheduleType:                   schedule,
			Schedule:                       apiclient.Schedule{Type: apiclient.ScheduleTypeHOURLY},
			AfterBackupKinds:               []apiclient.PhysicalBackupKind{},
			NotificationTriggers:           []apiclient.VerificationNotificationTrigger{},
		},
	)
	require.NoError(t, err)
	require.NotNil(t, saved.JSON200, string(saved.Body))

	backup := team.BackUp(t, database.Id, apiclient.BackupEncryptionENCRYPTED)
	team.App.WaitForBackupRuns(t)
	if schedule == apiclient.VerificationScheduleTypeINTERVAL {
		team.App.RunJobPass(t, "verification_scheduler")
	}

	listed, err := team.Owner.Client.ListVerificationsWithResponse(
		t.Context(),
		&apiclient.ListVerificationsParams{DatabaseId: database.Id},
	)
	require.NoError(t, err)
	require.NotNil(t, listed.JSON200, string(listed.Body))
	require.Len(t, listed.JSON200.Items, 1)
	run := listed.JSON200.Items[0]
	require.Equal(t, trigger, run.Trigger)
	require.Equal(t, &backup.Id, run.BackupId)

	verifyTimescaleRows(t, heldRestore{team: team, verificationID: run.Id}, tableName)
}

func verifyTimescaleRows(t *testing.T, job heldRestore, tableName string) {
	t.Helper()
	held, target := startTimescaleRestore(t, job, 0)
	held.gate.releaseStream()
	verification := waitForVerification(t, held.team.App, held.team.Owner, held.verificationID)
	requireCompleted(t, verification)
	assertSameImageName(t, haTarget, target.Image)

	var hasTable bool
	var rows int64
	for _, table := range verification.TableStats {
		if table.Name == tableName {
			hasTable = true
		}
		if strings.HasPrefix(table.SchemaName, "_timescaledb") && strings.HasPrefix(table.Name, "_hyper_") {
			rows += table.RowCount
		}
	}
	assert.True(t, hasTable)
	assert.Equal(t, int64(20), rows)
	requireNoLeftovers(t, held.engine, held.agentID)
}

func startTimescaleRestore(t *testing.T, held heldRestore, budgetMB int) (heldRestore, container.Summary) {
	t.Helper()
	team := held.team
	credentials := team.App.CreateVerificationAgent(t, team.Admin)
	held.agentID = credentials.Agent.ID
	held.engine = newEngine(t, held.agentID)
	held.gate = newGateway(t, team.App.URL, gatewayOptions{isStreamHeld: true, diskCapMb: budgetMB})
	newAgentProcess(t, currentBinaryDirectory).start(t, held.gate.url, credentials)

	target := waitForHeldRestoreContainer(t, held)
	inspection, err := held.engine.ContainerInspect(t.Context(), target.ID, client.ContainerInspectOptions{})
	require.NoError(t, err)
	host := inspection.Container.HostConfig
	require.Equal(t, "postgres", inspection.Container.Config.User)
	require.Equal(t, "none", string(host.NetworkMode))
	require.Empty(t, host.PortBindings)
	require.Empty(t, host.Binds)
	require.Empty(t, host.CapAdd)
	require.Contains(t, readContainerStatus(t, held.engine, target.ID), "CapBnd:\t0000000000000000")
	require.NotEqual(t, "0", strings.TrimSpace(runInContainer(t, held.engine, target.ID, "id", "-u")))
	require.Positive(t, host.Memory)
	require.NotNil(t, host.PidsLimit)
	require.Positive(t, *host.PidsLimit)

	return held, target
}
