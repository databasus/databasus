package backuping

import (
	"errors"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages"
)

// StorageFailure is the storage error a backup failed with: the archive its storage refused, or
// the parent's manifest that none of the storages holding it returned. The failed-backup
// notification names the storages and passes the error only after redaction.
type StorageFailure struct {
	StorageIDs []uuid.UUID
	Err        error
}

// isStoredFileMissingEverywhere tells a file that no storage holds any more from one whose storages
// failed to open it. Only a file missing everywhere is lost; an unavailable storage may return.
func isStoredFileMissingEverywhere(openErr error) bool {
	if errors.Is(openErr, storages.ErrNoStoredFileReference) {
		return true
	}

	var joinedErrors interface{ Unwrap() []error }
	if !errors.As(openErr, &joinedErrors) {
		return errors.Is(openErr, storages.ErrStoredFileNotFound)
	}

	for _, referenceErr := range joinedErrors.Unwrap() {
		if !errors.Is(referenceErr, storages.ErrStoredFileNotFound) {
			return false
		}
	}

	return true
}
