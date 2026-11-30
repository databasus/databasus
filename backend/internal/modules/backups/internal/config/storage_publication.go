package config

import (
	"context"

	"github.com/google/uuid"
)

// StoragePublication names the selection in the storage list that an attempt writes under and the
// history generation it started in. A reorder keeps every selection, so the attempt still publishes.
type StoragePublication struct {
	DatabaseID      uuid.UUID
	ConfigStorageID uuid.UUID
	Generation      int64
}

type PublicationFence struct {
	Configs     *Service
	Publication StoragePublication
}

func (f PublicationFence) Validate(ctx context.Context) error {
	return f.Configs.CheckStoragePublication(ctx, f.Publication)
}
