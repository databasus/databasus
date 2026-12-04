// Package logical starts, runs, lists, cancels, keeps and deletes the logical backups of databases,
// and serves their files to the restores, the downloads and the verification runs.
package logical

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	files_utils "databasus-backend/internal/lib/filename"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/pipeline"
	"databasus-backend/internal/modules/storages"
)

type Status string

const (
	StatusInProgress Status = "IN_PROGRESS"
	StatusCompleted  Status = "COMPLETED"
	StatusFailed     Status = "FAILED"
	StatusCanceled   Status = "CANCELED"
)

// VerificationStatus is the outcome of the backup's last restore verification.
type VerificationStatus string

const (
	VerificationStatusNotVerified        VerificationStatus = "NOT_VERIFIED"
	VerificationStatusVerifiedSuccessful VerificationStatus = "VERIFIED_SUCCESSFUL"
	VerificationStatusVerificationFailed VerificationStatus = "VERIFICATION_FAILED"
)

type LogicalBackup struct {
	ID         uuid.UUID
	DatabaseID uuid.UUID
	// The order of the config's current list, then the others. A running backup has only its primary
	// copy.
	Copies      []BackupCopy `gorm:"-"`
	Status      Status
	FailMessage *string
	// The sizes are megabytes of the stored file and of the database before the dump.
	BackupSizeMb      float64
	BackupRawDbSizeMb float64
	// BackupLargestIndexSizesMb holds the sizes of the largest dumped indexes in megabytes, largest
	// first. It is nil when they were not recorded and empty when the dumped tables have no index.
	BackupLargestIndexSizesMb pq.Float64Array `gorm:"type:double precision[]"`
	BackupDurationMs          int64
	Encryption                config.Encryption
	EncryptionSalt            *string
	EncryptionIV              *string
	// TimescaledbVersion is the source's TimescaleDB version at backup time, empty without the
	// extension. A non-empty one makes the restore run the TimescaleDB procedure.
	TimescaledbVersion string
	// DatabaseVersion is the version of the server the dump was taken from, whose client wrote it.
	// The restore guard and verification compare with it. It is empty for SQLite, which has no
	// server version.
	DatabaseVersion           string
	RestoreVerificationStatus VerificationStatus
	CreatedAt                 time.Time
}

// An encrypted backup without its salt and IV would be read as unencrypted and fail to decrypt, so it
// is an error.
func (b LogicalBackup) GetStoredBackup() (pipeline.StoredBackup, error) {
	storedBackup := pipeline.StoredBackup{
		BackupID:         b.ID,
		Files:            b.getStoredCopyFiles(),
		EncryptionHeader: nil,
	}

	if b.Encryption != config.EncryptionEncrypted {
		return storedBackup, nil
	}

	if b.EncryptionSalt == nil || b.EncryptionIV == nil {
		return pipeline.StoredBackup{}, errEncryptionMetadataMissing
	}

	storedBackup.EncryptionHeader = &pipeline.EncryptionHeader{Salt: *b.EncryptionSalt, Nonce: *b.EncryptionIV}

	return storedBackup, nil
}

func (b LogicalBackup) getStoredCopyFiles() []storages.StoredFileReference {
	storedFiles := make([]storages.StoredFileReference, 0, len(b.Copies))
	for _, backupCopy := range b.Copies {
		if backupCopy.Status == CopyStatusStored {
			storedFiles = append(storedFiles, backupCopy.getStoredFile())
		}
	}

	return storedFiles
}

func (b LogicalBackup) getPrimaryCopy() (BackupCopy, bool) {
	if len(b.Copies) == 0 {
		return BackupCopy{}, false
	}

	return b.Copies[0], true
}

// newFileName names the stored file of one backup attempt. The ID makes it unique per attempt.
func newFileName(databaseName string, backupID uuid.UUID, startedAt time.Time) string {
	return fmt.Sprintf("%s-%s-%s",
		files_utils.SanitizeFilename(databaseName), startedAt.UTC().Format("20060102-150405"), backupID)
}
