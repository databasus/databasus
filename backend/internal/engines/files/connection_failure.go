package files

import (
	"errors"

	"databasus-backend/internal/lib/sftpsession"
	"databasus-backend/internal/lib/sshclient"
)

// ConnectionFailure names the step of reaching the files that failed. Every value is also a value of
// DatabaseConnectionFailure in the API.
type ConnectionFailure string

const (
	ConnectionFailureConnectionFailed ConnectionFailure = "CONNECTION_FAILED"
	ConnectionFailureBadCredentials   ConnectionFailure = "BAD_CREDENTIALS"
	ConnectionFailureSftpUnavailable  ConnectionFailure = "SFTP_UNAVAILABLE"
	ConnectionFailureFileNotFound     ConnectionFailure = "FILE_NOT_FOUND"
	ConnectionFailureFileNotReadable  ConnectionFailure = "FILE_NOT_READABLE"
)

// classifyOpenError turns what opening a session failed with into a *ConnectionError where a step
// can be named, and returns any other error as it is.
func classifyOpenError(err error) error {
	switch {
	case errors.Is(err, sshclient.ErrCredentialsRefused), errors.Is(err, sshclient.ErrPrivateKeyUnusable):
		return &ConnectionError{Failure: ConnectionFailureBadCredentials, Err: err}
	case errors.Is(err, sshclient.ErrDialFailed), errors.Is(err, sshclient.ErrHandshakeFailed):
		return &ConnectionError{Failure: ConnectionFailureConnectionFailed, Err: err}
	case errors.Is(err, sftpsession.ErrSubsystemRefused):
		return &ConnectionError{Failure: ConnectionFailureSftpUnavailable, Err: err}
	}

	return err
}
