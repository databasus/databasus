package sqlite

import "errors"

var (
	ErrReaderBuildMissing = errors.New("a build of the SQLite reader is missing from the Databasus image")
	// ErrHostPlatformUnsupported is a server that is not Linux on amd64 or arm64; the platform it
	// reports follows.
	ErrHostPlatformUnsupported = errors.New(
		"the SQLite reader runs only on Linux on amd64 or arm64, and the server reports",
	)
	// ErrReaderNotStarted is a server that took the reader but did not run it, such as one whose home
	// directory is mounted noexec.
	ErrReaderNotStarted = errors.New("the server could not start the SQLite reader in the home directory")
	// ErrReaderNotReady is a session that ended before the reader said it was ready, for a reason the
	// shell did not report.
	ErrReaderNotReady = errors.New("the SQLite reader ended before it was ready")
	// ErrUnexpectedReaderOutput is output that is neither the reader's ready line nor its copy.
	ErrUnexpectedReaderOutput = errors.New("the SQLite reader printed unexpected output")
	// ErrCopyCorrupted is a copy whose zstd frame did not decode, such as one cut short or with a
	// wrong checksum.
	ErrCopyCorrupted = errors.New("the copy of the SQLite database is corrupted")
	// ErrFileNotReachable is a healthcheck that found no readable regular file at the path.
	ErrFileNotReachable = errors.New("the SQLite database file is missing or not readable")
)

// ConnectionError is a failure at a step of reaching the database that the user can fix, such as a
// refused password or an unreadable file.
type ConnectionError struct {
	Failure ConnectionFailure
	Err     error
}

func (e *ConnectionError) Error() string {
	return e.Err.Error()
}

func (e *ConnectionError) Unwrap() error {
	return e.Err
}

// GetConnectionFailure is the value of DatabaseConnectionFailure in the API.
func (e *ConnectionError) GetConnectionFailure() string {
	return string(e.Failure)
}
