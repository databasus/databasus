package apptest

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/databases"
)

type PhysicalSourceClusterSeed struct {
	DatabaseID        uuid.UUID
	SystemIdentifier  *string
	PostgresqlVersion string
	AdoptedAt         time.Time
}

// AdoptPhysicalSourceCluster closes the database's current source cluster and makes a new one current,
// as an adoption does, without touching the database's saved identity.
func (a *App) AdoptPhysicalSourceCluster(tb testing.TB, seed PhysicalSourceClusterSeed) uuid.UUID {
	tb.Helper()

	a.getCurrentPhysicalSourceClusterID(tb, seed.DatabaseID)

	if seed.AdoptedAt.IsZero() {
		seed.AdoptedAt = time.Now().UTC()
	}

	sourceClusterID := uuid.New()
	a.ExecuteSQL(tb, `UPDATE backups_physical_source_clusters SET closed_at = ?
		WHERE database_id = ? AND closed_at IS NULL`, seed.AdoptedAt, seed.DatabaseID)
	a.ExecuteSQL(tb, `INSERT INTO backups_physical_source_clusters
		(id, database_id, system_identifier, postgresql_version, wal_segment_size_bytes, adopted_at)
		VALUES (?, ?, ?, ?, 16777216, ?)`,
		sourceClusterID, seed.DatabaseID, seed.SystemIdentifier, seed.PostgresqlVersion, seed.AdoptedAt)

	return sourceClusterID
}

// GetCurrentPhysicalSourceClusterID returns the database's current source cluster, creating the first
// one from the saved identity as the first backup or WAL session does.
func (a *App) GetCurrentPhysicalSourceClusterID(tb testing.TB, databaseID uuid.UUID) uuid.UUID {
	tb.Helper()

	return a.getCurrentPhysicalSourceClusterID(tb, databaseID)
}

func (a *App) getCurrentPhysicalSourceClusterID(tb testing.TB, databaseID uuid.UUID) uuid.UUID {
	tb.Helper()

	a.ExecuteSQL(tb, `INSERT INTO backups_physical_source_clusters
		(database_id, system_identifier, postgresql_version, wal_segment_size_bytes)
		SELECT d.id, p.system_identifier, COALESCE(p.version, '17'), p.wal_segment_size_bytes
		FROM databases d LEFT JOIN databases_postgresql_physical p ON p.database_id = d.id
		WHERE d.id = ?
		ON CONFLICT (database_id) WHERE closed_at IS NULL DO NOTHING`, databaseID)

	var sourceClusterIDs []uuid.UUID
	a.QuerySQL(tb, &sourceClusterIDs, `SELECT id FROM backups_physical_source_clusters
		WHERE database_id = ? AND closed_at IS NULL`, databaseID)

	if len(sourceClusterIDs) != 1 {
		tb.Fatalf("database %s has %d current physical source clusters", databaseID, len(sourceClusterIDs))
	}

	return sourceClusterIDs[0]
}

func (a *App) getBackupSourceClusterID(tb testing.TB, backupID uuid.UUID) uuid.UUID {
	tb.Helper()

	var sourceClusterIDs []uuid.UUID
	a.QuerySQL(tb, &sourceClusterIDs, `SELECT source_cluster_id FROM backups_physical WHERE id = ?`, backupID)

	if len(sourceClusterIDs) != 1 {
		tb.Fatalf("physical backup %s is not seeded", backupID)
	}

	return sourceClusterIDs[0]
}

// Lets a test build a physical catalog component on a connection of its own.
func (a *App) GetDatabasesModule() databases.Module {
	return a.app.GetDatabasesModule()
}
