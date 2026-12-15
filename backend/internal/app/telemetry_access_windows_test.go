package app

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func checkIdentityAccess(t *testing.T, identity string) func() {
	t.Helper()
	before, err := os.ReadFile(identity)
	require.NoError(t, err)
	path, err := windows.UTF16PtrFromString(identity)
	require.NoError(t, err)
	handle, err := windows.CreateFile(
		path,
		windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_EXISTING,
		0,
		0,
	)
	require.NoError(t, err)
	release := func() {
		if handle != windows.InvalidHandle {
			require.NoError(t, windows.CloseHandle(handle))
			handle = windows.InvalidHandle
		}
	}
	t.Cleanup(release)
	require.NoError(
		t,
		windows.LockFileEx(
			handle,
			windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
			0,
			1,
			0,
			&windows.Overlapped{},
		),
	)
	_, err = os.ReadFile(identity)
	require.ErrorIs(t, err, windows.ERROR_LOCK_VIOLATION)
	return func() {
		release()
		after, err := os.ReadFile(identity)
		require.NoError(t, err)
		require.Equal(t, before, after)
	}
}
