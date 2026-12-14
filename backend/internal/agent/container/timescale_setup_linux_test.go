package container

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/agent/containerexec"
)

type setupEngine struct {
	fakeDockerHost
	fakeImageHost
	fakeImageRegistry
	environment string
	measurement containerexec.Result
	probe       []string
	started     string
}

func (e *setupEngine) Exec(
	ctx context.Context,
	_ string,
	cmd []string,
	_ io.Reader,
	_ []string,
) (containerexec.Result, error) {
	if cmd[0] == "psql" {
		return containerexec.Result{Stdout: e.environment}, nil
	}
	if cmd[0] != "du" {
		return containerexec.Result{}, nil
	}

	e.probe = cmd
	return e.measurement, ctx.Err()
}

func (*setupEngine) Ping(context.Context) error { return nil }

func (*setupEngine) GetHostCapabilities(context.Context) (HostCapabilities, error) {
	return HostCapabilities{}, nil
}

func (*setupEngine) CreateContainer(context.Context, SpawnSpec) (string, error) {
	return "restore", nil
}

func (e *setupEngine) StartContainer(_ context.Context, id string) error {
	e.started = id
	return nil
}

func (e *setupEngine) newManager(t *testing.T) *Manager {
	t.Helper()
	manager, err := NewManager(
		Deps{Engine: e, AgentID: "agent", EngineImageRepo: "example/pg", Logger: slog.New(slog.DiscardHandler)},
	)
	require.NoError(t, err)
	return manager
}

const (
	validHA = "16|2.32.0|t|t|/home/postgres/pgdata/data"
	haUsage = "1234 /home/postgres/pgdata\n500 /tmp"
)

func TestSpawnTimescaleHA(t *testing.T) {
	t.Parallel()
	request := SpawnRequest{PgMajor: "16", TimescaledbVersion: "2.32.0"}
	for _, scenario := range []struct {
		reason, environment, usage string
		exitCode                   int
	}{
		{"the server major differs", "17|2.32.0|t|t|/home/postgres/pgdata/data", haUsage, 0},
		{"the extension patch differs", "16|2.32.1|t|t|/home/postgres/pgdata/data", haUsage, 0},
		{"postgis is missing", "16|2.32.0|f|t|/home/postgres/pgdata/data", haUsage, 0},
		{"toolkit is missing", "16|2.32.0|t|f|/home/postgres/pgdata/data", haUsage, 0},
		{"the directory is a sibling", "16|2.32.0|t|t|/home/postgres/pgdata-copy", haUsage, 0},
		{"measurement is incomplete", validHA, "500 /tmp", 0},
		{"measurement is invalid", validHA, "bad /home/postgres/pgdata\n500 /tmp", 0},
		{"du fails with complete output", validHA, haUsage, 1},
	} {
		t.Run("removes the container when "+scenario.reason, func(t *testing.T) {
			t.Parallel()
			engine := &setupEngine{
				environment: scenario.environment,
				measurement: containerexec.Result{Stdout: scenario.usage, ExitCode: scenario.exitCode},
			}
			target, err := engine.newManager(t).Spawn(t.Context(), request)
			require.Error(t, err)
			require.Nil(t, target)
			require.Equal(t, "restore", engine.started)
			require.Contains(t, engine.log, "remove container restore")
		})
	}

	t.Run("reuses the selected digest after restart with a cached standard image", func(t *testing.T) {
		t.Parallel()
		engine := &setupEngine{environment: validHA, measurement: containerexec.Result{Stdout: haUsage}}
		manager := engine.newManager(t)
		ha := manager.timescaleImages[timescalePair{"16", "2.32.0"}]
		engine.localImages = map[string]string{"timescale/timescaledb:2.32.0-pg16": "standard"}

		target, err := manager.Spawn(t.Context(), request)
		require.NoError(t, err)
		require.Equal(t, []string{"du", "-sb", "/home/postgres/pgdata", "/tmp"}, engine.probe)
		require.Equal(t, []string{ha}, engine.pulledImages)

		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, err = target.GetDiskUsageBytes(ctx)
		require.ErrorIs(t, err, context.Canceled)

		engine.unavailableImages = []string{ha}
		_, err = engine.newManager(t).Spawn(t.Context(), request)
		require.NoError(t, err)
		require.Equal(t, []string{ha}, engine.pulledImages)

		engine.ensuredImages = nil
		delete(engine.localImages, ha)
		target, err = engine.newManager(t).Spawn(t.Context(), request)
		require.Error(t, err)
		require.Nil(t, target)
		require.Equal(t, []string{ha}, engine.ensuredImages)
		require.Equal(t, []string{ha, ha}, engine.pulledImages)
	})
}

func TestGetDiskUsageBytes(t *testing.T) {
	t.Parallel()
	t.Run("counts both roots once with standard and physical containers", func(t *testing.T) {
		t.Parallel()
		for _, request := range []SpawnRequest{
			{PgMajor: "16"},
			{PgMajor: "16", IsPhysical: true},
			{PgMajor: "17", TimescaledbVersion: "2.32.0"},
			{PgMajor: "16", TimescaledbVersion: "2.32.1"},
		} {
			engine := &setupEngine{measurement: containerexec.Result{Stdout: "123 /var/lib/postgresql\n456 /tmp"}}
			manager := engine.newManager(t)
			manager.timescaleImages = timescaleImages{{"16", "2.32.0"}: "ha"}
			target, err := manager.Spawn(t.Context(), request)
			require.NoError(t, err)
			if request.TimescaledbVersion != "" {
				ref := "timescale/timescaledb:" + request.TimescaledbVersion + "-pg" + request.PgMajor
				require.Equal(t, []string{ref}, engine.pulledImages)
			}

			size, err := target.GetDiskUsageBytes(t.Context())
			require.NoError(t, err)
			require.Equal(t, int64(579), size)
			require.Equal(t, []string{"du", "-sb", "/var/lib/postgresql", "/tmp"}, engine.probe)
		}
	})
}
