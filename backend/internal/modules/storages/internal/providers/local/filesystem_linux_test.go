package local

import (
	"os"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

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
