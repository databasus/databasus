package apptest

import "golang.org/x/sys/windows"

func GetConnectionRefusedMessage() string { return windows.WSAECONNREFUSED.Error() }
