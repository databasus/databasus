package config

import (
	"context"

	"github.com/google/uuid"
)

// A physical config keeps zero summaries: its copies are not counted here.
func (s *Service) addStorageSyncs(ctx context.Context, configs []AnyBackupConfig) ([]AnyBackupConfig, error) {
	databaseIDs := make([]uuid.UUID, 0, len(configs))
	for _, backupConfig := range configs {
		if backupConfig.GetMethod() == MethodLogical {
			databaseIDs = append(databaseIDs, backupConfig.GetBackupConfig().DatabaseID)
		}
	}

	if len(databaseIDs) == 0 {
		return configs, nil
	}

	syncRows, err := s.repository.listStorageSyncs(ctx, databaseIDs)
	if err != nil {
		return nil, err
	}

	completedBackupCounts, err := s.repository.listCompletedBackupCounts(ctx, databaseIDs)
	if err != nil {
		return nil, err
	}

	type databaseStorage struct {
		databaseID uuid.UUID
		storageID  uuid.UUID
	}

	syncs := make(map[databaseStorage]StorageSync, len(syncRows))
	for _, row := range syncRows {
		syncs[databaseStorage{databaseID: row.DatabaseID, storageID: row.StorageID}] = StorageSync{
			StoredBackupCount:  row.StoredBackupCount,
			PendingBackupCount: row.PendingBackupCount,
			FailingBackupCount: row.FailingBackupCount,
		}
	}

	for index, backupConfig := range configs {
		logicalConfig, isLogical := backupConfig.(LogicalBackupConfig)
		if !isLogical {
			continue
		}

		logicalConfig.CompletedBackupCount = completedBackupCounts[logicalConfig.DatabaseID]
		logicalConfig.Storages = append([]ConfigStorage(nil), logicalConfig.Storages...)
		for storageIndex, configStorage := range logicalConfig.Storages {
			logicalConfig.Storages[storageIndex].Sync = syncs[databaseStorage{
				databaseID: logicalConfig.DatabaseID,
				storageID:  configStorage.StorageID,
			}]
		}

		configs[index] = logicalConfig
	}

	return configs, nil
}
