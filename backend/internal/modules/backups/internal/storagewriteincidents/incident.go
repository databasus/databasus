package storagewriteincidents

import (
	"time"

	"github.com/google/uuid"
)

// Incident is a storage of a database's list that has refused the database's writes since
// FirstFailedAt, together with the selection it belongs to.
type Incident struct {
	ConfigStorageID uuid.UUID
	DatabaseID      uuid.UUID
	StorageID       uuid.UUID
	FirstFailedAt   time.Time
	FailedWrites    []WriteKind
	IsNotified      bool
	// IsNotifying says whether the config notifies on BACKUP_FAILED, the trigger incidents go under.
	IsNotifying bool
}
