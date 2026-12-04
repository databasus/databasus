package walstreaming

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	pgphysical "databasus-backend/internal/engines/postgresql/physical"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

// queueSourceClusterMarkerName names the file in the WAL queue directory that holds the ID of the
// source cluster the queued segments came from. A queue without it was left by a release without
// source clusters, and its segments belong to the database's first source cluster.
const queueSourceClusterMarkerName = "source_cluster"

// drainQueueOfPreviousSourceCluster archives the completed segments a previous source cluster left in
// the queue into that cluster, so the receiver never resumes from another cluster's WAL position. It
// then names the current source cluster in the marker.
func (s *Streamer) drainQueueOfPreviousSourceCluster(ctx context.Context, logger *slog.Logger) error {
	queuedSourceCluster, err := s.getQueuedSourceCluster(ctx)
	if err != nil {
		return err
	}

	if queuedSourceCluster.ID != s.spec.SourceCluster.ID {
		logger.InfoContext(ctx, "archiving wal queued by the previous source cluster",
			slog.Any("queued_source_cluster_id", queuedSourceCluster.ID))

		s.removeQueuedHistoryFiles(ctx, logger)

		uploader := NewWalUploader(s.getQueuedSourceClusterUploadDeps(queuedSourceCluster))
		segmentSizeBytes := uploader.deps.WalSegmentSizeBytes
		queuedSegments := listQueuedWalSegments(s.watchDir, segmentSizeBytes)
		sortQueuedWalSegments(queuedSegments)

		recoverQueuedWalSegments(ctx, logger, queuedWalRecoverySpec{
			Upload:                  uploader.RecoverSegment,
			RecordConcurrentUploads: uploader.RecordConcurrentUploads,
			Segments:                queuedSegments,
		})

		if err := removeIncompleteQueuedSegments(s.watchDir, segmentSizeBytes); err != nil {
			return err
		}

		if remainingSegments := listQueuedWalSegments(s.watchDir, segmentSizeBytes); len(remainingSegments) > 0 {
			return fmt.Errorf("%w: %d segments remain", errPreviousSourceClusterQueueNotDrained, len(remainingSegments))
		}
	}

	return writeQueueSourceClusterMarker(s.watchDir, s.spec.SourceCluster.ID)
}

func (s *Streamer) getQueuedSourceCluster(ctx context.Context) (*catalog.SourceCluster, error) {
	markedSourceClusterID, isMarked, err := readQueueSourceClusterMarker(s.watchDir)
	if err != nil {
		return nil, err
	}

	if !isMarked {
		return s.spec.SourceClusters.GetFirst(ctx, s.spec.DatabaseID)
	}

	if markedSourceClusterID == s.spec.SourceCluster.ID {
		return s.spec.SourceCluster, nil
	}

	return s.spec.SourceClusters.GetByID(ctx, markedSourceClusterID)
}

func (s *Streamer) getQueuedSourceClusterUploadDeps(queuedSourceCluster *catalog.SourceCluster) WalUploadDeps {
	deps := s.uploader.deps
	deps.SourceClusterID = queuedSourceCluster.ID
	deps.Version = queuedSourceCluster.PostgresqlVersion

	if queuedSourceCluster.WalSegmentSizeBytes != nil {
		deps.WalSegmentSizeBytes = *queuedSourceCluster.WalSegmentSizeBytes
	}

	return deps
}

// removeQueuedHistoryFiles drops history files the previous source cluster left: the upload reads a
// history from the live source, which is now another cluster.
func (s *Streamer) removeQueuedHistoryFiles(ctx context.Context, logger *slog.Logger) {
	entries, err := os.ReadDir(s.watchDir)
	if err != nil {
		logger.WarnContext(ctx, "failed to read wal watch dir", slog.Any("error", err))

		return
	}

	for _, entry := range entries {
		if entry.IsDir() || !pgphysical.IsTimelineHistoryFile(entry.Name()) {
			continue
		}

		if err := os.Remove(filepath.Join(s.watchDir, entry.Name())); err != nil && !os.IsNotExist(err) {
			logger.WarnContext(ctx, "failed to remove history file of the previous source cluster",
				slog.Any("name", entry.Name()), slog.Any("error", err))
		}
	}
}

// removeIncompleteQueuedSegments drops the segments a closed source cluster never finished, so they
// neither block the drain nor set the new receiver's resume position.
func removeIncompleteQueuedSegments(watchDir string, segmentSizeBytes int64) error {
	for _, queuedSegment := range listQueuedWalSegments(watchDir, segmentSizeBytes) {
		if queuedSegment.isComplete {
			continue
		}

		if err := os.Remove(queuedSegment.localPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove the incomplete wal segment of the previous source cluster: %w", err)
		}
	}

	return nil
}

func readQueueSourceClusterMarker(watchDir string) (uuid.UUID, bool, error) {
	content, err := os.ReadFile(filepath.Join(watchDir, queueSourceClusterMarkerName))
	if errors.Is(err, os.ErrNotExist) {
		return uuid.Nil, false, nil
	}

	if err != nil {
		return uuid.Nil, false, fmt.Errorf("read the source cluster marker of the wal queue: %w", err)
	}

	sourceClusterID, err := uuid.Parse(strings.TrimSpace(string(content)))
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("parse the source cluster marker of the wal queue: %w", err)
	}

	return sourceClusterID, true, nil
}

func writeQueueSourceClusterMarker(watchDir string, sourceClusterID uuid.UUID) error {
	markerPath := filepath.Join(watchDir, queueSourceClusterMarkerName)
	temporaryPath := markerPath + ".tmp"

	if err := os.WriteFile(temporaryPath, []byte(sourceClusterID.String()), 0o600); err != nil {
		return fmt.Errorf("write the source cluster marker of the wal queue: %w", err)
	}

	if err := os.Rename(temporaryPath, markerPath); err != nil {
		return fmt.Errorf("replace the source cluster marker of the wal queue: %w", err)
	}

	return nil
}
