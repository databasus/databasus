package app

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func checkIdentityAccess(t *testing.T, identity string) func() {
	t.Helper()
	watch, err := unix.InotifyInit1(unix.IN_NONBLOCK | unix.IN_CLOEXEC)
	require.NoError(t, err)
	t.Cleanup(func() { _ = unix.Close(watch) })
	_, err = unix.InotifyAddWatch(watch, identity, unix.IN_OPEN|unix.IN_ACCESS|unix.IN_MODIFY)
	require.NoError(t, err)
	return func() {
		events := make([]byte, 4096)
		_, err = unix.Read(watch, events)
		require.ErrorIs(t, err, unix.EAGAIN)
		_, err = os.ReadFile(identity)
		require.NoError(t, err)
		count, err := unix.Read(watch, events)
		require.NoError(t, err)
		require.Positive(t, count)
	}
}
