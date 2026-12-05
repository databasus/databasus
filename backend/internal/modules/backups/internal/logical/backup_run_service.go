package logical

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/pipeline"
	"databasus-backend/internal/modules/backups/internal/runcontext"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/storages"
)

const logicalBackupProgressInterval = 5 * time.Second

// runBackup dumps the database and publishes the backup, then sends the
// notification and publishes BackupCompleted. Every exit writes the backup's terminal state.
func (s *Service) runBackup(runCtx context.Context, backup LogicalBackup, backupDatabase databases.Database) {
	startedAt := s.clock.Now()

	// A stop must not cut this read short: without the config a failure cannot send its notification,
	// and the stop reaches the very next step anyway.
	backupConfig, err := s.configs.GetLogicalBackupConfig(context.WithoutCancel(runCtx), backup.DatabaseID)
	if err != nil {
		s.failBackup(runCtx, backup, backupDatabase, nil, startedAt, err)

		return
	}

	primaryCopy, hasPrimaryCopy := backup.getPrimaryCopy()
	if !hasPrimaryCopy {
		s.failBackup(runCtx, backup, backupDatabase, &backupConfig, startedAt, errPrimaryCopyMissing)

		return
	}

	result, err := s.pipeline.RunBackup(runCtx, pipeline.BackupSpec{
		BackupID:     backup.ID,
		DatabaseID:   backup.DatabaseID,
		DatabaseType: backupDatabase.Type,
		StorageID:    primaryCopy.StorageID,
		FileName:     primaryCopy.FileName,
		IsEncrypted:  backupConfig.Encryption == config.EncryptionEncrypted,
		OnProgress: func(storedSizeMb float64) {
			s.recordProgress(runCtx, backup, storedSizeMb, startedAt)
		},
		ProgressInterval: logicalBackupProgressInterval,
		Logger:           s.logger,
	})
	if errors.Is(err, runcontext.ErrBackupCancelled) {
		s.cancelBackup(runCtx, backup, startedAt)

		return
	}

	if err != nil {
		s.failBackup(runCtx, backup, backupDatabase, &backupConfig, startedAt, err)

		return
	}

	completedBackup, err := s.publishBackup(runCtx, backup, result, startedAt)
	if err != nil {
		s.failBackup(runCtx, backup, backupDatabase, &backupConfig, startedAt, err)

		return
	}

	s.logger.InfoContext(runCtx, "logical backup completed",
		slog.Float64("size_mb", completedBackup.BackupSizeMb),
		slog.Int64("duration_ms", completedBackup.BackupDurationMs),
	)

	s.notifyBackupOutcome(
		runCtx,
		completedBackup,
		backupDatabase,
		backupConfig,
		config.NotificationTriggerBackupSuccess,
	)
	s.publishBackupCompleted(runCtx, completedBackup)
}

func (s *Service) recordProgress(
	runCtx context.Context,
	backup LogicalBackup,
	storedSizeMb float64,
	startedAt time.Time,
) {
	_, err := s.repository.updateProgress(runCtx, backup.ID, storedSizeMb, s.getDurationMs(startedAt))
	if err != nil && runCtx.Err() == nil {
		s.logger.ErrorContext(runCtx, "failed to record the progress of the logical backup", slog.Any("error", err))
	}
}

// The receipt, the completion, the planned copies and the success on the database commit in one
// transaction. A database deleted while the backup ran fails the publication instead
// of keeping the backup's row.
func (s *Service) publishBackup(
	runCtx context.Context,
	backup LogicalBackup,
	result pipeline.BackupResult,
	startedAt time.Time,
) (LogicalBackup, error) {
	completedBackup := backup
	completedBackup.Status = StatusCompleted
	completedBackup.BackupSizeMb = result.StoredSizeMb
	completedBackup.BackupRawDbSizeMb = result.RawDatabaseSizeMb
	completedBackup.BackupLargestIndexSizesMb = pq.Float64Array(result.LargestIndexSizesMb)
	completedBackup.BackupDurationMs = s.getDurationMs(startedAt)
	completedBackup.TimescaledbVersion = result.TimescaledbVersion
	completedBackup.DatabaseVersion = result.DatabaseVersion

	if result.EncryptionHeader != nil {
		completedBackup.Encryption = config.EncryptionEncrypted
		completedBackup.EncryptionSalt = &result.EncryptionHeader.Salt
		completedBackup.EncryptionIV = &result.EncryptionHeader.Nonce
	}

	err := s.transactor.Transaction(context.WithoutCancel(runCtx), func(ctx context.Context) error {
		backupConfig, err := s.configs.LockAndGetLogicalBackupConfig(ctx, completedBackup.DatabaseID)
		if err != nil {
			return err
		}

		err = s.storages.ConfirmFileWrites(ctx, []storages.WriteReceipt{result.Receipt})
		if err != nil {
			return err
		}

		isCompleted, err := s.repository.complete(ctx, completion{
			backupID:            completedBackup.ID,
			sizeMb:              completedBackup.BackupSizeMb,
			rawDatabaseSizeMb:   completedBackup.BackupRawDbSizeMb,
			largestIndexSizesMb: completedBackup.BackupLargestIndexSizesMb,
			durationMs:          completedBackup.BackupDurationMs,
			encryption:          completedBackup.Encryption,
			encryptionSalt:      completedBackup.EncryptionSalt,
			encryptionIV:        completedBackup.EncryptionIV,
			timescaledbVersion:  completedBackup.TimescaledbVersion,
			databaseVersion:     completedBackup.DatabaseVersion,
		})
		if err != nil {
			return err
		}

		if !isCompleted {
			return errBackupNoLongerRunning
		}

		now := s.clock.Now().UTC()

		completedBackup.Copies, err = s.storeCopiesOfCompletedBackup(ctx, completedBackup, backupConfig, now)
		if err != nil {
			return err
		}

		return s.databases.RecordBackupSuccess(ctx, completedBackup.DatabaseID, now)
	})
	if err != nil {
		return LogicalBackup{}, err
	}

	s.wakeCopyDelivery()

	return completedBackup, nil
}

// The caller holds the config's lock, which a save of the list takes too,
// so the save either commits first and is seen here, or waits and sees the planned copies.
func (s *Service) storeCopiesOfCompletedBackup(
	ctx context.Context,
	completedBackup LogicalBackup,
	backupConfig config.LogicalBackupConfig,
	now time.Time,
) ([]BackupCopy, error) {
	if err := s.copies.storePrimary(ctx, completedBackup.ID, now); err != nil {
		return nil, err
	}

	copies := make([]BackupCopy, 0, len(backupConfig.Storages))
	for _, backupCopy := range completedBackup.Copies {
		backupCopy.Status = CopyStatusStored
		backupCopy.StoredAt = &now
		copies = append(copies, backupCopy)
	}

	var plannedCopies []BackupCopy
	for _, configStorage := range backupConfig.Storages {
		if slices.ContainsFunc(copies, func(backupCopy BackupCopy) bool {
			return backupCopy.StorageID == configStorage.StorageID
		}) {
			continue
		}

		plannedCopies = append(plannedCopies, newPlannedCopy(completedBackup.ID, configStorage, now))
	}

	if err := s.copies.insert(ctx, plannedCopies); err != nil {
		return nil, err
	}

	return append(copies, plannedCopies...), nil
}

// failBackup records the failure on the database and on the backup, discards the backup's files and
// sends the notification. backupConfig is nil when the config could not be read, which sends none.
func (s *Service) failBackup(
	runCtx context.Context,
	backup LogicalBackup,
	backupDatabase databases.Database,
	backupConfig *config.LogicalBackupConfig,
	startedAt time.Time,
	cause error,
) {
	ctx := context.WithoutCancel(runCtx)
	failMessage := cause.Error()

	s.logger.ErrorContext(ctx, "logical backup failed", slog.Any("error", cause))

	err := s.databases.RecordBackupFailure(ctx, backup.DatabaseID, failMessage)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to record the backup error on the database", slog.Any("error", err))
	}

	err = s.endBackupAndDiscardFiles(ctx, backup, func(ctx context.Context) (bool, error) {
		return s.repository.fail(ctx, backup.ID, failMessage, s.getDurationMs(startedAt))
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to record the failed logical backup", slog.Any("error", err))
	}

	if backupConfig == nil {
		return
	}

	notificationMessage := s.describeFailureForNotification(ctx, cause)
	failedBackup := backup
	failedBackup.Status = StatusFailed
	failedBackup.FailMessage = &notificationMessage

	s.notifyBackupOutcome(ctx, failedBackup, backupDatabase, *backupConfig, config.NotificationTriggerBackupFailed)
}

func (s *Service) cancelBackup(runCtx context.Context, backup LogicalBackup, startedAt time.Time) {
	ctx := context.WithoutCancel(runCtx)

	s.logger.WarnContext(ctx, "logical backup cancelled on request")

	err := s.endBackupAndDiscardFiles(ctx, backup, func(ctx context.Context) (bool, error) {
		return s.repository.cancel(ctx, backup.ID, s.getDurationMs(startedAt))
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to record the cancelled logical backup", slog.Any("error", err))
	}
}

// One transaction, so a failed or cancelled backup has no copies. A backup that is no longer running keeps its state and its files.
func (s *Service) endBackupAndDiscardFiles(
	ctx context.Context,
	backup LogicalBackup,
	writeTerminalState func(ctx context.Context) (bool, error),
) error {
	return s.transactor.Transaction(ctx, func(ctx context.Context) error {
		isEnded, err := writeTerminalState(ctx)
		if err != nil || !isEnded {
			return err
		}

		return s.discardCopiesOfEndedBackups(ctx, []uuid.UUID{backup.ID})
	})
}

// Every file the copies name is deleted, written or not: the dump may have reached the storage before
// another stage failed.
func (s *Service) discardCopiesOfEndedBackups(ctx context.Context, backupIDs []uuid.UUID) error {
	discardedCopies, err := s.copies.deleteByBackupIDs(ctx, backupIDs)
	if err != nil {
		return err
	}

	if len(discardedCopies) == 0 {
		return nil
	}

	return s.storages.RequestFileDeletions(ctx, getStoredFilesOfCopies(discardedCopies))
}

func (s *Service) publishBackupCompleted(ctx context.Context, backup LogicalBackup) {
	for _, handler := range s.completedBackupHandlers {
		err := handler(ctx, BackupCompleted{BackupID: backup.ID, DatabaseID: backup.DatabaseID})
		if err != nil {
			s.logger.ErrorContext(ctx, "a handler of the completed logical backup failed", slog.Any("error", err))
		}
	}
}

func (s *Service) getDurationMs(startedAt time.Time) int64 {
	return s.clock.Now().Sub(startedAt).Milliseconds()
}
