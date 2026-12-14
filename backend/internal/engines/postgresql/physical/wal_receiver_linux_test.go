package physical

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/lib/clock"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/lib/toolstub"
)

func newWalReceiverTestSpec(t *testing.T) WalReceiverSpec {
	t.Helper()
	return WalReceiverSpec{
		ClientTools:     pgshared.ClientTools{Root: t.TempDir()},
		Version:         pgshared.Version17,
		ApplicationName: WalReceiverApplicationNamePrefix + "test",
		WatchDir:        t.TempDir(),
		SlotName:        "slot",
		Clock:           clock.NewSystem(),
		Logger:          slog.New(slog.DiscardHandler),
	}
}

func TestWalReceiverAuthentication(t *testing.T) {
	t.Parallel()
	for _, scenario := range []struct {
		name       string
		isHbaEntry bool
		sqlState   string
	}{
		{"returns fatal without streaming when PostgreSQL rejects the password", true, "28P01"},
		{"returns fatal without streaming when PostgreSQL rejects replication through pg hba", false, "28000"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			var options []containers.PhysicalPostgresOption
			if !scenario.isHbaEntry {
				options = append(options, containers.WithoutReplicationHbaEntry())
			}
			server := startTestServer(t, "postgres:17", options...)
			spec := newWalReceiverTestSpec(t)
			spec.ExpectedSystemIdentifier = server.readSystemIdentifier(t)
			toolstub.Write(t,
				spec.ClientTools.GetExecutable(spec.Version, pgshared.ExecutablePgReceivewal),
				toolstub.Spec{Script: fmt.Sprintf("exec %q \"$@\"", getNativeWalReceiver(t, spec.Version))},
			)
			role := getAdminRole()
			if scenario.isHbaEntry {
				role.Password += "-incorrect"
			}
			hasStarted := false
			spec.OnStarted = func() { hasStarted = true }

			receiver := server.newSource(role).ReceiveWal(t.Context(), spec)

			require.Equal(t, WalReceiverFatal, receiver.Disposition)
			var serverError *pgconn.PgError
			require.ErrorAs(t, receiver.FatalErr, &serverError)
			require.Equal(t, scenario.sqlState, serverError.Code)
			require.False(t, hasStarted)
		})
	}
}

func TestReceiveWal(t *testing.T) {
	t.Parallel()
	t.Run("waits for the previous worker before replacement", func(t *testing.T) {
		t.Parallel()
		spec := newWalReceiverTestSpec(t)
		path := spec.ClientTools.GetExecutable(spec.Version, pgshared.ExecutablePgReceivewal)
		processSpec := walReceiverProcessSpec{Receiver: spec, ToolPath: path, SocketDirectory: t.TempDir()}
		leaderFile := filepath.Join(spec.WatchDir, "leader")
		workerFile := filepath.Join(spec.WatchDir, "worker")
		marker := filepath.Join(spec.WatchDir, "replacement")
		toolstub.Write(t, path, toolstub.Spec{Script: fmt.Sprintf(`
 trap 'exit 0' INT
 echo $$ > %q
 trap '' INT
 sleep 300 >/dev/null 2>&1 &
 worker=$!
 trap 'exit 0' INT
 echo "$worker" > %q
 wait
 `, leaderFile, workerFile)})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		source := NewSource(Settings{})
		done := make(chan WalReceiverExit, 1)
		go func() { done <- source.runWalReceiver(ctx, processSpec) }()
		leader := toolstub.WaitForProcess(t, leaderFile).PID
		worker := toolstub.WaitForProcess(t, workerFile).PID
		require.NoError(t, syscall.Kill(worker, 0))
		cancel()
		select {
		case exit := <-done:
			require.Equal(t, WalReceiverStopped, exit.Disposition)
		case <-time.After(testwait.DefaultLimit):
			t.Fatal("receiver failed to stop")
		}
		require.ErrorIs(t, syscall.Kill(-leader, 0), syscall.ESRCH)
		toolstub.Write(
			t,
			path,
			toolstub.Spec{Script: fmt.Sprintf("kill -0 %d 2>/dev/null || echo ready > %q", worker, marker)},
		)
		source.runWalReceiver(t.Context(), processSpec)
		require.FileExists(t, marker)
	})
	for _, scenario := range []struct {
		name        string
		stderr      string
		disposition WalReceiverDisposition
	}{
		{"returns fatal when the disk is full", "could not write 16777216 bytes to WAL file: No space left on device", WalReceiverFatal},
		{"returns fatal when authentication fails", `FATAL: password authentication failed for user "repl"`, WalReceiverFatal},
		{"returns fatal when pg hba rejects the connection", "FATAL: no pg_hba.conf entry for replication connection", WalReceiverFatal},
		{"returns fatal when writing is denied", "could not create archive status file: Permission denied", WalReceiverFatal},
		{"returns fatal when another receiver holds the slot", `replication slot "db_slot" is active for PID 4242`, WalReceiverFatal},
		{"returns resume mismatch when the segment was recycled", "requested WAL segment has already been removed", WalReceiverResumeMismatch},
		{"returns retryable when the connection closes", "server closed the connection unexpectedly", WalReceiverRetryable},
		{"returns retryable when the connection is refused", "connection to server failed: Connection refused", WalReceiverRetryable},
		{"returns retryable when error output is empty", "", WalReceiverRetryable},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			spec := newWalReceiverTestSpec(t)
			toolstub.Write(
				t,
				spec.ClientTools.GetExecutable(spec.Version, pgshared.ExecutablePgReceivewal),
				toolstub.Spec{Script: fmt.Sprintf("echo '%s' >&2; exit 1", scenario.stderr)},
			)

			receiver := NewSource(
				Settings{},
			).runWalReceiver(t.Context(), walReceiverProcessSpec{Receiver: spec, ToolPath: spec.ClientTools.GetExecutable(spec.Version, pgshared.ExecutablePgReceivewal), SocketDirectory: t.TempDir()})
			assert.Equal(t, scenario.disposition, receiver.Disposition)
			if scenario.disposition == WalReceiverFatal {
				require.ErrorContains(
					t,
					receiver.FatalErr,
					"pg_receivewal fatal error: exit status 1; stderr: "+scenario.stderr,
				)
				assert.NotContains(t, receiver.FatalErr.Error(), spec.ClientTools.Root)
			}
		})
	}
	t.Run("captures the rejection when stderr arrives after the receiver exits", func(t *testing.T) {
		t.Parallel()
		spec := newWalReceiverTestSpec(t)
		toolstub.Write(
			t,
			spec.ClientTools.GetExecutable(spec.Version, pgshared.ExecutablePgReceivewal),
			toolstub.Spec{Script: "(sleep 0.2; echo 'FATAL: password authentication failed' >&2) >/dev/null &\nexit 1"},
		)
		receiver := NewSource(
			Settings{},
		).runWalReceiver(t.Context(), walReceiverProcessSpec{Receiver: spec, ToolPath: spec.ClientTools.GetExecutable(spec.Version, pgshared.ExecutablePgReceivewal), SocketDirectory: t.TempDir()})
		assert.Equal(t, WalReceiverFatal, receiver.Disposition)
		require.ErrorContains(t, receiver.FatalErr, "password authentication failed")
	})
	t.Run("waits ten seconds before killing a receiver that ignores the interrupt", func(t *testing.T) {
		t.Parallel()
		spec := newWalReceiverTestSpec(t)
		pidPath := filepath.Join(t.TempDir(), "pid")
		toolstub.Write(
			t,
			spec.ClientTools.GetExecutable(spec.Version, pgshared.ExecutablePgReceivewal),
			toolstub.Spec{Script: fmt.Sprintf("trap '' INT\necho $$ > %q\nwhile true; do sleep 0.1; done", pidPath)},
		)

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		completed := make(chan WalReceiverExit, 1)
		go func() {
			completed <- NewSource(Settings{}).runWalReceiver(ctx, walReceiverProcessSpec{Receiver: spec, ToolPath: spec.ClientTools.GetExecutable(spec.Version, pgshared.ExecutablePgReceivewal), SocketDirectory: t.TempDir()})
		}()
		receiverPID := waitForToolPID(t, pidPath)

		startedAt := time.Now()
		cancel()
		receiver := <-completed
		assert.Equal(t, WalReceiverStopped, receiver.Disposition)
		assert.GreaterOrEqual(t, time.Since(startedAt), 10*time.Second)
		assert.Less(t, time.Since(startedAt), 15*time.Second)
		require.ErrorIs(t, syscall.Kill(receiverPID, 0), syscall.ESRCH)
	})
}

func TestWalReceiverClientArguments(t *testing.T) {
	t.Parallel()
	for _, hasTunnel := range []bool{true, false} {
		scenario := "uses only the private socket when upstream uses a tunnel"
		if !hasTunnel {
			scenario = "uses only the private socket when upstream has no tunnel"
		}
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			spec := newWalReceiverTestSpec(t)
			envPath := filepath.Join(t.TempDir(), "env")
			stub := toolstub.Write(
				t,
				spec.ClientTools.GetExecutable(spec.Version, pgshared.ExecutablePgReceivewal),
				toolstub.Spec{Script: fmt.Sprintf("env > %q", envPath)},
			)

			settings := Settings{Host: "cluster.internal", Port: 41000, Username: "replicator"}
			if hasTunnel {
				settings.HostAddr = "127.0.0.1"
			}
			socketDirectory := t.TempDir()
			receiver := NewSource(
				settings,
			).runWalReceiver(t.Context(), walReceiverProcessSpec{Receiver: spec, ToolPath: spec.ClientTools.GetExecutable(spec.Version, pgshared.ExecutablePgReceivewal), SocketDirectory: socketDirectory})
			assert.Equal(t, WalReceiverRetryable, receiver.Disposition)
			assert.Equal(
				t,
				[]string{
					"--directory=" + spec.WatchDir,
					"--slot=slot",
					"--no-loop",
					"--synchronous",
					"--verbose",
					"--no-password",
					"-h",
					socketDirectory,
					"-p",
					"5432",
					"-U",
					"replicator",
				},
				stub.GetLastArgs(t),
			)

			env, err := os.ReadFile(envPath)
			require.NoError(t, err)
			assert.Contains(t, string(env), "PGAPPNAME="+spec.ApplicationName)
			assert.Contains(t, string(env), "PGSSLMODE=disable")
			assert.NotContains(t, string(env), "PGHOSTADDR=")
			assert.NotContains(t, string(env), "cluster.internal")
		})
	}
}

// capturedForkRefusal is what pg_receivewal printed in TestTimelineCrossing when it resumed beyond
// the fork point of a promoted standby that never received the former primary's last writes.
const capturedForkRefusal = `pg_receivewal: starting log streaming at 0/7000000 (timeline 1)
pg_receivewal: error: could not send replication command "START_REPLICATION": ERROR:  requested starting point 0/7000000 on timeline 1 is not in this server's history`

func TestWalReceiverForkRealignment(t *testing.T) {
	t.Parallel()

	_, standbyEndpoint := containers.StartPhysicalPrimaryWithStandby(t, "postgres:17")
	standby := testServer{endpoint: standbyEndpoint, image: "postgres:17", version: pgshared.Version17}
	promoteCrossingStandby(t, standby.connectAs(t, getAdminRole()))
	fork := standby.newSource(getAdminRole()).mustReadFork(t, standby.readSystemIdentifier(t))

	for _, scenario := range []struct {
		name         string
		stderr       string
		disposition  WalReceiverDisposition
		expectedFork *WalReceiverFork
	}{
		{
			name:         "returns fork realignment with the fork point when the server refuses a start beyond it",
			stderr:       capturedForkRefusal,
			disposition:  WalReceiverForkRealignment,
			expectedFork: &WalReceiverFork{LeftTimelineID: 1, ForkLSN: fork.ForkLSN},
		},
		{
			name:        "returns retryable when the refused timeline is not in the server's history",
			stderr:      "ERROR:  requested starting point 0/7000000 on timeline 5 is not in this server's history",
			disposition: WalReceiverRetryable,
		},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			spec := newWalReceiverTestSpec(t)
			spec.ExpectedSystemIdentifier = standby.readSystemIdentifier(t)
			toolPath := spec.ClientTools.GetExecutable(spec.Version, pgshared.ExecutablePgReceivewal)
			toolstub.Write(
				t,
				toolPath,
				toolstub.Spec{Script: fmt.Sprintf("cat >&2 <<'REFUSAL'\n%s\nREFUSAL\nexit 1", scenario.stderr)},
			)

			receiver := standby.newSource(getAdminRole()).runWalReceiver(
				t.Context(),
				walReceiverProcessSpec{Receiver: spec, ToolPath: toolPath, SocketDirectory: t.TempDir()},
			)

			require.Equal(t, scenario.disposition, receiver.Disposition)
			require.Equal(t, scenario.expectedFork, receiver.Fork)
		})
	}
}

func (s *Source) mustReadFork(t *testing.T, systemIdentifier string) TimelineFork {
	t.Helper()

	history, err := s.GetTimelineHistory(
		t.Context(),
		TimelineHistoryRequest{ExpectedSystemIdentifier: systemIdentifier, TimelineID: 2},
	)
	require.NoError(t, err)

	return history.Fork
}
