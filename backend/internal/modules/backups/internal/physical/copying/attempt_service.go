package copying

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	// math/rand only adds retry jitter here, not anything secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/backoff"
	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/modules/storages"
)

const (
	copyRetryBaseDelay = time.Minute
	copyRetryMaxDelay  = time.Hour
	copyErrorMaxRunes  = 1000
)

// writtenCopy is what an attempt wrote: one object per file of its kind, each with the receipt that
// lets the publication keep it.
type writtenCopy struct {
	FileNames []string
	Receipts  []storages.WriteReceipt
}

// runAttempt ends an attempt in one of three ways. A stopped attempt, whose copy was deleted or which
// the shutdown cut, returns the copy to pending without counting a failure. A failed one counts a
// failure and waits for its retry. A written one publishes. A file that is never published stays
// with the deletion queue.
func (s *Service) runAttempt(attemptCtx context.Context, claimed claimedCopy) {
	written, writeErr := s.writeCopy(attemptCtx, claimed)
	isStopped := attemptCtx.Err() != nil
	// The cancellation guards only the write: the publication rechecks the copy under its lock. A
	// retry claimed after this attempt registers its own cancellation under the same copy.
	s.copies.Attempts.Unregister(claimed.ID)

	ctx := context.WithoutCancel(attemptCtx)

	if writeErr != nil && isStopped {
		s.logger.InfoContext(ctx, "physical backup copy stopped")

		if err := s.repository.returnToPending(ctx, claimed); err != nil {
			s.logger.ErrorContext(ctx, "failed to release the stopped physical backup copy", slog.Any("error", err))
		}

		return
	}

	if writeErr != nil {
		s.recordFailedAttempt(ctx, claimed, writeErr)

		return
	}

	s.recordTargetWriteSuccess(ctx, claimed)

	isPublished, err := s.publish(ctx, claimed, written)
	if err != nil {
		s.recordFailedAttempt(ctx, claimed, fmt.Errorf("publish the copy: %w", err))

		return
	}

	if isPublished {
		s.logger.InfoContext(ctx, "physical backup copy stored", slog.String("artifact", claimed.Kind.Name))
		s.writeIncidents.RecordWriteSuccess(ctx, claimed.ConfigStorageID)
	}
}

// writeCopy writes every file of the copy under a name of its own, so a retry never addresses a file
// a pending deletion already owns. Each file is read from the first stored copy that opens; once a
// file is open, a read error fails the attempt, because the bytes already sent cannot be taken back.
func (s *Service) writeCopy(ctx context.Context, claimed claimedCopy) (writtenCopy, error) {
	sourceFiles, err := claimed.Kind.FindSourceFiles(ctx, s.copies, claimed.ArtifactID)
	if err != nil {
		return writtenCopy{}, err
	}

	baseName := fmt.Sprintf("%s-%s-%s", claimed.DatabaseID, claimed.Label, uuid.New())
	written := writtenCopy{
		FileNames: make([]string, 0, len(sourceFiles)),
		Receipts:  make([]storages.WriteReceipt, 0, len(sourceFiles)),
	}

	for fileIndex, references := range sourceFiles {
		fileName := baseName + claimed.Kind.FileSuffixes[fileIndex]

		receipt, err := s.copyFile(ctx, references, storages.StoredFileReference{
			StorageID: claimed.StorageID,
			FileName:  fileName,
		})
		if err != nil {
			return writtenCopy{}, err
		}

		written.FileNames = append(written.FileNames, fileName)
		written.Receipts = append(written.Receipts, receipt)
	}

	return written, nil
}

func (s *Service) copyFile(
	ctx context.Context,
	sources []storages.StoredFileReference,
	target storages.StoredFileReference,
) (storages.WriteReceipt, error) {
	sourceFile, err := storages.OpenFirstStoredFile(ctx, s.storages, sources)
	if err != nil {
		return storages.WriteReceipt{}, fmt.Errorf("%w: %w", ErrSourceRead, err)
	}
	defer func() {
		_ = sourceFile.Close()
	}()

	source := &sourceReader{reader: sourceFile, readErr: nil}

	receipt, err := s.storages.WriteFile(ctx, target, source)
	if err != nil && source.readErr != nil {
		return storages.WriteReceipt{}, fmt.Errorf("%w: %w", ErrSourceRead, source.readErr)
	}

	if err != nil {
		return storages.WriteReceipt{}, fmt.Errorf("%w: %w", ErrTargetWrite, err)
	}

	return receipt, nil
}

func (s *Service) recordFailedAttempt(ctx context.Context, claimed claimedCopy, attemptErr error) {
	failedAt := s.clock.Now().UTC()
	policy := backoff.Exponential{First: copyRetryBaseDelay, Max: copyRetryMaxDelay}
	nextAttemptAt := failedAt.Add(getJitteredCopyDelay(policy.GetDelay(claimed.AttemptCount)))
	redactedError := logging.RedactError(attemptErr, copyErrorMaxRunes)

	s.logger.WarnContext(ctx, "physical backup copy failed",
		slog.String("artifact", claimed.Kind.Name),
		slog.Bool("is_source_failure", errors.Is(attemptErr, ErrSourceRead)),
		slog.Int("attempt_count", claimed.AttemptCount),
		slog.Time("next_attempt_at", nextAttemptAt),
		slog.String("error", redactedError))

	isCurrentAttempt, err := s.repository.recordFailure(ctx, claimed, copyFailure{
		FailedAt:      failedAt,
		NextAttemptAt: nextAttemptAt,
		LastError:     redactedError,
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to record the failed physical backup copy", slog.Any("error", err))

		return
	}

	if isCurrentAttempt && errors.Is(attemptErr, ErrTargetWrite) {
		s.recordTargetWriteFailure(ctx, claimed)
	}
}

// recordTargetWriteFailure counts only a refusal of the target storage. A source that did not open
// or broke off mid-stream says nothing about the target.
func (s *Service) recordTargetWriteFailure(ctx context.Context, claimed claimedCopy) {
	s.loads.setFailing(claimed.StorageID, true)
	s.writeIncidents.RecordWriteFailure(ctx, claimed.ConfigStorageID, claimed.Kind.Write)
}

// recordTargetWriteSuccess runs once the target accepted every file of the copy, whether or not the
// copy publishes: the storage works again, so the copies waiting for it go now instead of after
// their retry delay.
func (s *Service) recordTargetWriteSuccess(ctx context.Context, claimed claimedCopy) {
	s.loads.setFailing(claimed.StorageID, false)

	if err := s.repository.makeDueInStorage(ctx, claimed.StorageID, s.clock.Now().UTC()); err != nil {
		s.logger.ErrorContext(ctx, "failed to make the copies into the storage due", slog.Any("error", err))
	}
}

// sourceReader remembers its own read error, so a write that fails because the source broke off is
// told apart from a write the target refused.
type sourceReader struct {
	reader  io.Reader
	readErr error
}

func (r *sourceReader) Read(buffer []byte) (int, error) {
	readCount, err := r.reader.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		r.readErr = err
	}

	return readCount, err
}

func getJitteredCopyDelay(delay time.Duration) time.Duration {
	return delay/2 + time.Duration(rand.Int64N(int64(delay/2)+1))
}
