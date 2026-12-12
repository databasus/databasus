package catalog

import (
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages"
)

// WalSegmentCopy is one WAL segment in one storage. Every copy holds the same bytes, so it decrypts
// with the key material of its segment's row.
type WalSegmentCopy struct {
	ID           uuid.UUID `gorm:"column:id"`
	WalSegmentID uuid.UUID `gorm:"column:wal_segment_id"`
	StorageID    uuid.UUID `gorm:"column:storage_id"`
	// A copy publishes only while its selection exists, so a storage removed from the list never gets a
	// stored copy.
	ConfigStorageID uuid.UUID `gorm:"column:config_storage_id"`
	// FileName is unique per attempt and stays empty until an attempt starts writing.
	FileName      string     `gorm:"column:file_name"`
	Status        CopyStatus `gorm:"column:status"`
	AttemptCount  int        `gorm:"column:attempt_count"`
	NextAttemptAt time.Time  `gorm:"column:next_attempt_at"`
	LastFailedAt  *time.Time `gorm:"column:last_failed_at"`
	// Kept for the log only.
	LastError *string    `gorm:"column:last_error"`
	StoredAt  *time.Time `gorm:"column:stored_at"`
	CreatedAt time.Time  `gorm:"column:created_at"`
}

func (WalSegmentCopy) TableName() string {
	return "backups_physical_wal_segment_copies"
}

func (c WalSegmentCopy) GetStoredFiles() []storages.StoredFileReference {
	return getStoredFiles(c.StorageID, c.Status, c.FileName)
}

func (c WalSegmentCopy) GetID() uuid.UUID {
	return c.ID
}

func (c WalSegmentCopy) IsCopying() bool {
	return c.Status == CopyStatusCopying
}
