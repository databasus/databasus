package testfiles

import (
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func RefuseNewFiles(t *testing.T, directory string) {
	t.Helper()
	restrictAccess(t, directory, "D:P(D;;0x6;;;WD)(A;;FA;;;OW)")
}

func RefuseRead(t *testing.T, path string) func() {
	t.Helper()
	return restrictAccess(t, path, "D:P(D;;0x1;;;WD)(A;;FA;;;OW)")
}

func restrictAccess(t *testing.T, path, descriptor string) func() {
	t.Helper()
	previous, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	require.NoError(t, err)
	original, _, err := previous.DACL()
	require.NoError(t, err)
	restricted, err := windows.SecurityDescriptorFromString(descriptor)
	require.NoError(t, err)
	acl, _, err := restricted.DACL()
	require.NoError(t, err)
	set := func(value *windows.ACL) {
		require.NoError(
			t,
			windows.SetNamedSecurityInfo(
				path,
				windows.SE_FILE_OBJECT,
				windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
				nil,
				nil,
				value,
				nil,
			),
		)
	}
	set(acl)
	restore := sync.OnceFunc(func() { set(original) })
	t.Cleanup(restore)
	return restore
}

func GetRemovalError() error { return windows.ERROR_SHARING_VIOLATION }

func RefuseRemoval(t *testing.T, file string) func() {
	t.Helper()
	// Go opens files with read and write sharing but denies delete sharing on Windows.
	reader, err := os.Open(file)
	require.NoError(t, err)
	restore := sync.OnceFunc(func() { require.NoError(t, reader.Close()) })
	t.Cleanup(restore)
	return restore
}
