package container

import (
	"context"
	"fmt"
	"path"
	"strings"
	"time"

	"databasus-backend/internal/agent/psql"
)

const haDataRoot = "/home/postgres/pgdata"

const timescaleEnvironment = `CREATE EXTENSION IF NOT EXISTS timescaledb;
SELECT current_setting('server_version_num')::integer / 10000,
       extversion,
       EXISTS (SELECT FROM pg_available_extensions WHERE name = 'postgis'),
       EXISTS (SELECT FROM pg_available_extensions WHERE name = 'timescaledb_toolkit'),
       current_setting('data_directory')
FROM pg_extension WHERE extname = 'timescaledb'`

func (c *PostgresContainer) checkTimescaleHA(ctx context.Context, request SpawnRequest) error {
	environment, err := psql.NewClient(c, c.GetInContainerConn()).QueryValue(ctx, timescaleEnvironment, 30*time.Second)
	if err != nil {
		return err
	}

	fields := strings.Split(environment, "|")
	if len(fields) != 5 {
		return fmt.Errorf("missing TimescaleDB environment details")
	}

	if fields[0] != request.PgMajor || fields[1] != request.TimescaledbVersion {
		return fmt.Errorf("unexpected PostgreSQL major %s or TimescaleDB version %s", fields[0], fields[1])
	}

	if fields[2] != "t" || fields[3] != "t" {
		return fmt.Errorf("PostGIS and TimescaleDB Toolkit must both be available")
	}

	directory := path.Clean(fields[4])
	if directory != haDataRoot && !strings.HasPrefix(directory, haDataRoot+"/") {
		return fmt.Errorf("data directory %q outside %s", directory, haDataRoot)
	}

	_, err = c.GetDiskUsageBytes(ctx)
	return err
}
