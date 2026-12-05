package local

import "errors"

var (
	ErrProbeSaveFailed   = errors.New("save a file through local storage")
	ErrProbeDeleteFailed = errors.New("delete a file through local storage")
	// ErrStorageFolderEscapesDataFolder is a storage folder that a symbolic link leads out of the data
	// folder.
	ErrStorageFolderEscapesDataFolder = errors.New("the storage folder path escapes the data folder")
)
