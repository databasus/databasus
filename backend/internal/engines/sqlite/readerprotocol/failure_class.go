package readerprotocol

import "strings"

// FailureClass names the step of opening the database that failed. Every class but
// FailureClassReadFailed is also a value of DatabaseConnectionFailure in the API.
type FailureClass string

const (
	FailureClassFileNotFound        FailureClass = "FILE_NOT_FOUND"
	FailureClassFileNotReadable     FailureClass = "FILE_NOT_READABLE"
	FailureClassWalShmNotAccessible FailureClass = "WAL_SHM_NOT_ACCESSIBLE"
	FailureClassNotSqliteDatabase   FailureClass = "NOT_SQLITE_DATABASE"
	// FailureClassReadFailed is any other failure, such as a database that changed under a copy
	// or a lost stdin.
	FailureClassReadFailed FailureClass = "READ_FAILED"
)

func (c FailureClass) isKnown() bool {
	switch c {
	case FailureClassFileNotFound, FailureClassFileNotReadable, FailureClassWalShmNotAccessible,
		FailureClassNotSqliteDatabase, FailureClassReadFailed:
		return true
	}

	return false
}

const failureLineSeparator = ": "

// FormatFailureLine is the one line the reader prints to stderr before it exits with a failure.
// A message is a single line, so a line break in it, such as one from a driver error, becomes a
// space. Other whitespace stays, so a path with several spaces in a row is reported as it is.
func FormatFailureLine(failure *ClassifiedError) string {
	message := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(failure.Message)

	return string(failure.Class) + failureLineSeparator + message + "\n"
}

// ParseFailureLine reads the line FormatFailureLine wrote. It returns false for any other text,
// such as a shell's own error about a program it could not start.
func ParseFailureLine(line string) (*ClassifiedError, bool) {
	class, message, isSeparated := strings.Cut(strings.TrimSpace(line), failureLineSeparator)
	if !isSeparated || !FailureClass(class).isKnown() {
		return nil, false
	}

	return &ClassifiedError{Class: FailureClass(class), Message: message}, true
}
