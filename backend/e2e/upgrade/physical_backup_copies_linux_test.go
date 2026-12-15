package upgrade

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

const previousPhysicalHistoryTimelineID = 2

// writePreviousPhysicalHistory adds a timeline history row and its stored copy to the previous
// release's catalog, in the storage and source cluster its WAL went to. The source cluster never forks, so the previous
// release publishes no history of its own. The row records no fork point, so no timeline line crosses
// it and the restore set stays the same.
func writePreviousPhysicalHistory(
	ctx context.Context,
	docker *dockerHost,
	containerName, physicalDatabaseID string,
) error {
	databaseID, err := uuid.Parse(physicalDatabaseID)
	if err != nil {
		return fmt.Errorf("parse the physical database id: %w", err)
	}

	statement := fmt.Sprintf(`WITH segment_copy AS (
			SELECT segment.database_id, segment.source_cluster_id, copy.storage_id, copy.config_storage_id
			FROM backups_physical_wal_segments segment
			JOIN backups_physical_wal_segment_copies copy ON copy.wal_segment_id = segment.id
			WHERE segment.database_id = '%[1]s' AND segment.committed_at IS NOT NULL AND copy.status = 'STORED'
			LIMIT 1
		), history AS (
			INSERT INTO backups_physical_wal_history_files
			(database_id, source_cluster_id, timeline_id, history_filename)
			SELECT database_id, source_cluster_id, %[2]d, '%08[2]X.history' FROM segment_copy
			RETURNING id, database_id
		)
		INSERT INTO backups_physical_wal_history_file_copies
		(wal_history_file_id, storage_id, config_storage_id, file_name, status, stored_at)
		SELECT history.id, segment_copy.storage_id, segment_copy.config_storage_id,
			history.database_id || '-HIST-tl%[2]d.history.zst', 'STORED', now()
		FROM history, segment_copy
		RETURNING wal_history_file_id`, databaseID, previousPhysicalHistoryTimelineID)

	insertedID, err := runInstanceSQL(ctx, docker, containerName, statement)
	if err != nil {
		return fmt.Errorf("write a physical history row through the previous release: %w", err)
	}

	if insertedID == "" {
		return fmt.Errorf("the previous release archived no WAL to place a history row next to")
	}

	return nil
}

// checkPhysicalBackupCopies requires one stored copy of every completed backup, committed WAL
// segment and history file of the physical database after the upgrade.
func checkPhysicalBackupCopies(
	ctx context.Context,
	docker *dockerHost,
	containerName, physicalDatabaseID string,
) error {
	databaseID, err := uuid.Parse(physicalDatabaseID)
	if err != nil {
		return fmt.Errorf("parse the physical database id: %w", err)
	}

	query := fmt.Sprintf(`BEGIN READ ONLY;
		SELECT
			(SELECT count(*) FROM backups_physical
				WHERE database_id = '%[1]s' AND status = 'COMPLETED'),
			(SELECT count(*) FROM backups_physical backup
				WHERE database_id = '%[1]s' AND status = 'COMPLETED'
				AND (SELECT count(*) FROM backups_physical_copies copy
					WHERE copy.backup_id = backup.id AND copy.status = 'STORED') <> 1),
			(SELECT count(*) FROM backups_physical_wal_segments
				WHERE database_id = '%[1]s' AND committed_at IS NOT NULL),
			(SELECT count(*) FROM backups_physical_wal_segments segment
				WHERE database_id = '%[1]s' AND committed_at IS NOT NULL
				AND (SELECT count(*) FROM backups_physical_wal_segment_copies copy
					WHERE copy.wal_segment_id = segment.id AND copy.status = 'STORED') <> 1),
			(SELECT count(*) FROM backups_physical_wal_history_files
				WHERE database_id = '%[1]s'),
			(SELECT count(*) FROM backups_physical_wal_history_files history
				WHERE database_id = '%[1]s'
				AND (SELECT count(*) FROM backups_physical_wal_history_file_copies copy
					WHERE copy.wal_history_file_id = history.id AND copy.status = 'STORED') <> 1);
		ROLLBACK;`, databaseID)

	counts, err := runInstanceSQL(ctx, docker, containerName, query)
	if err != nil {
		return fmt.Errorf("read the physical backup copies after the upgrade: %w", err)
	}

	var (
		backupCount, backupsWithoutOneCopy    int
		segmentCount, segmentsWithoutOneCopy  int
		historyCount, historiesWithoutOneCopy int
	)
	if _, err := fmt.Sscanf(counts, "%d|%d|%d|%d|%d|%d",
		&backupCount, &backupsWithoutOneCopy, &segmentCount, &segmentsWithoutOneCopy,
		&historyCount, &historiesWithoutOneCopy,
	); err != nil {
		return fmt.Errorf("parse the physical backup copy counts %q: %w", counts, err)
	}

	if backupCount < 2 || segmentCount == 0 || historyCount != 1 ||
		backupsWithoutOneCopy+segmentsWithoutOneCopy+historiesWithoutOneCopy > 0 {
		return fmt.Errorf(
			"physical artifacts after the upgrade: %d backups (%d without one stored copy), "+
				"%d WAL segments (%d without one stored copy), %d history files (%d without one stored copy)",
			backupCount, backupsWithoutOneCopy, segmentCount, segmentsWithoutOneCopy,
			historyCount, historiesWithoutOneCopy,
		)
	}

	return nil
}

func runInstanceSQL(ctx context.Context, docker *dockerHost, containerName, statement string) (string, error) {
	output, err := docker.Execute(ctx, containerName, []string{
		"sh", "-c", `psql "$(cat /dev/shm/databasus-database-dsn)" -AtXq -v ON_ERROR_STOP=1 <<'SQL'
` + statement + `
SQL`,
	})
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(output), nil
}
