package psql

import "errors"

// ErrQueryFailed means psql ran and exited non-zero: it could not connect, or a statement failed.
var ErrQueryFailed = errors.New("psql exited non-zero")
