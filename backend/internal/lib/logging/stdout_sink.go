package logging

import (
	"io"
	"log/slog"
	"os"

	"github.com/lmittmann/tint"
)

const consoleTimeFormat = "2006/01/02 15:04:05"

func newStdoutHandler(isColored bool) slog.Handler {
	return newConsoleHandler(os.Stdout, isColored)
}

func newConsoleHandler(writer io.Writer, isColored bool) slog.Handler {
	if isColored {
		return tint.NewTextHandler(writer, &tint.Options{
			AddSource:   false,
			Level:       slog.LevelDebug,
			ReplaceAttr: formatConsoleTime,
			TimeFormat:  consoleTimeFormat,
			NoColor:     false,
		})
	}

	return slog.NewTextHandler(writer, &slog.HandlerOptions{
		AddSource:   false,
		Level:       slog.LevelDebug,
		ReplaceAttr: formatConsoleTime,
	})
}

func formatConsoleTime(_ []string, attr slog.Attr) slog.Attr {
	if attr.Key == slog.TimeKey && attr.Value.Kind() == slog.KindTime {
		attr.Value = slog.StringValue(attr.Value.Time().UTC().Format(consoleTimeFormat))
	}

	return attr
}
