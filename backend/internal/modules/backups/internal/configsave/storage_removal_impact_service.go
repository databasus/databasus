package configsave

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/physical"
	"databasus-backend/internal/modules/users"
	"databasus-backend/internal/modules/workspaces"
)

// StorageRemovalImpact is what a save that drops the named storages deletes. A logical config counts
// only BackupsToDeleteCount.
type StorageRemovalImpact struct {
	BackupsToDeleteCount            int64
	FullBackupsToDeleteCount        int64
	IncrementalBackupsToDeleteCount int64
	LostWalSegmentCount             int64
	LostWalTimeRanges               []physical.WalStreamTimeRange
}

// GetStorageRemovalImpact reads the removal the save would make and changes nothing. A logical save
// deletes the completed backups whose every stored copy lies in the named storages; a physical save
// applies StorageRemovalPlan, cascade included.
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

	backupTypes, err := s.databases.GetPhysicalBackupTypes(ctx, []uuid.UUID{databaseID})
	if err != nil {
		return StorageRemovalImpact{}, err
	}

	if _, isPhysical := backupTypes[databaseID]; isPhysical {
		return s.getPhysicalStorageRemovalImpact(ctx, databaseID, storageIDs)
	}

	backupsToDeleteCount, err := s.repository.CountBackupsStoredOnlyIn(ctx, databaseID, storageIDs)
	if err != nil {
		return StorageRemovalImpact{}, err
	}

	return StorageRemovalImpact{
		BackupsToDeleteCount:            backupsToDeleteCount,
		FullBackupsToDeleteCount:        0,
		IncrementalBackupsToDeleteCount: 0,
		LostWalSegmentCount:             0,
		LostWalTimeRanges:               []physical.WalStreamTimeRange{},
	}, nil
}

func (s *Service) getPhysicalStorageRemovalImpact(
	ctx context.Context,
	databaseID uuid.UUID,
	storageIDs []uuid.UUID,
) (StorageRemovalImpact, error) {
	impact, err := s.physicalBackups.GetStorageRemovalImpact(ctx, databaseID, storageIDs)
	if err != nil {
		return StorageRemovalImpact{}, err
	}

	return StorageRemovalImpact{
		BackupsToDeleteCount:            impact.FullBackupCount + impact.IncrementalBackupCount,
		FullBackupsToDeleteCount:        impact.FullBackupCount,
		IncrementalBackupsToDeleteCount: impact.IncrementalBackupCount,
		LostWalSegmentCount:             impact.LostWalSegmentCount,
		LostWalTimeRanges:               impact.LostWalTimeRanges,
	}, nil
}
