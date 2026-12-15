package migrations_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const physicalSourceClustersMigrationName = "20261204190222_add_physical_source_clusters.sql"

func TestPhysicalSourceClusterMigration(t *testing.T) {
	t.Parallel()

	t.Run("puts the history of every physical database into one source cluster of its identity", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, physicalSourceClustersMigrationName)
		workspaceID := insertWorkspace(t, db)
		storageID := insertStorage(t, db, workspaceID)
		identifier17 := "7706636905256173607"
		identifier18 := "7706636905256179999"
		ordersDatabase := seedPhysicalHistory(t, db, physicalHistorySeed{
			WorkspaceID: workspaceID, StorageID: storageID, Version: "17", SystemIdentifier: &identifier17,
			HasWal: true,
		})
		paymentsDatabase := seedPhysicalHistory(t, db, physicalHistorySeed{
			WorkspaceID: workspaceID, StorageID: storageID, Version: "18", SystemIdentifier: &identifier18,
			HasWal: true,
		})
		unidentifiedDatabase := seedPhysicalHistory(t, db, physicalHistorySeed{
			WorkspaceID: workspaceID, StorageID: storageID, Version: "17", SystemIdentifier: nil, HasWal: false,
		})
		artifactsBefore := listPhysicalArtifactRows(t, db)
		copiesBefore := listPhysicalCopyRows(t, db)

		applyAllMigrations(t, db, physicalSourceClustersMigrationName)

		for _, seeded := range []struct {
			databaseID       uuid.UUID
			version          string
			systemIdentifier *string
		}{
			{databaseID: ordersDatabase, version: "17", systemIdentifier: &identifier17},
			{databaseID: paymentsDatabase, version: "18", systemIdentifier: &identifier18},
			{databaseID: unidentifiedDatabase, version: "17", systemIdentifier: nil},
		} {
			sourceClusters := listMigratedSourceClusters(t, db, seeded.databaseID)
			require.Len(t, sourceClusters, 1)
			assert.Equal(t, seeded.version, sourceClusters[0].PostgresqlVersion)
			assert.Equal(t, seeded.systemIdentifier, sourceClusters[0].SystemIdentifier)
			assert.Nil(t, sourceClusters[0].ClosedAt)

			for _, table := range []string{
				"backups_physical", "backups_physical_wal_segments", "backups_physical_wal_history_files",
			} {
				assert.Empty(t, listIDs(t, db, "SELECT id FROM "+table+" WHERE database_id = '"+
					seeded.databaseID.String()+"' AND source_cluster_id <> '"+sourceClusters[0].ID.String()+"'"),
					table)
			}
		}
		assert.Equal(t, artifactsBefore, listPhysicalArtifactRows(t, db))
		assert.Equal(t, copiesBefore, listPhysicalCopyRows(t, db))
	})

	t.Run("keeps WAL of two source clusters at the same timeline position", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, physicalSourceClustersMigrationName)
		applyAllMigrations(t, db, physicalSourceClustersMigrationName)
		workspaceID := insertWorkspace(t, db)
		databaseID := insertMigratedDatabase(t, db, &workspaceID)
		closedClusterID, currentClusterID := uuid.New(), uuid.New()
		execute(t, db, `INSERT INTO backups_physical_source_clusters
			(id, database_id, postgresql_version, closed_at) VALUES (?, ?, '17', NOW())`, closedClusterID, databaseID)
		execute(t, db, `INSERT INTO backups_physical_source_clusters
			(id, database_id, postgresql_version) VALUES (?, ?, '18')`, currentClusterID, databaseID)

		for _, sourceClusterID := range []uuid.UUID{closedClusterID, currentClusterID} {
			execute(t, db, `INSERT INTO backups_physical_wal_segments
				(database_id, source_cluster_id, timeline_id, wal_filename, start_lsn, end_lsn)
				VALUES (?, ?, 1, '000000010000000000000001', '0/1000000', '0/2000000')`, databaseID, sourceClusterID)
			execute(t, db, `INSERT INTO backups_physical_wal_history_files
				(database_id, source_cluster_id, timeline_id, history_filename)
				VALUES (?, ?, 2, '00000002.history')`, databaseID, sourceClusterID)
		}

		assert.Len(t, listIDs(t, db, "SELECT id FROM backups_physical_wal_segments WHERE database_id = '"+
			databaseID.String()+"'"), 2)
		assert.Len(t, listIDs(t, db, "SELECT id FROM backups_physical_wal_history_files WHERE database_id = '"+
			databaseID.String()+"'"), 2)
	})

	t.Run("refuses a second current source cluster of one database", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, physicalSourceClustersMigrationName)
		applyAllMigrations(t, db, physicalSourceClustersMigrationName)
		workspaceID := insertWorkspace(t, db)
		databaseID := insertMigratedDatabase(t, db, &workspaceID)
		execute(t, db, `INSERT INTO backups_physical_source_clusters (database_id, postgresql_version)
			VALUES (?, '17')`, databaseID)

		err := db.WithContext(t.Context()).Exec(`INSERT INTO backups_physical_source_clusters
			(database_id, postgresql_version) VALUES (?, '18')`, databaseID).Error

		require.Error(t, err)
		assert.Contains(t, err.Error(), "uq_backups_physical_source_clusters_open_database")
	})
}

type physicalHistorySeed struct {
	WorkspaceID      uuid.UUID
	StorageID        uuid.UUID
	Version          string
	SystemIdentifier *string
	HasWal           bool
}

// seedPhysicalHistory writes a physical database with a FULL, an INCREMENTAL and their copies, and with
// HasWal also a WAL segment, the history of timeline 2 and their copies.
func seedPhysicalHistory(t *testing.T, db *gorm.DB, seed physicalHistorySeed) uuid.UUID {
	t.Helper()

	databaseID := insertPhysicalDatabase(t, db, seed)
	createdAt := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	fullID, incrementalID := uuid.New(), uuid.New()
	execute(t, db, `INSERT INTO backups_physical
		(id, database_id, timeline_id, status, kind, start_lsn, stop_lsn, created_at, completed_at)
		VALUES (?, ?, 1, 'COMPLETED', 'FULL', '0/1000100', '0/1000200', ?, ?)`,
		fullID, databaseID, createdAt, createdAt.Add(time.Minute))
	execute(t, db, `INSERT INTO backups_physical
		(id, database_id, timeline_id, status, kind, parent_backup_id, root_full_backup_id, start_lsn, stop_lsn,
		created_at, completed_at)
		VALUES (?, ?, 1, 'COMPLETED', 'INCREMENTAL', ?, ?, '0/3000100', '0/3000200', ?, ?)`,
		incrementalID, databaseID, fullID, fullID, createdAt.Add(time.Hour), createdAt.Add(time.Hour+time.Minute))

	for _, backupID := range []uuid.UUID{fullID, incrementalID} {
		execute(t, db, `INSERT INTO backups_physical_copies
			(backup_id, storage_id, config_storage_id, file_name, manifest_file_name, status)
			VALUES (?, ?, ?, ?, ?, 'STORED')`,
			backupID, seed.StorageID, uuid.New(), "backup-"+backupID.String(), "manifest-"+backupID.String())
	}

	if !seed.HasWal {
		return databaseID
	}

	segmentID, historyID := uuid.New(), uuid.New()
	execute(t, db, `INSERT INTO backups_physical_wal_segments
		(id, database_id, timeline_id, wal_filename, start_lsn, end_lsn, committed_at)
		VALUES (?, ?, 1, '000000010000000000000002', '0/2000000', '0/3000000', ?)`,
		segmentID, databaseID, createdAt.Add(30*time.Minute))
	execute(t, db, `INSERT INTO backups_physical_wal_segment_copies
		(wal_segment_id, storage_id, config_storage_id, file_name, status) VALUES (?, ?, ?, ?, 'STORED')`,
		segmentID, seed.StorageID, uuid.New(), "wal-"+segmentID.String())
	execute(t, db, `INSERT INTO backups_physical_wal_history_files
		(id, database_id, timeline_id, history_filename) VALUES (?, ?, 2, '00000002.history')`,
		historyID, databaseID)
	execute(t, db, `INSERT INTO backups_physical_wal_history_file_copies
		(wal_history_file_id, storage_id, config_storage_id, file_name, status) VALUES (?, ?, ?, ?, 'STORED')`,
		historyID, seed.StorageID, uuid.New(), "history-"+historyID.String())

	return databaseID
}

type migratedSourceCluster struct {
	ID                uuid.UUID
	SystemIdentifier  *string
	PostgresqlVersion string
	ClosedAt          *time.Time
}

func listMigratedSourceClusters(t *testing.T, db *gorm.DB, databaseID uuid.UUID) []migratedSourceCluster {
	t.Helper()

	var sourceClusters []migratedSourceCluster
	require.NoError(t, db.WithContext(t.Context()).Raw(`SELECT id, system_identifier, postgresql_version, closed_at
		FROM backups_physical_source_clusters WHERE database_id = ?`, databaseID).Scan(&sourceClusters).Error)

	return sourceClusters
}

// listPhysicalArtifactRows renders the artifact rows without the column the migration adds.
func listPhysicalArtifactRows(t *testing.T, db *gorm.DB) []string {
	t.Helper()

	var rows []string
	require.NoError(t, db.WithContext(t.Context()).Raw(`
		SELECT row_text FROM (
			SELECT (to_jsonb(backups_physical) - 'source_cluster_id')::text AS row_text FROM backups_physical
			UNION ALL
			SELECT (to_jsonb(backups_physical_wal_segments) - 'source_cluster_id')::text
			FROM backups_physical_wal_segments
			UNION ALL
			SELECT (to_jsonb(backups_physical_wal_history_files) - 'source_cluster_id')::text
			FROM backups_physical_wal_history_files
		) artifacts ORDER BY row_text`).Scan(&rows).Error)

	return rows
}

func listPhysicalCopyRows(t *testing.T, db *gorm.DB) []string {
	t.Helper()

	var rows []string
	require.NoError(t, db.WithContext(t.Context()).Raw(`
		SELECT row_text FROM (
			SELECT to_jsonb(backups_physical_copies)::text AS row_text FROM backups_physical_copies
			UNION ALL
			SELECT to_jsonb(backups_physical_wal_segment_copies)::text FROM backups_physical_wal_segment_copies
			UNION ALL
			SELECT to_jsonb(backups_physical_wal_history_file_copies)::text
			FROM backups_physical_wal_history_file_copies
		) copies ORDER BY row_text`).Scan(&rows).Error)

	return rows
}

func insertPhysicalDatabase(t *testing.T, db *gorm.DB, seed physicalHistorySeed) uuid.UUID {
	t.Helper()
	databaseID := uuid.New()
	execute(t, db, "INSERT INTO databases (id, name, type, workspace_id) VALUES (?, ?, 'POSTGRES_PHYSICAL', ?)",
		databaseID, "physical "+databaseID.String(), seed.WorkspaceID)
	execute(t, db, `INSERT INTO databases_postgresql_physical
		(database_id, version, host, port, username, password, replication_slot_name, backup_slot_name,
		system_identifier, backup_type, wal_segment_size_bytes)
		VALUES (?, ?, 'cluster.example.com', 5432, 'backup', 'encrypted-password', ?, ?, ?,
		'FULL_INCREMENTAL_WAL_STREAM', 16777216)`,
		databaseID, seed.Version, "slot_"+databaseID.String()[:8], "backup_slot_"+databaseID.String()[:8],
		seed.SystemIdentifier)

	return databaseID
}
