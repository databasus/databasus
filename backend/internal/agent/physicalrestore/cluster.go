package physicalrestore

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"databasus-backend/internal/agent/containerexec"
)

const (
	serverLogTailLines = 100
	stopTimeoutSeconds = 3600

	// The pid file may not exist yet right after pg_ctl returns, and the process that will become
	// the server may still be the shell pg_ctl starts it through, so one observation without a
	// server process is not proof that it exited.
	deadObservationsToExit = 2
)

const accessFilesScript = `set -eu
printf 'local all all trust\nhost all all 127.0.0.1/32 trust\n' > "$1"
: > "$2"
if [ ! -f "$3/postgresql.conf" ]; then
    : > "$3/postgresql.conf"
fi`

// serverLivenessScript reads the server's pid from the first line of postmaster.pid. Until that
// file exists it looks for any postgres process. A process counts as alive only when it exists and
// is not a zombie: the container's main process never reaps, so an exited server stays a zombie,
// and both pg_ctl status and kill -0 would still report it running.
const serverLivenessScript = `is_alive() {
    line=$(cat "$2/$1/stat" 2>/dev/null) || return 1
    state=${line##*) }
    state=${state%% *}
    [ "$state" != Z ]
}
if [ -f "$1/postmaster.pid" ]; then
    pid=$(head -n 1 "$1/postmaster.pid")
    is_alive "$pid" "$2" && exit 0
    exit 1
fi
for stat in "$2"/[0-9]*/stat; do
    line=$(cat "$stat" 2>/dev/null) || continue
    comm=${line#*(}
    comm=${comm%)*}
    pid=${stat#"$2"/}
    pid=${pid%/stat}
    if [ "$comm" = postgres ] && is_alive "$pid" "$2"; then
        exit 0
    fi
done
exit 1`

// Cluster is the cluster the recovery script built in the container.
type Cluster struct {
	exec    containerexec.Runner
	dataDir string
}

func NewCluster(exec containerexec.Runner, pgMajor string) *Cluster {
	return &Cluster{exec: exec, dataDir: getDataDir(pgMajor)}
}

// WriteAccessFiles writes the agent's own access rules, which admit only connections from inside
// the container, and an empty postgresql.conf when the source kept its configuration outside the
// data directory: the server refuses to start without one.
func (c *Cluster) WriteAccessFiles(ctx context.Context) error {
	return c.runChecked(ctx, "write the access files", []string{
		"sh", "-c", accessFilesScript, "sh", hbaFilePath, identFilePath, c.dataDir,
	})
}

// Start launches the server without waiting: the wait of pg_ctl is bounded by its timeout, while
// WAL replay lasts as long as the set's WAL. The -c settings override postgresql.conf and
// postgresql.auto.conf of the backup.
func (c *Cluster) Start(ctx context.Context, sharedBuffersMb int) error {
	return c.runChecked(ctx, "start the restored server", []string{
		"pg_ctl", "start", "-W",
		"-D", c.dataDir,
		"-l", serverLogPath,
		"-o", strings.Join(getServerOptions(sharedBuffersMb), " "),
	})
}

// getServerOptions is passed through pg_ctl's shell, so ” is an empty value.
func getServerOptions(sharedBuffersMb int) []string {
	settings := []string{
		"hba_file=" + hbaFilePath,
		"ident_file=" + identFilePath,
		"listen_addresses=" + serverHost,
		"port=" + strconv.Itoa(serverPort),
		"unix_socket_directories=" + socketDir,
		"ssl=off",
		"shared_preload_libraries=''",
		"archive_mode=off",
		"primary_conninfo=''",
		"hot_standby=off",
		"huge_pages=off",
		"jit=off",
		"shared_buffers=" + strconv.Itoa(sharedBuffersMb) + "MB",
		"fsync=off",
		"synchronous_commit=off",
		"logging_collector=off",
		"log_destination=stderr",
	}

	options := make([]string, 0, len(settings))
	for _, setting := range settings {
		options = append(options, "-c "+setting)
	}

	return options
}

// WaitForRecoveryEnd has no timeout of its own: with hot_standby off the server answers only once
// recovery ends, however long the replay takes. The wait ends when the server answers, when its
// process exits (ErrServerExited) or when ctx ends.
func (c *Cluster) WaitForRecoveryEnd(ctx context.Context, pollInterval time.Duration) error {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	deadObservations := 0

	for {
		isReady, err := c.isAcceptingConnections(ctx)
		if err != nil {
			return err
		}

		if isReady {
			return nil
		}

		isAlive, err := c.isServerAlive(ctx)
		if err != nil {
			return err
		}

		if isAlive {
			deadObservations = 0
		} else {
			deadObservations++
		}

		if deadObservations >= deadObservationsToExit {
			return ErrServerExited
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func getServerLivenessCmd(dataDir, procRoot string) []string {
	return []string{"sh", "-c", serverLivenessScript, "sh", dataDir, procRoot}
}

// GetServerLogTail returns the last lines of the server log, or why they could not be read.
func (c *Cluster) GetServerLogTail(ctx context.Context) string {
	result, err := c.exec.Exec(ctx, []string{"tail", "-n", strconv.Itoa(serverLogTailLines), serverLogPath}, nil, nil)
	if err != nil {
		return fmt.Sprintf("could not read the server log: %v", err)
	}

	if result.ExitCode != 0 {
		return fmt.Sprintf("could not read the server log: %s", strings.TrimSpace(result.Stderr))
	}

	return result.Stdout
}

// Stop shuts the server down cleanly, which the checksum check requires.
func (c *Cluster) Stop(ctx context.Context) error {
	return c.runChecked(ctx, "stop the restored server", []string{
		"pg_ctl", "stop", "-D", c.dataDir, "-m", "fast", "-t", strconv.Itoa(stopTimeoutSeconds),
	})
}

func (c *Cluster) isAcceptingConnections(ctx context.Context) (bool, error) {
	result, err := c.exec.Exec(ctx, []string{
		"pg_isready", "-q", "-h", serverHost, "-p", strconv.Itoa(serverPort),
	}, nil, nil)
	if err != nil {
		return false, fmt.Errorf("check the restored server's readiness: %w", err)
	}

	return result.ExitCode == 0, nil
}

func (c *Cluster) isServerAlive(ctx context.Context) (bool, error) {
	result, err := c.exec.Exec(ctx, getServerLivenessCmd(c.dataDir, "/proc"), nil, nil)
	if err != nil {
		return false, fmt.Errorf("check the restored server's process: %w", err)
	}

	switch result.ExitCode {
	case 0:
		return true, nil
	case 1:
		return false, nil
	default:
		return false, fmt.Errorf(
			"check the restored server's process: exited %d: %s", result.ExitCode, strings.TrimSpace(result.Stderr),
		)
	}
}

func (c *Cluster) runChecked(ctx context.Context, step string, cmd []string) error {
	result, err := c.exec.Exec(ctx, cmd, nil, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", step, err)
	}

	if result.ExitCode != 0 {
		return &CommandError{
			Step:     step,
			ExitCode: result.ExitCode,
			Output:   strings.TrimSpace(result.Stdout + "\n" + result.Stderr),
		}
	}

	return nil
}
