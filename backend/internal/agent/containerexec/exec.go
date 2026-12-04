// Package containerexec names what running a command inside a restore container returns, so the
// packages that run commands there and the container that executes them share one type.
package containerexec

import (
	"context"
	"io"
)

// Result describes a finished command. A non-zero ExitCode is not a Go error: only failing to
// create, start or attach the exec is.
type Result struct {
	ExitCode int
	Stdout   string
	Stderr   string
}

type Runner interface {
	Exec(ctx context.Context, cmd []string, stdin io.Reader, env []string) (Result, error)
}
