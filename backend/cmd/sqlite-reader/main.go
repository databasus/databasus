// Command sqlite-reader is the SQLite reader that Databasus delivers over SSH to the server that
// holds a SQLite database. It runs for one check or one copy; internal/engines/sqlite/reader
// describes what it does.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"databasus-backend/internal/engines/sqlite/reader"
	"databasus-backend/internal/engines/sqlite/readerprotocol"
	"databasus-backend/internal/lib/background"
)

func main() { os.Exit(run()) }

func run() int {
	removeOwnFile()

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	err := reader.Serve(context.Background(), reader.ServeSpec{
		Input:      os.Stdin,
		Output:     os.Stdout,
		Goroutines: background.New(background.Deps{Logger: logger}),
		OnInputClosed: func() {
			printFailure(reader.ErrInputClosed)
			os.Exit(1)
		},
	})
	if err == nil {
		return 0
	}

	printFailure(err)

	return 1
}

func printFailure(err error) {
	classifiedErr, isClassified := errors.AsType[*readerprotocol.ClassifiedError](err)
	if !isClassified {
		classifiedErr = &readerprotocol.ClassifiedError{
			Class:   readerprotocol.FailureClassReadFailed,
			Message: err.Error(),
		}
	}

	fmt.Fprint(os.Stderr, readerprotocol.FormatFailureLine(classifiedErr))
}

// removeOwnFile deletes the delivered program as soon as it runs, so nothing of Databasus stays on
// the server even when the session is cut before the shell removes its directory.
func removeOwnFile() {
	ownPath, err := os.Executable()
	if err != nil {
		return
	}

	_ = os.Remove(ownPath)
}
