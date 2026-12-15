package clienttools

import (
	"crypto/rand"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// Older Windows clients interpret arguments in the system code page. A session-local
// DOS device gives the private directory an ASCII name even on volumes without 8.3 names.
// The file stays in the profile and retains its NTFS permissions.
func OpenClientDirectory(directory string) (string, func() error, error) {
	if strings.IndexFunc(directory, func(r rune) bool { return r > 127 }) < 0 {
		return directory, func() error { return nil }, nil
	}
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return "", nil, err
	}
	name := "Databasus-" + rand.Text()
	device, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return "", nil, err
	}
	target, err := windows.UTF16PtrFromString(absolute)
	if err != nil {
		return "", nil, err
	}
	if err = windows.DefineDosDevice(windows.DDD_NO_BROADCAST_SYSTEM, device, target); err != nil {
		return "", nil, err
	}
	return `\\?\` + name + `\`, func() error {
		return windows.DefineDosDevice(
			windows.DDD_NO_BROADCAST_SYSTEM|windows.DDD_REMOVE_DEFINITION|windows.DDD_EXACT_MATCH_ON_REMOVE,
			device,
			target,
		)
	}, nil
}
