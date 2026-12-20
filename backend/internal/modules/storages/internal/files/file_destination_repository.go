package files

import (
	"context"
	"time"

	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/storages/internal/providers"
)

type boundSettings interface {
	GetDestination() (providers.FileDestination, bool)
	MatchesDestination(providers.FileDestination) bool
}

func (r *PendingDeletionRepository) bindDestination(
	ctx context.Context,
	reference StoredFileReference,
	settings boundSettings,
) error {
	address, requiresLock := settings.GetDestination()
	return database.Conn(ctx, r.db).Exec(`
 INSERT INTO storages_file_destinations (
     storage_id, file_name, endpoint, region, bucket, prefix, is_virtual_hosted_style, requires_lock
 ) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		reference.StorageID, reference.FileName, address.Endpoint, address.Region, address.Bucket, address.Prefix,
		address.IsVirtualHostedStyle, requiresLock,
	).Error
}

func (r *PendingDeletionRepository) recordDeadline(
	ctx context.Context,
	reference StoredFileReference,
	until time.Time,
) error {
	result := database.Conn(ctx, r.db).
		Exec(`UPDATE storages_file_destinations SET protected_until=greatest(protected_until,?) WHERE storage_id=? AND file_name=?`, until, reference.StorageID, reference.FileName)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrReceiptNoLongerValid
	}
	return nil
}

type fileDestination struct {
	providers.FileDestination
	HasRequestedLock bool `gorm:"column:requires_lock"`
}

func (r *PendingDeletionRepository) getDestination(
	ctx context.Context,
	reference StoredFileReference,
) (fileDestination, bool, error) {
	var address fileDestination
	result := database.Conn(ctx, r.db).Raw(`
 SELECT endpoint, region, bucket, prefix, is_virtual_hosted_style, requires_lock
 FROM storages_file_destinations
 WHERE storage_id = ? AND file_name = ?`, reference.StorageID, reference.FileName).Scan(&address)
	return address, result.RowsAffected == 1, result.Error
}

func (r *PendingDeletionRepository) confirmReceipt(ctx context.Context, receipt WriteReceipt) error {
	result := database.Conn(ctx, r.db).Exec(`
 DELETE FROM storages_pending_file_deletions p
 WHERE p.id = ? AND p.generation = ? AND p.storage_id = ? AND p.file_name = ?
   AND (NOT p.requires_destination OR EXISTS (
       SELECT FROM storages_file_destinations f
       WHERE f.storage_id = p.storage_id AND f.file_name = p.file_name AND f.endpoint IS NOT NULL AND f.bucket IS NOT NULL
         AND (NOT f.requires_lock OR f.protected_until IS NOT NULL)
   ))`, receipt.PendingDeletionID, receipt.Generation, receipt.Reference.StorageID, receipt.Reference.FileName)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrReceiptNoLongerValid
	}
	return nil
}

func (r *PendingDeletionRepository) releaseDestination(ctx context.Context, pending PendingDeletion) error {
	return database.Conn(ctx, r.db).
		Exec(`DELETE FROM storages_file_destinations WHERE storage_id=? AND file_name=?`, pending.StorageID, pending.FileName).
		Error
}
