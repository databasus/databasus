package pipeline

import (
	"context"
	"errors"
	"fmt"
	"io"
)

// A failure after the stream starts is not retried from another copy, because the bytes
// already read would reach the target twice.
func (p *Pipeline) openStoredFile(ctx context.Context, backup StoredBackup) (io.ReadCloser, error) {
	if len(backup.Files) == 0 {
		return nil, errNoStoredCopy
	}

	var openErrors []error

	for _, storedFile := range backup.Files {
		storageReader, err := p.storages.GetStorageReader(ctx, storedFile.StorageID)
		if err != nil {
			openErrors = append(openErrors, fmt.Errorf("open the storage %s: %w", storedFile.StorageID, err))

			continue
		}

		backupFile, err := storageReader.OpenFile(ctx, storedFile.FileName)
		if err != nil {
			openErrors = append(
				openErrors,
				fmt.Errorf("open the file in the storage %s: %w", storedFile.StorageID, err),
			)

			continue
		}

		return backupFile, nil
	}

	return nil, fmt.Errorf("open the backup file: %w", errors.Join(openErrors...))
}
