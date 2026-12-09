package backuping

import (
	"errors"

	"github.com/google/uuid"
)

var (
	errBackupRowSuperseded = errors.New("physical backup row is no longer in progress")
	errDatabaseNotFound    = errors.New("database not found")
	errStorageNotFound     = errors.New("storage not found")

	errStorageAcceptedNoData = errors.New("storage accepted no data")

	errParentBackupMissing     = errors.New("parent backup missing or has no stop_lsn")
	errParentManifestNotStored = errors.New("parent backup has no stored copy with a manifest")

	errBackupSlotLost = errors.New(
		"the source removed WAL this backup needed, because max_slot_wal_keep_size is smaller than " +
			"the WAL written while the backup ran; set max_slot_wal_keep_size above the WAL the source " +
			"writes during one full backup",
	)
)

type parentManifestOpenError struct {
	Err error
}

func (e *parentManifestOpenError) Error() string {
	return e.Err.Error()
}

func (e *parentManifestOpenError) Unwrap() error {
	return e.Err
}

// parentManifestStreamError is a parent manifest whose storage broke off the stream after it opened.
type parentManifestStreamError struct {
	StorageID uuid.UUID
	Err       error
}

func (e *parentManifestStreamError) Error() string {
	return e.Err.Error()
}

func (e *parentManifestStreamError) Unwrap() error {
	return e.Err
}

// parentManifestUnreadableError is a parent manifest that the storage returned whole but that does not
// decrypt, so no copy of it can serve the chain.
type parentManifestUnreadableError struct {
	Err error
}

func (e *parentManifestUnreadableError) Error() string {
	return e.Err.Error()
}

func (e *parentManifestUnreadableError) Unwrap() error {
	return e.Err
}
