// Package reader is the SQLite reader: the program Databasus sends over SSH to the server that holds
// a SQLite database, for one check or one copy, and that deletes itself as it starts. It is the only
// package that imports the SQLite driver, and only cmd/sqlite-reader imports it, so the server binary
// never contains SQLite.
package reader

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"

	"databasus-backend/internal/engines/sqlite/readerprotocol"
	"databasus-backend/internal/lib/background"
)

type ServeSpec struct {
	// Input carries the request line and then stays open until Databasus is done; its end stops the
	// reader.
	Input  io.Reader
	Output io.Writer
	// Goroutines runs the watch over Input.
	Goroutines *background.Group
	// OnInputClosed runs when Input ends. The command exits the process there: a write blocked on
	// a slow storage never sees the cancelled context, and only the exit releases the database at
	// once.
	OnInputClosed func()
}

// Serve prints the ready line, reads one request and answers it. When Input ends before the answer
// is complete, because the backup was cancelled or the connection was lost, the read transaction
// ends with it and Serve returns, so the database is released at once.
func Serve(ctx context.Context, spec ServeSpec) error {
	if _, err := io.WriteString(spec.Output, readerprotocol.ReadyLine+"\n"); err != nil {
		return fmt.Errorf("print the ready line: %w", err)
	}

	input := bufio.NewReader(spec.Input)

	requestLine, err := input.ReadBytes('\n')
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRequestMissing, err)
	}

	request, err := readerprotocol.DecodeRequestLine(requestLine)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	spec.Goroutines.Go(ctx, "sqlite reader input watch", func(context.Context) error {
		_, err := io.Copy(io.Discard, input)
		cancel(ErrInputClosed)
		spec.OnInputClosed()

		return err
	})

	err = answerRequest(ctx, request, spec.Output)
	if err != nil && ctx.Err() != nil {
		return context.Cause(ctx)
	}

	return err
}

func answerRequest(ctx context.Context, request readerprotocol.Request, output io.Writer) error {
	file, err := inspectDatabaseFile(request.Path)
	if err != nil {
		return err
	}

	openedSnapshot, err := openSnapshot(ctx, file)
	if err != nil {
		return err
	}
	defer openedSnapshot.close()

	switch request.Operation {
	case readerprotocol.OperationCheck:
		return nil
	case readerprotocol.OperationCopy:
		if err := copyPages(ctx, openedSnapshot, output); err != nil {
			return err
		}

		if !file.isImmutable {
			return nil
		}

		return file.checkNotWrittenDuringCopy()
	}

	return errors.Join(readerprotocol.ErrMalformedRequest, fmt.Errorf("unknown operation %q", request.Operation))
}
