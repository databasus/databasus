package walstreaming

import (
	"context"
	"log/slog"
	"time"

	"databasus-backend/internal/modules/backups/internal/physical/timelines"
)

// historyRepublicationTimeout ends a run against an unresponsive source, so a later reconcile pass can
// start the next one.
const historyRepublicationTimeout = 30 * time.Second

// RepublishMissingHistory publishes again, into the current primary storage, the history of every
// timeline the catalog holds WAL or backups on without its history, as when the history left with the
// only storage that held it. The source keeps the history of every ancestor
// timeline in pg_wal, so it serves any timeline on its line. A timeline it no longer serves stays
// without history, and its WAL stays pending history, until a later pass succeeds.
func (s *Streamer) RepublishMissingHistory(ctx context.Context, logger *slog.Logger) {
	ctx, cancel := context.WithTimeout(ctx, historyRepublicationTimeout)
	defer cancel()

	timelineIDs, err := s.spec.HistoryRepo.ListTimelinesMissingHistory(ctx, s.spec.SourceCluster.ID)
	if err != nil {
		logger.ErrorContext(ctx, "failed to list the timelines missing history", slog.Any("error", err))

		return
	}

	for _, timelineID := range timelineIDs {
		if _, err := timelines.UploadHistoryFile(ctx, s.getHistoryUploadSpec(logger, timelineID)); err != nil {
			// Every pass retries, so a timeline the source no longer serves would repeat a warning every
			// 15 seconds; the Monitoring tab already reports the missing history.
			logger.DebugContext(ctx, "missing timeline history not republished",
				slog.Any("timeline_id", timelineID), slog.Any("error", err))

			continue
		}

		logger.InfoContext(ctx, "missing timeline history republished", slog.Any("timeline_id", timelineID))
	}
}

func (s *Streamer) getHistoryUploadSpec(logger *slog.Logger, timelineID int) timelines.HistoryUploadSpec {
	return timelines.HistoryUploadSpec{
		Publication:     s.spec.Publication,
		Clock:           s.spec.Clock,
		Transactor:      s.spec.Transactor,
		TimelineID:      timelineID,
		SourceClusterID: s.spec.SourceCluster.ID,
		FileStore:       s.spec.FileStore,
		SourceDB:        s.spec.SourceDB,
		StorageID:       s.spec.StorageID,
		ConfigStorageID: s.spec.ConfigStorageID,
		HistoryRepo:     s.spec.HistoryRepo,
		Copies:          s.spec.Copies,
		Encryption:      s.spec.Encryption,
		MasterKey:       s.spec.MasterKey,
		WriteIncidents:  s.spec.WriteIncidents,
		Logger:          logger,
	}
}
