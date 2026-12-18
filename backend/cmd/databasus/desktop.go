package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"syscall"
	"time"

	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/config"
)

func hasDesktopLauncher() bool {
	input, err := os.Stdin.Stat()
	if err != nil || input.Mode()&(os.ModeNamedPipe|os.ModeSocket) == 0 || !config.IsDesktopLaunch() {
		return false
	}

	var start [1]byte
	_, err = io.ReadFull(os.Stdin, start[:])

	return err == nil && start[0] == 'D'
}

func watchDesktopLauncher(ctx context.Context, cancel context.CancelFunc) {
	if runtime.GOOS == "linux" {
		// Client processes must not extend the lifetime of the inherited profile lock.
		syscall.CloseOnExec(3)
	}

	group := background.New(background.Deps{Logger: slog.Default()})
	group.Go(ctx, "desktop launcher", func(context.Context) error {
		_, _ = io.Copy(io.Discard, os.Stdin)

		time.AfterFunc(15*time.Second, func() { os.Exit(1) })
		cancel()

		return nil
	})
}

func newDesktopReporter(ctx context.Context, output io.Writer) func(string) {
	return func(status string) {
		if output != nil && ctx.Err() == nil {
			_, _ = fmt.Fprintln(output, "desktop:", status)
			output = nil
		}
	}
}
