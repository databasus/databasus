package physical

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

type StorageRemovalImpact struct {
	FullBackupCount        int64
	IncrementalBackupCount int64
	LostWalSegmentCount    int64
	LostWalTimeRanges      []WalStreamTimeRange
}

// GetStorageRemovalImpact runs the removal plan of a save without applying it, so the warning names
// what the save would delete. The caller has authorized the read.
func (s *Service) GetStorageRemovalImpact(
	ctx context.Context,
	databaseID uuid.UUID,
	removedStorageIDs []uuid.UUID,
) (StorageRemovalImpact, error) {
	plan, err := s.chains.PlanStorageRemoval(ctx, catalog.StorageRemoval{
		DatabaseID:        databaseID,
		RemovedStorageIDs: removedStorageIDs,
	})
	if err != nil {
		return StorageRemovalImpact{}, err
	}

	impact := plan.GetImpact()

	return StorageRemovalImpact{
		FullBackupCount:        impact.FullBackupCount,
		IncrementalBackupCount: impact.IncrementalBackupCount,
		LostWalSegmentCount:    impact.LostWalSegmentCount,
		LostWalTimeRanges:      toWalStreamTimeRanges(impact.LostWalTimeRanges),
	}, nil
}
