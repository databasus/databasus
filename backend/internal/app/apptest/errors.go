package apptest

import "errors"

var (
	errCopyFailureNotLogged   = errors.New("the copy failure is not logged yet")
	errMailServerRefused      = errors.New("the test mail server refuses the message")
	errStorageWriteNotSettled = errors.New("a write that started before the endpoint change is still running")
)
