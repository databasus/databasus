package main

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

// A snapshot taken after a command misses reads and short-lived credential directories.
func watchDirectory(t *testing.T, path string) func() string {
	t.Helper()
	fd, err := unix.InotifyInit1(unix.IN_NONBLOCK | unix.IN_CLOEXEC)
	require.NoError(t, err)
	t.Cleanup(func() { _ = unix.Close(fd) })
	_, err = unix.InotifyAddWatch(fd, path, unix.IN_OPEN|unix.IN_CREATE|unix.IN_MODIFY|unix.IN_DELETE)
	require.NoError(t, err)
	return func() string {
		t.Helper()
		var events [16384]byte
		n, err := unix.Read(fd, events[:])
		if err == unix.EAGAIN {
			return ""
		}
		require.NoError(t, err)
		return string(events[:n])
	}
}
