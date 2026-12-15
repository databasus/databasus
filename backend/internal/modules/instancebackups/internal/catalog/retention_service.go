package catalog

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/instancebackups/internal/configs"
	"databasus-backend/internal/modules/storages"
)

const (
	RetentionJobName     = "instancebackups_retention"
	RetentionJobInterval = time.Hour
	day                  = 24 * time.Hour
)

// RunRetentionPass deletes, per current destination, the stored copies older than the retention
// period, always keeping the destination's newest stored copy, so failed later runs never leave it
// without one. Storages that stopped being destinations keep their copies. It also drops expired
// download tokens.
func (s *Service) RunRetentionPass(ctx context.Context, now time.Time) error {
	config, err := s.configs.GetConfig(ctx)
	if err != nil {
		return err
	}

	destinations, err := s.configs.GetDestinations(ctx)
	if err != nil {
		return err
	}

	storedBefore := now.Add(-time.Duration(config.RetentionDays) * day)

	for _, destination := range destinations {
		if err := s.deleteExpiredCopies(ctx, destination, storedBefore); err != nil {
			return err
		}
	}

	_, err = s.tokens.DeleteExpired(ctx, now)

	return err
}

func (s *Service) deleteExpiredCopies(
	ctx context.Context,
	destination configs.Destination,
	storedBefore time.Time,
) error {
	storageID := destination.StorageID
	expiredCopies, err := s.copies.listExpired(ctx, storageID, storedBefore)
	if err != nil || len(expiredCopies) == 0 {
		return err
	}

	references := make([]storages.StoredFileReference, len(expiredCopies))
	for index, archive := range expiredCopies {
		references[index] = storages.StoredFileReference{StorageID: storageID, FileName: *archive.FileName}
	}

	eligible := s.storages.GetDeletableFiles(ctx, references)
	if len(eligible) == 0 {
		return nil
	}

	var copyIDs []uuid.UUID
	err = s.transactor.Transaction(ctx, func(txCtx context.Context) error {
		locked, err := s.storages.GetStoragesBlockingChanges(txCtx, []uuid.UUID{storageID})
		if err != nil || len(locked) == 0 {
			return err
		}

		settings, isCurrent, err := s.configs.LockCurrentDestination(
			txCtx,
			storageID,
			destination.DestinationGeneration,
		)
		if err != nil || !isCurrent {
			return err
		}

		cutoff := s.clock.Now().Add(-time.Duration(settings.RetentionDays) * day)
		var removals []storages.StoredFileReference
		for index, ref := range references {
			archive := expiredCopies[index]
			if eligible[ref] && archive.StoredAt.Before(cutoff) {
				copyIDs = append(copyIDs, archive.ID)
				removals = append(removals, ref)
			}
		}
		if len(copyIDs) == 0 {
			return nil
		}
		if err := s.storages.RequestFileDeletions(txCtx, removals); err != nil {
			return err
		}

		return s.copies.markDeleted(txCtx, copyIDs)
	})
	if err != nil || len(copyIDs) == 0 {
		return err
	}

	s.logger.InfoContext(ctx, "expired databasus backup copies deleted",
		slog.String("storage_id", storageID.String()), slog.Int("copy_count", len(copyIDs)))

	return nil
}
