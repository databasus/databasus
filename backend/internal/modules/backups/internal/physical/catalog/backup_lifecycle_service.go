package catalog

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/storages"
)

type BackupLifecycleDeps struct {
	Configs        *config.Service
	Backups        *BackupRepository
	SourceClusters *SourceClusters
	Copies         *Copies
	Databases      databases.Module
	Storages       storages.Module
	Transactor     *database.Transactor
	Clock          clock.Source
}

type BackupLifecycle struct {
	configs        *config.Service
	backups        *BackupRepository
	sourceClusters *SourceClusters
	copies         *Copies
	databases      databases.Module
	storages       storages.Module
	transactor     *database.Transactor
	clock          clock.Source

	completedHandlers []BackupCompletedHandler
}

func NewBackupLifecycle(deps BackupLifecycleDeps) *BackupLifecycle {
	return &BackupLifecycle{
		configs:           deps.Configs,
		backups:           deps.Backups,
		sourceClusters:    deps.SourceClusters,
		copies:            deps.Copies,
		databases:         deps.Databases,
		storages:          deps.Storages,
		transactor:        deps.Transactor,
		clock:             deps.Clock,
		completedHandlers: nil,
	}
}

// SubscribeToBackupCompleted adds a handler after the ones subscribed before it. internal/app
// subscribes while it builds the application.
func (s *BackupLifecycle) SubscribeToBackupCompleted(handler BackupCompletedHandler) {
	s.completedHandlers = append(s.completedHandlers, handler)
}

// Start inserts the running backup with the copy its attempt writes, in the storage that is primary
// when it starts.
func (s *BackupLifecycle) Start(ctx context.Context, backup *Backup, attemptCopy *BackupCopy) (bool, error) {
	var isInserted bool
	err := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		if err := s.configs.CheckStoragePublication(
			ctx,
			config.StoragePublication{
				DatabaseID:      backup.DatabaseID,
				ConfigStorageID: attemptCopy.ConfigStorageID,
				Generation:      backup.HistoryGeneration,
			},
		); err != nil {
			return err
		}

		sourceCluster, err := s.sourceClusters.GetCurrent(ctx, backup.DatabaseID)
		if err != nil {
			return err
		}

		backup.SourceClusterID = sourceCluster.ID
		backup.Status = BackupStatusInProgress
		isInserted, err = s.backups.InsertRunning(ctx, backup)
		if err != nil || !isInserted {
			return err
		}

		attemptCopy.BackupID = backup.ID
		attemptCopy.Status = CopyStatusPending
		attemptCopy.NextAttemptAt = backup.CreatedAt
		attemptCopy.CreatedAt = backup.CreatedAt

		return s.copies.Backups.Insert(ctx, attemptCopy)
	})
	return isInserted, err
}

// Complete publishes the backup. An incremental whose parent is gone ends canceled instead and
// returns ErrIncrementalParentDeleted.
func (s *BackupLifecycle) Complete(
	ctx context.Context,
	backup *Backup,
	receipts []storages.WriteReceipt,
) (bool, error) {
	return s.transition(ctx, backupTransition{Backup: backup, Receipts: receipts, Status: BackupStatusCompleted})
}

func (s *BackupLifecycle) Fail(ctx context.Context, backup *Backup) (bool, error) {
	return s.transition(ctx, backupTransition{Backup: backup, Status: BackupStatusError})
}

func (s *BackupLifecycle) MarkChainBroken(ctx context.Context, backup *Backup) (bool, error) {
	return s.transition(ctx, backupTransition{Backup: backup, Status: BackupStatusChainBroken})
}

func (s *BackupLifecycle) Cancel(ctx context.Context, backup *Backup) (bool, error) {
	backup.ErrorReason = new(BackupErrorCanceledByUser)
	backup.FailMessage = new(context.Canceled.Error())
	backup.CompletedAt = new(s.clock.Now())
	return s.transition(ctx, backupTransition{Backup: backup, Status: BackupStatusCanceled})
}

func (s *BackupLifecycle) FailLeftInProgress(ctx context.Context) error {
	backups, err := s.backups.FindAllRunning(ctx)
	if err != nil {
		return err
	}
	for _, backup := range backups {
		backup.ErrorReason = new(BackupErrorApplicationRestart)
		backup.FailMessage = new(
			"Backup was interrupted by an application restart and marked failed. Trigger a new backup.",
		)
		backup.CompletedAt = new(s.clock.Now())
		if _, err := s.Fail(ctx, backup); err != nil {
			return err
		}
	}
	return nil
}

type backupTransition struct {
	Backup   *Backup
	Receipts []storages.WriteReceipt
	Status   BackupStatus
}

func (s *BackupLifecycle) transition(ctx context.Context, spec backupTransition) (bool, error) {
	var isChanged, isPublished, isParentDeleted bool
	err := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		var err error
		switch spec.Status {
		case BackupStatusCompleted:
			err = s.transactor.Transaction(ctx, func(ctx context.Context) error {
				return s.publish(ctx, spec)
			})
			if err == nil {
				isChanged, isPublished = true, true
				return nil
			}

			if errors.Is(err, ErrIncrementalParentDeleted) {
				isParentDeleted = true
				isChanged, err = s.cancelWithoutParent(ctx, spec.Backup)
			} else if !isBackupUnpublishable(err) {
				return err
			}
		case BackupStatusError:
			isChanged, err = s.backups.MarkFailed(ctx, spec.Backup)
		case BackupStatusChainBroken:
			isChanged, err = s.backups.MarkChainBroken(ctx, spec.Backup)
		case BackupStatusCanceled:
			isChanged, err = s.backups.MarkCanceled(ctx, spec.Backup)
		case BackupStatusInProgress:
			panic("terminal backup transition requires a terminal status")
		}

		if err != nil && !isBackupUnpublishable(err) {
			return err
		}

		references, err := s.deleteCopies(ctx, spec.Backup.ID)
		if err != nil {
			return err
		}

		return s.storages.RequestFileDeletions(ctx, references)
	})
	if err == nil && isPublished {
		s.copies.DeliveryWake.Wake()
	}

	if err == nil && isParentDeleted {
		return isChanged, ErrIncrementalParentDeleted
	}

	return isChanged, err
}

func (s *BackupLifecycle) cancelWithoutParent(ctx context.Context, backup *Backup) (bool, error) {
	backup.Status = BackupStatusCanceled
	backup.ErrorReason = new(BackupErrorCanceledByUser)
	backup.FailMessage = new("the parent backup was deleted before the incremental backup finished")

	return s.backups.MarkCanceled(ctx, backup)
}

func (s *BackupLifecycle) publish(ctx context.Context, spec backupTransition) error {
	attemptCopy, isFound, err := s.copies.Backups.FindAttemptByBackupID(ctx, spec.Backup.ID)
	if err != nil {
		return err
	}

	if !isFound {
		return errBackupSuperseded
	}

	if err := s.configs.CheckStoragePublication(
		ctx,
		config.StoragePublication{
			DatabaseID:      spec.Backup.DatabaseID,
			ConfigStorageID: attemptCopy.ConfigStorageID,
			Generation:      spec.Backup.HistoryGeneration,
		},
	); err != nil {
		return err
	}

	if err := s.requireParent(ctx, spec.Backup); err != nil {
		return err
	}

	if err := s.databases.RecordBackupSuccess(ctx, spec.Backup.DatabaseID, spec.Backup.CreatedAt); err != nil {
		return err
	}

	isCompleted, err := s.backups.MarkCompleted(ctx, spec.Backup)
	if err != nil {
		return err
	}

	if !isCompleted {
		return errBackupSuperseded
	}

	attemptCopy.StoredAt = spec.Backup.CompletedAt
	isStored, err := s.copies.Backups.MarkStored(ctx, attemptCopy)
	if err != nil {
		return err
	}

	if !isStored {
		return errBackupSuperseded
	}

	if err := s.copies.Backups.PlanInListedStorages(ctx, spec.Backup.ID, s.clock.Now()); err != nil {
		return err
	}

	if err := s.storages.ConfirmFileWrites(ctx, spec.Receipts); err != nil {
		return err
	}

	return s.publishCompleted(ctx, spec.Backup)
}

func (s *BackupLifecycle) publishCompleted(ctx context.Context, backup *Backup) error {
	event := BackupCompleted{BackupID: backup.ID, DatabaseID: backup.DatabaseID, Kind: backup.Kind}
	for _, handler := range s.completedHandlers {
		if err := handler(ctx, event); err != nil {
			return fmt.Errorf("%w: backup %s: %w", ErrCompletedHandlerFailed, backup.ID, err)
		}
	}

	return nil
}

// requireParent runs under the fence's locks, which a storage list change also takes, so the
// parent cannot leave between this check and the publication.
func (s *BackupLifecycle) requireParent(ctx context.Context, backup *Backup) error {
	if backup.ParentBackupID == nil {
		return nil
	}

	parent, isFound, err := s.backups.FindByID(ctx, *backup.ParentBackupID)
	if err != nil {
		return err
	}

	if !isFound || parent.Status != BackupStatusCompleted {
		return ErrIncrementalParentDeleted
	}

	return nil
}

// deleteCopies removes the copies of a backup that ends without being published and returns their
// files for deletion.
func (s *BackupLifecycle) deleteCopies(
	ctx context.Context,
	backupID uuid.UUID,
) ([]storages.StoredFileReference, error) {
	deletedCopies, err := s.copies.Backups.DeleteByBackupID(ctx, backupID)
	if err != nil {
		return nil, err
	}

	return GetStoredFilesOfCopies(deletedCopies), nil
}

// isBackupUnpublishable answers true when the backup can no longer become completed: another
// transition ended its row, or its storage changed. Its files then only wait for deletion.
func isBackupUnpublishable(err error) bool {
	return errors.Is(err, errBackupSuperseded) || errors.Is(err, config.ErrStaleStoragePublication)
}
