package main

import (
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func watchDirectory(t *testing.T, path string) func() string {
	t.Helper()
	directory, err := windows.UTF16PtrFromString(path)
	require.NoError(t, err)
	handle, err := windows.CreateFile(
		directory,
		windows.FILE_LIST_DIRECTORY,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OVERLAPPED,
		0,
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = windows.CloseHandle(handle) })
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = windows.CloseHandle(event) })
	operation := &windows.Overlapped{HEvent: event}
	buffer := make([]byte, 64*1024)
	start := func() {
		require.NoError(t, windows.ResetEvent(event))
		require.NoError(
			t,
			windows.ReadDirectoryChanges(
				handle,
				&buffer[0],
				uint32(len(buffer)),
				false,
				windows.FILE_NOTIFY_CHANGE_FILE_NAME|windows.FILE_NOTIFY_CHANGE_DIR_NAME|windows.FILE_NOTIFY_CHANGE_LAST_WRITE,
				nil,
				operation,
				0,
			),
		)
	}
	start()
	t.Cleanup(func() {
		_ = windows.CancelIoEx(handle, operation)
		var count uint32
		_ = windows.GetOverlappedResult(handle, operation, &count, true)
	})
	return func() string {
		state, err := windows.WaitForSingleObject(event, 0)
		require.NoError(t, err)
		if state == uint32(windows.WAIT_TIMEOUT) {
			return ""
		}
		var count uint32
		require.NoError(t, windows.GetOverlappedResult(handle, operation, &count, true))
		require.Positive(t, count)
		var names []string
		for record := buffer[:count]; ; {
			next := binary.LittleEndian.Uint32(record)
			size := binary.LittleEndian.Uint32(record[8:])
			name := make([]uint16, size/2)
			_, err := binary.Decode(record[12:], binary.LittleEndian, name)
			require.NoError(t, err)
			names = append(names, string(utf16.Decode(name)))
			if next == 0 {
				break
			}
			record = record[next:]
		}
		start()
		return strings.Join(names, "\n")
	}
}
