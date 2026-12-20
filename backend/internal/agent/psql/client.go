// Package psql runs SQL against the restored database with psql inside the restore container.
// The container has no network, so the agent reaches the database only through commands it runs
// there; see "Verification agent" in docs/architecture.md.
package psql

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/agent/dbconn"
)

const (
	readinessQuery            = "SELECT 1"
	readinessStatementTimeout = 5 * time.Second
	connectTimeoutSeconds     = 5

	// Cancelling an exec call does not stop its process inside the container, so the server's
	// statement_timeout bounds a query and this grace only bounds the wait for psql to answer.
	execGrace = 10 * time.Second
)

type Client struct {
	runner          containerexec.Runner
	conn            dbconn.Conn
	sessionSettings []string
}

func NewClient(runner containerexec.Runner, conn dbconn.Conn) *Client {
	return &Client{runner: runner, conn: conn, sessionSettings: nil}
}

// NewSessionClient passes each "name=value" setting at connection start, so it overrides what the
// database's configuration, ALTER ROLE ... SET and ALTER DATABASE ... SET give the session. An
// empty value clears a list setting such as local_preload_libraries.
func NewSessionClient(runner containerexec.Runner, conn dbconn.Conn, sessionSettings []string) *Client {
	return &Client{runner: runner, conn: conn, sessionSettings: sessionSettings}
}

// QueryValue returns the single value of a query that yields one row with one column.
func (c *Client) QueryValue(ctx context.Context, sql string, statementTimeout time.Duration) (string, error) {
	return c.run(ctx, []string{sql}, statementTimeout)
}

// ExecStatements runs the statements one after another in one psql call; the first failing
// statement stops the rest.
func (c *Client) ExecStatements(ctx context.Context, statements []string, statementTimeout time.Duration) error {
	if len(statements) == 0 {
		return nil
	}

	_, err := c.run(ctx, statements, statementTimeout)

	return err
}

// CheckReady connects over the container's TCP loopback rather than the unix socket. The
// official image's entrypoint runs a temporary server during initdb that listens only on the
// socket, so a socket answer could come from it before the real server starts.
func (c *Client) CheckReady(ctx context.Context) error {
	_, err := c.run(ctx, []string{readinessQuery}, readinessStatementTimeout)

	return err
}

type command struct {
	args, env []string
	timeout   time.Duration
}

type RequiredRead struct {
	Logger           *slog.Logger
	StatementTimeout time.Duration
}

func (c *Client) QueryRequiredValue(ctx context.Context, sql string, read RequiredRead) (string, error) {
	const connectionLimit = 30 * time.Second
	const timeoutMessage = `psql: error: connection to server at "%s", port %d failed: timeout expired`

	cmd := command{
		args:    c.buildCommand([]string{sql}),
		env:     append(c.buildEnv(read.StatementTimeout, int(connectionLimit/time.Second)), "LC_ALL=C"),
		timeout: connectionLimit + read.StatementTimeout + execGrace,
	}
	diagnostic := fmt.Sprintf(timeoutMessage, c.conn.Host, c.conn.Port)

	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		started := time.Now()
		response, err := c.executeCommand(ctx, cmd)
		if err != nil {
			return "", err
		}

		isConnectionTimeout := response.ExitCode == 2 && response.Stdout == "" &&
			strings.TrimSuffix(response.Stderr, "\n") == diagnostic
		if attempt == 3 || !isConnectionTimeout {
			return getQueryValue(response)
		}

		elapsed := time.Since(started)

		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(2 * time.Second):
		}

		read.Logger.WarnContext(ctx, "retrying postgresql connection",
			slog.String("database", c.conn.Database),
			slog.Int("attempt", attempt+1),
			slog.String("reason", "connection timeout"),
			slog.Int64("elapsed_ms", elapsed.Milliseconds()),
		)
	}
}

func (c *Client) run(ctx context.Context, statements []string, statementTimeout time.Duration) (string, error) {
	response, err := c.executeCommand(ctx, command{
		args:    c.buildCommand(statements),
		env:     c.buildEnv(statementTimeout, connectTimeoutSeconds),
		timeout: statementTimeout + execGrace,
	})
	if err != nil {
		return "", err
	}

	return getQueryValue(response)
}

func (c *Client) executeCommand(ctx context.Context, cmd command) (containerexec.Result, error) {
	execCtx, cancel := context.WithTimeout(ctx, cmd.timeout)
	defer cancel()

	response, err := c.runner.Exec(execCtx, cmd.args, nil, cmd.env)
	if err != nil {
		return containerexec.Result{}, fmt.Errorf("run psql: %w", err)
	}

	return response, execCtx.Err()
}

func getQueryValue(execResult containerexec.Result) (string, error) {
	if execResult.ExitCode != 0 {
		return "", fmt.Errorf(
			"%w with exit code %d: %s", ErrQueryFailed, execResult.ExitCode, strings.TrimSpace(execResult.Stderr),
		)
	}

	return strings.TrimSuffix(execResult.Stdout, "\n"), nil
}

func (c *Client) buildCommand(statements []string) []string {
	cmd := []string{
		"psql", "-X", "-A", "-t", "-q",
		"-v", "ON_ERROR_STOP=1",
		"-h", c.conn.Host,
		"-p", strconv.Itoa(c.conn.Port),
		"-U", c.conn.User,
		"-d", c.conn.Database,
	}

	for _, statement := range statements {
		cmd = append(cmd, "-c", statement)
	}

	return cmd
}

func (c *Client) buildEnv(statementTimeout time.Duration, connectSeconds int) []string {
	options := []string{fmt.Sprintf("-c statement_timeout=%d", statementTimeout.Milliseconds())}
	for _, setting := range c.sessionSettings {
		options = append(options, "-c "+setting)
	}

	return []string{
		"PGPASSWORD=" + c.conn.Password,
		"PGCONNECT_TIMEOUT=" + strconv.Itoa(connectSeconds),
		"PGOPTIONS=" + strings.Join(options, " "),
	}
}
