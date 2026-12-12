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
