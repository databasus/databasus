package configsave

import (
	"context"

	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/storages"
)

// A dropped storage loses its copies, and a completed backup left without a stored copy goes with them. An added
// storage gets a new selection and copies of the completed backups. Clearing the list
// keeps every copy until the next assignment, which compares itself with the storages holding copies.
func (s *Service) saveLogicalBackupConfig(
	ctx context.Context,
	scope saveScope,
	savedConfig config.LogicalBackupConfig,
) (config.AnyBackupConfig, error) {
	savedConfig.NotificationTriggers = config.NormalizeTriggers(savedConfig.NotificationTriggers)

	err := savedConfig.Validate()
	if err != nil {
		return nil, err
	}

	err = s.transactor.Transaction(ctx, func(ctx context.Context) error {
		if err := s.databases.LockDatabaseForBackup(ctx, savedConfig.DatabaseID); err != nil {
			return err
		}
		if err := s.repository.LockDatabaseConfig(ctx, savedConfig.DatabaseID); err != nil {
			return err
		}
		previousConfig, _, err := s.repository.GetBackupConfig(ctx, savedConfig.DatabaseID, config.ForUpdateRowLock)
		if err != nil {
			return err
		}

		err = s.checkStoragesInWorkspace(ctx, savedConfig.GetStorageIDs(), scope.WorkspaceID)
		if err != nil {
			return err
		}

		if err := s.removeDroppedStorages(ctx, scope, previousConfig, savedConfig); err != nil {
			return err
		}

		savedConfig, err = s.repository.UpsertLogical(ctx, savedConfig)
		if err != nil {
			return err
		}

		err = s.logicalBackups.PlanCopiesInAddedStorages(
			ctx,
			savedConfig.DatabaseID,
			getAddedStorages(previousConfig.Storages, savedConfig.Storages),
		)
		if err != nil {
			return err
		}

		if len(savedConfig.Storages) == 0 && len(previousConfig.Storages) > 0 {
			return s.logicalBackups.StopCopyingAfterCommit(ctx, savedConfig.DatabaseID)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return savedConfig, nil
}

// The save never contacts a dropped storage.
func (s *Service) removeDroppedStorages(
	ctx context.Context,
	scope saveScope,
	previousConfig config.BackupConfig,
	savedConfig config.LogicalBackupConfig,
) error {
	if len(savedConfig.Storages) == 0 {
		return nil
	}

	currentStorageIDs := previousConfig.GetStorageIDs()
	if len(currentStorageIDs) == 0 {
		holdingStorageIDs, err := s.logicalBackups.ListStorageIDsHoldingCopies(ctx, savedConfig.DatabaseID)
		if err != nil {
			return err
		}

		currentStorageIDs = holdingStorageIDs
	}

	droppedStorageIDs := getRemovedStorageIDs(currentStorageIDs, savedConfig.Storages)

	if len(droppedStorageIDs) == 0 {
		return nil
	}

	removedFiles, err := s.logicalBackups.RemoveCopiesInDroppedStorages(ctx, savedConfig.DatabaseID, droppedStorageIDs)
	if err != nil {
		return err
	}

	return s.storages.RequestScopedFileDeletions(ctx, storages.FileDeletionRequest{
		References: removedFiles,
		Scope:      &storages.CleanupScope{DatabaseID: savedConfig.DatabaseID, WorkspaceID: scope.WorkspaceID},
	})
}
