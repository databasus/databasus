package catalog

import (
	"context"

	"github.com/google/uuid"
)

// BackupCompleted is published inside the transaction that publishes a FULL or INCREMENTAL backup.
type BackupCompleted struct {
	BackupID   uuid.UUID
	DatabaseID uuid.UUID
	Kind       BackupKind
}

// BackupCompletedHandler runs in the publishing transaction. An error rolls the publication back,
// so the backup does not complete without what the handler records for it.
type BackupCompletedHandler func(ctx context.Context, event BackupCompleted) error
