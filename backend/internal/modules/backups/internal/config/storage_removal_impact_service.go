package config

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/users"
	"databasus-backend/internal/modules/workspaces"
)

type StorageRemovalImpact struct {
	BackupsToDeleteCount int64
}

// A save that drops all the named storages deletes the completed backups whose every stored copy
// lies in them.
func (s *Service) GetStorageRemovalImpact(
	ctx context.Context,
	actor users.Actor,
	databaseID uuid.UUID,
	storageIDs []uuid.UUID,
) (StorageRemovalImpact, error) {
	configDatabase, err := s.getDatabase(ctx, databaseID)
	if err != nil {
		return StorageRemovalImpact{}, err
	}

	err = s.authorizeDatabase(ctx, actor, configDatabase, workspaces.ActionView)
	if err != nil {
		return StorageRemovalImpact{}, err
	}

	backupsToDeleteCount, err := s.repository.CountBackupsStoredOnlyIn(ctx, databaseID, storageIDs)
	if err != nil {
		return StorageRemovalImpact{}, err
	}

	return StorageRemovalImpact{BackupsToDeleteCount: backupsToDeleteCount}, nil
}
