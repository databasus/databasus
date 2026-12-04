package reader

import "errors"

var (
	ErrRequestMissing = errors.New("no request reached the SQLite reader")
	// ErrInputClosed ends the reader when Databasus closes its stdin: the backup was cancelled or
	// the connection to Databasus was lost.
	ErrInputClosed = errors.New(
		"the input of the SQLite reader closed: the operation was cancelled or the connection was lost",
	)
)
