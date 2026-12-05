package files

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrListedPathMissing = errors.New("a listed path does not exist")
	// ErrListedPathSpecial is a listed path that is, or leads to, a socket, a FIFO or a device file,
	// which hold no data and must never be read.
	ErrListedPathSpecial = errors.New("a listed path is a socket, a FIFO or a device file")
	ErrPathNotReadable   = errors.New("the SSH user cannot read the path")
	ErrFileShrank        = errors.New("a file became shorter while the backup read it")
)

// unreadablePathsShownLimit bounds the paths a failure or a scan names, so a tree of thousands of
// unreadable files gives a readable message and bounded memory.
const unreadablePathsShownLimit = 20

type UnreadableEntriesError struct {
	Count int64
	// FirstPaths holds at most unreadablePathsShownLimit paths, in the order of the walk.
	FirstPaths []string
}

func (e *UnreadableEntriesError) Error() string {
	return fmt.Sprintf(
		"the SSH user cannot read %d files or directories, such as: %s",
		e.Count,
		strings.Join(e.FirstPaths, ", "),
	)
}

// SettingField names a list of the settings in the words of the API.
type SettingField string

const (
	SettingFieldPaths             SettingField = "paths"
	SettingFieldExclusionPatterns SettingField = "exclusionPatterns"
)

// InvalidSettingError is a path or an exclusion pattern the engine refuses before connecting.
type InvalidSettingError struct {
	Field  SettingField
	Detail string
}

func (e *InvalidSettingError) Error() string {
	return string(e.Field) + " " + e.Detail
}

// ConnectionError is a failure at a step of reaching the files that the user can fix, such as a
// refused password or a missing path.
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
