package local

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/testfiles"
)

func TestSaveSubPathFileDirectlyWhenDataFolderIsOnAnotherFilesystem(t *testing.T) {
	t.Parallel()

	_, folders := newTestProvider(t)
	otherFilesystemFolder := getOtherFilesystemFolder(t, folders.TempFolder)
	testfiles.RefuseNewFiles(t, folders.TempFolder)
	require.NoError(t, os.Symlink(otherFilesystemFolder, filepath.Join(folders.DataFolder, "mounted")))
	folders.DataFolder = filepath.Join(folders.DataFolder, "mounted")
	provider := New(Deps{WrapDestination: nil, Repositories: Repositories{settings: nil}, Folders: folders})
	fileAccess := newSubPathFileAccess("team-a", "backup")

	require.NoError(t, provider.SaveFile(t.Context(), fileAccess, strings.NewReader("payload")))

	assert.Equal(t, "payload", readStoredFile(t, provider, fileAccess))
	assert.FileExists(t, filepath.Join(otherFilesystemFolder, "team-a", "backup"))
	assert.NoFileExists(t, filepath.Join(folders.TempFolder, "backup"))
}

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
