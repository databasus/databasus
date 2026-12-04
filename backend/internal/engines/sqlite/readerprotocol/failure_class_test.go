package readerprotocol

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFailureLine(t *testing.T) {
	t.Parallel()

	t.Run("parses the class and the message it formatted", func(t *testing.T) {
		t.Parallel()
		reportedFailure := &ClassifiedError{
			Class:   FailureClassFileNotReadable,
			Message: "cannot read /srv/app.db: permission denied",
		}

		parsedFailure, isParsed := ParseFailureLine(FormatFailureLine(reportedFailure))

		require.True(t, isParsed)
		assert.Equal(t, reportedFailure, parsedFailure)
	})

	t.Run("joins a message with newlines into one line", func(t *testing.T) {
		t.Parallel()

		failureLine := FormatFailureLine(&ClassifiedError{Class: FailureClassReadFailed, Message: "first\nsecond"})

		assert.Equal(t, "READ_FAILED: first second\n", failureLine)
	})

	t.Run("keeps a path with several spaces in a row as it is", func(t *testing.T) {
		t.Parallel()

		reportedFailure := &ClassifiedError{
			Class:   FailureClassFileNotFound,
			Message: "cannot read /srv/my  app.db: no such file",
		}

		parsedFailure, isParsed := ParseFailureLine(FormatFailureLine(reportedFailure))

		require.True(t, isParsed)
		assert.Equal(t, reportedFailure.Message, parsedFailure.Message)
	})

	t.Run("does not parse a line of the shell", func(t *testing.T) {
		t.Parallel()

		_, isParsed := ParseFailureLine("sh: /home/u/.databasus-x/r: Permission denied")

		assert.False(t, isParsed)
	})
}
