package logical

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	// math/rand only adds retry jitter here, not anything secret.
	// nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	"math/rand/v2"
	"sync"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/backoff"
	io_utils "databasus-backend/internal/lib/iox"
	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/storagewriteincidents"
	"databasus-backend/internal/modules/storages"
)

const (
	CopyDeliveryJobName  = "backups_logical_copy_delivery"
	copyDeliveryInterval = 30 * time.Second
	// maxRunningCopies keeps copies, which share the network with running backups, to the order of
	// the parallel WAL uploads of one database.
	maxRunningCopies   = 4
	copyRetryBaseDelay = time.Minute
	copyRetryMaxDelay  = time.Hour
	copyErrorMaxRunes  = 1000
)

// One copy per storage at a time keeps a sync of many old backups from flooding one NAS or SFTP server.
type copyDeliveryTargets struct {
	mutex      sync.Mutex
	storageIDs map[uuid.UUID]struct{}
}

func newCopyDeliveryTargets() *copyDeliveryTargets {
	return &copyDeliveryTargets{mutex: sync.Mutex{}, storageIDs: map[uuid.UUID]struct{}{}}
}

func (t *copyDeliveryTargets) getBusyStorageIDs() []uuid.UUID {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	busyStorageIDs := make([]uuid.UUID, 0, len(t.storageIDs))
	for storageID := range t.storageIDs {
		busyStorageIDs = append(busyStorageIDs, storageID)
	}

	return busyStorageIDs
}

func (t *copyDeliveryTargets) add(storageID uuid.UUID) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.storageIDs[storageID] = struct{}{}
}

func (t *copyDeliveryTargets) remove(storageID uuid.UUID) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	delete(t.storageIDs, storageID)
}

func (s *Service) GetCopyDeliveryJob() background.Job {
	return background.Job{
		Name:       CopyDeliveryJobName,
		Interval:   copyDeliveryInterval,
		Run:        s.deliverDueCopies,
		WakeSignal: s.copyDeliveryWake,
	}
}

func (s *Service) wakeCopyDelivery() {
	select {
	case s.copyDeliveryWake <- struct{}{}:
	default:
	}
}

func (s *Service) deliverDueCopies(ctx context.Context, now time.Time) error {
	busyStorageIDs := s.copyDeliveryTargets.getBusyStorageIDs()

	freeSlots := maxRunningCopies - len(busyStorageIDs)
	if freeSlots <= 0 {
		return nil
	}

	claimedCopies, err := s.copies.claimDue(ctx, now.UTC(), busyStorageIDs, freeSlots)
	if err != nil {
		return err
	}

	for _, claimed := range claimedCopies {
		s.launchCopy(ctx, claimed)
	}

	return nil
}

func (s *Service) launchCopy(ctx context.Context, claimed claimedCopy) {
	copyCtx, cancel := context.WithCancel(s.getAppContext(ctx))
	copyCtx = logging.With(copyCtx, "backup_id", claimed.BackupID, "storage_id", claimed.StorageID)

	s.copyDeliveryTargets.add(claimed.StorageID)
	s.cancellations.Register(claimed.ID, cancel)

	s.runs.Go(copyCtx, "logical backup copy", func(copyCtx context.Context) error {
		defer s.wakeCopyDelivery()
		defer s.copyDeliveryTargets.remove(claimed.StorageID)
		defer s.cancellations.Unregister(claimed.ID)
		defer cancel()

		s.runCopy(copyCtx, claimed)

		return nil
	})
}

// A failure counts as a failed attempt. A stopped attempt, whose copy was removed or whose list was
// cleared, or which the shutdown cut, returns the copy to pending without counting a failure. Only
// a refusal of the target storage counts against it as a storage write failure.
func (s *Service) runCopy(copyCtx context.Context, claimed claimedCopy) {
	attempt := copyAttempt{copyID: claimed.ID, attemptCount: claimed.AttemptCount}

	isStored, err := s.copyFile(copyCtx, claimed, attempt)
	if err == nil {
		if isStored {
			s.writeIncidents.RecordWriteSuccess(copyCtx, claimed.ConfigStorageID)
		}

		return
	}

	ctx := context.WithoutCancel(copyCtx)

	if copyCtx.Err() != nil || errors.Is(err, config.ErrStaleStoragePublication) {
		s.logger.InfoContext(ctx, "logical backup copy stopped")

		s.releaseStoppedCopy(ctx, attempt)

		return
	}

	failedAt := s.clock.Now().UTC()
	policy := backoff.Exponential{First: copyRetryBaseDelay, Max: copyRetryMaxDelay}
	nextAttemptAt := failedAt.Add(getJitteredCopyDelay(policy.GetDelay(claimed.AttemptCount)))

	record := func(tx context.Context) (bool, error) {
		return s.copies.recordFailure(tx, copyFailure{
			attempt:       attempt,
			failedAt:      failedAt,
			nextAttemptAt: nextAttemptAt,
			lastError:     logging.RedactError(err, copyErrorMaxRunes),
		})
	}
	failure := storagewriteincidents.WriteFailure{
		Selection:     claimed.getWriteSelection(),
		Kind:          storagewriteincidents.WriteKindBackupCopy,
		Cause:         err,
		RecordAttempt: record,
	}
	_, recordErr := s.writeIncidents.RecordCopyFailure(ctx, failure, errors.Is(err, errCopyTargetWrite))
	if errors.Is(recordErr, config.ErrStaleStoragePublication) {
		s.releaseStoppedCopy(ctx, attempt)
		return
	}
	if recordErr != nil {
		s.logger.ErrorContext(ctx, "failed to record the failed logical backup copy", slog.Any("error", recordErr))
	}

	s.logger.WarnContext(ctx, "logical backup copy failed",
		slog.Bool("is_source_failure", errors.Is(err, errCopySourceRead)),
		slog.Int("attempt_count", claimed.AttemptCount),
		slog.Time("next_attempt_at", nextAttemptAt),
		slog.Any("error", err))
}

func (s *Service) releaseStoppedCopy(ctx context.Context, attempt copyAttempt) {
	if err := s.copies.returnToPending(ctx, attempt); err != nil {
		s.logger.ErrorContext(ctx, "failed to release the stopped logical backup copy", slog.Any("error", err))
	}
}

func (c claimedCopy) getWriteSelection() storages.LocalFileRegistering {
	return storages.LocalFileRegistering{DatabaseID: c.DatabaseID, ConfigStorageID: c.ConfigStorageID}
}

// copyFile reports whether the copy became stored. A source that does not open or breaks off
// mid-stream is told apart from a target that refuses the bytes.
func (s *Service) copyFile(copyCtx context.Context, claimed claimedCopy, attempt copyAttempt) (bool, error) {
	backup, isFound, err := s.repository.get(copyCtx, claimed.BackupID)
	if err != nil {
		return false, err
	}

	if !isFound {
		return false, nil
	}

	backupDatabase, err := s.getDatabase(copyCtx, claimed.DatabaseID)
	if err != nil {
		return false, err
	}

	sourceFile, err := storages.OpenFirstStoredFile(copyCtx, s.storages, backup.getStoredCopyFiles())
	if err != nil {
		return false, fmt.Errorf("%w: %w", errCopySourceRead, err)
	}
	defer func() {
		_ = sourceFile.Close()
	}()

	source := io_utils.NewFailureTrackingReader(sourceFile)
	fileName := newFileName(backupDatabase.Name, uuid.New(), claimed.BackupCreatedAt)

	target := storages.SelectedFile{
		Selection: claimed.getWriteSelection(),
		Reference: storages.StoredFileReference{
			StorageID: claimed.StorageID,
			FileName:  fileName,
		},
	}
	receipt, err := s.storages.WriteSelectedFile(copyCtx, target, source)
	if err != nil && source.GetFirstReadError() != nil {
		return false, fmt.Errorf("%w: %w", errCopySourceRead, source.GetFirstReadError())
	}

	if err != nil {
		return false, fmt.Errorf("%w: %w", errCopyTargetWrite, err)
	}

	return s.publishCopy(context.WithoutCancel(copyCtx), claimed, attempt, copyPublication{
		receipt:  receipt,
		fileName: fileName,
	})
}

type copyPublication struct {
	receipt  storages.WriteReceipt
	fileName string
}

// The copy is stored only while its attempt is current and its selection still names the storage in
// the config's list. Otherwise the receipt stays unspent and the deletion queue removes the
// written file; a copy whose selection went away, because the list was cleared, waits as pending.
func (s *Service) publishCopy(
	ctx context.Context,
	claimed claimedCopy,
	attempt copyAttempt,
	publication copyPublication,
) (bool, error) {
	isStored := false

	err := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		isStored = false

		if _, err := s.configs.LockAndGetLogicalBackupConfig(ctx, claimed.DatabaseID); err != nil {
			if errors.Is(err, config.ErrDatabaseNotFound) {
				return nil
			}

			return err
		}

		_, isCurrent, err := s.copies.getCopyingForUpdate(ctx, attempt)
		if err != nil || !isCurrent {
			return err
		}

		isSelected, err := s.configs.IsConfigStorageSelected(ctx, claimed.ConfigStorageID)
		if err != nil {
			return err
		}

		if !isSelected {
			return s.copies.returnToPending(ctx, attempt)
		}

		if err := s.storages.ConfirmFileWrites(ctx, []storages.WriteReceipt{publication.receipt}); err != nil {
			return err
		}

		isStored, err = s.copies.store(ctx, attempt, publication.fileName, s.clock.Now().UTC())

		return err
	})

	return isStored, err
}

func getJitteredCopyDelay(delay time.Duration) time.Duration {
	return delay/2 + time.Duration(rand.Int64N(int64(delay/2)+1))
}

func newPlannedCopy(backupID uuid.UUID, configStorage config.ConfigStorage, now time.Time) BackupCopy {
	return BackupCopy{
		ID:              uuid.New(),
		BackupID:        backupID,
		StorageID:       configStorage.StorageID,
		ConfigStorageID: configStorage.ID,
		FileName:        "",
		Status:          CopyStatusPending,
		AttemptCount:    0,
		NextAttemptAt:   now,
		LastFailedAt:    nil,
		LastError:       nil,
		StoredAt:        nil,
		CreatedAt:       now,
	}
}
