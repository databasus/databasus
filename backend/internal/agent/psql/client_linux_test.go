package psql

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/agent/dbconn"
)

type recordedExec struct {
	cmd []string
	env []string
}

type fakeExecRunner struct {
	recorded []recordedExec
	result   containerexec.Result
	err      error
	respond  func(context.Context, int) (containerexec.Result, error)
}

func (f *fakeExecRunner) Exec(
	ctx context.Context, cmd []string, _ io.Reader, env []string,
) (containerexec.Result, error) {
	f.recorded = append(f.recorded, recordedExec{cmd: cmd, env: env})

	if f.respond != nil {
		return f.respond(ctx, len(f.recorded))
	}

	return f.result, f.err
}

func testConn() dbconn.Conn {
	return dbconn.Conn{Host: "127.0.0.1", Port: 5432, User: "postgres", Password: "deadbeef", Database: "postgres"}
}

func TestQueryValue(t *testing.T) {
	t.Parallel()

	t.Run(
		"runs psql inside the container with the password and statement timeout in its environment",
		func(t *testing.T) {
			t.Parallel()
			runner := &fakeExecRunner{result: containerexec.Result{ExitCode: 0, Stdout: "42\n"}}

			value, err := NewClient(runner, testConn()).QueryValue(t.Context(), "SELECT 42", 30*time.Second)

			require.NoError(t, err)
			assert.Equal(t, "42", value)
			require.Len(t, runner.recorded, 1)
			assert.Equal(t, []string{
				"psql", "-X", "-A", "-t", "-q", "-v", "ON_ERROR_STOP=1",
				"-h", "127.0.0.1", "-p", "5432", "-U", "postgres", "-d", "postgres",
				"-c", "SELECT 42",
			}, runner.recorded[0].cmd)
			assert.Equal(t, []string{
				"PGPASSWORD=deadbeef",
				"PGCONNECT_TIMEOUT=5",
				"PGOPTIONS=-c statement_timeout=30000",
			}, runner.recorded[0].env)
		},
	)

	t.Run("passes the session settings after the statement timeout when the client has them", func(t *testing.T) {
		t.Parallel()
		runner := &fakeExecRunner{result: containerexec.Result{ExitCode: 0, Stdout: "postgres\n"}}
		client := NewSessionClient(
			runner,
			testConn(),
			[]string{"local_preload_libraries=", "search_path=pg_catalog"},
		)

		_, err := client.QueryValue(t.Context(), "SELECT current_user", 30*time.Second)

		require.NoError(t, err)
		require.Len(t, runner.recorded, 1)
		assert.Contains(
			t,
			runner.recorded[0].env,
			"PGOPTIONS=-c statement_timeout=30000 -c local_preload_libraries= -c search_path=pg_catalog",
		)
	})
	t.Run("keeps inner newlines when the value spans several lines", func(t *testing.T) {
		t.Parallel()
		runner := &fakeExecRunner{result: containerexec.Result{ExitCode: 0, Stdout: "first line\nsecond line\n"}}

		value, err := NewClient(runner, testConn()).QueryValue(t.Context(), "SELECT 1", time.Second)

		require.NoError(t, err)
		assert.Equal(t, "first line\nsecond line", value)
	})

	t.Run("returns the psql error output when psql exits with a nonzero code", func(t *testing.T) {
		t.Parallel()
		runner := &fakeExecRunner{result: containerexec.Result{
			ExitCode: 2,
			Stderr:   "psql: error: connection to server at \"127.0.0.1\", port 5432 failed: Connection refused\n",
		}}

		_, err := NewClient(runner, testConn()).QueryValue(t.Context(), "SELECT 1", time.Second)

		require.ErrorIs(t, err, ErrQueryFailed)
		assert.Contains(t, err.Error(), "exit code 2")
		assert.Contains(t, err.Error(), "Connection refused")
		assert.NotContains(t, err.Error(), testConn().Password)
	})

	t.Run("returns an exec error when the container cannot run psql", func(t *testing.T) {
		t.Parallel()
		runner := &fakeExecRunner{err: errors.New("container is not running")}

		_, err := NewClient(runner, testConn()).QueryValue(t.Context(), "SELECT 1", time.Second)

		require.Error(t, err)
		require.NotErrorIs(t, err, ErrQueryFailed)
		assert.Contains(t, err.Error(), "container is not running")
	})
}

func TestExecStatements(t *testing.T) {
	t.Parallel()

	t.Run("runs every statement in one psql call that stops at the first error", func(t *testing.T) {
		t.Parallel()
		runner := &fakeExecRunner{result: containerexec.Result{ExitCode: 0}}

		err := NewClient(runner, testConn()).ExecStatements(
			t.Context(), []string{"SELECT a()", "SELECT b()"}, time.Minute,
		)

		require.NoError(t, err)
		require.Len(t, runner.recorded, 1)
		assert.Contains(t, runner.recorded[0].cmd, "ON_ERROR_STOP=1")
		assert.Equal(
			t,
			[]string{"-c", "SELECT a()", "-c", "SELECT b()"},
			runner.recorded[0].cmd[len(runner.recorded[0].cmd)-4:],
		)
	})

	t.Run("runs nothing when there are no statements", func(t *testing.T) {
		t.Parallel()
		runner := &fakeExecRunner{}

		err := NewClient(runner, testConn()).ExecStatements(t.Context(), nil, time.Minute)

		require.NoError(t, err)
		assert.Empty(t, runner.recorded)
	})

	t.Run("returns the failing statement output when a statement fails", func(t *testing.T) {
		t.Parallel()
		runner := &fakeExecRunner{result: containerexec.Result{
			ExitCode: 3, Stderr: "ERROR:  function b() does not exist\n",
		}}

		err := NewClient(runner, testConn()).ExecStatements(t.Context(), []string{"SELECT b()"}, time.Minute)

		require.ErrorIs(t, err, ErrQueryFailed)
		assert.Contains(t, err.Error(), "function b() does not exist")
	})
}

func TestCheckReady(t *testing.T) {
	t.Parallel()

	t.Run("queries over the tcp loopback when checking readiness", func(t *testing.T) {
		t.Parallel()
		runner := &fakeExecRunner{result: containerexec.Result{ExitCode: 0, Stdout: "1\n"}}

		err := NewClient(runner, testConn()).CheckReady(t.Context())

		require.NoError(t, err)
		require.Len(t, runner.recorded, 1)
		assert.Contains(t, runner.recorded[0].cmd, "127.0.0.1")
		assert.Equal(t, []string{"-c", "SELECT 1"}, runner.recorded[0].cmd[len(runner.recorded[0].cmd)-2:])
	})
}

func TestQueryRequiredValue(t *testing.T) {
	t.Parallel()
	const diagnostic = `psql: error: connection to server at "127.0.0.1", port 5432 failed: timeout expired`
	timeout := containerexec.Result{ExitCode: 2, Stderr: diagnostic + "\n"}
	read := RequiredRead{Logger: slog.New(slog.DiscardHandler), StatementTimeout: 30 * time.Second}

	t.Run("returns the value after two connection timeouts", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			var logs bytes.Buffer
			started := time.Now()
			runner := &fakeExecRunner{respond: func(ctx context.Context, attempt int) (containerexec.Result, error) {
				deadline, _ := ctx.Deadline()
				assert.Equal(t, 70*time.Second, time.Until(deadline))
				assert.Equal(t, time.Duration(attempt-1)*32*time.Second, time.Since(started))

				if attempt == 3 {
					return containerexec.Result{Stdout: "42\n"}, nil
				}

				<-time.After(30 * time.Second)

				return timeout, nil
			}}
			policy := read
			policy.Logger = slog.New(slog.NewTextHandler(&logs, nil))

			value, err := NewClient(runner, testConn()).QueryRequiredValue(t.Context(), "SELECT 42", policy)

			require.NoError(t, err)
			assert.Equal(t, "42", value)
			require.Len(t, runner.recorded, 3)
			for _, call := range runner.recorded {
				assert.Equal(t, runner.recorded[0], call)
				assert.Contains(t, call.env, "PGCONNECT_TIMEOUT=30")
				assert.Contains(t, call.env, "LC_ALL=C")
				assert.Contains(t, call.env, "PGOPTIONS=-c statement_timeout=30000")
			}

			assert.Equal(t, 2, strings.Count(logs.String(), "level=WARN"))
			for _, field := range []string{"database=postgres", "attempt=2", "attempt=3", `reason="connection timeout"`, "elapsed_ms=30000"} {
				assert.Contains(t, logs.String(), field)
			}

			for _, secret := range []string{testConn().Password, "SELECT", diagnostic} {
				assert.NotContains(t, logs.String(), secret)
			}
		})
	})

	for _, failure := range []struct {
		name           string
		code           int
		stderr, stdout string
		attempts       int
	}{
		{"stops when authentication fails", 2, "FATAL: password authentication failed", "", 2},
		{"stops when access is denied", 2, "FATAL: permission denied for database", "", 2},
		{"stops when the database is missing", 2, "FATAL: database does not exist", "", 2},
		{"stops when the connection is refused", 2, "Connection refused", "", 2},
		{"stops when the statement times out", 3, "ERROR: canceling statement due to statement timeout", "", 2},
		{"stops with a different exit code", 1, diagnostic, "", 2},
		{"stops when a notice quotes the timeout", 2, "NOTICE: " + diagnostic, "", 2},
		{"stops when the query returned output", 2, diagnostic, "1", 2},
		{"stops after three connection timeouts", 2, diagnostic, "", 3},
	} {
		t.Run(failure.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				response := containerexec.Result{ExitCode: failure.code, Stderr: failure.stderr, Stdout: failure.stdout}
				runner := &fakeExecRunner{respond: func(_ context.Context, attempt int) (containerexec.Result, error) {
					if attempt == 1 {
						return timeout, nil
					}

					return response, nil
				}}
				started := time.Now()

				_, err := NewClient(runner, testConn()).QueryRequiredValue(t.Context(), "SELECT 1", read)

				require.ErrorIs(t, err, ErrQueryFailed)
				require.ErrorContains(t, err, failure.stderr)
				assert.Len(t, runner.recorded, failure.attempts)
				assert.Equal(t, time.Duration(failure.attempts-1)*2*time.Second, time.Since(started))
			})
		})
	}

	t.Run("stops waiting when the job is cancelled", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			time.AfterFunc(time.Second, cancel)
			runner := &fakeExecRunner{result: timeout}
			started := time.Now()

			_, err := NewClient(runner, testConn()).QueryRequiredValue(ctx, "SELECT 1", read)

			require.ErrorIs(t, err, context.Canceled)
			assert.Equal(t, time.Second, time.Since(started))
			assert.Len(t, runner.recorded, 1)
		})
	})

	for _, limit := range []struct {
		name                              string
		jobLimit, statementLimit, elapsed time.Duration
	}{
		{"stops during execution when the job deadline expires", time.Second, 30 * time.Second, time.Second},
		{"returns the execution error when the container call times out", time.Hour, 5 * time.Minute, 340 * time.Second},
	} {
		t.Run(limit.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), limit.jobLimit)
				defer cancel()

				policy := read
				policy.StatementTimeout = limit.statementLimit
				runner := &fakeExecRunner{respond: func(ctx context.Context, _ int) (containerexec.Result, error) {
					<-ctx.Done()

					return timeout, ctx.Err()
				}}
				started := time.Now()

				_, err := NewClient(runner, testConn()).QueryRequiredValue(ctx, "SELECT 1", policy)

				require.ErrorIs(t, err, context.DeadlineExceeded)
				assert.Equal(t, limit.elapsed, time.Since(started))
				assert.Len(t, runner.recorded, 1)
			})
		})
	}
}
