package catalog

import (
	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages"
)

// getStoredFiles skips the empty names of a copy no attempt has written yet.
func getStoredFiles(storageID uuid.UUID, status CopyStatus, fileNames ...string) []storages.StoredFileReference {
	references := make([]storages.StoredFileReference, 0, len(fileNames))

	for _, fileName := range fileNames {
		if fileName == "" {
			continue
		}

		references = append(
			references,
			storages.StoredFileReference{
				StorageID:     storageID,
				FileName:      fileName,
				IsUnpublished: status != CopyStatusStored,
			},
		)
	}

	return references
}

type StoredCopy interface {
	GetStoredFiles() []storages.StoredFileReference
}

func GetStoredFilesOfCopies[Copy StoredCopy](copies []Copy) []storages.StoredFileReference {
	references := make([]storages.StoredFileReference, 0, len(copies))

	for _, artifactCopy := range copies {
		references = append(references, artifactCopy.GetStoredFiles()...)
	}

	return references
}
