package sshexec

import (
	"errors"
	"fmt"
)

// ErrConnectionLost is a connection that ended before the command reported its exit, such as a
// network that went silent or a server that hung up.
var ErrConnectionLost = errors.New("the SSH connection was lost")

type ExitError struct {
	Code   int
	Stderr string
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("the remote command exited with code %d", e.Code)
}
