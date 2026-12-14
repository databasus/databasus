package files

import (
	"context"
	"fmt"
	"log/slog"
	// math/rand only adds retry jitter here, not anything secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/backoff"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/lib/logging"
)

const (
	DeletionJobName = "storage_file_deletion"

	maxPersistedErrorLength = 500
)

// DeletionJob drains the obligations nobody claimed. It never touches a file whose write is still
// running in this process, and it commits its claim before it talks to a provider, so a stalled
// provider call holds no database lock.
type DeletionJob struct {
	store      *Store
	repository *PendingDeletionRepository
	transactor *database.Transactor
	locator    StorageLocator
	logger     *slog.Logger
	clock      clock.Source
	timings    Timings

	// jitter is replaceable so a test can assert the backoff instead of the noise.
	jitter func(time.Duration) time.Duration
}

func NewDeletionJob(store *Store, deps Deps) *DeletionJob {
	return &DeletionJob{
		store:      store,
		repository: deps.Repository,
		transactor: deps.Transactor,
		locator:    deps.Locator,
		logger:     deps.Logger,
		clock:      deps.Clock,
		timings:    deps.Timings,
		jitter:     getJitteredDelay,
	}
}

func (j *DeletionJob) GetJob() background.Job {
	return background.Job{
		Name:       DeletionJobName,
		Interval:   j.timings.WorkerTick,
		Run:        j.RunPass,
		WakeSignal: j.store.deletionRequests,
	}
}

// RunPass makes one pass over the due obligations.
func (j *DeletionJob) RunPass(ctx context.Context, now time.Time) error {
	claimed, err := j.claimDue(ctx, now)
	if err != nil {
		return err
	}

	for _, pending := range claimed {
		j.attemptDeletion(ctx, pending)
	}

	if len(claimed) == j.timings.ClaimBatchSize {
		j.store.requestDeletionPass()
	}

	j.reportSummary(ctx)

	return nil
}

func (j *DeletionJob) claimDue(ctx context.Context, now time.Time) ([]PendingDeletion, error) {
	var claimed []PendingDeletion

	err := j.store.withLiveWrites(func(excludedIDs []uuid.UUID) error {
		batch, claimErr := j.repository.ClaimDue(ctx, ClaimRequest{
			Limit:        j.timings.ClaimBatchSize,
			AttemptLease: j.timings.AttemptLease,
			ExcludedIDs:  excludedIDs,
			Now:          now,
		})
		claimed = batch

		return claimErr
	})

	return claimed, err
}

func (j *DeletionJob) attemptDeletion(ctx context.Context, pending PendingDeletion) {
	ctx = logging.With(ctx,
		slog.String("storage_id", pending.StorageID.String()),
		slog.String("file_name", pending.FileName))

	duration, err := j.prepareAttempt(ctx, &pending)
	if err != nil {
		j.logger.ErrorContext(ctx, "failed to prepare deletion attempt", slog.Any("error", err))

		return
	}

	if duration <= 0 {
		return
	}

	ctx = logging.With(ctx, slog.Int("attempt", pending.AttemptCount))
	attemptCtx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	err = j.deleteFromProvider(attemptCtx, pending)
	if err == nil {
		j.releaseDeletedFile(ctx, pending)

		return
	}

	retryDelay := j.getRetryDelay(pending.AttemptCount)
	now := j.clock.Now()

	var isRescheduled bool
	rescheduleErr := j.transactor.Transaction(ctx, func(ctx context.Context) error {
		isCurrent, lockErr := j.repository.LockAttempt(
			ctx,
			AttemptLock{Pending: pending, Now: now, ShouldAllowExpired: true},
		)
		if lockErr != nil {
			return lockErr
		}

		if !isCurrent {
			return nil
		}

		var updateErr error
		isRescheduled, updateErr = j.repository.RescheduleIfGeneration(
			ctx,
			Rescheduling{
				PendingDeletionID: pending.ID,
				Generation:        pending.Generation,
				NotBefore:         now.Add(retryDelay),
				Now:               now,
			},
			logging.RedactError(err, maxPersistedErrorLength),
		)
		if updateErr != nil {
			return updateErr
		}

		return nil
	})
	if rescheduleErr != nil {
		j.logger.ErrorContext(ctx, "failed to reschedule a file deletion", slog.Any("error", rescheduleErr))

		return
	}

	if !isRescheduled {
		j.logger.WarnContext(ctx, "file deletion attempt failed, a newer request now owns it", slog.Any("error", err))

		return
	}

	j.logger.WarnContext(ctx, "file deletion attempt failed, retrying",
		slog.Duration("retry_in", retryDelay),
		slog.Any("error", err))
}

func (j *DeletionJob) releaseDeletedFile(ctx context.Context, pending PendingDeletion) {
	var isReleased bool
	err := j.transactor.Transaction(ctx, func(ctx context.Context) error {
		now := j.clock.Now()
		isCurrent, lockErr := j.repository.LockAttempt(
			ctx,
			AttemptLock{Pending: pending, Now: now, ShouldAllowExpired: false},
		)
		if lockErr != nil || !isCurrent {
			return lockErr
		}

		var deleteErr error
		isReleased, deleteErr = j.repository.CompleteIfGeneration(ctx, pending.ID, pending.Generation)
		if deleteErr == nil && isReleased {
			return j.repository.releaseDestination(ctx, pending)
		}
		return deleteErr
	})
	if err != nil {
		j.logger.ErrorContext(ctx, "failed to release a completed file deletion", slog.Any("error", err))

		return
	}

	if !isReleased {
		j.logger.InfoContext(ctx, "deleted stored file, a newer request now owns it")

		return
	}

	j.logger.InfoContext(ctx, "deleted stored file")
}

func (j *DeletionJob) deleteFromProvider(ctx context.Context, pending PendingDeletion) error {
	located, err := j.locator.LocateStorage(ctx, pending.StorageID)
	if err != nil {
		return fmt.Errorf("locate storage for deletion: %w", err)
	}

	if settings, ok := located.Location.Settings.(boundSettings); ok {
		if err = j.checkDestination(ctx, pending, settings); err != nil {
			return err
		}
	}

	access := located.getFileAccess(pending.FileName, j.logger)
	access.Checkpoint = deletionCheckpoint{store: j.store, pending: pending}
	if err = located.Provider.DeleteFile(ctx, access); err != nil {
		return err
	}
	if _, ok := access.Settings.(boundSettings); !ok {
		return nil
	}

	current, err := j.locator.LocateStorage(ctx, pending.StorageID)
	if err != nil {
		return err
	}
	settings, ok := current.Location.Settings.(boundSettings)
	if !ok {
		return errDestinationChanged
	}
	return j.checkDestination(ctx, pending, settings)
}

func (j *DeletionJob) checkDestination(ctx context.Context, pending PendingDeletion, settings boundSettings) error {
	address, isFound, err := j.repository.getDestination(ctx, pending.GetReference())
	if err != nil {
		return err
	}
	if !isFound || !settings.MatchesDestination(address) {
		return errDestinationChanged
	}
	return nil
}

func (j *DeletionJob) reportSummary(ctx context.Context) {
	summary, err := j.repository.GetPendingDeletionSummary(ctx, j.clock.Now())
	if err != nil {
		j.logger.ErrorContext(ctx, "failed to summarize pending file deletions", slog.Any("error", err))

		return
	}

	if summary.Pending == 0 {
		return
	}

	j.logger.InfoContext(ctx, "pending file deletions remain",
		slog.Int64("pending_count", summary.Pending),
		slog.Int64("overdue_count", summary.Overdue),
		slog.Duration("oldest_age", time.Duration(summary.OldestAgeMs)*time.Millisecond))
}

func (j *DeletionJob) getRetryDelay(attemptCount int) time.Duration {
	policy := backoff.Exponential{First: j.timings.RetryBaseDelay, Max: j.timings.RetryMaxDelay}

	return j.jitter(policy.GetDelay(attemptCount))
}

func getJitteredDelay(delay time.Duration) time.Duration {
	return delay/2 + time.Duration(rand.Int64N(int64(delay/2)+1))
}

func (j *DeletionJob) prepareAttempt(ctx context.Context, pending *PendingDeletion) (time.Duration, error) {
	now := j.clock.Now()
	isStarted, err := j.repository.StartAttempt(ctx, *pending, now)
	if err != nil || !isStarted {
		return 0, err
	}

	pending.AttemptCount++

	return pending.NotBefore.Sub(now), nil
}
