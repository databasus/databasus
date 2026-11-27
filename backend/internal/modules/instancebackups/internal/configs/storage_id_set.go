package configs

import (
	"slices"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages"
)

// uniqueIDs sorts the IDs and drops repeats, so ID sets compare and lock in one order.
func uniqueIDs(ids []uuid.UUID) []uuid.UUID {
	sortedIDs := slices.Clone(ids)
	slices.SortFunc(sortedIDs, compareIDs)

	return slices.Compact(sortedIDs)
}

func getStorageIDs(listedStorages []storages.Storage) []uuid.UUID {
	storageIDs := make([]uuid.UUID, 0, len(listedStorages))
	for _, storage := range listedStorages {
		storageIDs = append(storageIDs, storage.ID)
	}

	return uniqueIDs(storageIDs)
}

func isSubset(ids, of []uuid.UUID) bool {
	for _, id := range ids {
		if !slices.Contains(of, id) {
			return false
		}
	}

	return true
}

func intersectIDs(ids, with []uuid.UUID) []uuid.UUID {
	return uniqueIDs(slices.DeleteFunc(slices.Clone(ids), func(id uuid.UUID) bool {
		return !slices.Contains(with, id)
	}))
}
