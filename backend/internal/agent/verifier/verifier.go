// Package verifier runs the post-restore check tiers with psql inside the
// restore container. It returns stats and an error; it does NOT classify the
// failure — the runner decides (an unresponsive database is agent infra, a
// responsive database with an impossible tier-1 result is a bad backup).
package verifier

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/agent/dbconn"
	"databasus-backend/internal/agent/psql"
)

const (
	queryTimeout          = 30 * time.Second
	probeTimeout          = 5 * time.Second
	minimumAnalyzeTimeout = 60 * time.Second
	analyzeTimeoutMax     = 10 * time.Minute

	excludedSchemas = "'pg_catalog','information_schema','pg_toast'"
	// information_schema.schemata on PG 12 exposes per-session pg_temp_N and
	// pg_toast_temp_N namespaces that PG 13+ hides; the regex filters them so
	// SchemaCount / TableCount / tableStats stay consistent across majors.
	excludedSchemaRegex = `^pg_(temp|toast_temp)_`

	DBSizeSQL      = `SELECT pg_database_size(current_database())`
	SchemaCountSQL = `SELECT count(*) FROM information_schema.schemata ` +
		`WHERE schema_name NOT IN (` + excludedSchemas + `) ` +
		`AND schema_name !~ '` + excludedSchemaRegex + `'`
	TableCountSQL = `SELECT count(*) FROM information_schema.tables ` +
		`WHERE table_schema NOT IN (` + excludedSchemas + `) ` +
		`AND table_schema !~ '` + excludedSchemaRegex + `' ` +
		`AND table_type = 'BASE TABLE'`
	// One JSON value instead of rows: the server escapes names holding commas, quotes or newlines,
	// so the agent reads every tier through the same single-value psql output.
	tableStatsSQL = `SELECT coalesce(json_agg(t ORDER BY t.row_count DESC), '[]') FROM (` +
		`SELECT n.nspname AS schema_name, c.relname AS name, c.reltuples::bigint AS row_count ` +
		`FROM pg_class c JOIN pg_namespace n ON c.relnamespace = n.oid ` +
		`WHERE c.relkind = 'r' ` +
		`AND n.nspname NOT IN (` + excludedSchemas + `) ` +
		`AND n.nspname !~ '` + excludedSchemaRegex + `' ` +
		`ORDER BY c.reltuples DESC LIMIT 100) t`
	fkCountSQL = `SELECT count(*) FROM information_schema.referential_constraints`
)

type TableStat struct {
	SchemaName string `json:"schema_name"`
	Name       string `json:"name"`
	RowCount   int64  `json:"row_count"`
}

type Stats struct {
	DBSizeBytes int64
	SchemaCount int
	TableCount  int
	TableStats  []TableStat
	FKCount     int
}

type StatsCollector struct{}

type StatsRequest struct {
	Exec   containerexec.Runner
	Conn   dbconn.Conn
	Logger *slog.Logger
}

func (StatsCollector) CollectStats(ctx context.Context, job StatsRequest) (Stats, error) {
	client := psql.NewClient(job.Exec, job.Conn)

	var stats Stats

	dbSizeBytes, err := parseInt(client.QueryRequiredValue(ctx, DBSizeSQL, psql.RequiredRead{
		Logger: job.Logger, StatementTimeout: queryTimeout,
	}))
	if err != nil {
		return Stats{}, fmt.Errorf("tier 1 database size: %w", err)
	}

	stats.DBSizeBytes = dbSizeBytes
	stats.SchemaCount = job.queryOptionalInt(ctx, client, statistic{SchemaCountSQL, "tier 2 schema count unavailable"})
	stats.TableCount = job.queryOptionalInt(ctx, client, statistic{TableCountSQL, "tier 3 table count unavailable"})
	stats.TableStats = job.collectTableStats(ctx, client, dbSizeBytes)
	stats.FKCount = job.queryOptionalInt(ctx, client, statistic{fkCountSQL, "tier 5 fk metadata unavailable"})

	return stats, nil
}

// Best-effort: any failure yields nil, never an error — a large DB whose
// ANALYZE exceeds the budget is expected, not a verification failure.
func (r StatsRequest) collectTableStats(ctx context.Context, client *psql.Client, dbSizeBytes int64) []TableStat {
	analyzeTimeout := computeAnalyzeTimeout(dbSizeBytes, analyzeTimeoutMax)
	if err := client.ExecStatements(ctx, []string{"ANALYZE"}, analyzeTimeout); err != nil {
		r.Logger.WarnContext(ctx, "tier 4 skipped: ANALYZE failed or timed out", slog.Any("error", err))
		return nil
	}

	tableStatsJSON, err := client.QueryValue(ctx, tableStatsSQL, queryTimeout)
	if err != nil {
		r.Logger.WarnContext(ctx, "tier 4 table stats unavailable", slog.Any("error", err))
		return nil
	}

	tableStats := []TableStat{}
	if err := json.Unmarshal([]byte(tableStatsJSON), &tableStats); err != nil {
		r.Logger.WarnContext(ctx, "tier 4 table stats unreadable", slog.Any("error", err))
		return nil
	}

	return tableStats
}

// IsRestoredDatabaseAlive is the runner's disambiguator: a failed tier while
// the database does not answer is agent infra (retry), a failed tier while it
// answers is a broken restored DB (terminal).
func IsRestoredDatabaseAlive(ctx context.Context, exec containerexec.Runner, conn dbconn.Conn) bool {
	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()

	return psql.NewClient(exec, conn).CheckReady(probeCtx) == nil
}

func parseInt(value string, err error) (int64, error) {
	if err != nil {
		return 0, err
	}

	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %q: %w", value, err)
	}

	return number, nil
}

type statistic struct {
	sql, label string
}

func (r StatsRequest) queryOptionalInt(ctx context.Context, client *psql.Client, query statistic) int {
	number, err := parseInt(client.QueryValue(ctx, query.sql, queryTimeout))
	if err != nil {
		r.Logger.WarnContext(ctx, "optional statistic unavailable",
			slog.String("statistic", query.label), slog.Any("error", err))
		return 0
	}

	return int(number)
}

// computeAnalyzeTimeout scales the ANALYZE budget with database size: a flat
// 30s makes tier-4 stats reliably absent on exactly the large databases they
// matter for.
func computeAnalyzeTimeout(dbSizeBytes int64, maxTimeout time.Duration) time.Duration {
	const bytesPerGB = 1024 * 1024 * 1024
	const perGB = 30 * time.Second

	gb := float64(dbSizeBytes) / bytesPerGB

	scaled := minimumAnalyzeTimeout + time.Duration(gb*float64(perGB))
	if scaled < minimumAnalyzeTimeout {
		return minimumAnalyzeTimeout
	}

	if scaled > maxTimeout {
		return maxTimeout
	}

	return scaled
}
