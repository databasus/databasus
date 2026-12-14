package testfiles

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func RefuseNewFiles(t *testing.T, directory string) {
	t.Helper()
	restrictAccess(t, directory, 0o500)
}

func RefuseRead(t *testing.T, path string) func() {
	t.Helper()
	return restrictAccess(t, path, 0)
}

func RefuseRemoval(t *testing.T, file string) func() {
	t.Helper()
	return restrictAccess(t, filepath.Dir(file), 0o500)
}

func restrictAccess(t *testing.T, path string, mode os.FileMode) func() {
	t.Helper()
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.NoError(t, os.Chmod(path, mode))
	restore := sync.OnceFunc(func() { require.NoError(t, os.Chmod(path, info.Mode().Perm())) })
	t.Cleanup(restore)
	return restore
}

func GetRemovalError() error { return os.ErrPermission }
