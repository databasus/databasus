package catalog

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/database"
)

type StorageRemoval struct {
	DatabaseID        uuid.UUID
	RemovedStorageIDs []uuid.UUID
}

// withoutStoredCopyElsewhere keeps the artifacts whose every stored copy lies in a removed storage.
// A copy outside the list, kept from a cleared list or moved by the migration, still holds the
// artifact.
func withoutStoredCopyElsewhere(copies copyTable) string {
	return " AND NOT EXISTS (SELECT 1 FROM " + copies.table + " WHERE " + copies.table + "." +
		copies.artifactColumn + " = " + copies.artifactTable + ".id AND " + copies.table +
		".status = 'STORED' AND " + copies.table + ".storage_id NOT IN ?)"
}

func (r *Repository) FindCompletedBackupIDsLosingStoredCopies(
	ctx context.Context,
	removal StorageRemoval,
) ([]uuid.UUID, error) {
	var backupIDs []uuid.UUID

	err := database.Conn(ctx, r.db).
		Raw("SELECT backups_physical.id FROM backups_physical WHERE backups_physical.database_id = ? AND "+
			getBackupCopyTable().storedArtifact+withoutStoredCopyElsewhere(getBackupCopyTable()),
			removal.DatabaseID, removal.RemovedStorageIDs).
		Scan(&backupIDs).Error
	if err != nil {
		return nil, fmt.Errorf("find the physical backups the storage removal leaves without a copy: %w", err)
	}

	return backupIDs, nil
}

// FindWalSegmentsLosingStoredCopies lists the committed WAL segments the removal leaves without a
// stored copy, in WAL order on each timeline.
func (r *Repository) FindWalSegmentsLosingStoredCopies(
	ctx context.Context,
	removal StorageRemoval,
) ([]*WalSegment, error) {
	var segments []*WalSegment

	err := database.Conn(ctx, r.db).
		Raw("SELECT backups_physical_wal_segments.* FROM backups_physical_wal_segments "+
			"WHERE backups_physical_wal_segments.database_id = ? AND "+getWalSegmentCopyTable().storedArtifact+
			withoutStoredCopyElsewhere(getWalSegmentCopyTable())+
			" ORDER BY backups_physical_wal_segments.timeline_id, backups_physical_wal_segments.start_lsn",
			removal.DatabaseID, removal.RemovedStorageIDs).
		Scan(&segments).Error
	if err != nil {
		return nil, fmt.Errorf("find the wal segments the storage removal leaves without a copy: %w", err)
	}

	return segments, nil
}

func (r *Repository) FindHistoryFilesLosingStoredCopies(
	ctx context.Context,
	removal StorageRemoval,
) ([]*WalHistoryFile, error) {
	var historyFiles []*WalHistoryFile

	err := database.Conn(ctx, r.db).
		Raw("SELECT backups_physical_wal_history_files.* FROM backups_physical_wal_history_files "+
			"WHERE backups_physical_wal_history_files.database_id = ?"+
			withoutStoredCopyElsewhere(getHistoryFileCopyTable())+
			" ORDER BY backups_physical_wal_history_files.timeline_id",
			removal.DatabaseID, removal.RemovedStorageIDs).
		Scan(&historyFiles).Error
	if err != nil {
		return nil, fmt.Errorf("find the timeline histories the storage removal leaves without a copy: %w", err)
	}

	return historyFiles, nil
}
