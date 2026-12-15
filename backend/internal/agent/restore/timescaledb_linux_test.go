package restore

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/engines/postgresql/logical/pgrestore"
)

func TestRunTimescaleRestoreSteps(t *testing.T) {
	t.Parallel()

	t.Run("runs the pre restore statements in one psql call", func(t *testing.T) {
		t.Parallel()
		exec := &fakeExecRunner{result: containerexec.Result{ExitCode: 0}}

		err := NewRestorer(slog.New(slog.DiscardHandler)).RunTimescalePreRestore(t.Context(), exec, testConn())

		require.NoError(t, err)
		require.Len(t, exec.recorded, 1)
		for _, statement := range pgrestore.GetTimescaleDBPreRestoreStatements() {
			assert.Contains(t, exec.recorded[0].cmd, statement)
		}
	})

	t.Run("returns the statement error when the post restore step fails", func(t *testing.T) {
		t.Parallel()
		exec := &fakeExecRunner{result: containerexec.Result{ExitCode: 3, Stderr: "ERROR:  extension missing"}}

		err := NewRestorer(slog.New(slog.DiscardHandler)).RunTimescalePostRestore(t.Context(), exec, testConn())

		require.ErrorContains(t, err, "extension missing")
	})
}
