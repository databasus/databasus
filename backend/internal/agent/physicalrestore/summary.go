package physicalrestore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"databasus-backend/internal/agent/dbconn"
	"databasus-backend/internal/agent/psql"
	"databasus-backend/internal/agent/verifier"
)

const (
	summaryQueryTimeout = 5 * time.Minute
	bootstrapDatabase   = "template1"

	bootstrapSuperuserSQL = `SELECT rolname FROM pg_roles WHERE oid = 10`
	isInRecoverySQL       = `SELECT pg_is_in_recovery()`
	reachedLsnSQL         = `SELECT pg_current_wal_insert_lsn()`
	// One JSON value, so a name holding a newline cannot split the list.
	databaseNamesSQL = `SELECT coalesce(json_agg(datname ORDER BY datname), '[]') FROM pg_database ` +
		`WHERE NOT datistemplate AND datallowconn`
	databaseSummarySQL = `SELECT json_build_array((` + verifier.SchemaCountSQL + `), (` +
		verifier.TableCountSQL + `), pg_database_size(current_database()))`
)

// The role from the assignment is usually a replication role without superuser rights, so its one
// connection passes only settings any role may set. Every later connection runs as the bootstrap
// superuser, which may also switch off session libraries and event triggers. Settings passed at
// connection start beat the ALTER ROLE ... SET and ALTER DATABASE ... SET values of the backup,
// and the search path keeps functions from the backup's schemas out of the agent's queries.
func getAssignedRoleSessionSettings() []string {
	return []string{"local_preload_libraries=", "search_path=pg_catalog"}
}

func getSuperuserSessionSettings() []string {
	return []string{
		"session_preload_libraries=",
		"local_preload_libraries=",
		"event_triggers=off",
		"search_path=pg_catalog",
	}
}

type Summary struct {
	ReachedLsn string
	Databases  []DatabaseSummary
}

type DatabaseSummary struct {
	Name        string
	SizeBytes   int64
	SchemaCount int
	TableCount  int
}

// Summarize reads what the restored cluster holds once its recovery has ended. A database that
// refuses the agent's connection or query is a *DatabaseError; a cluster still in recovery is
// ErrStillInRecovery.
func (c *Cluster) Summarize(ctx context.Context, assignedRole string) (Summary, error) {
	assignedRoleClient := c.newClient(assignedRole, bootstrapDatabase, getAssignedRoleSessionSettings())

	superuser, err := assignedRoleClient.QueryValue(ctx, bootstrapSuperuserSQL, summaryQueryTimeout)
	if err != nil {
		return Summary{}, getDatabaseError(bootstrapDatabase, err)
	}

	superuserClient := c.newClient(superuser, bootstrapDatabase, getSuperuserSessionSettings())

	isInRecovery, err := superuserClient.QueryValue(ctx, isInRecoverySQL, summaryQueryTimeout)
	if err != nil {
		return Summary{}, getDatabaseError(bootstrapDatabase, err)
	}

	if isInRecovery != "f" {
		return Summary{}, ErrStillInRecovery
	}

	reachedLsn, err := superuserClient.QueryValue(ctx, reachedLsnSQL, summaryQueryTimeout)
	if err != nil {
		return Summary{}, getDatabaseError(bootstrapDatabase, err)
	}

	databaseNames, err := c.listDatabaseNames(ctx, superuserClient)
	if err != nil {
		return Summary{}, err
	}

	databases := make([]DatabaseSummary, 0, len(databaseNames))
	for _, databaseName := range databaseNames {
		database, err := c.summarizeDatabase(ctx, superuser, databaseName)
		if err != nil {
			return Summary{}, err
		}

		databases = append(databases, database)
	}

	return Summary{ReachedLsn: reachedLsn, Databases: databases}, nil
}

func (c *Cluster) listDatabaseNames(ctx context.Context, superuserClient *psql.Client) ([]string, error) {
	namesJSON, err := superuserClient.QueryValue(ctx, databaseNamesSQL, summaryQueryTimeout)
	if err != nil {
		return nil, getDatabaseError(bootstrapDatabase, err)
	}

	var databaseNames []string
	if err := json.Unmarshal([]byte(namesJSON), &databaseNames); err != nil {
		return nil, fmt.Errorf("parse the database list %q: %w", namesJSON, err)
	}

	return databaseNames, nil
}

func (c *Cluster) summarizeDatabase(ctx context.Context, superuser, databaseName string) (DatabaseSummary, error) {
	databaseClient := c.newClient(superuser, databaseName, getSuperuserSessionSettings())

	summaryJSON, err := databaseClient.QueryValue(ctx, databaseSummarySQL, summaryQueryTimeout)
	if err != nil {
		return DatabaseSummary{}, getDatabaseError(databaseName, err)
	}

	var counts []int64
	if err := json.Unmarshal([]byte(summaryJSON), &counts); err != nil || len(counts) != 3 {
		return DatabaseSummary{}, fmt.Errorf("parse the summary %q of database %q: %w", summaryJSON, databaseName, err)
	}

	return DatabaseSummary{
		Name:        databaseName,
		SchemaCount: int(counts[0]),
		TableCount:  int(counts[1]),
		SizeBytes:   counts[2],
	}, nil
}

// newClient connects over the container's loopback, which the agent's access rules trust.
func (c *Cluster) newClient(role, database string, sessionSettings []string) *psql.Client {
	return psql.NewSessionClient(c.exec, dbconn.Conn{
		Host:     serverHost,
		Port:     serverPort,
		User:     role,
		Password: "",
		Database: database,
	}, sessionSettings)
}

// getDatabaseError keeps a failure to run psql in the container apart from psql's own failure,
// which is the restored cluster refusing the connection or the query.
func getDatabaseError(databaseName string, err error) error {
	if errors.Is(err, psql.ErrQueryFailed) {
		return &DatabaseError{Database: databaseName, Err: err}
	}

	return err
}
