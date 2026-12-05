package local

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"databasus-backend/internal/modules/storages/internal/providers"
)

// storageFolder is the folder a local storage publishes its files in: its sub-path inside the data
// folder, or the data folder itself. Its files are reached through an os.Root of the data folder, so
// a symbolic link can never lead an operation out of it.
type storageFolder struct {
	folders providers.LocalFolders
	subPath string
}

func newStorageFolder(folders providers.LocalFolders, settings providers.Settings) (storageFolder, error) {
	localSettings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return storageFolder{}, err
	}

	return storageFolder{folders: folders, subPath: localSettings.SubPath}, nil
}

func (f storageFolder) getPath() string {
	return filepath.Join(f.folders.DataFolder, f.subPath)
}

func (f storageFolder) getFilePath(fileName string) string {
	return filepath.Join(f.getPath(), fileName)
}

func (f storageFolder) openOrCreate() (*os.Root, error) {
	return f.open(true)
}

// openExisting answers an error that wraps fs.ErrNotExist when the storage folder is missing, and
// creates nothing.
func (f storageFolder) openExisting() (*os.Root, error) {
	return f.open(false)
}

func (f storageFolder) open(isCreateMissing bool) (*os.Root, error) {
	if isCreateMissing {
		if err := os.MkdirAll(f.folders.DataFolder, directoryPermissions); err != nil {
			return nil, fmt.Errorf("failed to ensure the data folder: %w", err)
		}
	}

	dataRoot, err := os.OpenRoot(f.folders.DataFolder)
	if err != nil {
		return nil, fmt.Errorf("open the data folder: %w", err)
	}

	defer func() {
		_ = dataRoot.Close()
	}()

	if f.subPath == "" {
		return dataRoot.OpenRoot(".")
	}

	if isCreateMissing {
		if err = dataRoot.MkdirAll(f.subPath, directoryPermissions); err != nil {
			return nil, f.describeOpenError(err)
		}
	}

	storageRoot, err := dataRoot.OpenRoot(f.subPath)
	if err != nil {
		return nil, f.describeOpenError(err)
	}

	return storageRoot, nil
}

// describeOpenError names an escape through a symbolic link, which os.Root reports without a sentinel
// error, so the user learns why the folder cannot be used.
func (f storageFolder) describeOpenError(err error) error {
	if !errors.Is(err, fs.ErrNotExist) && f.isLinkedOutsideDataFolder() {
		return fmt.Errorf("%w: %s", ErrStorageFolderEscapesDataFolder, f.subPath)
	}

	return fmt.Errorf("open the storage folder %s: %w", f.subPath, err)
}

func (f storageFolder) isLinkedOutsideDataFolder() bool {
	resolvedDataFolder, err := filepath.EvalSymlinks(f.folders.DataFolder)
	if err != nil {
		return false
	}

	resolvedStorageFolder, err := resolveExistingPrefix(f.getPath())
	if err != nil {
		return false
	}

	return !isInsideFolder(resolvedStorageFolder, resolvedDataFolder)
}

// resolveExistingPrefix resolves the symbolic links of the longest existing prefix of path, because
// the folders below an escaping link may not exist yet.
func resolveExistingPrefix(path string) (string, error) {
	resolvedPath, err := filepath.EvalSymlinks(path)
	if err == nil {
		return resolvedPath, nil
	}

	parentPath := filepath.Dir(path)
	if !errors.Is(err, fs.ErrNotExist) || parentPath == path {
		return "", err
	}

	resolvedParent, err := resolveExistingPrefix(parentPath)
	if err != nil {
		return "", err
	}

	return filepath.Join(resolvedParent, filepath.Base(path)), nil
}
