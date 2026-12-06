package logging

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

const ansiEscape = "\x1b["

func Test_ConsoleHandler_WhenColored_WritesTheRecordWithColors(t *testing.T) {
	var output bytes.Buffer

	slog.New(newConsoleHandler(&output, true)).
		WarnContext(t.Context(), "wal archiving progress", slog.Int("archived_segments", 1))

	assert.Contains(t, output.String(), ansiEscape)
	assert.Contains(t, output.String(), "wal archiving progress")
	assert.Contains(t, output.String(), "archived_segments")
}

func Test_ConsoleHandler_WhenNotColored_WritesPlainText(t *testing.T) {
	var output bytes.Buffer

	slog.New(newConsoleHandler(&output, false)).
		WarnContext(t.Context(), "wal archiving progress", slog.Int("archived_segments", 1))

	assert.NotContains(t, output.String(), ansiEscape)
	assert.Contains(t, output.String(), `msg="wal archiving progress" archived_segments=1`)
}
