package verifier

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/agent/dbconn"
)

func TestComputeAnalyzeTimeout(t *testing.T) {
	t.Run("scales with size within floor and cap", func(t *testing.T) {
		maxTimeout := 10 * time.Minute

		// Empty DB → exactly the 60s floor; a tiny DB stays close to it.
		assert.Equal(t, minimumAnalyzeTimeout, computeAnalyzeTimeout(0, maxTimeout))
		tiny := computeAnalyzeTimeout(50*1024*1024, maxTimeout)
		assert.GreaterOrEqual(t, tiny, minimumAnalyzeTimeout)
		assert.Less(t, tiny, minimumAnalyzeTimeout+2*time.Second)

		// 10 GB → 60s + 10*30s = 360s, below the cap.
		assert.Equal(t, 360*time.Second, computeAnalyzeTimeout(10*1024*1024*1024, maxTimeout))

		// Huge DB → capped at maxTimeout, never unbounded.
		assert.Equal(t, maxTimeout, computeAnalyzeTimeout(500*1024*1024*1024, maxTimeout))
	})
}

func TestTierQueries(t *testing.T) {
	t.Run("exclude system schemas", func(t *testing.T) {
		for _, sql := range []string{SchemaCountSQL, TableCountSQL, tableStatsSQL} {
			assert.Contains(t, sql, "pg_catalog")
			assert.Contains(t, sql, "information_schema")
			assert.Contains(t, sql, "pg_toast")
			assert.Contains(t, sql, excludedSchemaRegex)
		}

		assert.True(t, strings.HasPrefix(DBSizeSQL, "SELECT pg_database_size"))
		assert.Contains(t, TableCountSQL, "BASE TABLE")
		assert.Contains(t, tableStatsSQL, "LIMIT 100")
	})
}

type scriptedExecRunner struct {
	results  map[string]containerexec.Result
	err      error
	commands [][]string
	envs     [][]string
}

// Exec answers by the last psql argument, the SQL statement; a statement without a scripted
// result fails the way psql reports a failed query.
func (f *scriptedExecRunner) Exec(
	_ context.Context, cmd []string, _ io.Reader, env []string,
) (containerexec.Result, error) {
	f.commands = append(f.commands, cmd)
	f.envs = append(f.envs, env)

	if f.err != nil {
		return containerexec.Result{}, f.err
	}

	scripted, isScripted := f.results[cmd[len(cmd)-1]]
	if !isScripted {
		return containerexec.Result{ExitCode: 1, Stderr: "ERROR:  unexpected statement"}, nil
	}

	return scripted, nil
}

func answer(stdout string) containerexec.Result {
	return containerexec.Result{ExitCode: 0, Stdout: stdout + "\n"}
}

func testConn() dbconn.Conn {
	return dbconn.Conn{Host: "127.0.0.1", Port: 5432, User: "postgres", Password: "deadbeef", Database: "postgres"}
}

func getHealthyDatabaseResults() map[string]containerexec.Result {
	return map[string]containerexec.Result{
		DBSizeSQL:      answer("10485760"),
		SchemaCountSQL: answer("2"),
		TableCountSQL:  answer("3"),
		"ANALYZE":      answer(""),
		tableStatsSQL: answer(`[{"schema_name":"public","name":"orders, \"2026\"\nq1","row_count":120},` +
			`{"schema_name":"audit","name":"log","row_count":7}]`),
		fkCountSQL: answer("1"),
	}
}

func TestCollectStats(t *testing.T) {
	t.Parallel()

	t.Run("returns every tier when the restored database answers each query", func(t *testing.T) {
		t.Parallel()
		exec := &scriptedExecRunner{results: getHealthyDatabaseResults()}

		stats, err := NewVerifier(slog.New(slog.DiscardHandler)).CollectStats(t.Context(), exec, testConn())

		require.NoError(t, err)
		assert.Equal(t, Stats{
			DBSizeBytes: 10485760,
			SchemaCount: 2,
			TableCount:  3,
			TableStats: []TableStat{
				{SchemaName: "public", Name: "orders, \"2026\"\nq1", RowCount: 120},
				{SchemaName: "audit", Name: "log", RowCount: 7},
			},
			FKCount: 1,
		}, stats)
	})

	t.Run("bounds ANALYZE with a statement timeout scaled to the database size", func(t *testing.T) {
		t.Parallel()
		exec := &scriptedExecRunner{results: getHealthyDatabaseResults()}

		_, err := NewVerifier(slog.New(slog.DiscardHandler)).CollectStats(t.Context(), exec, testConn())

		require.NoError(t, err)
		analyzeTimeout := computeAnalyzeTimeout(10485760, analyzeTimeoutMax)
		for i, cmd := range exec.commands {
			if cmd[len(cmd)-1] == "ANALYZE" {
				assert.Contains(t, exec.envs[i],
					fmt.Sprintf("PGOPTIONS=-c statement_timeout=%d", analyzeTimeout.Milliseconds()))
			}
		}
	})

	t.Run("returns an error when the database size query fails", func(t *testing.T) {
		t.Parallel()
		results := getHealthyDatabaseResults()
		delete(results, DBSizeSQL)
		exec := &scriptedExecRunner{results: results}

		_, err := NewVerifier(slog.New(slog.DiscardHandler)).CollectStats(t.Context(), exec, testConn())

		require.ErrorContains(t, err, "tier 1 database size")
	})

	t.Run("keeps the other tiers when optional tiers fail", func(t *testing.T) {
		t.Parallel()
		results := getHealthyDatabaseResults()
		delete(results, SchemaCountSQL)
		delete(results, fkCountSQL)
		exec := &scriptedExecRunner{results: results}

		stats, err := NewVerifier(slog.New(slog.DiscardHandler)).CollectStats(t.Context(), exec, testConn())

		require.NoError(t, err)
		assert.Zero(t, stats.SchemaCount)
		assert.Zero(t, stats.FKCount)
		assert.Equal(t, 3, stats.TableCount)
		assert.Len(t, stats.TableStats, 2)
	})

	t.Run("omits table stats when ANALYZE fails", func(t *testing.T) {
		t.Parallel()
		results := getHealthyDatabaseResults()
		delete(results, "ANALYZE")
		exec := &scriptedExecRunner{results: results}

		stats, err := NewVerifier(slog.New(slog.DiscardHandler)).CollectStats(t.Context(), exec, testConn())

		require.NoError(t, err)
		assert.Nil(t, stats.TableStats)
		assert.Equal(t, 1, stats.FKCount)
	})

	t.Run("returns empty table stats when the database has no tables", func(t *testing.T) {
		t.Parallel()
		results := getHealthyDatabaseResults()
		results[tableStatsSQL] = answer("[]")
		exec := &scriptedExecRunner{results: results}

		stats, err := NewVerifier(slog.New(slog.DiscardHandler)).CollectStats(t.Context(), exec, testConn())

		require.NoError(t, err)
		assert.Empty(t, stats.TableStats)
	})
}

func TestIsRestoredDatabaseAlive(t *testing.T) {
	t.Parallel()

	t.Run("returns false when the container cannot run the readiness query", func(t *testing.T) {
		t.Parallel()
		exec := &scriptedExecRunner{err: errors.New("container is gone")}

		assert.False(t, IsRestoredDatabaseAlive(t.Context(), exec, testConn()))
	})

	t.Run("returns false when psql cannot reach the database", func(t *testing.T) {
		t.Parallel()
		exec := &scriptedExecRunner{results: map[string]containerexec.Result{
			"SELECT 1": {ExitCode: 2, Stderr: "psql: error: Connection refused"},
		}}

		assert.False(t, IsRestoredDatabaseAlive(t.Context(), exec, testConn()))
	})

	t.Run("returns true when the database answers", func(t *testing.T) {
		t.Parallel()
		exec := &scriptedExecRunner{results: map[string]containerexec.Result{"SELECT 1": answer("1")}}

		assert.True(t, IsRestoredDatabaseAlive(t.Context(), exec, testConn()))
	})
}
