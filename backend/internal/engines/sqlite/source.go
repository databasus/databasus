package sqlite

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/klauspost/compress/zstd"

	"databasus-backend/internal/engines/sqlite/readerprotocol"
	"databasus-backend/internal/lib/sshexec"
)

type Source struct {
	settings Settings
	builds   ReaderBuilds
}

func NewSource(settings Settings, builds ReaderBuilds) *Source {
	return &Source{settings: settings, builds: builds}
}

// TestConnection runs the reader's check, which opens the database the way a copy would. A failure
// the user can fix is a *ConnectionError that names the step.
func (s *Source) TestConnection(ctx context.Context, logger *slog.Logger) error {
	session, err := s.startReader(ctx, readerprotocol.OperationCheck, logger)
	if err != nil {
		return err
	}

	unexpectedBytes, err := io.Copy(io.Discard, session.stdout)
	if err != nil {
		return session.endWith(fmt.Errorf("read the answer of the SQLite reader: %w", err))
	}

	if err := session.wait(); err != nil {
		return err
	}

	if unexpectedBytes > 0 {
		return fmt.Errorf("%w: %d bytes after a check", ErrUnexpectedReaderOutput, unexpectedBytes)
	}

	return nil
}

// Copy writes the database to output as the zstd frame the reader made, and returns the size of the
// database in bytes. The frame is decoded on the way, so a copy counts only when its checksum and
// declared size match and the reader exited cleanly.
func (s *Source) Copy(ctx context.Context, logger *slog.Logger, output io.Writer) (int64, error) {
	session, err := s.startReader(ctx, readerprotocol.OperationCopy, logger)
	if err != nil {
		return 0, err
	}

	stdout := &endTrackingReader{source: session.stdout, isEnded: false}
	storedOutput := &errorRecordingWriter{destination: output, err: nil}

	decoder, err := zstd.NewReader(io.TeeReader(stdout, storedOutput), zstd.WithDecoderConcurrency(1))
	if err != nil {
		session.abandon()

		return 0, fmt.Errorf("create the zstd decoder: %w", err)
	}

	rawSizeBytes, decodeErr := io.Copy(io.Discard, decoder)
	decoder.Close()

	if storedOutput.err != nil {
		session.abandon()

		return 0, storedOutput.err
	}

	if decodeErr != nil {
		return 0, endCorruptedCopy(session, stdout.isEnded, decodeErr)
	}

	if err := session.wait(); err != nil {
		return 0, err
	}

	return rawSizeBytes, nil
}

// CheckFileReachable checks that the path is a readable regular file without delivering the reader,
// because a healthcheck runs every few minutes. The path arrives on stdin.
func (s *Source) CheckFileReachable(ctx context.Context, logger *slog.Logger) error {
	session, err := sshexec.Start(ctx, sshexec.StartSpec{
		Settings:          s.settings.SSH,
		Command:           livenessCommand,
		Logger:            logger,
		KeepaliveInterval: 0,
		KeepaliveTimeout:  0,
	})
	if err != nil {
		return classifySessionError(err)
	}

	if _, err := io.WriteString(session.Stdin, s.settings.FilePath+"\n"); err != nil {
		session.Close()
		_ = session.Wait()

		return fmt.Errorf("send the path to the server: %w", err)
	}

	_ = session.Stdin.Close()

	err = session.Wait()
	if exitErr, isExitError := errors.AsType[*sshexec.ExitError](err); isExitError && exitErr.Code == 1 {
		return fmt.Errorf("%w: %s", ErrFileNotReachable, s.settings.FilePath)
	}

	if err != nil {
		return classifySessionError(err)
	}

	return nil
}

func (s *Source) startReader(
	ctx context.Context,
	operation readerprotocol.Operation,
	logger *slog.Logger,
) (*readerSession, error) {
	return startReaderSession(ctx, readerSessionSpec{
		settings: s.settings,
		builds:   s.builds,
		request:  readerprotocol.Request{Operation: operation, Path: s.settings.FilePath},
		logger:   logger,
	})
}

type endTrackingReader struct {
	source  io.Reader
	isEnded bool
}

func (r *endTrackingReader) Read(buffer []byte) (int, error) {
	n, err := r.source.Read(buffer)
	if errors.Is(err, io.EOF) {
		r.isEnded = true
	}

	return n, err
}

// errorRecordingWriter keeps the error of the destination apart from the errors of the reader's
// output, so a failed storage is reported as itself.
type errorRecordingWriter struct {
	destination io.Writer
	err         error
}

func (w *errorRecordingWriter) Write(content []byte) (int, error) {
	n, err := w.destination.Write(content)
	if err != nil {
		w.err = err
	}

	return n, err
}

// endCorruptedCopy prefers the reader's own failure: a frame cut short usually means the reader
// stopped and said why. A frame that broke while the reader still writes is abandoned at once.
func endCorruptedCopy(session *readerSession, isOutputEnded bool, decodeErr error) error {
	corruptionErr := fmt.Errorf("%w: %w", ErrCopyCorrupted, decodeErr)

	if !isOutputEnded {
		session.abandon()

		return corruptionErr
	}

	if err := session.wait(); err != nil {
		return err
	}

	return corruptionErr
}
