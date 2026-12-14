package privatefiles

import (
	"errors"
	"os"
	"path/filepath"
)

// Both the data directory and its temporary child must stay inside the selected profile.
func ValidateTempDirectory(root string) error {
	if root == "" {
		return nil
	}

	for _, path := range []string{filepath.Dir(root), root} {
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			operation := "validate temporary directory"
			if path != root {
				operation = "validate Desktop data directory"
			}
			return &os.PathError{Op: operation, Path: path, Err: os.ErrPermission}
		}
	}
	return nil
}

func NewTempDirectory(root, pattern string) (string, error) {
	if err := ValidateTempDirectory(root); err != nil {
		return "", err
	}

	dir, err := createTempDirectory(root, pattern)
	if err != nil {
		return "", err
	}

	if err = EnsureDirectory(dir); err == nil {
		err = ValidateDirectory(dir)
	}

	if err != nil {
		_ = os.RemoveAll(dir)
		return "", err
	}

	return dir, nil
}

func ValidateFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	return errors.Join(verifyCredential(file), file.Close())
}

func WriteCredential(path string, content []byte) error {
	if err := ValidateDirectory(filepath.Dir(path)); err != nil {
		return err
	}

	file, err := Create(path)
	if err != nil {
		return err
	}
	err = writeVerified(file, content)
	closeErr := file.Close()
	if err != nil {
		return err
	}

	return closeErr
}

func writeVerified(file *os.File, content []byte) error {
	if err := verifyCredential(file); err != nil {
		return err
	}
	_, err := file.Write(content)
	return err
}
