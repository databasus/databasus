package configsave

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/storages"
)

type storageSwitchScope struct {
	WorkspaceID uuid.UUID
	IsTransfer  bool
}

type physicalStorageSwitchSave struct {
	Scope             storageSwitchScope
	PreviousStorageID *uuid.UUID
	Config            config.PhysicalBackupConfig
}

// A physical config holds at most one storage, so a change of it is a switch.
func (s *Service) requestPhysicalStorageChangeCleanup(
	ctx context.Context,
	save physicalStorageSwitchSave,
) (bool, error) {
	scope, previousStorageID := save.Scope, save.PreviousStorageID
	primaryStorageID := save.Config.GetPrimaryStorageID()
	if primaryStorageID == nil || (!scope.IsTransfer && isSameStorage(previousStorageID, primaryStorageID)) {
		return false, nil
	}

	lastSelectedStorageID, hasLastSelectedStorage, err := s.repository.GetLastSelectedStorageID(
		ctx,
		save.Config.DatabaseID,
	)
	if err != nil {
		return false, err
	}

	var unfinishedStorageID *uuid.UUID
	if hasLastSelectedStorage {
		unfinishedStorageID = &lastSelectedStorageID
	}

	history, err := s.physicalBackups.RemoveBackupsForStorageChange(ctx, config.HistoryRemoval{
		UnfinishedStorageID: unfinishedStorageID,
		DatabaseID:          save.Config.DatabaseID,
		TargetStorageID:     *primaryStorageID,
		ShouldResetAll:      previousStorageID == nil,
	})
	if err != nil {
		return false, err
	}

	if previousStorageID == nil && !scope.IsTransfer && !history.HasHistory && len(history.References) == 0 {
		return false, nil
	}

	err = s.storages.RequestScopedFileDeletions(ctx, storages.FileDeletionRequest{
		References: history.References,
		Scope:      &storages.CleanupScope{DatabaseID: save.Config.DatabaseID, WorkspaceID: scope.WorkspaceID},
	})

	return true, err
}
