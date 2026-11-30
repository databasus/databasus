package physical

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/config"
)

// SavedConfigReaction is what a committed save of a physical config stops.
type SavedConfigReaction struct {
	PreviousConfig *config.PhysicalBackupConfig
	SavedConfig    config.PhysicalBackupConfig
	IsHistoryReset bool
	// IsPrimaryStorageRemoved restarts the WAL streamer on the new primary storage with its local queue.
	IsPrimaryStorageRemoved bool
	RemovedRunningBackupIDs []uuid.UUID
}

// ReactToSavedConfig runs after the save commits. A history reset, a cleared list and disabled backups
// stop the running backup and the WAL streamer, whose queue then holds WAL of no current history.
func (s *Service) ReactToSavedConfig(ctx context.Context, reaction SavedConfigReaction) error {
	for _, backupID := range reaction.RemovedRunningBackupIDs {
		s.cancellations.Cancel(backupID)
	}

	previous, saved := reaction.PreviousConfig, reaction.SavedConfig
	isStorageCleared := previous != nil && len(previous.Storages) > 0 && len(saved.Storages) == 0
	isDisabled := previous != nil && previous.IsBackupsEnabled && !saved.IsBackupsEnabled
	if isStorageCleared || isDisabled || reaction.IsHistoryReset {
		if err := s.canceller.CancelRunningForDatabase(ctx, saved.DatabaseID); err != nil {
			return err
		}

		s.cancellations.Cancel(saved.DatabaseID)

		return nil
	}

	if reaction.IsPrimaryStorageRemoved {
		s.streams.RestartStreamer(saved.DatabaseID)
	}

	return nil
}
