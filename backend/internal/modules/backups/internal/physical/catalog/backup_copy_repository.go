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

const backupCopyColumns = "backups_physical_copies.id, backups_physical_copies.backup_id, " +
	"backups_physical_copies.storage_id, backups_physical_copies.config_storage_id, " +
	"backups_physical_copies.file_name, backups_physical_copies.manifest_file_name, " +
	"backups_physical_copies.status, backups_physical_copies.attempt_count, backups_physical_copies.next_attempt_at, " +
	"backups_physical_copies.last_failed_at, backups_physical_copies.last_error, backups_physical_copies.stored_at, " +
	"backups_physical_copies.created_at"

type BackupCopyRepository struct{ db *gorm.DB }

func NewBackupCopyRepository(db *gorm.DB) *BackupCopyRepository { return &BackupCopyRepository{db: db} }

func (r *BackupCopyRepository) Insert(ctx context.Context, backupCopy *BackupCopy) error {
	if backupCopy.ID == uuid.Nil {
		backupCopy.ID = uuid.New()
	}

	err := database.Conn(ctx, r.db).Exec(`INSERT INTO backups_physical_copies
		(id, backup_id, storage_id, config_storage_id, file_name, manifest_file_name, status, attempt_count,
		next_attempt_at, last_failed_at, last_error, stored_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		backupCopy.ID, backupCopy.BackupID, backupCopy.StorageID, backupCopy.ConfigStorageID,
		backupCopy.FileName, backupCopy.ManifestFileName, backupCopy.Status, backupCopy.AttemptCount,
		backupCopy.NextAttemptAt, backupCopy.LastFailedAt, backupCopy.LastError, backupCopy.StoredAt,
		backupCopy.CreatedAt,
	).Error
	if err != nil {
		return fmt.Errorf("insert a copy of the physical backup: %w", err)
	}

	return nil
}

// FindAttemptByBackupID returns the copy a running backup writes: the only copy it has until it
// completes.
func (r *BackupCopyRepository) FindAttemptByBackupID(
	ctx context.Context,
	backupID uuid.UUID,
) (*BackupCopy, bool, error) {
	var backupCopy BackupCopy

	err := database.Conn(ctx, r.db).
		Where("backup_id = ? AND status <> ?", backupID, CopyStatusStored).
		Order("created_at, id").
		First(&backupCopy).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, fmt.Errorf("find the attempt copy of the physical backup: %w", err)
	}

	return &backupCopy, true, nil
}

// PlanInListedStorages inserts a pending copy of the backup in every storage of its config's list that
// holds no copy of it yet. The caller holds the config's lock, which a save of the list takes too, so
// the plan matches the list the save commits.
func (r *BackupCopyRepository) PlanInListedStorages(ctx context.Context, backupID uuid.UUID, now time.Time) error {
	err := database.Conn(ctx, r.db).Exec(`INSERT INTO backups_physical_copies
		(backup_id, storage_id, config_storage_id, file_name, manifest_file_name, status, next_attempt_at,
		created_at)
		SELECT backups_physical.id, backups_config_storages.storage_id, backups_config_storages.id, '', '',
			'PENDING', ?, ?
		FROM backups_physical
		JOIN backups_config_storages ON backups_config_storages.database_id = backups_physical.database_id
		WHERE backups_physical.id = ?
			AND NOT EXISTS (SELECT 1 FROM backups_physical_copies
				WHERE backups_physical_copies.backup_id = backups_physical.id
					AND backups_physical_copies.storage_id = backups_config_storages.storage_id)`,
		now, now, backupID,
	).Error
	if err != nil {
		return fmt.Errorf("plan the copies of the physical backup: %w", err)
	}

	return nil
}

func (r *BackupCopyRepository) UpdateAttemptFileNames(ctx context.Context, backupCopy *BackupCopy) error {
	err := database.Conn(ctx, r.db).
		Exec("UPDATE backups_physical_copies SET file_name = ?, manifest_file_name = ? WHERE id = ?",
			backupCopy.FileName, backupCopy.ManifestFileName, backupCopy.ID).Error
	if err != nil {
		return fmt.Errorf("record the file names of the physical backup attempt: %w", err)
	}

	return nil
}

// MarkStored answers false when the copy is gone or already stored, so a late attempt publishes
// nothing.
func (r *BackupCopyRepository) MarkStored(ctx context.Context, backupCopy *BackupCopy) (bool, error) {
	storing := database.Conn(ctx, r.db).Exec(`UPDATE backups_physical_copies
		SET status = 'STORED', file_name = ?, manifest_file_name = ?, stored_at = ?,
			last_failed_at = NULL, last_error = NULL
		WHERE id = ? AND status <> 'STORED'`,
		backupCopy.FileName, backupCopy.ManifestFileName, backupCopy.StoredAt, backupCopy.ID)
	if storing.Error != nil {
		return false, fmt.Errorf("store the copy of the physical backup: %w", storing.Error)
	}

	return storing.RowsAffected == 1, nil
}

func (r *BackupCopyRepository) FindStoredBackupIDs(
	ctx context.Context,
	sourceClusterID uuid.UUID,
	scope CopyScope,
) (map[uuid.UUID]bool, error) {
	var backupIDs []uuid.UUID

	storedCondition, storedArgs := scope.getStoredCondition("backups_physical", "backups_physical_copies",
		"backup_id")
	if err := database.Conn(ctx, r.db).Model(&Backup{}).
		Where(storedCondition, storedArgs...).
		Where("source_cluster_id = ?", sourceClusterID).
		Pluck("id", &backupIDs).Error; err != nil {
		return nil, fmt.Errorf("list the stored physical backups of the source cluster: %w", err)
	}

	storedBackupIDs := make(map[uuid.UUID]bool, len(backupIDs))
	for _, backupID := range backupIDs {
		storedBackupIDs[backupID] = true
	}

	return storedBackupIDs, nil
}

// FindStoredByBackupIDs lists each backup's stored copies in the order of its config's storage list,
// then the copies outside the list.
func (r *BackupCopyRepository) FindStoredByBackupIDs(
	ctx context.Context,
	backupIDs []uuid.UUID,
) (map[uuid.UUID][]BackupCopy, error) {
	copiesByBackup := make(map[uuid.UUID][]BackupCopy, len(backupIDs))
	if len(backupIDs) == 0 {
		return copiesByBackup, nil
	}

	var copies []BackupCopy

	err := database.Conn(ctx, r.db).Raw("SELECT "+backupCopyColumns+` FROM backups_physical_copies
		JOIN backups_physical ON backups_physical.id = backups_physical_copies.backup_id
		LEFT JOIN backups_config_storages
			ON backups_config_storages.database_id = backups_physical.database_id
			AND backups_config_storages.storage_id = backups_physical_copies.storage_id
		WHERE backups_physical_copies.backup_id IN ? AND backups_physical_copies.status = 'STORED'
		ORDER BY backups_physical_copies.backup_id, backups_config_storages.position NULLS LAST,
			backups_physical_copies.created_at, backups_physical_copies.id`, backupIDs).
		Scan(&copies).Error
	if err != nil {
		return nil, fmt.Errorf("list the stored copies of the physical backups: %w", err)
	}

	for _, backupCopy := range copies {
		copiesByBackup[backupCopy.BackupID] = append(copiesByBackup[backupCopy.BackupID], backupCopy)
	}

	return copiesByBackup, nil
}

func (r *BackupCopyRepository) DeleteByBackupID(ctx context.Context, backupID uuid.UUID) ([]BackupCopy, error) {
	var deletedCopies []BackupCopy

	err := database.Conn(ctx, r.db).
		Raw("DELETE FROM backups_physical_copies WHERE backup_id = ? RETURNING "+backupCopyColumns, backupID).
		Scan(&deletedCopies).Error
	if err != nil {
		return nil, fmt.Errorf("delete the copies of the physical backup: %w", err)
	}

	return deletedCopies, nil
}

func (r *BackupCopyRepository) FindInRemovedStorages(
	ctx context.Context,
	removal StorageRemoval,
) ([]BackupCopy, error) {
	var copies []BackupCopy

	err := database.Conn(ctx, r.db).Raw("SELECT "+backupCopyColumns+` FROM backups_physical_copies
		JOIN backups_physical ON backups_physical.id = backups_physical_copies.backup_id
		WHERE backups_physical.database_id = ? AND backups_physical_copies.storage_id IN ?`,
		removal.DatabaseID, removal.RemovedStorageIDs).
		Scan(&copies).Error
	if err != nil {
		return nil, fmt.Errorf("list the physical backup copies in the removed storages: %w", err)
	}

	return copies, nil
}

func (r *BackupCopyRepository) DeleteInRemovedStorages(
	ctx context.Context,
	removal StorageRemoval,
) ([]BackupCopy, error) {
	var deletedCopies []BackupCopy

	err := database.Conn(ctx, r.db).Raw(`DELETE FROM backups_physical_copies USING backups_physical
		WHERE backups_physical.id = backups_physical_copies.backup_id AND backups_physical.database_id = ?
			AND backups_physical_copies.storage_id IN ? RETURNING `+backupCopyColumns,
		removal.DatabaseID, removal.RemovedStorageIDs).
		Scan(&deletedCopies).Error
	if err != nil {
		return nil, fmt.Errorf("delete the physical backup copies in the removed storages: %w", err)
	}

	return deletedCopies, nil
}
