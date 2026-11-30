package configsave

import (
	"context"
	"log/slog"
	"slices"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/physical"
)

type physicalSave struct {
	Config         config.PhysicalBackupConfig
	PreviousConfig *config.PhysicalBackupConfig
}

// physicalStorageListChange is the difference between the stored list and the saved one. A cleared
// list keeps every copy, so a later assignment compares itself with the storages holding copies.
type physicalStorageListChange struct {
	RemovedStorageIDs         []uuid.UUID
	UnfinishedWriteStorageIDs []uuid.UUID
	// IsAssignmentAfterClearing starts a new history: no WAL was archived while the list was empty, so
	// the stored chains cannot continue.
	IsAssignmentAfterClearing bool
}

// A removed storage takes its copies and every artifact left without a stored copy, by StorageRemovalPlan.
// An added storage gets a copy of every stored artifact. A reorder keeps every
// selection, so running work still publishes.
func (s *Service) savePhysicalBackupConfig(
	ctx context.Context,
	scope saveScope,
	savedConfig config.PhysicalBackupConfig,
) (config.AnyBackupConfig, error) {
	savedConfig.NotificationTriggers = config.NormalizeTriggers(savedConfig.NotificationTriggers)

	if err := savedConfig.Validate(); err != nil {
		return nil, err
	}

	err := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		save, err := s.preparePhysicalSave(ctx, savedConfig)
		if err != nil {
			return err
		}

		if err := s.checkStoragesInWorkspace(ctx, save.Config.GetStorageIDs(), scope.WorkspaceID); err != nil {
			return err
		}

		reaction, err := s.persistPhysicalSave(ctx, scope, save)
		if err != nil {
			return err
		}

		savedConfig = reaction.SavedConfig

		return s.registerPhysicalSaveReaction(ctx, reaction)
	})
	if err != nil {
		return nil, err
	}

	return savedConfig, nil
}

func (s *Service) preparePhysicalSave(
	ctx context.Context,
	savedConfig config.PhysicalBackupConfig,
) (physicalSave, error) {
	if err := s.repository.LockPhysicalHistory(ctx, savedConfig.DatabaseID); err != nil {
		return physicalSave{}, err
	}
	if err := s.databases.LockDatabaseForBackup(ctx, savedConfig.DatabaseID); err != nil {
		return physicalSave{}, err
	}
	if err := s.repository.LockDatabaseConfig(ctx, savedConfig.DatabaseID); err != nil {
		return physicalSave{}, err
	}
	if _, _, err := s.repository.GetBackupConfig(ctx, savedConfig.DatabaseID, config.ForUpdateRowLock); err != nil {
		return physicalSave{}, err
	}

	// A type change takes these locks too, so validation uses the type committed with this save.
	backupTypes, err := s.databases.GetPhysicalBackupTypes(ctx, []uuid.UUID{savedConfig.DatabaseID})
	if err != nil {
		return physicalSave{}, err
	}

	savedConfig.BackupType = backupTypes[savedConfig.DatabaseID]
	if err := savedConfig.Validate(); err != nil {
		return physicalSave{}, err
	}

	previousConfigs, err := s.repository.ListPhysical(ctx, []uuid.UUID{savedConfig.DatabaseID})
	if err != nil {
		return physicalSave{}, err
	}

	save := physicalSave{Config: savedConfig, PreviousConfig: nil}
	if len(previousConfigs) > 0 {
		save.PreviousConfig = &previousConfigs[0]
		save.PreviousConfig.BackupType = savedConfig.BackupType
		save.Config.ForceFullRequestedAt = save.PreviousConfig.ForceFullRequestedAt
		save.Config.ForceIncrementalRequestedAt = save.PreviousConfig.ForceIncrementalRequestedAt
		save.Config.HistoryGeneration = save.PreviousConfig.HistoryGeneration
	}

	return save, nil
}

// persistPhysicalSave resets the history when no chain can continue after the change, or on an
// assignment after clearing, whether or not backups are enabled. Disabled backups record no FULL
// request: the reset history holds no chain of the current generation, so their first backup is a FULL
// anyway.
func (s *Service) persistPhysicalSave(
	ctx context.Context,
	scope saveScope,
	save physicalSave,
) (physical.SavedConfigReaction, error) {
	listChange, err := s.getPhysicalStorageListChange(ctx, save)
	if err != nil {
		return physical.SavedConfigReaction{}, err
	}

	wasChainContinuable, err := s.isChainContinuableBeforeRemoval(ctx, save, listChange)
	if err != nil {
		return physical.SavedConfigReaction{}, err
	}

	removalPlan, err := s.physicalBackups.RemoveStorages(ctx, physical.StorageRemovalRequest{
		DatabaseID:                save.Config.DatabaseID,
		WorkspaceID:               scope.WorkspaceID,
		RemovedStorageIDs:         listChange.RemovedStorageIDs,
		UnfinishedWriteStorageIDs: listChange.UnfinishedWriteStorageIDs,
	})
	if err != nil {
		return physical.SavedConfigReaction{}, err
	}

	upsertedConfig, err := s.repository.UpsertPhysical(ctx, save.Config)
	if err != nil {
		return physical.SavedConfigReaction{}, err
	}

	var previousStorages []config.ConfigStorage
	if save.PreviousConfig != nil {
		previousStorages = save.PreviousConfig.Storages
	}

	addedStorages := getAddedStorages(previousStorages, upsertedConfig.Storages)
	if err := s.physicalBackups.PlanCopiesInAddedStorages(ctx, save.Config.DatabaseID, addedStorages); err != nil {
		return physical.SavedConfigReaction{}, err
	}

	isHistoryReset := listChange.IsAssignmentAfterClearing
	if wasChainContinuable {
		isChainContinuable, err := s.physicalBackups.HasContinuableChain(
			ctx, save.Config.DatabaseID, save.Config.HistoryGeneration,
		)
		if err != nil {
			return physical.SavedConfigReaction{}, err
		}

		isHistoryReset = isHistoryReset || !isChainContinuable
	}

	if isHistoryReset {
		if err := s.resetPhysicalHistory(ctx, upsertedConfig); err != nil {
			return physical.SavedConfigReaction{}, err
		}
	}

	return physical.SavedConfigReaction{
		PreviousConfig:          save.PreviousConfig,
		SavedConfig:             upsertedConfig,
		IsHistoryReset:          isHistoryReset,
		IsPrimaryStorageRemoved: isPrimaryStorageRemoved(save, listChange),
		RemovedRunningBackupIDs: removalPlan.GetRunningBackupIDs(),
	}, nil
}

func (s *Service) getPhysicalStorageListChange(
	ctx context.Context,
	save physicalSave,
) (physicalStorageListChange, error) {
	if len(save.Config.Storages) == 0 {
		return physicalStorageListChange{}, nil
	}

	if save.PreviousConfig != nil && len(save.PreviousConfig.Storages) > 0 {
		removedStorageIDs := getRemovedStorageIDs(save.PreviousConfig.GetStorageIDs(), save.Config.Storages)

		return physicalStorageListChange{
			RemovedStorageIDs:         removedStorageIDs,
			UnfinishedWriteStorageIDs: removedStorageIDs,
			IsAssignmentAfterClearing: false,
		}, nil
	}

	databaseID := save.Config.DatabaseID

	hasHistory, err := s.physicalBackups.HasHistory(ctx, databaseID)
	if err != nil {
		return physicalStorageListChange{}, err
	}

	holdingStorageIDs, err := s.physicalBackups.ListStorageIDsHoldingCopies(ctx, databaseID)
	if err != nil {
		return physicalStorageListChange{}, err
	}

	// The storage of the last list may still hold a file a stopped write left before any row named it.
	writtenStorageIDs := holdingStorageIDs
	lastSelectedStorageID, hasLastSelectedStorage, err := s.repository.GetLastSelectedStorageID(ctx, databaseID)
	if err != nil {
		return physicalStorageListChange{}, err
	}

	if hasLastSelectedStorage {
		writtenStorageIDs = append(slices.Clone(holdingStorageIDs), lastSelectedStorageID)
	}

	return physicalStorageListChange{
		RemovedStorageIDs:         getRemovedStorageIDs(holdingStorageIDs, save.Config.Storages),
		UnfinishedWriteStorageIDs: getRemovedStorageIDs(writtenStorageIDs, save.Config.Storages),
		IsAssignmentAfterClearing: hasHistory,
	}, nil
}

// isChainContinuableBeforeRemoval tells whether a removal may end the chain the next incremental
// backup would extend. Without removed storages the catalog keeps every chain.
func (s *Service) isChainContinuableBeforeRemoval(
	ctx context.Context,
	save physicalSave,
	listChange physicalStorageListChange,
) (bool, error) {
	if len(listChange.RemovedStorageIDs) == 0 || listChange.IsAssignmentAfterClearing {
		return false, nil
	}

	return s.physicalBackups.HasContinuableChain(ctx, save.Config.DatabaseID, save.Config.HistoryGeneration)
}

func (s *Service) resetPhysicalHistory(ctx context.Context, savedConfig config.PhysicalBackupConfig) error {
	if err := s.repository.IncrementHistoryGeneration(ctx, savedConfig.DatabaseID); err != nil {
		return err
	}

	if err := s.databases.ResetBackupHistory(ctx, savedConfig.DatabaseID); err != nil {
		return err
	}

	reset := config.PhysicalRequestsReset{DatabaseID: savedConfig.DatabaseID, FullRequestedAt: nil}
	if savedConfig.IsBackupsEnabled {
		reset.FullRequestedAt = new(s.clock.Now())
	}

	return s.repository.ResetPhysicalRequests(ctx, reset)
}

func isPrimaryStorageRemoved(save physicalSave, listChange physicalStorageListChange) bool {
	if save.PreviousConfig == nil {
		return false
	}

	previousPrimaryStorageID := save.PreviousConfig.GetPrimaryStorageID()

	return previousPrimaryStorageID != nil && slices.Contains(listChange.RemovedStorageIDs, *previousPrimaryStorageID)
}

// The reaction waits for the outermost commit, including a workspace transfer's transaction.
func (s *Service) registerPhysicalSaveReaction(ctx context.Context, reaction physical.SavedConfigReaction) error {
	return database.AfterCommit(ctx, func(ctx context.Context) {
		if err := s.physicalBackups.ReactToSavedConfig(ctx, reaction); err != nil {
			s.logger.ErrorContext(ctx, "failed to react to saved physical config", slog.Any("error", err))
		}
	})
}
