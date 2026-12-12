package physical

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/backups/internal/physical/chains"
	"databasus-backend/internal/modules/storages"
)

type StorageRemovalRequest struct {
	DatabaseID        uuid.UUID
	WorkspaceID       uuid.UUID
	RemovedStorageIDs []uuid.UUID
	// UnfinishedWriteStorageIDs are the storages whose writes no catalog row names yet, such as the file
	// a stopped backup was still writing. Their files join the cleanup of the removal.
	UnfinishedWriteStorageIDs []uuid.UUID
}

// A copy in any status counts. A save after the list was cleared removes the ones it does not list
// again.
func (s *Service) ListStorageIDsHoldingCopies(ctx context.Context, databaseID uuid.UUID) ([]uuid.UUID, error) {
	return s.chains.ListStorageIDsHoldingCopies(ctx, databaseID)
}

// RemoveStorages applies the removal plan in the caller's transaction and requests the deletion of
// every removed file in the database's cleanup. It refuses while a restore set of the database
// downloads and the removal deletes copies. A backup or WAL streamer writing into a removed storage
// does not block it: it stops once the save commits, through the plan's running backups and
// SavedConfigReaction.
func (s *Service) RemoveStorages(
	ctx context.Context,
	request StorageRemovalRequest,
) (chains.StorageRemovalPlan, error) {
	plan, err := s.chains.PlanStorageRemoval(ctx, catalog.StorageRemoval{
		DatabaseID:        request.DatabaseID,
		RemovedStorageIDs: request.RemovedStorageIDs,
	})
	if err != nil {
		return chains.StorageRemovalPlan{}, err
	}

	// The save holds the config row FOR UPDATE, which waits for a stream start holding it FOR KEY SHARE,
	// so a stream that selected its restore set from the current catalog is registered by now.
	if plan.IsRemovingCopies() && s.restoreTokenService.IsStreamRunning(request.DatabaseID) {
		return chains.StorageRemovalPlan{}, ErrStorageRemovalRestoreStreamRunning
	}

	removedFiles, err := s.chains.ApplyStorageRemoval(ctx, plan)
	if err != nil {
		return chains.StorageRemovalPlan{}, err
	}

	unfinishedFiles, err := s.listUnfinishedWrites(ctx, request)
	if err != nil {
		return chains.StorageRemovalPlan{}, err
	}

	err = s.storages.RequestScopedFileDeletions(ctx, storages.FileDeletionRequest{
		References: getDistinctFiles(append(removedFiles, unfinishedFiles...)),
		Scope:      &storages.CleanupScope{DatabaseID: request.DatabaseID, WorkspaceID: request.WorkspaceID},
	})
	if err != nil {
		return chains.StorageRemovalPlan{}, err
	}

	return plan, nil
}

func (s *Service) listUnfinishedWrites(
	ctx context.Context,
	request StorageRemovalRequest,
) ([]storages.StoredFileReference, error) {
	if len(request.UnfinishedWriteStorageIDs) == 0 {
		return nil, nil
	}

	pendingFiles, err := s.storages.GetPendingFileReferences(ctx, request.DatabaseID.String()+"-")
	if err != nil {
		return nil, err
	}

	var unfinishedFiles []storages.StoredFileReference
	for _, pendingFile := range pendingFiles {
		if slices.Contains(request.UnfinishedWriteStorageIDs, pendingFile.StorageID) {
			pendingFile.IsUnpublished = true
			unfinishedFiles = append(unfinishedFiles, pendingFile)
		}
	}

	return unfinishedFiles, nil
}

func getDistinctFiles(references []storages.StoredFileReference) []storages.StoredFileReference {
	distinctFiles := make([]storages.StoredFileReference, 0, len(references))
	for _, reference := range references {
		if !slices.Contains(distinctFiles, reference) {
			distinctFiles = append(distinctFiles, reference)
		}
	}

	return distinctFiles
}

// PlanCopiesInAddedStorages gives every added storage a copy of each stored artifact of the database.
// The copies it already holds move to its new selection, and the copy worker wakes once the save
// commits.
func (s *Service) PlanCopiesInAddedStorages(
	ctx context.Context,
	databaseID uuid.UUID,
	addedStorages []config.ConfigStorage,
) error {
	if len(addedStorages) == 0 {
		return nil
	}

	plannedStorages := make([]catalog.AddedStorage, 0, len(addedStorages))
	for _, addedStorage := range addedStorages {
		plannedStorages = append(plannedStorages, catalog.AddedStorage{
			DatabaseID:      databaseID,
			StorageID:       addedStorage.StorageID,
			ConfigStorageID: addedStorage.ID,
		})
	}

	return s.chains.PlanCopiesInAddedStorages(ctx, plannedStorages, s.clock.Now().UTC())
}

func (s *Service) HasContinuableChain(
	ctx context.Context,
	databaseID uuid.UUID,
	historyGeneration int64,
) (bool, error) {
	return s.chains.HasContinuableChain(ctx, databaseID, historyGeneration)
}

func (s *Service) HasHistory(ctx context.Context, databaseID uuid.UUID) (bool, error) {
	return s.chains.HasDatabaseHistory(ctx, databaseID)
}
