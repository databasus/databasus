package chains

import (
	"context"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/storages"
)

type (
	removedFilesKey struct{}
	removedFiles    struct {
		references []storages.StoredFileReference
	}
)

// PlanStorageRemoval reads the catalog and changes nothing. The caller holds the locks of a save of
// the list, so the plan stays valid for ApplyStorageRemoval in the same transaction.
func (s *Service) PlanStorageRemoval(
	ctx context.Context,
	removal catalog.StorageRemoval,
) (StorageRemovalPlan, error) {
	if len(removal.RemovedStorageIDs) == 0 {
		return StorageRemovalPlan{Removal: removal}, nil
	}

	removalCatalog, err := s.loadStorageRemovalCatalog(ctx, removal)
	if err != nil {
		return StorageRemovalPlan{}, err
	}

	return planStorageRemoval(removal, removalCatalog), nil
}

func (s *Service) loadStorageRemovalCatalog(
	ctx context.Context,
	removal catalog.StorageRemoval,
) (storageRemovalCatalog, error) {
	var removalCatalog storageRemovalCatalog
	var err error

	if removalCatalog.RemovedCopies.Backups, err = s.copies.Backups.FindInRemovedStorages(ctx, removal); err != nil {
		return storageRemovalCatalog{}, err
	}
	if removalCatalog.RemovedCopies.WalSegments, err = s.copies.WalSegments.FindInRemovedStorages(
		ctx, removal,
	); err != nil {
		return storageRemovalCatalog{}, err
	}
	if removalCatalog.RemovedCopies.HistoryFiles, err = s.copies.WalHistoryFiles.FindInRemovedStorages(
		ctx, removal,
	); err != nil {
		return storageRemovalCatalog{}, err
	}

	if removalCatalog.Backups, err = s.backupRepository.FindAllByDatabase(ctx, removal.DatabaseID); err != nil {
		return storageRemovalCatalog{}, err
	}
	if removalCatalog.BackupIDsLosingCopies, err = s.repository.FindCompletedBackupIDsLosingStoredCopies(
		ctx, removal,
	); err != nil {
		return storageRemovalCatalog{}, err
	}
	if removalCatalog.WalSegmentsLosingCopies, err = s.repository.FindWalSegmentsLosingStoredCopies(
		ctx, removal,
	); err != nil {
		return storageRemovalCatalog{}, err
	}
	if removalCatalog.HistoryFilesLosingCopies, err = s.repository.FindHistoryFilesLosingStoredCopies(
		ctx, removal,
	); err != nil {
		return storageRemovalCatalog{}, err
	}

	return removalCatalog, nil
}

// ApplyStorageRemoval deletes what the plan names in the caller's transaction, whole and without the
// WAL byte budget of retention: a partial removal would leave an artifact without a stored copy.
// It records no file deletion itself. It returns the files of every deleted copy, so the caller
// requests their deletion scoped to the database and its workspace. Copy attempts of the deleted
// copies stop once the transaction commits.
func (s *Service) ApplyStorageRemoval(
	ctx context.Context,
	plan StorageRemovalPlan,
) ([]storages.StoredFileReference, error) {
	captured := &removedFiles{}
	ctx = context.WithValue(ctx, removedFilesKey{}, captured)

	for _, backup := range plan.Backups {
		if err := s.deleteBackupArtifactAndRow(ctx, backup); err != nil {
			return nil, err
		}
	}

	for _, segment := range plan.WalSegments {
		if err := s.deleteWalSegment(ctx, segment); err != nil {
			return nil, err
		}
	}

	for _, historyFile := range plan.HistoryFiles {
		if err := s.deleteHistoryFile(ctx, historyFile); err != nil {
			return nil, err
		}
	}

	if err := s.deleteCopiesInRemovedStorages(ctx, plan.Removal); err != nil {
		return nil, err
	}

	return captured.references, nil
}

func (s *Service) deleteCopiesInRemovedStorages(ctx context.Context, removal catalog.StorageRemoval) error {
	if len(removal.RemovedStorageIDs) == 0 {
		return nil
	}

	backupCopies, err := s.copies.Backups.DeleteInRemovedStorages(ctx, removal)
	if err != nil {
		return err
	}
	if err := s.forgetDeletedCopies(ctx, catalog.GetStoredFilesOfCopies(backupCopies),
		catalog.GetCopyingIDs(backupCopies)); err != nil {
		return err
	}

	segmentCopies, err := s.copies.WalSegments.DeleteInRemovedStorages(ctx, removal)
	if err != nil {
		return err
	}
	if err := s.forgetDeletedCopies(ctx, catalog.GetStoredFilesOfCopies(segmentCopies),
		catalog.GetCopyingIDs(segmentCopies)); err != nil {
		return err
	}

	historyCopies, err := s.copies.WalHistoryFiles.DeleteInRemovedStorages(ctx, removal)
	if err != nil {
		return err
	}

	return s.forgetDeletedCopies(ctx, catalog.GetStoredFilesOfCopies(historyCopies),
		catalog.GetCopyingIDs(historyCopies))
}

func (s *Service) forgetDeletedCopies(
	ctx context.Context,
	references []storages.StoredFileReference,
	copyingIDs []uuid.UUID,
) error {
	if err := s.requestFileDeletions(ctx, references); err != nil {
		return err
	}

	return s.copies.Attempts.CancelAfterCommit(ctx, copyingIDs)
}

// PlanCopiesInAddedStorages gives every added storage a copy of each stored artifact of the database
// and wakes the copy worker once the caller's transaction commits.
func (s *Service) PlanCopiesInAddedStorages(
	ctx context.Context,
	addedStorages []catalog.AddedStorage,
	now time.Time,
) error {
	for _, addedStorage := range addedStorages {
		if err := s.repository.PlanCopiesInAddedStorage(ctx, addedStorage, now); err != nil {
			return err
		}
	}

	return database.AfterCommit(ctx, func(context.Context) {
		s.copies.DeliveryWake.Wake()
	})
}

func (s *Service) ListStorageIDsHoldingCopies(ctx context.Context, databaseID uuid.UUID) ([]uuid.UUID, error) {
	return s.repository.ListStorageIDsHoldingCopies(ctx, databaseID)
}

func (s *Service) HasDatabaseHistory(ctx context.Context, databaseID uuid.UUID) (bool, error) {
	return s.repository.HasDatabaseHistory(ctx, databaseID)
}
