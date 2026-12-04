package physical

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"

	"databasus-backend/internal/modules/backups/internal/physical/chains"
)

// VerificationRestoreSet is the stream of a restore set a verification agent restores, with what the
// restore must reach.
type VerificationRestoreSet struct {
	Body    io.ReadCloser
	Summary chains.RestoreSetSummary
}

// OpenRestoreSetForVerification opens the restore set of the subject like a user's restore stream,
// under the config lock and registered as a running stream of the database, but without a user. It
// answers ErrRestoreSetGone when the catalog holds no restore set for the subject.
func (s *Service) OpenRestoreSetForVerification(
	ctx context.Context,
	subject chains.RestoreSetSubject,
) (VerificationRestoreSet, error) {
	var restoreSet *chains.RestoreSet
	unregisterStream := func() {}
	err := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		if err := s.configs.LockBackupConfigForRestoreStream(ctx, subject.DatabaseID); err != nil {
			return err
		}

		var err error
		restoreSet, err = s.chains.ResolveRestoreSetForSubject(ctx, subject)
		if err != nil {
			return err
		}

		unregisterStream = s.restoreTokenService.RegisterRunningStream(subject.DatabaseID)

		return nil
	})
	if err != nil {
		unregisterStream()
		if chains.IsNoRestoreSet(err) {
			return VerificationRestoreSet{}, fmt.Errorf("%w: %w", ErrRestoreSetGone, err)
		}

		return VerificationRestoreSet{}, err
	}

	streamCtx, cancel := context.WithCancel(ctx)
	stopShutdown := context.AfterFunc(s.appCtx, cancel)
	pipeReader, pipeWriter := io.Pipe()
	s.runs.Go(streamCtx, "physical_verification_restore_stream", func(ctx context.Context) error {
		err := s.restoreStreamWriter.Write(ctx, pipeWriter, restoreSet, s.masterKey)
		if err != nil && ctx.Err() == nil {
			s.logger.ErrorContext(
				ctx,
				"failed to write physical restore set for verification",
				slog.Any("database_id", subject.DatabaseID),
				slog.Any("error", err),
			)
		}

		_ = pipeWriter.CloseWithError(err)

		return nil
	})

	var closeOnce sync.Once
	body := &verificationStreamBody{
		reader: pipeReader,
		close: func() {
			closeOnce.Do(func() {
				cancel()
				stopShutdown()
				unregisterStream()
			})
		},
	}

	return VerificationRestoreSet{Body: body, Summary: chains.SummarizeRestoreSet(restoreSet, subject)}, nil
}

type verificationStreamBody struct {
	reader *io.PipeReader
	close  func()
}

func (b *verificationStreamBody) Read(buffer []byte) (int, error) {
	return b.reader.Read(buffer)
}

func (b *verificationStreamBody) Close() error {
	err := b.reader.Close()
	b.close()

	return err
}
