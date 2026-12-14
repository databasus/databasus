package e2e_test

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	agent_container "databasus-backend/internal/agent/container"
	"databasus-backend/internal/agent/restore"
	"databasus-backend/internal/lib/testwait"
)

func TestTimescaleRestoreContainer(t *testing.T) {
	t.Parallel()
	t.Run("preserves spatial objects and measures both directories with an HA image", func(t *testing.T) {
		t.Parallel()
		logger := slog.New(slog.DiscardHandler)
		engine, err := agent_container.NewDockerEngine(logger)
		require.NoError(t, err)
		deps := agent_container.Deps{
			Engine:          engine,
			AgentID:         uuid.NewString(),
			EngineImageRepo: "example/pg",
			Logger:          logger,
		}
		manager, err := agent_container.NewManager(deps)
		require.NoError(t, err)
		request := agent_container.SpawnRequest{
			VerificationID: uuid.New(), PgMajor: "16", TimescaledbVersion: "2.32.0",
			CPUPerJob: 1, RAMMbPerJob: 2048,
		}
		target, err := manager.Spawn(t.Context(), request)
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, target.Terminate(t.Context())) })

		run := func(command ...string) string {
			t.Helper()
			execution, err := target.Exec(t.Context(), command, nil, nil)
			require.NoError(t, err)
			require.Zero(t, execution.ExitCode, execution.Stderr)
			return execution.Stdout
		}
		directorySizes := func() (int64, int64) {
			t.Helper()
			var cluster, staging int64
			sizes := run("du", "-sb", "/home/postgres/pgdata", "/tmp")
			_, err := fmt.Sscanf(sizes, "%d /home/postgres/pgdata\n%d /tmp", &cluster, &staging)
			require.NoError(t, err)
			return cluster, staging
		}
		measure := func() (int64, int64) {
			t.Helper()
			var cluster, staging int64
			testwait.Until(t, "directory sizes stay stable across the disk probe", func(ctx context.Context) error {
				cluster, staging = directorySizes()
				measured, err := target.GetDiskUsageBytes(ctx)
				require.NoError(t, err)
				clusterAfter, stagingAfter := directorySizes()
				if cluster != clusterAfter || staging != stagingAfter {
					return fmt.Errorf("disk usage changed during measurement")
				}
				require.Equal(t, cluster+staging, measured)
				return nil
			})
			return cluster, staging
		}

		run("createdb", "source")
		run("psql", "-X", "-v", "ON_ERROR_STOP=1", "-d", "source", "-c", gpsStatements)
		const archivePath = "/tmp/gps.dump"
		_, emptyStaging := measure()
		run("pg_dump", "-Fc", "-f", archivePath, "source")
		initialCluster, staged := measure()
		require.Greater(t, staged, emptyStaging)

		restorer := restore.NewRestorer(logger)
		conn := target.GetInContainerConn()
		require.NoError(t, restorer.RunTimescalePreRestore(t.Context(), target, conn))
		restored, err := restorer.RunPgRestore(
			t.Context(),
			target,
			restore.PgRestoreSpec{Conn: conn, ParallelJobs: 1, IsTimescaledb: true, ArchivePath: archivePath},
		)
		require.NoError(t, err, restored.StderrTail)
		require.NoError(t, restorer.RunTimescalePostRestore(t.Context(), target, conn))

		cluster, _ := measure()
		require.Greater(t, cluster, initialCluster)
		checks := run("psql", "-XAt", "-d", "postgres", "-c", `SELECT count(*),
 count(*) FILTER (WHERE ST_X(location::geometry)=speed AND ST_Y(location::geometry)=2*speed),
 (SELECT indisvalid FROM pg_index WHERE indexrelid='gps_location'::regclass),
 (SELECT mean_speed FROM speed_summary)
 FROM gps`)
		require.Equal(t, "20|20|t|10.5", strings.TrimSpace(checks))
	})
}
