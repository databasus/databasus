package psql

import (
	"context"
	"errors"
	"io"
	"testing"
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
}

func (f *fakeExecRunner) Exec(
	_ context.Context, cmd []string, _ io.Reader, env []string,
) (containerexec.Result, error) {
	f.recorded = append(f.recorded, recordedExec{cmd: cmd, env: env})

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
