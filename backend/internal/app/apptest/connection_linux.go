package apptest

import "syscall"

func GetConnectionRefusedMessage() string { return syscall.ECONNREFUSED.Error() }
