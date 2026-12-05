package files

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync/atomic"

	"databasus-backend/internal/lib/sftpsession"
)

type Source struct {
	settings Settings
}

func NewSource(settings Settings) *Source {
	return &Source{settings: settings}
}

// TestConnection signs in, starts SFTP and checks that each listed path exists and may be read,
// which for a directory means listed. It reads nothing below a directory. A failure the user can fix
// is a *ConnectionError that names the step.
func (s *Source) TestConnection(ctx context.Context, logger *slog.Logger) error {
	return s.withSession(ctx, logger, func(session *sftpsession.Session) error {
		for _, listedPath := range s.settings.Paths {
			if err := checkListedPathReadable(session, listedPath); err != nil {
				return err
			}
		}

		return nil
	})
}

// Archive writes a tar.gz archive of the listed paths to output and returns the sum of the sizes of
// the archived files.
func (s *Source) Archive(ctx context.Context, logger *slog.Logger, output io.Writer) (int64, error) {
	var archivedBytes int64

	err := s.withSession(ctx, logger, func(session *sftpsession.Session) error {
		writtenBytes, err := writeArchive(session.GetClient(), s.settings, output)
		archivedBytes = writtenBytes

		return err
	})
	if err != nil {
		return 0, err
	}

	return archivedBytes, nil
}

// CheckPathsExist is the healthcheck: it signs in, starts SFTP and stats every listed path, without
// listing a directory or opening a file.
func (s *Source) CheckPathsExist(ctx context.Context, logger *slog.Logger) error {
	return s.withSession(ctx, logger, func(session *sftpsession.Session) error {
		for _, listedPath := range s.settings.Paths {
			if _, err := session.GetClient().Stat(listedPath); err != nil {
				return classifyListedPathError(listedPath, err)
			}
		}

		return nil
	})
}

// Scan counts what a backup of the settings would hold. Its progress is readable while Run works.
type Scan struct {
	settings Settings
	visitor  atomic.Pointer[scanVisitor]
}

func NewScan(settings Settings) *Scan {
	return &Scan{settings: settings, visitor: atomic.Pointer[scanVisitor]{}}
}

// Run walks the paths as a backup would, without reading content. An unreadable entry does not fail
// it; a missing or special listed path and a lost connection do.
func (s *Scan) Run(ctx context.Context, logger *slog.Logger) error {
	source := Source{settings: s.settings}

	return source.withSession(ctx, logger, func(session *sftpsession.Session) error {
		visitor := newScanVisitor(session, len(s.settings.ExclusionPatterns))
		s.visitor.Store(visitor)

		scanWalker := walker{
			client:  session.GetClient(),
			matcher: newExclusionMatcher(s.settings.ExclusionPatterns),
			visitor: visitor,
		}

		walkErr := scanWalker.walk(s.settings.Paths)
		openErr := visitor.endWalkAndGetOpenError()

		if walkErr != nil {
			return walkErr
		}

		return openErr
	})
}

func (s *Scan) GetExclusionPatterns() []string {
	return s.settings.ExclusionPatterns
}

func (s *Scan) GetProgress() ScanProgress {
	visitor := s.visitor.Load()
	if visitor == nil {
		return ScanProgress{
			Included:             EntrySums{Files: 0, Directories: 0, Bytes: 0},
			Total:                EntrySums{Files: 0, Directories: 0, Bytes: 0},
			ExcludedByPattern:    make([]EntrySums, len(s.settings.ExclusionPatterns)),
			UnreadableCount:      0,
			FirstUnreadablePaths: nil,
			SkippedSockets:       0,
			SkippedFifos:         0,
			SkippedDevices:       0,
			CurrentDirectory:     "",
		}
	}

	return visitor.GetProgress()
}

// withSession opens one SFTP session for the operation and closes it at the end. A failure that came
// from an ended context or a lost connection reports that cause instead.
func (s *Source) withSession(
	ctx context.Context,
	logger *slog.Logger,
	operation func(session *sftpsession.Session) error,
) error {
	session, err := sftpsession.Open(ctx, sftpsession.OpenSpec{
		Settings:          s.settings.SSH,
		Logger:            logger,
		KeepaliveInterval: 0,
		KeepaliveTimeout:  0,
	})
	if err != nil {
		return classifyOpenError(err)
	}
	defer session.Close()

	operationErr := operation(session)
	if operationErr == nil {
		return nil
	}

	if _, isConnectionError := errors.AsType[*ConnectionError](operationErr); isConnectionError {
		return operationErr
	}

	return session.ExplainFailure(operationErr)
}

func checkListedPathReadable(session *sftpsession.Session, listedPath string) error {
	client := session.GetClient()

	info, err := client.Stat(listedPath)
	if err != nil {
		return classifyListedPathError(listedPath, err)
	}

	switch {
	case info.IsDir():
		_, err = client.ReadDir(listedPath)
	case info.Mode().IsRegular():
		var file io.Closer

		file, err = client.Open(listedPath)
		if err == nil {
			_ = file.Close()
		}
	default:
		return &ConnectionError{
			Failure: ConnectionFailureFileNotReadable,
			Err:     fmt.Errorf("%w: %s", ErrListedPathSpecial, listedPath),
		}
	}

	if err != nil {
		return classifyListedPathError(listedPath, err)
	}

	return nil
}

func classifyListedPathError(listedPath string, err error) error {
	switch classifyEntryError(err) {
	case entryErrorVanished:
		return &ConnectionError{
			Failure: ConnectionFailureFileNotFound,
			Err:     fmt.Errorf("%w: %s", ErrListedPathMissing, listedPath),
		}
	case entryErrorDenied:
		return &ConnectionError{
			Failure: ConnectionFailureFileNotReadable,
			Err:     fmt.Errorf("%w: %s", ErrPathNotReadable, listedPath),
		}
	case entryErrorOther:
	}

	return fmt.Errorf("check the listed path %s: %w", listedPath, err)
}
