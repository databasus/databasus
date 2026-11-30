package catalog

import "errors"

var (
	errBackupSuperseded = errors.New("physical backup is no longer running")
	// ErrIncrementalParentDeleted ends an incremental backup canceled: its chain lost the parent while
	// it ran, so publishing it would leave an incremental without a base.
	ErrIncrementalParentDeleted = errors.New("the parent of the physical incremental backup was deleted")
)
