//go:build !windows

package privatefiles

import (
	"os"
	"syscall"
)

func createTempDirectory(root, pattern string) (string, error) { return os.MkdirTemp(root, pattern) }

func EnsureDirectory(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return err
	}

	return os.Chmod(path, 0o700)
}

func Create(path string) (*os.File, error) { return CreateInSharedDirectory(path) }

func CreateInSharedDirectory(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
}

func Read(path string) ([]byte, error) {
	if err := os.Chmod(path, 0o600); err != nil {
		return nil, err
	}

	return os.ReadFile(path)
}

func verifyFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	if info.Mode().Perm()&0o077 != 0 {
		return os.ErrPermission
	}

	return nil
}

func ValidateDirectory(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}

	return verifyOwnerMode(info, os.ModeDir|0o700)
}

func verifyCredential(file *os.File) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}

	return verifyOwnerMode(info, 0o600)
}

func verifyOwnerMode(info os.FileInfo, mode os.FileMode) error {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) != os.Geteuid() || info.Mode() != mode {
		return os.ErrPermission
	}

	return nil
}
