package config

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type databaseStorage struct {
	databaseID uuid.UUID
	storageID  uuid.UUID
}

// A summary counts completed backups only: logical backups, or the full and incremental backups of a
// physical config. WAL stays out of it, because a range holds thousands of segments.
func (s *Service) addStorageSyncs(ctx context.Context, configs []AnyBackupConfig) ([]AnyBackupConfig, error) {
	databaseIDs := make([]uuid.UUID, 0, len(configs))
	for _, backupConfig := range configs {
		databaseIDs = append(databaseIDs, backupConfig.GetBackupConfig().DatabaseID)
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

	syncs := make(map[databaseStorage]StorageSync, len(syncRows))
	for _, row := range syncRows {
		syncs[databaseStorage{databaseID: row.DatabaseID, storageID: row.StorageID}] = StorageSync{
			StoredBackupCount:  row.StoredBackupCount,
			PendingBackupCount: row.PendingBackupCount,
			FailingBackupCount: row.FailingBackupCount,
		}
	}

	for index, backupConfig := range configs {
		summarizedConfig, err := withStorageSyncs(backupConfig, syncs, completedBackupCounts)
		if err != nil {
			return nil, err
		}

		configs[index] = summarizedConfig
	}

	return configs, nil
}

func withStorageSyncs(
	backupConfig AnyBackupConfig,
	syncs map[databaseStorage]StorageSync,
	completedBackupCounts map[uuid.UUID]int64,
) (AnyBackupConfig, error) {
	switch typedConfig := backupConfig.(type) {
	case LogicalBackupConfig:
		typedConfig.BackupConfig = summarizeStorages(typedConfig.BackupConfig, syncs, completedBackupCounts)
		return typedConfig, nil
	case PhysicalBackupConfig:
		typedConfig.BackupConfig = summarizeStorages(typedConfig.BackupConfig, syncs, completedBackupCounts)
		return typedConfig, nil
	default:
		return nil, fmt.Errorf("%w: %T", errUnknownConfigType, backupConfig)
	}
}

func summarizeStorages(
	sharedConfig BackupConfig,
	syncs map[databaseStorage]StorageSync,
	completedBackupCounts map[uuid.UUID]int64,
) BackupConfig {
	sharedConfig.CompletedBackupCount = completedBackupCounts[sharedConfig.DatabaseID]
	sharedConfig.Storages = append([]ConfigStorage(nil), sharedConfig.Storages...)
	for storageIndex, configStorage := range sharedConfig.Storages {
		sharedConfig.Storages[storageIndex].Sync = syncs[databaseStorage{
			databaseID: sharedConfig.DatabaseID,
			storageID:  configStorage.StorageID,
		}]
	}

	return sharedConfig
}
