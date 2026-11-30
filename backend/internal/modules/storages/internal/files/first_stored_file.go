package files

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/google/uuid"
)

// StorageReaders opens the storages whose files a caller reads. The file store implements it, and a
// caller that reads many files may put a cache of its own in front of it.
type StorageReaders interface {
	GetStorageReader(ctx context.Context, storageID uuid.UUID) (StorageReader, error)
}

// OpenFirstStoredFile opens the first of the references, in their order, whose storage and file both
// open. A storage that does not open and a file it no longer holds lead to the next reference. The
// caller does not switch to another reference once it has read from the opened file, because the
// bytes already read would reach their target twice.
func OpenFirstStoredFile(
	ctx context.Context,
	readers StorageReaders,
	references []StoredFileReference,
) (io.ReadCloser, error) {
	if len(references) == 0 {
		return nil, ErrNoStoredFileReference
	}

	openErrors := make([]error, 0, len(references))

	for _, reference := range references {
		storageReader, err := readers.GetStorageReader(ctx, reference.StorageID)
		if err != nil {
			openErrors = append(openErrors,
				fmt.Errorf("open the storage %s of %s: %w", reference.StorageID, reference.FileName, err))

			continue
		}

		openedFile, err := storageReader.OpenFile(ctx, reference.FileName)
		if err != nil {
			openErrors = append(openErrors,
				fmt.Errorf("open %s in the storage %s: %w", reference.FileName, reference.StorageID, err))

			continue
		}

		return openedFile, nil
	}

	return nil, fmt.Errorf("open a stored file: %w", errors.Join(openErrors...))
}
