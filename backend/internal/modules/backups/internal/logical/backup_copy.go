package logical

import (
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages"
)

// COPYING is a running attempt; the API reports it as PENDING or FAILING, see GetReportedStatus.
type CopyStatus string

const (
	CopyStatusPending CopyStatus = "PENDING"
	CopyStatusCopying CopyStatus = "COPYING"
	CopyStatusStored  CopyStatus = "STORED"
)

type ReportedCopyStatus string

const (
	ReportedCopyStatusPending ReportedCopyStatus = "PENDING"
	ReportedCopyStatusStored  ReportedCopyStatus = "STORED"
	ReportedCopyStatusFailing ReportedCopyStatus = "FAILING"
)

// The first copy, the one the dump is written to, is created with the backup; the others are copied from a stored copy after the backup completes.
type BackupCopy struct {
	ID        uuid.UUID `gorm:"column:id"`
	BackupID  uuid.UUID `gorm:"column:backup_id"`
	StorageID uuid.UUID `gorm:"column:storage_id"`
	// A copy publishes only while its selection exists, so a storage removed from the list never gets a stored copy.
	ConfigStorageID uuid.UUID `gorm:"column:config_storage_id"`
	// FileName is unique per attempt, so a retry never addresses a file a pending deletion owns.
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

// GetReportedStatus keeps a copy FAILING through its retries, so its state does not flip on every
// attempt, until an attempt stores it.
func (c BackupCopy) GetReportedStatus() ReportedCopyStatus {
	switch {
	case c.Status == CopyStatusStored:
		return ReportedCopyStatusStored
	case c.LastFailedAt != nil:
		return ReportedCopyStatusFailing
	default:
		return ReportedCopyStatusPending
	}
}

func (c BackupCopy) getStoredFile() storages.StoredFileReference {
	return storages.StoredFileReference{
		StorageID:     c.StorageID,
		FileName:      c.FileName,
		IsUnpublished: c.Status != CopyStatusStored,
	}
}

func getStoredFilesOfCopies(copies []BackupCopy) []storages.StoredFileReference {
	storedFiles := make([]storages.StoredFileReference, 0, len(copies))
	for _, backupCopy := range copies {
		storedFiles = append(storedFiles, backupCopy.getStoredFile())
	}

	return storedFiles
}
