package physicalrestore

import (
	"errors"
	"fmt"
)

// ErrServerExited means the restored server's process ended before it accepted connections.
var (
	ErrServerExited    = errors.New("server process exited during recovery")
	ErrStillInRecovery = errors.New("the restored cluster is still in recovery")
)

// CommandError is a step whose command ran in the container and exited non-zero.
type CommandError struct {
	Step     string
	ExitCode int
	Output   string
}

func (e *CommandError) Error() string {
	return fmt.Sprintf("%s: exited %d: %s", e.Step, e.ExitCode, e.Output)
}

// DatabaseError is a database of the restored cluster refusing the agent's connection or query.
type DatabaseError struct {
	Database string
	Err      error
}

func (e *DatabaseError) Error() string {
	return fmt.Sprintf("database %q: %v", e.Database, e.Err)
}

func (e *DatabaseError) Unwrap() error { return e.Err }
