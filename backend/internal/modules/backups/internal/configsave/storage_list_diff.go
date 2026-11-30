package configsave

import (
	"slices"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/config"
)

func getAddedStorages(previousStorages, savedStorages []config.ConfigStorage) []config.ConfigStorage {
	var addedStorages []config.ConfigStorage
	for _, savedStorage := range savedStorages {
		if !slices.ContainsFunc(previousStorages, func(previousStorage config.ConfigStorage) bool {
			return previousStorage.StorageID == savedStorage.StorageID
		}) {
			addedStorages = append(addedStorages, savedStorage)
		}
	}

	return addedStorages
}

func getRemovedStorageIDs(currentStorageIDs []uuid.UUID, savedStorages []config.ConfigStorage) []uuid.UUID {
	var removedStorageIDs []uuid.UUID
	for _, storageID := range currentStorageIDs {
		isKept := slices.ContainsFunc(savedStorages, func(savedStorage config.ConfigStorage) bool {
			return savedStorage.StorageID == storageID
		})
		if !isKept && !slices.Contains(removedStorageIDs, storageID) {
			removedStorageIDs = append(removedStorageIDs, storageID)
		}
	}

	return removedStorageIDs
}
