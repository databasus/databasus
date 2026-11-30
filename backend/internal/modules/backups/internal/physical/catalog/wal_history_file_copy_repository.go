package catalog

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

const walHistoryFileCopyColumns = "backups_physical_wal_history_file_copies.id, " +
	"backups_physical_wal_history_file_copies.wal_history_file_id, " +
	"backups_physical_wal_history_file_copies.storage_id, " +
	"backups_physical_wal_history_file_copies.config_storage_id, " +
	"backups_physical_wal_history_file_copies.file_name, backups_physical_wal_history_file_copies.status, " +
	"backups_physical_wal_history_file_copies.attempt_count, " +
	"backups_physical_wal_history_file_copies.next_attempt_at, " +
	"backups_physical_wal_history_file_copies.last_failed_at, backups_physical_wal_history_file_copies.last_error, " +
	"backups_physical_wal_history_file_copies.stored_at, backups_physical_wal_history_file_copies.created_at"

type WalHistoryFileCopyRepository struct{ db *gorm.DB }

func NewWalHistoryFileCopyRepository(db *gorm.DB) *WalHistoryFileCopyRepository {
	return &WalHistoryFileCopyRepository{db: db}
}

func (r *WalHistoryFileCopyRepository) Insert(ctx context.Context, historyCopy *WalHistoryFileCopy) error {
	if historyCopy.ID == uuid.Nil {
		historyCopy.ID = uuid.New()
	}

	err := database.Conn(ctx, r.db).Exec(`INSERT INTO backups_physical_wal_history_file_copies
		(id, wal_history_file_id, storage_id, config_storage_id, file_name, status, attempt_count, next_attempt_at,
		last_failed_at, last_error, stored_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		historyCopy.ID, historyCopy.WalHistoryFileID, historyCopy.StorageID, historyCopy.ConfigStorageID,
		historyCopy.FileName, historyCopy.Status, historyCopy.AttemptCount, historyCopy.NextAttemptAt,
		historyCopy.LastFailedAt, historyCopy.LastError, historyCopy.StoredAt, historyCopy.CreatedAt,
	).Error
	if err != nil {
		return fmt.Errorf("insert a copy of the history file: %w", err)
	}

	return nil
}

// PlanInListedStorages inserts a pending copy of the history file in every storage of its config's
// list that holds no copy of it yet. The caller holds the config's lock, which a save of the list
// takes too, so the plan matches the list the save commits.
func (r *WalHistoryFileCopyRepository) PlanInListedStorages(
	ctx context.Context,
	historyFileID uuid.UUID,
	now time.Time,
) error {
	err := database.Conn(ctx, r.db).Exec(`INSERT INTO backups_physical_wal_history_file_copies
		(wal_history_file_id, storage_id, config_storage_id, file_name, status, next_attempt_at, created_at)
		SELECT backups_physical_wal_history_files.id, backups_config_storages.storage_id,
			backups_config_storages.id, '', 'PENDING', ?, ?
		FROM backups_physical_wal_history_files
		JOIN backups_config_storages
			ON backups_config_storages.database_id = backups_physical_wal_history_files.database_id
		WHERE backups_physical_wal_history_files.id = ?
			AND NOT EXISTS (SELECT 1 FROM backups_physical_wal_history_file_copies
				WHERE backups_physical_wal_history_file_copies.wal_history_file_id =
						backups_physical_wal_history_files.id
					AND backups_physical_wal_history_file_copies.storage_id = backups_config_storages.storage_id)`,
		now, now, historyFileID,
	).Error
	if err != nil {
		return fmt.Errorf("plan the copies of the history file: %w", err)
	}

	return nil
}

// FindStoredByHistoryFileIDs lists each history file's stored copies in the order of its config's
// storage list, then the copies outside the list.
func (r *WalHistoryFileCopyRepository) FindStoredByHistoryFileIDs(
	ctx context.Context,
	historyFileIDs []uuid.UUID,
) (map[uuid.UUID][]WalHistoryFileCopy, error) {
	copiesByHistoryFile := make(map[uuid.UUID][]WalHistoryFileCopy, len(historyFileIDs))
	if len(historyFileIDs) == 0 {
		return copiesByHistoryFile, nil
	}

	var copies []WalHistoryFileCopy

	err := database.Conn(ctx, r.db).Raw("SELECT "+walHistoryFileCopyColumns+
		` FROM backups_physical_wal_history_file_copies
		JOIN backups_physical_wal_history_files
			ON backups_physical_wal_history_files.id = backups_physical_wal_history_file_copies.wal_history_file_id
		LEFT JOIN backups_config_storages
			ON backups_config_storages.database_id = backups_physical_wal_history_files.database_id
			AND backups_config_storages.storage_id = backups_physical_wal_history_file_copies.storage_id
		WHERE backups_physical_wal_history_file_copies.wal_history_file_id IN ?
			AND backups_physical_wal_history_file_copies.status = 'STORED'
		ORDER BY backups_physical_wal_history_file_copies.wal_history_file_id,
			backups_config_storages.position NULLS LAST, backups_physical_wal_history_file_copies.created_at,
			backups_physical_wal_history_file_copies.id`, historyFileIDs).
		Scan(&copies).Error
	if err != nil {
		return nil, fmt.Errorf("list the stored copies of the history files: %w", err)
	}

	for _, historyCopy := range copies {
		copiesByHistoryFile[historyCopy.WalHistoryFileID] = append(
			copiesByHistoryFile[historyCopy.WalHistoryFileID], historyCopy,
		)
	}

	return copiesByHistoryFile, nil
}

func (r *WalHistoryFileCopyRepository) DeleteByHistoryFileID(
	ctx context.Context,
	historyFileID uuid.UUID,
) ([]WalHistoryFileCopy, error) {
	var deletedCopies []WalHistoryFileCopy

	err := database.Conn(ctx, r.db).
		Raw("DELETE FROM backups_physical_wal_history_file_copies WHERE wal_history_file_id = ? RETURNING "+
			walHistoryFileCopyColumns, historyFileID).
		Scan(&deletedCopies).Error
	if err != nil {
		return nil, fmt.Errorf("delete the copies of the history file: %w", err)
	}

	return deletedCopies, nil
}

func (r *WalHistoryFileCopyRepository) FindInRemovedStorages(
	ctx context.Context,
	removal StorageRemoval,
) ([]WalHistoryFileCopy, error) {
	var copies []WalHistoryFileCopy

	err := database.Conn(ctx, r.db).Raw("SELECT "+walHistoryFileCopyColumns+
		` FROM backups_physical_wal_history_file_copies
		JOIN backups_physical_wal_history_files
			ON backups_physical_wal_history_files.id = backups_physical_wal_history_file_copies.wal_history_file_id
		WHERE backups_physical_wal_history_files.database_id = ?
			AND backups_physical_wal_history_file_copies.storage_id IN ?`,
		removal.DatabaseID, removal.RemovedStorageIDs).
		Scan(&copies).Error
	if err != nil {
		return nil, fmt.Errorf("list the history copies in the removed storages: %w", err)
	}

	return copies, nil
}

func (r *WalHistoryFileCopyRepository) DeleteInRemovedStorages(
	ctx context.Context,
	removal StorageRemoval,
) ([]WalHistoryFileCopy, error) {
	var deletedCopies []WalHistoryFileCopy

	err := database.Conn(ctx, r.db).Raw(`DELETE FROM backups_physical_wal_history_file_copies
		USING backups_physical_wal_history_files
		WHERE backups_physical_wal_history_files.id = backups_physical_wal_history_file_copies.wal_history_file_id
			AND backups_physical_wal_history_files.database_id = ?
			AND backups_physical_wal_history_file_copies.storage_id IN ? RETURNING `+walHistoryFileCopyColumns,
		removal.DatabaseID, removal.RemovedStorageIDs).
		Scan(&deletedCopies).Error
	if err != nil {
		return nil, fmt.Errorf("delete the history copies in the removed storages: %w", err)
	}

	return deletedCopies, nil
}
