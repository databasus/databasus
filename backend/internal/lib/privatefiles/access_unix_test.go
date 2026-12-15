//go:build !windows

package privatefiles

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrivateFileAccess(t *testing.T) {
	t.Parallel()
	t.Run("refuses credentials before writing to an exposed file", func(t *testing.T) {
		t.Parallel()
		dir, err := NewTempDirectory(t.TempDir(), "credentials")
		require.NoError(t, err)
		file, err := Create(filepath.Join(dir, "empty"))
		require.NoError(t, err)
		require.NoError(t, file.Chmod(0o644))
		require.ErrorIs(t, writeVerified(file, []byte("secret")), os.ErrPermission)
		info, err := file.Stat()
		require.NoError(t, err)
		require.Zero(t, info.Size())
		require.NoError(t, file.Close())
		require.Error(t, writeVerified(file, []byte("secret")))
		require.NoError(t, os.Chmod(dir, 0o755))
		path := filepath.Join(dir, "refused")
		require.ErrorIs(t, WriteCredential(path, []byte("secret")), os.ErrPermission)
		require.NoFileExists(t, path)
		require.NoError(t, EnsureDirectory(dir))
		require.NoError(t, WriteCredential(path, []byte("secret")))
		if os.Geteuid() != 0 {
			root, err := os.Stat("/")
			require.NoError(t, err)
			require.ErrorIs(t, verifyOwnerMode(root, root.Mode()), os.ErrPermission)
		}
	})
	t.Run("restricts the directory and key when staging is reused", func(t *testing.T) {
		t.Parallel()
		directory := filepath.Join(t.TempDir(), "operation")
		path := filepath.Join(directory, "key")
		for range 2 {
			require.NoError(t, EnsureDirectory(directory))
			info, err := os.Stat(directory)
			require.NoError(t, err)
			require.Equal(t, os.FileMode(0o700), info.Mode().Perm())
			require.NoError(t, Write(path, []byte("private")))
			require.NoError(t, verifyFile(path))
			require.NoError(t, os.Chmod(path, 0o644))
			content, err := Read(path)
			require.NoError(t, err)
			require.Equal(t, "private", string(content))
			require.NoError(t, verifyFile(path))
			require.NoError(t, os.Chmod(directory, 0o755))
		}
	})
}

func blockRename(t *testing.T, destination string) {
	t.Helper()
	// Keep the file writable so an unsafe copy fallback would succeed.
	directory := filepath.Dir(destination)
	require.NoError(t, os.Chmod(directory, 0o500))
	t.Cleanup(func() { require.NoError(t, os.Chmod(directory, 0o700)) })
}
