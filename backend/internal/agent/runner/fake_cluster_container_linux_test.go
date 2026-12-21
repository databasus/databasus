package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/agent/dbconn"
	"databasus-backend/internal/agent/verifier"
)

const connectionTimeout = `psql: error: connection to server at "127.0.0.1", port 5432 failed: timeout expired`

// fakeClusterContainer answers the commands a physical verification runs in its container the
// way the image's tools do, from a scripted cluster: the recovery script's outcome, how many
// readiness checks pass before the server answers, whether its process is still there, what the
// restored databases hold and whether their pages match their checksums.
type fakeClusterContainer struct {
	mu    sync.Mutex
	execs []recordedClusterExec

	extractResult      containerexec.Result
	scriptResult       containerexec.Result
	runScript          func(context.Context) error
	startResult        containerexec.Result
	pollsUntilReady    int
	isServerGone       bool
	serverLog          string
	timeoutsByDatabase map[string]int
	bootstrapSuperuser string
	isInRecovery       bool
	reachedLsn         string
	databases          []fakeRestoredDatabase
	checksumVersion    int
	checksumsResult    containerexec.Result
	execErrByCommand   map[string]error

	readinessPolls  atomic.Int32
	onReadinessPoll func(poll int32)
	diskUsageBytes  atomic.Int64
	hasMeasuredDisk atomic.Bool
	isTerminated    atomic.Bool
}

type recordedClusterExec struct {
	cmd []string
	env []string
}

type fakeRestoredDatabase struct {
	name             string
	schemaCount      int
	tableCount       int
	sizeBytes        int64
	isRefusingAccess bool
}

func newHealthyClusterContainer() *fakeClusterContainer {
	return &fakeClusterContainer{
		bootstrapSuperuser: "postgres",
		reachedLsn:         "0/3000060",
		databases: []fakeRestoredDatabase{
			{name: "app", schemaCount: 2, tableCount: 5, sizeBytes: 9_000_000},
			{name: "postgres", schemaCount: 1, tableCount: 0, sizeBytes: 7_000_000},
		},
		checksumVersion: 1,
	}
}

func (c *fakeClusterContainer) Exec(
	ctx context.Context, cmd []string, stdin io.Reader, env []string,
) (containerexec.Result, error) {
	if stdin != nil {
		_, _ = io.Copy(io.Discard, stdin)
	}

	c.mu.Lock()
	c.execs = append(c.execs, recordedClusterExec{cmd: slices.Clone(cmd), env: slices.Clone(env)})
	execErr := c.execErrByCommand[getClusterStep(cmd)]
	c.mu.Unlock()

	if getClusterStep(cmd) == "extract" {
		return c.extractResult, execErr
	}

	if execErr != nil {
		return containerexec.Result{}, execErr
	}

	switch getClusterStep(cmd) {
	case "prepare", "write access files", "pg_ctl stop":
		return containerexec.Result{ExitCode: 0}, nil
	case "recovery script":
		if c.runScript != nil {
			return c.scriptResult, c.runScript(ctx)
		}
		return c.scriptResult, nil
	case "pg_ctl start":
		return c.startResult, nil
	case "pg_isready":
		return c.answerReadiness(), nil
	case "server liveness":
		if c.isServerGone {
			return containerexec.Result{ExitCode: 1}, nil
		}

		return containerexec.Result{ExitCode: 0}, nil
	case "tail":
		return containerexec.Result{ExitCode: 0, Stdout: c.serverLog}, nil
	case "psql":
		return c.answerQuery(cmd), nil
	case "pg_controldata":
		return containerexec.Result{
			ExitCode: 0,
			Stdout: fmt.Sprintf(
				"Database cluster state:               shut down\nData page checksum version:           %d\n",
				c.checksumVersion,
			),
		}, nil
	case "pg_checksums":
		return c.checksumsResult, nil
	default:
		return containerexec.Result{ExitCode: 127, Stderr: "unknown command " + strings.Join(cmd, " ")}, nil
	}
}

func (c *fakeClusterContainer) GetInContainerConn() dbconn.Conn { return testConn() }

func (c *fakeClusterContainer) GetDiskUsageBytes(context.Context) (int64, error) {
	c.hasMeasuredDisk.Store(true)
	return c.diskUsageBytes.Load(), nil
}

func (c *fakeClusterContainer) Terminate(context.Context) error {
	c.isTerminated.Store(true)

	return nil
}

func (c *fakeClusterContainer) answerReadiness() containerexec.Result {
	poll := c.readinessPolls.Add(1)
	if c.onReadinessPoll != nil {
		c.onReadinessPoll(poll)
	}

	if c.pollsUntilReady >= 0 && int(poll) > c.pollsUntilReady {
		return containerexec.Result{ExitCode: 0}
	}

	return containerexec.Result{ExitCode: 2}
}

func (c *fakeClusterContainer) answerQuery(cmd []string) containerexec.Result {
	database := getFlagValue(cmd, "-d")
	if c.timeoutsByDatabase[database] > 0 {
		c.timeoutsByDatabase[database]--
		return containerexec.Result{ExitCode: 2, Stderr: connectionTimeout}
	}

	sql := cmd[len(cmd)-1]

	switch {
	case sql == verifier.DBSizeSQL:
		return containerexec.Result{Stdout: "10485760\n"}
	case sql == verifier.SchemaCountSQL:
		return containerexec.Result{ExitCode: 2, Stderr: connectionTimeout}
	case sql == verifier.TableCountSQL:
		return containerexec.Result{Stdout: "3\n"}
	case sql == "SELECT 1":
		return containerexec.Result{Stdout: "1\n"}
	case strings.Contains(sql, "oid = 10"):
		return containerexec.Result{ExitCode: 0, Stdout: c.bootstrapSuperuser + "\n"}
	case strings.Contains(sql, "pg_is_in_recovery"):
		if c.isInRecovery {
			return containerexec.Result{ExitCode: 0, Stdout: "t\n"}
		}

		return containerexec.Result{ExitCode: 0, Stdout: "f\n"}
	case strings.Contains(sql, "pg_current_wal_insert_lsn"):
		return containerexec.Result{ExitCode: 0, Stdout: c.reachedLsn + "\n"}
	case strings.Contains(sql, "FROM pg_database"):
		names := []string{}
		for _, restoredDatabase := range c.databases {
			names = append(names, restoredDatabase.name)
		}

		namesJSON, _ := json.Marshal(names)

		return containerexec.Result{ExitCode: 0, Stdout: string(namesJSON) + "\n"}
	case strings.Contains(sql, "json_build_array"):
		for _, restoredDatabase := range c.databases {
			if restoredDatabase.name != database {
				continue
			}

			if restoredDatabase.isRefusingAccess {
				return containerexec.Result{
					ExitCode: 2,
					Stderr: `psql: error: connection to server at "127.0.0.1", port 5432 failed: ` +
						`FATAL:  invalid page in block 0 of relation base/16384/1259`,
				}
			}

			return containerexec.Result{ExitCode: 0, Stdout: fmt.Sprintf(
				"[%d, %d, %d]\n", restoredDatabase.schemaCount, restoredDatabase.tableCount, restoredDatabase.sizeBytes,
			)}
		}

		return containerexec.Result{ExitCode: 2, Stderr: "FATAL:  database does not exist"}
	default:
		return containerexec.Result{ExitCode: 1, Stderr: "unexpected query " + sql}
	}
}

func (c *fakeClusterContainer) getExecs() []recordedClusterExec {
	c.mu.Lock()
	defer c.mu.Unlock()

	return slices.Clone(c.execs)
}

// getSteps names every command in order, with consecutive repeats of one step folded together.
func (c *fakeClusterContainer) getSteps() []string {
	steps := []string{}
	for _, recorded := range c.getExecs() {
		step := getClusterStep(recorded.cmd)
		if len(steps) > 0 && steps[len(steps)-1] == step {
			continue
		}

		steps = append(steps, step)
	}

	return steps
}

func (c *fakeClusterContainer) findExecs(step string) []recordedClusterExec {
	found := []recordedClusterExec{}
	for _, recorded := range c.getExecs() {
		if getClusterStep(recorded.cmd) == step {
			found = append(found, recorded)
		}
	}

	return found
}

func (c *fakeClusterContainer) getQueriesByDatabase() map[string][]recordedClusterExec {
	attempts := map[string][]recordedClusterExec{}
	for _, query := range c.findExecs("psql") {
		database := getFlagValue(query.cmd, "-d")
		attempts[database] = append(attempts[database], query)
	}

	return attempts
}

func getClusterStep(cmd []string) string {
	switch cmd[0] {
	case "flock":
		if slices.Contains(cmd, "--agent-extract") {
			return "extract"
		}

		return "prepare"
	case "sh":
		if cmd[1] != "-c" {
			return "recovery script"
		}

		if strings.Contains(cmd[2], "postmaster.pid") {
			return "server liveness"
		}

		return "write access files"
	case "pg_ctl":
		return "pg_ctl " + cmd[1]
	default:
		return cmd[0]
	}
}

func getFlagValue(cmd []string, flag string) string {
	for index, arg := range cmd[:len(cmd)-1] {
		if arg == flag {
			return cmd[index+1]
		}
	}

	return ""
}
