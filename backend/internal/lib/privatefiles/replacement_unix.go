//go:build !windows

package privatefiles

import (
	"errors"
	"os"
	"path/filepath"
)

func replaceFile(temporary string, spec Replacement) error {
	if err := os.Rename(temporary, spec.Destination); err != nil {
		return err
	}

	directory := filepath.Dir(spec.Destination)
	err := syncDirectory(directory)
	if directory != spec.Directory {
		return errors.Join(err, syncDirectory(spec.Directory))
	}

	return err
}

func syncDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}

	return errors.Join(directory.Sync(), directory.Close())
}
