package app

import (
	"context"

	"databasus-backend/internal/modules/storages"
)

const storagePermissionsDocumentationURL = "https://databasus.com/advanced-config/#docker-storage-permissions"

// Container startup runs this before the internal database exists.
func ProbeStorage(ctx context.Context, environment *Environment) error {
	err := storages.ProbeLocalStorage(ctx, storages.LocalFolders{
		TempFolder:      environment.Config.TempFolder,
		DataFolder:      environment.Config.DataFolder,
		ReservedFolders: []string{environment.Config.WalQueueFolder},
	})
	if err != nil {
		return &StorageProbeError{
			TempFolder: environment.Config.TempFolder,
			DataFolder: environment.Config.DataFolder,
			Err:        err,
		}
	}

	return nil
}
