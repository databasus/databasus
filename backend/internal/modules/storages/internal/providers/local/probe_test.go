package local

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/storages/internal/providers"
)

type refusedProbe struct{ *os.File }

func (p refusedProbe) Write(content []byte) (int, error) {
	n, err := p.File.Write(content[:1])
	if err != nil {
		return n, err
	}
	return n, syscall.ENOSPC
}

func TestProbe(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"temporary", "backup", "connection"} {
		for _, refuseRemoval := range []bool{false, true} {
			name := "cleans up a partial " + mode + " probe after a write failure"
			if refuseRemoval {
				name = "reports both errors when the " + mode + " probe cannot be removed"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				provider, folders := newTestProvider(t)
				folder := folders.DataFolder
				if mode == "temporary" {
					folder = folders.TempFolder
				}
				neighbor := filepath.Join(folder, ".databasus-storage-test-existing")
				require.NoError(t, os.WriteFile(neighbor, nil, 0o600))
				provider.wrapDestination = func(file *os.File) Destination {
					if filepath.Dir(filepath.Clean(file.Name())) != folder {
						return file
					}
					if refuseRemoval {
						require.NoError(t, os.Chmod(folder, 0o500))
						t.Cleanup(func() { _ = os.Chmod(folder, 0o700) })
					}
					return refusedProbe{file}
				}
				var err error
				if mode == "connection" {
					err = provider.TestConnection(t.Context(), providers.Location{Settings: Settings{}})
				} else {
					err = provider.probeStorage(t.Context())
				}
				require.ErrorIs(t, err, syscall.ENOSPC)
				assert.FileExists(t, neighbor)
				if refuseRemoval {
					require.ErrorIs(t, err, ErrProbeDeleteFailed)
					require.ErrorIs(t, err, os.ErrPermission)
					assert.Len(t, readFolder(t, folder), 2)
				} else {
					assert.Len(t, readFolder(t, folder), 1)
				}
			})
		}
	}
	t.Run("leaves both folders empty when they are writable", func(t *testing.T) {
		t.Parallel()
		folders := providers.LocalFolders{TempFolder: t.TempDir(), DataFolder: t.TempDir()}

		err := Probe(t.Context(), folders)

		require.NoError(t, err)
		assert.Empty(t, readFolder(t, folders.TempFolder))
		assert.Empty(t, readFolder(t, folders.DataFolder))
	})

	t.Run("cleans up the temporary probe when the data folder cannot be created", func(t *testing.T) {
		t.Parallel()
		folders := providers.LocalFolders{
			TempFolder: t.TempDir(),
			DataFolder: filepath.Join(t.TempDir(), "missing", "data"),
		}
		require.NoError(t, os.WriteFile(filepath.Dir(folders.DataFolder), []byte("a file"), 0o600))

		err := Probe(t.Context(), folders)

		require.ErrorIs(t, err, ErrProbeSaveFailed)
		assert.Empty(t, readFolder(t, folders.TempFolder))
	})
}

func readFolder(t *testing.T, folder string) []os.DirEntry {
	t.Helper()

	entries, err := os.ReadDir(folder)
	require.NoError(t, err)

	return entries
}
