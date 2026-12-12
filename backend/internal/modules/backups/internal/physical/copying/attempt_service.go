package copying

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	// math/rand only adds retry jitter here, not anything secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/backoff"
	"databasus-backend/internal/lib/iox"
	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/storagewriteincidents"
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
	isStopped := attemptCtx.Err() != nil || errors.Is(writeErr, config.ErrStaleStoragePublication)
	// The cancellation guards only the write: the publication rechecks the copy under its lock. A
	// retry claimed after this attempt registers its own cancellation under the same copy.
	s.copies.Attempts.Unregister(claimed.ID)

	ctx := context.WithoutCancel(attemptCtx)

	if writeErr != nil && isStopped {
		s.logger.InfoContext(ctx, "physical backup copy stopped")

		s.releaseStoppedCopy(ctx, claimed)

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

		receipt, err := s.copyFile(
			ctx,
			references,
			storages.SelectedFile{
				Selection: claimed.getWriteSelection(),
				Reference: storages.StoredFileReference{
					StorageID: claimed.StorageID,
					FileName:  fileName,
				},
			},
		)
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
	target storages.SelectedFile,
) (storages.WriteReceipt, error) {
	sourceFile, err := storages.OpenFirstStoredFile(ctx, s.storages, sources)
	if err != nil {
		return storages.WriteReceipt{}, fmt.Errorf("%w: %w", ErrSourceRead, err)
	}
	defer func() {
		_ = sourceFile.Close()
	}()

	source := iox.NewFailureTrackingReader(sourceFile)

	receipt, err := s.storages.WriteSelectedFile(ctx, target, source)
	if err != nil && source.GetFirstReadError() != nil {
		return storages.WriteReceipt{}, fmt.Errorf("%w: %w", ErrSourceRead, source.GetFirstReadError())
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

	record := func(tx context.Context) (bool, error) {
		return s.repository.recordFailure(tx, claimed, copyFailure{
			FailedAt:      failedAt,
			NextAttemptAt: nextAttemptAt,
			LastError:     redactedError,
		})
	}
	failure := storagewriteincidents.WriteFailure{
		Selection:     claimed.getWriteSelection(),
		Kind:          claimed.Kind.Write,
		Cause:         attemptErr,
		RecordAttempt: record,
	}
	isTargetFailure, err := s.writeIncidents.RecordCopyFailure(ctx, failure, errors.Is(attemptErr, ErrTargetWrite))
	switch {
	case errors.Is(err, config.ErrStaleStoragePublication):
		s.releaseStoppedCopy(ctx, claimed)
		return
	case err != nil:
		s.logger.ErrorContext(ctx, "failed to record the failed physical backup copy", slog.Any("error", err))
	case isTargetFailure:
		s.loads.setFailing(claimed.StorageID, true)
	}

	s.logger.WarnContext(ctx, "physical backup copy failed",
		slog.String("artifact", claimed.Kind.Name),
		slog.Bool("is_source_failure", errors.Is(attemptErr, ErrSourceRead)),
		slog.Int("attempt_count", claimed.AttemptCount),
		slog.Time("next_attempt_at", nextAttemptAt),
		slog.String("error", redactedError))
}

func (s *Service) releaseStoppedCopy(ctx context.Context, claimed claimedCopy) {
	if err := s.repository.returnToPending(ctx, claimed); err != nil {
		s.logger.ErrorContext(ctx, "failed to release the stopped physical backup copy", slog.Any("error", err))
	}
}

func (c claimedCopy) getWriteSelection() storages.LocalFileRegistering {
	return storages.LocalFileRegistering{DatabaseID: c.DatabaseID, ConfigStorageID: c.ConfigStorageID}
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

func getJitteredCopyDelay(delay time.Duration) time.Duration {
	return delay/2 + time.Duration(rand.Int64N(int64(delay/2)+1))
}
