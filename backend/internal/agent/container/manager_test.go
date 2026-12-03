package container

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/agent/dbconn"
	"databasus-backend/internal/agent/psql"
)

type refusingExecRunner struct{}

func (refusingExecRunner) Exec(context.Context, []string, io.Reader, []string) (containerexec.Result, error) {
	return containerexec.Result{
		ExitCode: 2,
		Stderr: "psql: error: connection to server at \"127.0.0.1\", port 5432 failed: " +
			"Connection refused\n\tIs the server running on that host and accepting TCP/IP connections?\n",
	}, nil
}

func TestWaitForReady(t *testing.T) {
	t.Run("returns deadline with last readiness error when the database refuses connections", func(t *testing.T) {
		const password = "secret-restore-pw-123"

		readiness := psql.NewClient(refusingExecRunner{}, dbconn.Conn{
			Host: "127.0.0.1", Port: pgInternalPort, User: restoreUser, Password: password, Database: restoreDB,
		})

		err := waitForReady(t.Context(), readiness, 100*time.Millisecond)

		require.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Contains(t, err.Error(), "last readiness error")
		assert.Contains(t, err.Error(), "Connection refused",
			"the error must say why Postgres stayed unreachable, not only that time ran out")
		assert.NotContains(t, err.Error(), password, "the report must not leak the database password")
	})
}
