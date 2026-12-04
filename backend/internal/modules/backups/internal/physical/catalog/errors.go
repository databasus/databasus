package catalog

import "errors"

var (
	errBackupSuperseded = errors.New("physical backup is no longer running")
	// ErrIncrementalParentDeleted ends an incremental backup canceled: its chain lost the parent while
	// it ran, so publishing it would leave an incremental without a base.
	ErrIncrementalParentDeleted = errors.New("the parent of the physical incremental backup was deleted")
	// ErrCompletedHandlerFailed rolls back a publication whose completion handler failed. Unlike a
	// stale publication, which a storage change cancels, nothing else ends such a backup.
	ErrCompletedHandlerFailed = errors.New("a completion handler of the physical backup failed")

	errFirstSourceClusterNotCreated = errors.New("the first physical source cluster was not created")
	ErrSourceClusterNotFound        = errors.New("the physical source cluster was not found")
)
