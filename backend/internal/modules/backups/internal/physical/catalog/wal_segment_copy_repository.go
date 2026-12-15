package catalog

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/storages"
)

const walSegmentCopyColumns = "backups_physical_wal_segment_copies.id, " +
	"backups_physical_wal_segment_copies.wal_segment_id, backups_physical_wal_segment_copies.storage_id, " +
	"backups_physical_wal_segment_copies.config_storage_id, backups_physical_wal_segment_copies.file_name, " +
	"backups_physical_wal_segment_copies.status, backups_physical_wal_segment_copies.attempt_count, " +
	"backups_physical_wal_segment_copies.next_attempt_at, backups_physical_wal_segment_copies.last_failed_at, " +
	"backups_physical_wal_segment_copies.last_error, backups_physical_wal_segment_copies.stored_at, " +
	"backups_physical_wal_segment_copies.created_at"

type WalSegmentCopyRepository struct{ db *gorm.DB }

func NewWalSegmentCopyRepository(db *gorm.DB) *WalSegmentCopyRepository {
	return &WalSegmentCopyRepository{db: db}
}

func (r *WalSegmentCopyRepository) Insert(ctx context.Context, segmentCopy *WalSegmentCopy) error {
	if segmentCopy.ID == uuid.Nil {
		segmentCopy.ID = uuid.New()
	}

	err := database.Conn(ctx, r.db).Exec(`INSERT INTO backups_physical_wal_segment_copies
		(id, wal_segment_id, storage_id, config_storage_id, file_name, status, attempt_count, next_attempt_at,
		last_failed_at, last_error, stored_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		segmentCopy.ID, segmentCopy.WalSegmentID, segmentCopy.StorageID, segmentCopy.ConfigStorageID,
		segmentCopy.FileName, segmentCopy.Status, segmentCopy.AttemptCount, segmentCopy.NextAttemptAt,
		segmentCopy.LastFailedAt, segmentCopy.LastError, segmentCopy.StoredAt, segmentCopy.CreatedAt,
	).Error
	if err != nil {
		return fmt.Errorf("insert a copy of the wal segment: %w", err)
	}

	return nil
}

// PlanInListedStorages inserts a pending copy of the segment in every storage of its config's list
// that holds no copy of it yet. The caller holds the config's lock, which a save of the list takes
// too, so the plan matches the list the save commits.
func (r *WalSegmentCopyRepository) PlanInListedStorages(
	ctx context.Context,
	segmentID uuid.UUID,
	now time.Time,
) error {
	err := database.Conn(ctx, r.db).Exec(`INSERT INTO backups_physical_wal_segment_copies
		(wal_segment_id, storage_id, config_storage_id, file_name, status, next_attempt_at, created_at)
		SELECT backups_physical_wal_segments.id, backups_config_storages.storage_id, backups_config_storages.id,
			'', 'PENDING', ?, ?
		FROM backups_physical_wal_segments
		JOIN backups_config_storages
			ON backups_config_storages.database_id = backups_physical_wal_segments.database_id
		WHERE backups_physical_wal_segments.id = ?
			AND NOT EXISTS (SELECT 1 FROM backups_physical_wal_segment_copies
				WHERE backups_physical_wal_segment_copies.wal_segment_id = backups_physical_wal_segments.id
					AND backups_physical_wal_segment_copies.storage_id = backups_config_storages.storage_id)`,
		now, now, segmentID,
	).Error
	if err != nil {
		return fmt.Errorf("plan the copies of the wal segment: %w", err)
	}

	return nil
}

// FindStoredBySegmentIDs lists each segment's stored copies in the order of its config's storage
// list, then the copies outside the list.
func (r *WalSegmentCopyRepository) FindStoredBySegmentIDs(
	ctx context.Context,
	segmentIDs []uuid.UUID,
) (map[uuid.UUID][]WalSegmentCopy, error) {
	copiesBySegment := make(map[uuid.UUID][]WalSegmentCopy, len(segmentIDs))
	if len(segmentIDs) == 0 {
		return copiesBySegment, nil
	}

	var copies []WalSegmentCopy

	err := database.Conn(ctx, r.db).Raw("SELECT "+walSegmentCopyColumns+` FROM backups_physical_wal_segment_copies
		JOIN backups_physical_wal_segments
			ON backups_physical_wal_segments.id = backups_physical_wal_segment_copies.wal_segment_id
		LEFT JOIN backups_config_storages
			ON backups_config_storages.database_id = backups_physical_wal_segments.database_id
			AND backups_config_storages.storage_id = backups_physical_wal_segment_copies.storage_id
		WHERE backups_physical_wal_segment_copies.wal_segment_id IN ?
			AND backups_physical_wal_segment_copies.status = 'STORED'
		ORDER BY backups_physical_wal_segment_copies.wal_segment_id, backups_config_storages.position NULLS LAST,
			backups_physical_wal_segment_copies.created_at, backups_physical_wal_segment_copies.id`, segmentIDs).
		Scan(&copies).Error
	if err != nil {
		return nil, fmt.Errorf("list the stored copies of the wal segments: %w", err)
	}

	for _, segmentCopy := range copies {
		copiesBySegment[segmentCopy.WalSegmentID] = append(copiesBySegment[segmentCopy.WalSegmentID], segmentCopy)
	}

	return copiesBySegment, nil
}

func (r *WalSegmentCopyRepository) DeleteBySegmentID(
	ctx context.Context,
	segmentID uuid.UUID,
) ([]WalSegmentCopy, error) {
	var deletedCopies []WalSegmentCopy

	err := database.Conn(ctx, r.db).
		Raw("DELETE FROM backups_physical_wal_segment_copies WHERE wal_segment_id = ? RETURNING "+
			walSegmentCopyColumns, segmentID).
		Scan(&deletedCopies).Error
	if err != nil {
		return nil, fmt.Errorf("delete the copies of the wal segment: %w", err)
	}

	return deletedCopies, nil
}

func (r *WalSegmentCopyRepository) FindInRemovedStorages(
	ctx context.Context,
	removal StorageRemoval,
) ([]WalSegmentCopy, error) {
	var copies []WalSegmentCopy

	err := database.Conn(ctx, r.db).Raw("SELECT "+walSegmentCopyColumns+` FROM backups_physical_wal_segment_copies
		JOIN backups_physical_wal_segments
			ON backups_physical_wal_segments.id = backups_physical_wal_segment_copies.wal_segment_id
		WHERE backups_physical_wal_segments.database_id = ? AND backups_physical_wal_segment_copies.storage_id IN ?`,
		removal.DatabaseID, removal.RemovedStorageIDs).
		Scan(&copies).Error
	if err != nil {
		return nil, fmt.Errorf("list the wal segment copies in the removed storages: %w", err)
	}

	return copies, nil
}

func (r *WalSegmentCopyRepository) DeleteInRemovedStorages(
	ctx context.Context,
	removal StorageRemoval,
) ([]WalSegmentCopy, error) {
	var deletedCopies []WalSegmentCopy

	err := database.Conn(ctx, r.db).Raw(`DELETE FROM backups_physical_wal_segment_copies
		USING backups_physical_wal_segments
		WHERE backups_physical_wal_segments.id = backups_physical_wal_segment_copies.wal_segment_id
			AND backups_physical_wal_segments.database_id = ?
			AND backups_physical_wal_segment_copies.storage_id IN ? RETURNING `+walSegmentCopyColumns,
		removal.DatabaseID, removal.RemovedStorageIDs).
		Scan(&deletedCopies).Error
	if err != nil {
		return nil, fmt.Errorf("delete the wal segment copies in the removed storages: %w", err)
	}

	return deletedCopies, nil
}

func (r *WalSegmentCopyRepository) FindStoredFilesInSpan(
	ctx context.Context,
	clusterID uuid.UUID,
	span TimelineSpan,
) ([]storages.StoredFileReference, error) {
	var files []storages.StoredFileReference
	err := containedWal(database.Conn(ctx, r.db), clusterID, span).
		Select("c.storage_id, c.file_name").
		Joins("JOIN backups_physical_wal_segment_copies c ON c.wal_segment_id = backups_physical_wal_segments.id").
		Where("c.status = 'STORED'").Scan(&files).Error
	return files, err
}
