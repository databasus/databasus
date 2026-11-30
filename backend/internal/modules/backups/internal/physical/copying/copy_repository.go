package copying

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

type Repositories struct {
	copies *copyRepository
}

func NewRepositories(db *gorm.DB) Repositories {
	return Repositories{copies: &copyRepository{db: db}}
}

// copyRepository moves the copies of every artifact kind through their attempts. The rows themselves
// belong to the physical catalog; this repository only claims, publishes and releases them.
type copyRepository struct {
	db *gorm.DB
}

type claimedCopy struct {
	Kind            copyKind
	ID              uuid.UUID
	ArtifactID      uuid.UUID
	DatabaseID      uuid.UUID
	StorageID       uuid.UUID
	ConfigStorageID uuid.UUID
	AttemptCount    int
	Label           string
}

type claimedCopyRow struct {
	ID              uuid.UUID `gorm:"column:id"`
	ArtifactID      uuid.UUID `gorm:"column:artifact_id"`
	DatabaseID      uuid.UUID `gorm:"column:database_id"`
	StorageID       uuid.UUID `gorm:"column:storage_id"`
	ConfigStorageID uuid.UUID `gorm:"column:config_storage_id"`
	AttemptCount    int       `gorm:"column:attempt_count"`
	Label           string    `gorm:"column:label"`
}

type copyFailure struct {
	FailedAt      time.Time
	NextAttemptAt time.Time
	LastError     string
}

// claimDue claims the due copies of one kind, as many per target storage as free slots it has, the
// longest queued first, and no more than the process has free. A copy whose selection is gone, because
// the list was cleared, waits; so does a copy of an artifact that is not committed yet.
func (r *copyRepository) claimDue(
	ctx context.Context,
	kind copyKind,
	now time.Time,
	free freeSlots,
) ([]claimedCopy, error) {
	var rows []claimedCopyRow

	err := database.Conn(ctx, r.db).Raw(`WITH targets AS (
			SELECT DISTINCT artifact_copy.storage_id FROM `+kind.CopyTable+` AS artifact_copy
			WHERE artifact_copy.status = 'PENDING' AND artifact_copy.next_attempt_at <= ?
		), slots AS (
			SELECT targets.storage_id, COALESCE(storage_load.slots, ?) AS slots
			FROM targets
			LEFT JOIN unnest(?::uuid[], ?::int[]) AS storage_load (storage_id, slots)
				ON storage_load.storage_id = targets.storage_id
		), due AS (
			SELECT picked.id, picked.queued_at
			FROM slots CROSS JOIN LATERAL (
				SELECT artifact_copy.id, `+kind.QueueColumn+` AS queued_at
				FROM `+kind.CopyTable+` AS artifact_copy
				JOIN `+kind.ArtifactTable+` AS artifact ON artifact.id = artifact_copy.`+kind.ArtifactColumn+`
				JOIN backups_config_storages ON backups_config_storages.id = artifact_copy.config_storage_id
				WHERE artifact_copy.storage_id = slots.storage_id AND artifact_copy.status = 'PENDING'
					AND artifact_copy.next_attempt_at <= ? AND `+kind.CommittedFilter+`
				ORDER BY queued_at, artifact_copy.id
				LIMIT slots.slots
			) AS picked
		), limited AS (
			SELECT id FROM due ORDER BY queued_at, id LIMIT ?
		)
		UPDATE `+kind.CopyTable+` AS artifact_copy SET status = 'COPYING', attempt_count = artifact_copy.attempt_count + 1
		FROM limited, `+kind.ArtifactTable+` AS artifact
		WHERE artifact_copy.id = limited.id AND artifact.id = artifact_copy.`+kind.ArtifactColumn+`
			AND artifact_copy.status = 'PENDING'
		RETURNING artifact_copy.id, artifact_copy.`+kind.ArtifactColumn+` AS artifact_id, artifact.database_id,
			artifact_copy.storage_id, artifact_copy.config_storage_id, artifact_copy.attempt_count,
			`+kind.LabelExpression+` AS label`,
		now, free.DefaultPerStorage, pq.Array(free.StorageIDs), pq.Array(free.StorageSlots), now, free.Process,
	).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("claim the due copies of the physical %ss: %w", kind.Name, err)
	}

	claimedCopies := make([]claimedCopy, 0, len(rows))
	for _, row := range rows {
		claimedCopies = append(claimedCopies, claimedCopy{
			Kind: kind, ID: row.ID, ArtifactID: row.ArtifactID, DatabaseID: row.DatabaseID,
			StorageID: row.StorageID, ConfigStorageID: row.ConfigStorageID, AttemptCount: row.AttemptCount,
			Label: row.Label,
		})
	}

	return claimedCopies, nil
}

// lockCurrentAttempt answers false once the copy is deleted, stored or claimed again, so a late
// attempt changes nothing.
func (r *copyRepository) lockCurrentAttempt(ctx context.Context, claimed claimedCopy) (bool, error) {
	var lockedIDs []uuid.UUID

	err := database.Conn(ctx, r.db).
		Raw("SELECT id FROM "+claimed.Kind.CopyTable+
			" WHERE id = ? AND status = 'COPYING' AND attempt_count = ? FOR UPDATE",
			claimed.ID, claimed.AttemptCount).
		Scan(&lockedIDs).Error
	if err != nil {
		return false, fmt.Errorf("lock the copy of the physical %s: %w", claimed.Kind.Name, err)
	}

	return len(lockedIDs) > 0, nil
}

func (r *copyRepository) isArtifactCommitted(ctx context.Context, claimed claimedCopy) (bool, error) {
	var isCommitted bool

	err := database.Conn(ctx, r.db).
		Raw("SELECT EXISTS (SELECT 1 FROM "+claimed.Kind.ArtifactTable+" AS artifact WHERE artifact.id = ? AND "+
			claimed.Kind.CommittedFilter+")", claimed.ArtifactID).
		Scan(&isCommitted).Error
	if err != nil {
		return false, fmt.Errorf("check the physical %s of the copy: %w", claimed.Kind.Name, err)
	}

	return isCommitted, nil
}

// store records the attempt's object names, one per file of the kind, in the order of its name
// columns.
func (r *copyRepository) store(
	ctx context.Context,
	claimed claimedCopy,
	fileNames []string,
	storedAt time.Time,
) (bool, error) {
	nameColumns := "file_name = ?"
	values := []any{fileNames[0]}
	if len(fileNames) > 1 {
		nameColumns += ", manifest_file_name = ?"
		values = append(values, fileNames[1])
	}
	values = append(values, storedAt, claimed.ID, claimed.AttemptCount)

	storing := database.Conn(ctx, r.db).Exec("UPDATE "+claimed.Kind.CopyTable+" SET status = 'STORED', "+
		nameColumns+`, stored_at = ?, last_failed_at = NULL, last_error = NULL
		WHERE id = ? AND status = 'COPYING' AND attempt_count = ?`, values...)
	if storing.Error != nil {
		return false, fmt.Errorf("store the copy of the physical %s: %w", claimed.Kind.Name, storing.Error)
	}

	return storing.RowsAffected > 0, nil
}

// recordFailure reports whether the copy's counter accepted the attempt. A superseded attempt counts
// as no failure.
func (r *copyRepository) recordFailure(ctx context.Context, claimed claimedCopy, failure copyFailure) (bool, error) {
	update := database.Conn(ctx, r.db).Exec("UPDATE "+claimed.Kind.CopyTable+
		` SET status = 'PENDING', last_failed_at = ?, next_attempt_at = ?, last_error = ?
		WHERE id = ? AND status = 'COPYING' AND attempt_count = ?`,
		failure.FailedAt, failure.NextAttemptAt, failure.LastError, claimed.ID, claimed.AttemptCount)
	if update.Error != nil {
		return false, fmt.Errorf("record the failed copy of the physical %s: %w", claimed.Kind.Name, update.Error)
	}

	return update.RowsAffected > 0, nil
}

// returnToPending does not count a failure: the attempt was stopped, or its selection went away
// while it ran.
func (r *copyRepository) returnToPending(ctx context.Context, claimed claimedCopy) error {
	err := database.Conn(ctx, r.db).Exec("UPDATE "+claimed.Kind.CopyTable+
		" SET status = 'PENDING' WHERE id = ? AND status = 'COPYING' AND attempt_count = ?",
		claimed.ID, claimed.AttemptCount).Error
	if err != nil {
		return fmt.Errorf("return the copy of the physical %s to pending: %w", claimed.Kind.Name, err)
	}

	return nil
}

// makeDueInStorage ends the retry delay of every pending copy into the storage, because a write into
// it just went through.
func (r *copyRepository) makeDueInStorage(ctx context.Context, storageID uuid.UUID, now time.Time) error {
	for _, kind := range getClaimOrder() {
		err := database.Conn(ctx, r.db).Exec("UPDATE "+kind.CopyTable+
			" SET next_attempt_at = ? WHERE storage_id = ? AND status = 'PENDING' AND next_attempt_at > ?",
			now, storageID, now).Error
		if err != nil {
			return fmt.Errorf("make the pending copies of the physical %ss due: %w", kind.Name, err)
		}
	}

	return nil
}

// resetCopying runs at startup. The write receipts of the interrupted attempts were never spent, so
// their files already belong to the deletion queue.
func (r *copyRepository) resetCopying(ctx context.Context) error {
	for _, kind := range getClaimOrder() {
		err := database.Conn(ctx, r.db).
			Table(kind.CopyTable).
			Where("status = ?", "COPYING").
			Update("status", "PENDING").Error
		if err != nil {
			return fmt.Errorf("return the running copies of the physical %ss to pending: %w", kind.Name, err)
		}
	}

	return nil
}
