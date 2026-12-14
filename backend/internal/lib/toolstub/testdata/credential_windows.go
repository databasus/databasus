package main

import (
	"os"
	"strings"

	"golang.org/x/sys/windows"
)

func resolveCredentialPath(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	buffer := make([]uint16, 32768)
	length, err := windows.GetFinalPathNameByHandle(windows.Handle(file.Fd()), &buffer[0], uint32(len(buffer)), 0)
	if err != nil {
		return "", err
	}
	if length >= uint32(len(buffer)) {
		return "", windows.ERROR_FILENAME_EXCED_RANGE
	}
	return strings.TrimPrefix(windows.UTF16ToString(buffer), `\\?\`), nil
}
