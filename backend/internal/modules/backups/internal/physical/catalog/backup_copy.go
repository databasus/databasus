package catalog

import (
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages"
)

// BackupCopy is the archive and the manifest of a FULL or INCR in one storage. Every copy holds the
// same bytes, so it decrypts with the key material of its backup's row.
type BackupCopy struct {
	ID        uuid.UUID `gorm:"column:id"`
	BackupID  uuid.UUID `gorm:"column:backup_id"`
	StorageID uuid.UUID `gorm:"column:storage_id"`
	// A copy publishes only while its selection exists, so a storage removed from the list never gets a
	// stored copy.
	ConfigStorageID uuid.UUID `gorm:"column:config_storage_id"`
	// The names are unique per attempt, so a retry never addresses a file a pending deletion owns. They
	// stay empty until an attempt starts writing.
	FileName         string     `gorm:"column:file_name"`
	ManifestFileName string     `gorm:"column:manifest_file_name"`
	Status           CopyStatus `gorm:"column:status"`
	AttemptCount     int        `gorm:"column:attempt_count"`
	NextAttemptAt    time.Time  `gorm:"column:next_attempt_at"`
	LastFailedAt     *time.Time `gorm:"column:last_failed_at"`
	// Kept for the log only.
	LastError *string    `gorm:"column:last_error"`
	StoredAt  *time.Time `gorm:"column:stored_at"`
	CreatedAt time.Time  `gorm:"column:created_at"`
}

func (BackupCopy) TableName() string {
	return "backups_physical_copies"
}

func (c BackupCopy) GetStoredFiles() []storages.StoredFileReference {
	return getStoredFiles(c.StorageID, c.Status, c.FileName, c.ManifestFileName)
}

// GetArchiveFiles lists the archive of each copy, in the order of the copies, for a reader that falls
// back to the next copy.
func GetArchiveFiles(copies []BackupCopy) []storages.StoredFileReference {
	references := make([]storages.StoredFileReference, 0, len(copies))

	for _, backupCopy := range copies {
		references = append(references, getStoredFiles(backupCopy.StorageID, backupCopy.Status, backupCopy.FileName)...)
	}

	return references
}

// GetManifestFiles lists the manifest of each copy, in the order of the copies, for a reader that
// falls back to the next copy.
func GetManifestFiles(copies []BackupCopy) []storages.StoredFileReference {
	references := make([]storages.StoredFileReference, 0, len(copies))

	for _, backupCopy := range copies {
		references = append(
			references,
			getStoredFiles(backupCopy.StorageID, backupCopy.Status, backupCopy.ManifestFileName)...,
		)
	}

	return references
}

func (c BackupCopy) GetID() uuid.UUID {
	return c.ID
}

func (c BackupCopy) IsCopying() bool {
	return c.Status == CopyStatusCopying
}
