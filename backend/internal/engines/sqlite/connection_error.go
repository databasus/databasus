package sqlite

import (
	"errors"
	"strings"

	"databasus-backend/internal/engines/sqlite/readerprotocol"
	"databasus-backend/internal/lib/sshclient"
	"databasus-backend/internal/lib/sshexec"
)

// ConnectionFailure names the step of reaching a SQLite database that failed. Every value is also a
// value of DatabaseConnectionFailure in the API.
type ConnectionFailure string

const (
	ConnectionFailureConnectionFailed        ConnectionFailure = "CONNECTION_FAILED"
	ConnectionFailureBadCredentials          ConnectionFailure = "BAD_CREDENTIALS"
	ConnectionFailureHostPlatformUnsupported ConnectionFailure = "HOST_PLATFORM_UNSUPPORTED"
	ConnectionFailureReaderNotStarted        ConnectionFailure = "READER_NOT_STARTED"
	ConnectionFailureFileNotFound            ConnectionFailure = "FILE_NOT_FOUND"
	ConnectionFailureFileNotReadable         ConnectionFailure = "FILE_NOT_READABLE"
	ConnectionFailureWalShmNotAccessible     ConnectionFailure = "WAL_SHM_NOT_ACCESSIBLE"
	ConnectionFailureNotSqliteDatabase       ConnectionFailure = "NOT_SQLITE_DATABASE"
)

// classifySessionError turns what a session ended with into a *ConnectionError where a step can be
// named, and returns any other error as it is.
func classifySessionError(err error) error {
	switch {
	case errors.Is(err, sshclient.ErrCredentialsRefused), errors.Is(err, sshclient.ErrPrivateKeyUnusable):
		return &ConnectionError{Failure: ConnectionFailureBadCredentials, Err: err}
	case errors.Is(err, sshclient.ErrDialFailed), errors.Is(err, sshclient.ErrHandshakeFailed):
		return &ConnectionError{Failure: ConnectionFailureConnectionFailed, Err: err}
	}

	exitErr, isExitError := errors.AsType[*sshexec.ExitError](err)
	if !isExitError {
		return err
	}

	if readerErr, isReaderFailure := findReaderFailure(exitErr.Stderr); isReaderFailure {
		return classifyReaderFailure(readerErr)
	}

	stderr := strings.TrimSpace(exitErr.Stderr)

	switch exitErr.Code {
	case exitCodeCannotRun, exitCodeNoDirectory:
		return &ConnectionError{
			Failure: ConnectionFailureReaderNotStarted,
			Err:     errors.Join(ErrReaderNotStarted, errors.New(stderr)),
		}
	}

	if stderr == "" {
		return err
	}

	return errors.Join(err, errors.New(stderr))
}

// findReaderFailure takes the failure line out of the reader's stderr, which may also hold log
// records of the reader and messages of the shell.
func findReaderFailure(stderr string) (*readerprotocol.ClassifiedError, bool) {
	for line := range strings.SplitSeq(stderr, "\n") {
		if readerErr, isParsed := readerprotocol.ParseFailureLine(line); isParsed {
			return readerErr, true
		}
	}

	return nil, false
}

func classifyReaderFailure(readerErr *readerprotocol.ClassifiedError) error {
	switch readerErr.Class {
	case readerprotocol.FailureClassFileNotFound:
		return &ConnectionError{Failure: ConnectionFailureFileNotFound, Err: readerErr}
	case readerprotocol.FailureClassFileNotReadable:
		return &ConnectionError{Failure: ConnectionFailureFileNotReadable, Err: readerErr}
	case readerprotocol.FailureClassWalShmNotAccessible:
		return &ConnectionError{Failure: ConnectionFailureWalShmNotAccessible, Err: readerErr}
	case readerprotocol.FailureClassNotSqliteDatabase:
		return &ConnectionError{Failure: ConnectionFailureNotSqliteDatabase, Err: readerErr}
	case readerprotocol.FailureClassReadFailed:
		return readerErr
	}

	return readerErr
}
