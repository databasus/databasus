package restore

import (
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/agent/containerexec"
)

func TestPrepareArchive(t *testing.T) {
	t.Run("skips the database when the archive has no owners", func(t *testing.T) {
		exec := &fakeExecRunner{result: containerexec.Result{ExitCode: 0, Stdout: ";\n"}}
		r := NewRestorer(slog.New(slog.DiscardHandler))

		preparation, err := r.PrepareArchive(t.Context(), exec, testSpec(1))

		require.NoError(t, err)
		assert.Empty(t, preparation.OwnerRoleNames)
		require.Len(t, exec.recorded, 1)
		assert.Equal(t, []string{"pg_restore", "-l", "/restore/x.dump"}, exec.recorded[0].cmd)
	})
	t.Run("creates each owner role through psql when the archive names owners", func(t *testing.T) {
		exec := &fakeExecRunner{result: containerexec.Result{ExitCode: 0, Stdout: tocListing}}
		r := NewRestorer(slog.New(slog.DiscardHandler))

		preparation, err := r.PrepareArchive(t.Context(), exec, testSpec(1))

		require.NoError(t, err)
		assert.Equal(t, []string{"ts_app", "reporting"}, preparation.OwnerRoleNames)
		require.Len(t, exec.recorded, 2)
		roleCommand := exec.recorded[1].cmd
		assert.Equal(t, "psql", roleCommand[0])
		assert.Contains(t, roleCommand,
			`DO $$ BEGIN CREATE ROLE "ts_app" NOLOGIN; EXCEPTION WHEN duplicate_object THEN NULL; END $$`)
		assert.Contains(t, roleCommand,
			`DO $$ BEGIN CREATE ROLE "reporting" NOLOGIN; EXCEPTION WHEN duplicate_object THEN NULL; END $$`)
		assert.Contains(t, exec.recorded[1].env, "PGPASSWORD="+testConn().Password)
	})
	t.Run("returns error when listing fails", func(t *testing.T) {
		exec := &fakeExecRunner{err: errors.New("exec attach failed")}
		r := NewRestorer(slog.New(slog.DiscardHandler))

		_, err := r.PrepareArchive(t.Context(), exec, testSpec(1))

		require.ErrorContains(t, err, "pg_restore -l exec")
	})
	t.Run("yields to pg restore verdict when the archive is unreadable", func(t *testing.T) {
		exec := &fakeExecRunner{result: containerexec.Result{ExitCode: 1, Stderr: "not a valid archive"}}
		r := NewRestorer(slog.New(slog.DiscardHandler))

		preparation, err := r.PrepareArchive(t.Context(), exec, testSpec(1))

		require.NoError(t, err,
			"a corrupt archive must reach pg_restore, whose exit code lets the backend reject the backup")
		assert.Empty(t, preparation.OwnerRoleNames)
	})
}
