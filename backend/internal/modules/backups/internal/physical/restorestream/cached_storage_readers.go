package restorestream

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages"
)

// cachedStorageReaders locates each storage once per stream, because a restore set reads thousands of
// WAL segments from the same few storages.
type cachedStorageReaders struct {
	storages storages.StorageReaders
	readers  map[uuid.UUID]storages.StorageReader
}

func newCachedStorageReaders(storageReaders storages.StorageReaders) *cachedStorageReaders {
	return &cachedStorageReaders{storages: storageReaders, readers: make(map[uuid.UUID]storages.StorageReader)}
}

func (r *cachedStorageReaders) GetStorageReader(
	ctx context.Context,
	storageID uuid.UUID,
) (storages.StorageReader, error) {
	if cachedReader, isCached := r.readers[storageID]; isCached {
		return cachedReader, nil
	}

	storageReader, err := r.storages.GetStorageReader(ctx, storageID)
	if err != nil {
		return nil, err
	}

	r.readers[storageID] = storageReader

	return storageReader, nil
}
