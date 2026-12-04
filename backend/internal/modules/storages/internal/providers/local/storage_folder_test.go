package local

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/storages/internal/providers"
)

func TestSubPathFiles(t *testing.T) {
	t.Parallel()

	t.Run(
		"publishes, reads and deletes the file in the sub-path folder and creates it when missing",
		func(t *testing.T) {
			t.Parallel()
			provider, folders := newTestProvider(t)
			fileAccess := newSubPathFileAccess("nfs/team-a", "backup")

			require.NoError(t, provider.SaveFile(t.Context(), fileAccess, strings.NewReader("payload")))

			assert.FileExists(t, filepath.Join(folders.DataFolder, "nfs", "team-a", "backup"))
			assert.NoFileExists(t, filepath.Join(folders.DataFolder, "backup"))
			assert.Equal(t, "payload", readStoredFile(t, provider, fileAccess))

			require.NoError(t, provider.DeleteFile(t.Context(), fileAccess))
			assert.NoFileExists(t, filepath.Join(folders.DataFolder, "nfs", "team-a", "backup"))
		},
	)

	t.Run(
		"returns file-not-found for a storage without a sub-path when the file is under a sub-path",
		func(t *testing.T) {
			t.Parallel()
			provider, _ := newTestProvider(t)
			require.NoError(t, provider.SaveFile(
				t.Context(), newSubPathFileAccess("team-a", "backup"), strings.NewReader("payload"),
			))

			_, err := provider.OpenFile(t.Context(), newSubPathFileAccess("", "backup"))

			require.ErrorIs(t, err, providers.ErrFileNotFound)
		},
	)

	t.Run("returns file-not-found and creates no folder when the sub-path folder is missing", func(t *testing.T) {
		t.Parallel()
		provider, folders := newTestProvider(t)

		_, err := provider.OpenFile(t.Context(), newSubPathFileAccess("team-a", "backup"))

		require.ErrorIs(t, err, providers.ErrFileNotFound)
		assert.NoDirExists(t, filepath.Join(folders.DataFolder, "team-a"))
	})

	t.Run("removes the staging file and creates no folder when the sub-path folder is missing", func(t *testing.T) {
		t.Parallel()
		provider, folders := newTestProvider(t)
		stagingPath := filepath.Join(folders.TempFolder, "backup")
		require.NoError(t, os.WriteFile(stagingPath, []byte("partial"), 0o600))

		err := provider.DeleteFile(t.Context(), newSubPathFileAccess("team-a", "backup"))

		require.NoError(t, err)
		assert.NoFileExists(t, stagingPath)
		assert.NoDirExists(t, filepath.Join(folders.DataFolder, "team-a"))
	})

	t.Run(
		"publishes a sub-path file through the copy when the data folder is on another filesystem",
		func(t *testing.T) {
			t.Parallel()
			_, folders := newTestProvider(t)
			otherFilesystemFolder := getOtherFilesystemFolder(t, folders.TempFolder)
			require.NoError(t, os.Symlink(otherFilesystemFolder, filepath.Join(folders.DataFolder, "mounted")))
			folders.DataFolder = filepath.Join(folders.DataFolder, "mounted")
			provider := New(Deps{Repositories: Repositories{settings: nil}, Folders: folders})
			fileAccess := newSubPathFileAccess("team-a", "backup")

			require.NoError(t, provider.SaveFile(t.Context(), fileAccess, strings.NewReader("payload")))

			assert.Equal(t, "payload", readStoredFile(t, provider, fileAccess))
			assert.FileExists(t, filepath.Join(otherFilesystemFolder, "team-a", "backup"))
			assert.NoFileExists(t, filepath.Join(folders.TempFolder, "backup"))
		},
	)
}

func TestStorageFolderLinkedOutsideDataFolder(t *testing.T) {
	t.Parallel()

	t.Run("refuses the save and writes nothing at the link's target", func(t *testing.T) {
		t.Parallel()
		provider, targetFolder := newProviderWithEscapingSubPath(t)

		err := provider.SaveFile(t.Context(), newSubPathFileAccess("escape", "backup"), strings.NewReader("payload"))

		require.ErrorIs(t, err, ErrStorageFolderEscapesDataFolder)
		assert.Empty(t, readFolder(t, targetFolder))
	})

	t.Run("refuses the read of a file at the link's target", func(t *testing.T) {
		t.Parallel()
		provider, targetFolder := newProviderWithEscapingSubPath(t)
		require.NoError(t, os.WriteFile(filepath.Join(targetFolder, "backup"), []byte("outside"), 0o600))

		_, err := provider.OpenFile(t.Context(), newSubPathFileAccess("escape", "backup"))

		require.ErrorIs(t, err, ErrStorageFolderEscapesDataFolder)
	})

	t.Run("refuses the deletion and keeps the file at the link's target", func(t *testing.T) {
		t.Parallel()
		provider, targetFolder := newProviderWithEscapingSubPath(t)
		targetFile := filepath.Join(targetFolder, "backup")
		require.NoError(t, os.WriteFile(targetFile, []byte("outside"), 0o600))

		err := provider.DeleteFile(t.Context(), newSubPathFileAccess("escape", "backup"))

		require.ErrorIs(t, err, ErrStorageFolderEscapesDataFolder)
		assert.FileExists(t, targetFile)
	})

	t.Run("refuses a save to a folder below the link", func(t *testing.T) {
		t.Parallel()
		provider, targetFolder := newProviderWithEscapingSubPath(t)

		err := provider.SaveFile(
			t.Context(), newSubPathFileAccess("escape/team-a", "backup"), strings.NewReader("payload"),
		)

		require.ErrorIs(t, err, ErrStorageFolderEscapesDataFolder)
		assert.Empty(t, readFolder(t, targetFolder))
	})

	t.Run("fails the connection test and writes nothing at the link's target", func(t *testing.T) {
		t.Parallel()
		provider, targetFolder := newProviderWithEscapingSubPath(t)

		err := provider.TestConnection(t.Context(), providers.Location{
			StorageID: uuid.New(), Settings: Settings{SubPath: "escape"},
		})

		require.ErrorIs(t, err, ErrStorageFolderEscapesDataFolder)
		assert.Empty(t, readFolder(t, targetFolder))
	})
}

func TestSubPathConnection(t *testing.T) {
	t.Parallel()

	t.Run("creates the missing sub-path folder and leaves it empty", func(t *testing.T) {
		t.Parallel()
		provider, folders := newTestProvider(t)

		err := provider.TestConnection(t.Context(), providers.Location{
			StorageID: uuid.New(), Settings: Settings{SubPath: "nfs/team-a"},
		})

		require.NoError(t, err)
		assert.Empty(t, readFolder(t, filepath.Join(folders.DataFolder, "nfs", "team-a")))
		assert.Empty(t, readFolder(t, folders.TempFolder))
	})

	t.Run("fails when the storage folder is read-only", func(t *testing.T) {
		t.Parallel()

		if os.Geteuid() == 0 {
			t.Skip("root ignores directory permissions")
		}

		provider, folders := newTestProvider(t)
		storageFolder := filepath.Join(folders.DataFolder, "read-only")
		require.NoError(t, os.Mkdir(storageFolder, 0o500))

		t.Cleanup(func() {
			_ = os.Chmod(storageFolder, 0o755)
		})

		err := provider.TestConnection(t.Context(), providers.Location{
			StorageID: uuid.New(), Settings: Settings{SubPath: "read-only"},
		})

		require.ErrorIs(t, err, os.ErrPermission)
		assert.ErrorContains(t, err, "storage folder")
	})
}

func newSubPathFileAccess(subPath, fileName string) providers.FileAccess {
	return providers.FileAccess{
		StorageID: uuid.New(), Settings: Settings{SubPath: subPath},
		FileName: fileName,
		Logger:   slog.New(slog.DiscardHandler),
	}
}

func newProviderWithEscapingSubPath(t *testing.T) (*Provider, string) {
	t.Helper()

	provider, folders := newTestProvider(t)
	targetFolder := t.TempDir()
	require.NoError(t, os.Symlink(targetFolder, filepath.Join(folders.DataFolder, "escape")))

	return provider, targetFolder
}

func readStoredFile(t *testing.T, provider *Provider, fileAccess providers.FileAccess) string {
	t.Helper()

	openedFile, err := provider.OpenFile(t.Context(), fileAccess)
	require.NoError(t, err)

	defer func() { _ = openedFile.Close() }()

	storedContent, err := io.ReadAll(openedFile)
	require.NoError(t, err)

	return string(storedContent)
}

// getOtherFilesystemFolder returns a folder in /dev/shm, a tmpfs, when the temp folder lives on another
// device, so publishing has to copy instead of rename.
func getOtherFilesystemFolder(t *testing.T, tempFolder string) string {
	t.Helper()

	//nolint:usetesting // t.TempDir lives on the temp folder's own filesystem, which this folder must not share.
	otherFolder, err := os.MkdirTemp("/dev/shm", "databasus-local-storage-")
	if err != nil {
		t.Skipf("no tmpfs at /dev/shm: %v", err)
	}

	t.Cleanup(func() { _ = os.RemoveAll(otherFolder) })

	if getDeviceID(t, otherFolder) == getDeviceID(t, tempFolder) {
		t.Skip("/dev/shm and the temp folder share a filesystem")
	}

	return otherFolder
}

func getDeviceID(t *testing.T, path string) uint64 {
	t.Helper()

	fileInfo, err := os.Stat(path)
	require.NoError(t, err)

	fileStat, isStat := fileInfo.Sys().(*syscall.Stat_t)
	require.True(t, isStat)

	return fileStat.Dev
}
