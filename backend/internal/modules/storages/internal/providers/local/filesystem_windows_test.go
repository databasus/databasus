package local

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func getOtherFilesystemFolder(t *testing.T, tempFolder string) string {
	t.Helper()
	for drive := 'A'; drive <= 'Z'; drive++ {
		root := string(drive) + ":\\"
		if strings.EqualFold(filepath.VolumeName(tempFolder), filepath.VolumeName(root)) {
			continue
		}
		name, err := windows.UTF16PtrFromString(root)
		require.NoError(t, err)
		if windows.GetDriveType(name) != windows.DRIVE_FIXED {
			continue
		}
		dir, err := os.MkdirTemp(root, "databasus-local-storage-")
		if err != nil {
			continue
		}
		t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
		return dir
	}
	t.Skip("no second writable fixed drive")
	return ""
}
