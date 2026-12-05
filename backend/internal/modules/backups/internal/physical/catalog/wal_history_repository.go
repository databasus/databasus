package catalog

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

type WalHistoryRepository struct{ db *gorm.DB }

func NewWalHistoryRepository(db *gorm.DB) *WalHistoryRepository { return &WalHistoryRepository{db: db} }

func (r *WalHistoryRepository) Insert(ctx context.Context,
	file *WalHistoryFile, now time.Time,
) error {
	if file.DatabaseID == uuid.Nil || file.SourceClusterID == uuid.Nil {
		return errors.New("database and source cluster IDs are required")
	}

	if file.ID == uuid.Nil {
		file.ID = uuid.New()
	}

	if file.CreatedAt.IsZero() {
		file.CreatedAt = now
	}

	return database.Conn(ctx, r.db).Create(file).Error
}

func (r *WalHistoryRepository) FindBySourceClusterTimeline(ctx context.Context, sourceClusterID uuid.UUID,
	timelineID int,
) (*WalHistoryFile, bool, error) {
	var file WalHistoryFile

	err := database.Conn(ctx, r.db).
		Where("source_cluster_id = ? AND timeline_id = ?", sourceClusterID, timelineID).
		First(&file).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}

		return nil, false, err
	}

	return &file, true, nil
}

func (r *WalHistoryRepository) FindAllBySourceCluster(ctx context.Context, sourceClusterID uuid.UUID,
) ([]*WalHistoryFile, error) {
	var files []*WalHistoryFile

	if err := database.Conn(ctx, r.db).
		Where("source_cluster_id = ?", sourceClusterID).
		Order("timeline_id ASC").
		Find(&files).Error; err != nil {
		return nil, err
	}

	return files, nil
}

// FindStoredBySourceCluster returns the history rows with a stored copy in the scope, by timeline.
func (r *WalHistoryRepository) FindStoredBySourceCluster(ctx context.Context, sourceClusterID uuid.UUID,
	scope CopyScope,
) ([]*WalHistoryFile, error) {
	var files []*WalHistoryFile

	storedCondition, storedArgs := scope.getStoredCondition("backups_physical_wal_history_files",
		"backups_physical_wal_history_file_copies", "wal_history_file_id")
	if err := database.Conn(ctx, r.db).
		Where(storedCondition, storedArgs...).
		Where("source_cluster_id = ?", sourceClusterID).
		Order("timeline_id ASC").
		Find(&files).Error; err != nil {
		return nil, fmt.Errorf("list the stored history files of the source cluster: %w", err)
	}

	return files, nil
}

func (r *WalHistoryRepository) MarkConflicting(ctx context.Context, id uuid.UUID) error {
	return database.Conn(ctx, r.db).
		Model(&WalHistoryFile{}).
		Where("id = ?", id).
		Update("is_conflicting", true).Error
}

func (r *WalHistoryRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	return database.Conn(ctx, r.db).Delete(&WalHistoryFile{}, "id = ?", id).Error
}

func (r *WalHistoryRepository) FindAllBySourceClusterTimeline(
	ctx context.Context,
	sourceClusterID uuid.UUID,
	timelineID int,
) ([]*WalHistoryFile, error) {
	var files []*WalHistoryFile
	err := database.Conn(ctx, r.db).
		Where("source_cluster_id = ? AND timeline_id = ?", sourceClusterID, timelineID).
		Find(&files).
		Error
	return files, err
}

// ListTimelinesMissingHistory lists the timelines above 1 that committed WAL or a completed backup of
// the source cluster lies on without a history row, oldest first. Timeline 1 starts no fork, so it needs
// none.
func (r *WalHistoryRepository) ListTimelinesMissingHistory(
	ctx context.Context,
	sourceClusterID uuid.UUID,
) ([]int, error) {
	var timelineIDs []int

	err := database.Conn(ctx, r.db).
		Raw(`SELECT DISTINCT used.timeline_id FROM (
				SELECT timeline_id FROM backups_physical_wal_segments
				WHERE source_cluster_id = @sourceClusterID AND committed_at IS NOT NULL
				UNION
				SELECT timeline_id FROM backups_physical
				WHERE source_cluster_id = @sourceClusterID AND status = 'COMPLETED'
			) used
			WHERE used.timeline_id > 1 AND NOT EXISTS (
				SELECT 1 FROM backups_physical_wal_history_files history
				WHERE history.source_cluster_id = @sourceClusterID AND history.timeline_id = used.timeline_id
			)
			ORDER BY used.timeline_id`, map[string]any{"sourceClusterID": sourceClusterID}).
		Scan(&timelineIDs).Error
	if err != nil {
		return nil, fmt.Errorf("list the timelines missing history: %w", err)
	}

	return timelineIDs, nil
}
