package logical

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/storages"
)

// A copy in any status counts. A save after the list was cleared drops the ones it does not list again.
func (s *Service) ListStorageIDsHoldingCopies(ctx context.Context, databaseID uuid.UUID) ([]uuid.UUID, error) {
	return s.copies.listStorageIDsOfDatabase(ctx, databaseID)
}

// The completed backups left without a stored copy go too. It refuses while a running backup writes into a dropped storage or a restore
// of the database runs. A running backup that writes elsewhere stays: its primary copy is not stored
// yet. The attempts that copy into a dropped storage stop once the removal commits.
func (s *Service) RemoveCopiesInDroppedStorages(
	ctx context.Context,
	databaseID uuid.UUID,
	droppedStorageIDs []uuid.UUID,
) ([]storages.StoredFileReference, error) {
	if len(droppedStorageIDs) == 0 {
		return nil, nil
	}

	// A restore start holds a key share lock on its backup's row until it commits, so this lock waits
	// for a restore that is being inserted and the check below sees it.
	if _, err := s.repository.lockAndListBackupIDsOfDatabase(ctx, databaseID); err != nil {
		return nil, err
	}

	isDumpRunning, err := s.copies.isDumpRunningInto(ctx, databaseID, droppedStorageIDs)
	if err != nil {
		return nil, err
	}

	if isDumpRunning {
		return nil, ErrStorageChangeBackupRunning
	}

	isRestoreRunning, err := s.restores.IsRestoreRunningForDatabase(ctx, databaseID)
	if err != nil {
		return nil, err
	}

	if isRestoreRunning {
		return nil, ErrStorageChangeRestoreRunning
	}

	var droppedCopyIDs []uuid.UUID
	for _, storageID := range droppedStorageIDs {
		storageCopies, err := s.copies.listByDatabaseAndStorage(ctx, databaseID, storageID)
		if err != nil {
			return nil, err
		}

		for _, storageCopy := range storageCopies {
			droppedCopyIDs = append(droppedCopyIDs, storageCopy.ID)
		}
	}

	droppedCopies, err := s.copies.deleteByIDs(ctx, droppedCopyIDs)
	if err != nil {
		return nil, err
	}

	if err := s.cancelCopyingAfterCommit(ctx, droppedCopies); err != nil {
		return nil, err
	}

	orphanedBackupIDs, err := s.copies.listCompletedBackupIDsWithoutStoredCopy(ctx, databaseID)
	if err != nil {
		return nil, err
	}

	orphanedBackups, err := s.deleteBackupRecords(ctx, orphanedBackupIDs)
	if err != nil {
		return nil, err
	}

	removedFiles := LogicalBackup{Copies: droppedCopies}.getStoredCopyFiles()
	for _, orphanedBackup := range orphanedBackups {
		removedFiles = append(removedFiles, orphanedBackup.getStoredCopyFiles()...)
	}

	return removedFiles, nil
}

// The copies a storage held before it left a cleared list move to its new selection.
func (s *Service) PlanCopiesInAddedStorages(
	ctx context.Context,
	databaseID uuid.UUID,
	addedStorages []config.ConfigStorage,
) error {
	if len(addedStorages) == 0 {
		return nil
	}

	now := s.clock.Now().UTC()

	for _, addedStorage := range addedStorages {
		err := s.copies.reassignSelection(ctx, databaseID, addedStorage.StorageID, addedStorage.ID)
		if err != nil {
			return err
		}

		err = s.copies.insertMissingForStorage(ctx, databaseID, addedStorage.StorageID, addedStorage.ID, now)
		if err != nil {
			return err
		}
	}

	return database.AfterCommit(ctx, func(context.Context) {
		s.wakeCopyDelivery()
	})
}

// Each stopped copy returns to pending and waits until its storage is listed again.
func (s *Service) StopCopyingAfterCommit(ctx context.Context, databaseID uuid.UUID) error {
	copyingIDs, err := s.copies.listCopyingIDsOfDatabase(ctx, databaseID)
	if err != nil {
		return err
	}

	if len(copyingIDs) == 0 {
		return nil
	}

	return database.AfterCommit(ctx, func(context.Context) {
		for _, copyID := range copyingIDs {
			s.cancellations.Cancel(copyID)
		}
	})
}
