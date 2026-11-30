package logical

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

const copyColumns = "backups_logical_copies.id, backups_logical_copies.backup_id, backups_logical_copies.storage_id, " +
	"backups_logical_copies.config_storage_id, backups_logical_copies.file_name, backups_logical_copies.status, " +
	"backups_logical_copies.attempt_count, backups_logical_copies.next_attempt_at, " +
	"backups_logical_copies.last_failed_at, backups_logical_copies.last_error, backups_logical_copies.stored_at, " +
	"backups_logical_copies.created_at"

const copyListOrder = " ORDER BY backups_logical_copies.backup_id, backups_config_storages.position NULLS LAST, " +
	"backups_logical_copies.created_at, backups_logical_copies.id"

const copyListJoin = " FROM backups_logical_copies " +
	"JOIN backups_logical ON backups_logical.id = backups_logical_copies.backup_id " +
	"LEFT JOIN backups_config_storages ON backups_config_storages.database_id = backups_logical.database_id " +
	"AND backups_config_storages.storage_id = backups_logical_copies.storage_id"

type copyRepository struct {
	db *gorm.DB
}

// A late attempt whose count is behind changes nothing.
type copyAttempt struct {
	copyID       uuid.UUID
	attemptCount int
}

type copyFailure struct {
	attempt       copyAttempt
	failedAt      time.Time
	nextAttemptAt time.Time
	lastError     string
}

type claimedCopy struct {
	BackupCopy
	DatabaseID      uuid.UUID `gorm:"column:database_id"`
	BackupCreatedAt time.Time `gorm:"column:backup_created_at"`
}

func (r *copyRepository) insert(ctx context.Context, copies []BackupCopy) error {
	for _, backupCopy := range copies {
		err := database.Conn(ctx, r.db).Exec(`INSERT INTO backups_logical_copies
			(id, backup_id, storage_id, config_storage_id, file_name, status, attempt_count, next_attempt_at,
			last_failed_at, last_error, stored_at, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			backupCopy.ID, backupCopy.BackupID, backupCopy.StorageID, backupCopy.ConfigStorageID,
			backupCopy.FileName, backupCopy.Status, backupCopy.AttemptCount, backupCopy.NextAttemptAt,
			backupCopy.LastFailedAt, backupCopy.LastError, backupCopy.StoredAt, backupCopy.CreatedAt,
		).Error
		if err != nil {
			return fmt.Errorf("insert a copy of the logical backup: %w", err)
		}
	}

	return nil
}

func (r *copyRepository) insertMissingForStorage(
	ctx context.Context,
	databaseID uuid.UUID,
	storageID, configStorageID uuid.UUID,
	now time.Time,
) error {
	err := database.Conn(ctx, r.db).Exec(`INSERT INTO backups_logical_copies
		(backup_id, storage_id, config_storage_id, file_name, status, next_attempt_at, created_at)
		SELECT backups_logical.id, ?, ?, '', 'PENDING', ?, ?
		FROM backups_logical
		WHERE backups_logical.database_id = ? AND backups_logical.status = 'COMPLETED'
		AND NOT EXISTS (SELECT 1 FROM backups_logical_copies
			WHERE backups_logical_copies.backup_id = backups_logical.id
			AND backups_logical_copies.storage_id = ?)`,
		storageID, configStorageID, now, now, databaseID, storageID,
	).Error
	if err != nil {
		return fmt.Errorf("plan copies of the existing backups: %w", err)
	}

	return nil
}

func (r *copyRepository) listByBackupIDs(
	ctx context.Context,
	backupIDs []uuid.UUID,
) (map[uuid.UUID][]BackupCopy, error) {
	copiesByBackup := make(map[uuid.UUID][]BackupCopy, len(backupIDs))
	if len(backupIDs) == 0 {
		return copiesByBackup, nil
	}

	var copies []BackupCopy

	err := database.Conn(ctx, r.db).
		Raw("SELECT "+copyColumns+copyListJoin+" WHERE backups_logical_copies.backup_id IN ?"+copyListOrder,
			backupIDs).
		Scan(&copies).Error
	if err != nil {
		return nil, fmt.Errorf("list the copies of the logical backups: %w", err)
	}

	for _, backupCopy := range copies {
		copiesByBackup[backupCopy.BackupID] = append(copiesByBackup[backupCopy.BackupID], backupCopy)
	}

	return copiesByBackup, nil
}

func (r *copyRepository) listByDatabaseAndStorage(
	ctx context.Context,
	databaseID, storageID uuid.UUID,
) ([]BackupCopy, error) {
	var copies []BackupCopy

	err := database.Conn(ctx, r.db).
		Raw("SELECT "+copyColumns+` FROM backups_logical_copies
			JOIN backups_logical ON backups_logical.id = backups_logical_copies.backup_id
			WHERE backups_logical.database_id = ? AND backups_logical_copies.storage_id = ?`,
			databaseID, storageID).
		Scan(&copies).Error
	if err != nil {
		return nil, fmt.Errorf("list the copies of the database in the storage: %w", err)
	}

	return copies, nil
}

func (r *copyRepository) listStorageIDsOfDatabase(ctx context.Context, databaseID uuid.UUID) ([]uuid.UUID, error) {
	var storageIDs []uuid.UUID

	err := database.Conn(ctx, r.db).
		Raw(`SELECT DISTINCT backups_logical_copies.storage_id FROM backups_logical_copies
			JOIN backups_logical ON backups_logical.id = backups_logical_copies.backup_id
			WHERE backups_logical.database_id = ?`, databaseID).
		Scan(&storageIDs).Error
	if err != nil {
		return nil, fmt.Errorf("list the storages that hold copies of the database: %w", err)
	}

	return storageIDs, nil
}

func (r *copyRepository) deleteByIDs(ctx context.Context, copyIDs []uuid.UUID) ([]BackupCopy, error) {
	if len(copyIDs) == 0 {
		return nil, nil
	}

	var deletedCopies []BackupCopy

	err := database.Conn(ctx, r.db).
		Raw("DELETE FROM backups_logical_copies WHERE id IN ? RETURNING "+copyColumns, copyIDs).
		Scan(&deletedCopies).Error
	if err != nil {
		return nil, fmt.Errorf("delete the copies of the logical backups: %w", err)
	}

	return deletedCopies, nil
}

func (r *copyRepository) deleteByBackupIDs(ctx context.Context, backupIDs []uuid.UUID) ([]BackupCopy, error) {
	if len(backupIDs) == 0 {
		return nil, nil
	}

	var deletedCopies []BackupCopy

	err := database.Conn(ctx, r.db).
		Raw("DELETE FROM backups_logical_copies WHERE backup_id IN ? RETURNING "+copyColumns, backupIDs).
		Scan(&deletedCopies).Error
	if err != nil {
		return nil, fmt.Errorf("delete the copies of the logical backups: %w", err)
	}

	return deletedCopies, nil
}

func (r *copyRepository) storePrimary(ctx context.Context, backupID uuid.UUID, storedAt time.Time) error {
	err := database.Conn(ctx, r.db).Exec(`UPDATE backups_logical_copies
		SET status = 'STORED', stored_at = ?, last_failed_at = NULL, last_error = NULL
		WHERE backup_id = ? AND status = 'PENDING'`, storedAt, backupID).Error
	if err != nil {
		return fmt.Errorf("store the primary copy of the logical backup: %w", err)
	}

	return nil
}

// Runs when the storage returns to a cleared list.
func (r *copyRepository) reassignSelection(
	ctx context.Context,
	databaseID, storageID, configStorageID uuid.UUID,
) error {
	err := database.Conn(ctx, r.db).Exec(`UPDATE backups_logical_copies SET config_storage_id = ?
		FROM backups_logical
		WHERE backups_logical.id = backups_logical_copies.backup_id
		AND backups_logical.database_id = ? AND backups_logical_copies.storage_id = ?`,
		configStorageID, databaseID, storageID).Error
	if err != nil {
		return fmt.Errorf("reassign the copies to the storage's new selection: %w", err)
	}

	return nil
}

// At most one copy per storage is claimed, and none in a busy storage. A copy whose selection is gone, because the list was cleared,
// waits. Only copies of completed backups are copied.
func (r *copyRepository) claimDue(
	ctx context.Context,
	now time.Time,
	busyStorageIDs []uuid.UUID,
	limit int,
) ([]claimedCopy, error) {
	var claimedCopies []claimedCopy

	err := database.Conn(ctx, r.db).Raw(`WITH due AS (
			SELECT DISTINCT ON (backups_logical_copies.storage_id) backups_logical_copies.id
			FROM backups_logical_copies
			JOIN backups_logical ON backups_logical.id = backups_logical_copies.backup_id
			JOIN backups_config_storages ON backups_config_storages.id = backups_logical_copies.config_storage_id
			WHERE backups_logical_copies.status = 'PENDING' AND backups_logical_copies.next_attempt_at <= ?
			AND backups_logical.status = 'COMPLETED'
			AND NOT (backups_logical_copies.storage_id = ANY (?::uuid[]))
			ORDER BY backups_logical_copies.storage_id, backups_logical_copies.next_attempt_at,
				backups_logical.created_at
		), limited AS (
			SELECT id FROM due LIMIT ?
		)
		UPDATE backups_logical_copies SET status = 'COPYING', attempt_count = attempt_count + 1
		FROM limited, backups_logical
		WHERE backups_logical_copies.id = limited.id AND backups_logical.id = backups_logical_copies.backup_id
		AND backups_logical_copies.status = 'PENDING'
		RETURNING `+copyColumns+`, backups_logical.database_id, backups_logical.created_at AS backup_created_at`,
		now, pq.Array(busyStorageIDs), limit,
	).Scan(&claimedCopies).Error
	if err != nil {
		return nil, fmt.Errorf("claim the due copies of the logical backups: %w", err)
	}

	return claimedCopies, nil
}

// The copy is not found once it is deleted, stored or claimed again.
func (r *copyRepository) getCopyingForUpdate(ctx context.Context, attempt copyAttempt) (BackupCopy, bool, error) {
	var copies []BackupCopy

	err := database.Conn(ctx, r.db).
		Raw("SELECT "+copyColumns+` FROM backups_logical_copies
			WHERE id = ? AND status = 'COPYING' AND attempt_count = ? FOR UPDATE`,
			attempt.copyID, attempt.attemptCount).
		Scan(&copies).Error
	if err != nil {
		return BackupCopy{}, false, fmt.Errorf("lock the copy of the logical backup: %w", err)
	}

	if len(copies) == 0 {
		return BackupCopy{}, false, nil
	}

	return copies[0], true, nil
}

func (r *copyRepository) store(
	ctx context.Context,
	attempt copyAttempt,
	fileName string,
	storedAt time.Time,
) (bool, error) {
	update := database.Conn(ctx, r.db).Exec(`UPDATE backups_logical_copies
		SET status = 'STORED', file_name = ?, stored_at = ?, last_failed_at = NULL, last_error = NULL
		WHERE id = ? AND status = 'COPYING' AND attempt_count = ?`,
		fileName, storedAt, attempt.copyID, attempt.attemptCount)
	if update.Error != nil {
		return false, fmt.Errorf("store the copy of the logical backup: %w", update.Error)
	}

	return update.RowsAffected > 0, nil
}

// recordFailure reports whether the copy's counter accepted the attempt. A superseded attempt counts
// as no failure.
func (r *copyRepository) recordFailure(ctx context.Context, failure copyFailure) (bool, error) {
	update := database.Conn(ctx, r.db).Exec(`UPDATE backups_logical_copies
		SET status = 'PENDING', last_failed_at = ?, next_attempt_at = ?, last_error = ?
		WHERE id = ? AND status = 'COPYING' AND attempt_count = ?`,
		failure.failedAt, failure.nextAttemptAt, failure.lastError,
		failure.attempt.copyID, failure.attempt.attemptCount)
	if update.Error != nil {
		return false, fmt.Errorf("record the failed copy of the logical backup: %w", update.Error)
	}

	return update.RowsAffected > 0, nil
}

// The attempt does not count as a failure: the copy's selection went away while it ran.
func (r *copyRepository) returnToPending(ctx context.Context, attempt copyAttempt) error {
	err := database.Conn(ctx, r.db).Exec(`UPDATE backups_logical_copies SET status = 'PENDING'
		WHERE id = ? AND status = 'COPYING' AND attempt_count = ?`, attempt.copyID, attempt.attemptCount).Error
	if err != nil {
		return fmt.Errorf("return the copy of the logical backup to pending: %w", err)
	}

	return nil
}

// The write receipts of the attempts were never spent, so their files already belong to the deletion
// queue.
func (r *copyRepository) resetCopying(ctx context.Context) error {
	err := database.Conn(ctx, r.db).
		Exec("UPDATE backups_logical_copies SET status = 'PENDING' WHERE status = 'COPYING'").Error
	if err != nil {
		return fmt.Errorf("return the running copies of the logical backups to pending: %w", err)
	}

	return nil
}

func (r *copyRepository) listCopyingIDsOfDatabase(ctx context.Context, databaseID uuid.UUID) ([]uuid.UUID, error) {
	var copyIDs []uuid.UUID

	err := database.Conn(ctx, r.db).
		Raw(`SELECT backups_logical_copies.id FROM backups_logical_copies
			JOIN backups_logical ON backups_logical.id = backups_logical_copies.backup_id
			WHERE backups_logical.database_id = ? AND backups_logical_copies.status = 'COPYING'`, databaseID).
		Scan(&copyIDs).Error
	if err != nil {
		return nil, fmt.Errorf("list the running copies of the database: %w", err)
	}

	return copyIDs, nil
}

func (r *copyRepository) isDumpRunningInto(
	ctx context.Context,
	databaseID uuid.UUID,
	storageIDs []uuid.UUID,
) (bool, error) {
	var isRunning bool

	err := database.Conn(ctx, r.db).Raw(`SELECT EXISTS (SELECT 1 FROM backups_logical_copies
		JOIN backups_logical ON backups_logical.id = backups_logical_copies.backup_id
		WHERE backups_logical.database_id = ? AND backups_logical.status = 'IN_PROGRESS'
		AND backups_logical_copies.storage_id IN ?)`, databaseID, storageIDs).
		Scan(&isRunning).Error
	if err != nil {
		return false, fmt.Errorf("check for a backup writing into the storages: %w", err)
	}

	return isRunning, nil
}

func (r *copyRepository) listCompletedBackupIDsWithoutStoredCopy(
	ctx context.Context,
	databaseID uuid.UUID,
) ([]uuid.UUID, error) {
	var backupIDs []uuid.UUID

	err := database.Conn(ctx, r.db).Raw(`SELECT backups_logical.id FROM backups_logical
		WHERE backups_logical.database_id = ? AND backups_logical.status = 'COMPLETED'
		AND NOT EXISTS (SELECT 1 FROM backups_logical_copies
			WHERE backups_logical_copies.backup_id = backups_logical.id
			AND backups_logical_copies.status = 'STORED')`, databaseID).
		Scan(&backupIDs).Error
	if err != nil {
		return nil, fmt.Errorf("list the backups left without a stored copy: %w", err)
	}

	return backupIDs, nil
}
