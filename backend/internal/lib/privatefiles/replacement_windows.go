package privatefiles

import (
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

type renameInfo struct {
	ReplaceIfExists uint32
	RootDirectory   windows.Handle
	FileNameLength  uint32
	FileName        [1]uint16
}

func replaceFile(temporary string, spec Replacement) error {
	path, err := windows.UTF16PtrFromString(temporary)
	if err != nil {
		return err
	}
	handle, err := windows.CreateFile(path, windows.DELETE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(handle) }()

	destination, err := filepath.Abs(spec.Destination)
	if err != nil {
		return err
	}
	name, err := windows.UTF16FromString(destination)
	if err != nil {
		return err
	}

	buffer := make([]byte, int(unsafe.Sizeof(renameInfo{}))+len(name)*2)
	info := (*renameInfo)(unsafe.Pointer(&buffer[0]))
	info.ReplaceIfExists = 1
	info.FileNameLength = uint32((len(name) - 1) * 2)
	copy(unsafe.Slice(&info.FileName[0], len(name)), name)

	return windows.SetFileInformationByHandle(handle, windows.FileRenameInfo, &buffer[0], uint32(len(buffer)))
}
