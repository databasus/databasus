package chains

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

// WalSegmentTarget is the moment a restore to the end of a WAL segment reaches. TargetTime is nil
// when no restore set reaches the segment's end.
type WalSegmentTarget struct {
	DatabaseID uuid.UUID
	TargetTime *time.Time
}

// GetWalSegmentTargetTime is the restorable moment at the end of the segment, counted from its
// anchor: the newest completed backup of the newest chain on whose timeline line the segment lies
// that stopped at or before the segment's start. The moment is the last transaction in the WAL from
// the anchor to the segment's end minus a microsecond, or the anchor's completion without one. It
// answers ErrWalSegmentNotFound for an unknown segment.
func (s *Service) GetWalSegmentTargetTime(ctx context.Context, segmentID uuid.UUID) (WalSegmentTarget, error) {
	segment, isFound, err := s.walSegmentRepository.FindByID(ctx, segmentID)
	if err != nil {
		return WalSegmentTarget{}, err
	}

	if !isFound || segment.CommittedAt == nil {
		return WalSegmentTarget{}, ErrWalSegmentNotFound
	}

	targetTime, err := s.getWalSegmentTargetTime(ctx, segment)
	if err != nil {
		if IsNoRestoreSet(err) {
			return WalSegmentTarget{DatabaseID: segment.DatabaseID, TargetTime: nil}, nil
		}

		return WalSegmentTarget{}, err
	}

	return WalSegmentTarget{DatabaseID: segment.DatabaseID, TargetTime: &targetTime}, nil
}

func (s *Service) getWalSegmentTargetTime(ctx context.Context, segment *catalog.WalSegment) (time.Time, error) {
	histories, err := s.walHistoryRepository.FindStoredBySourceCluster(
		ctx,
		segment.SourceClusterID,
		catalog.AnyStoredCopy(),
	)
	if err != nil {
		return time.Time{}, err
	}

	chain, anchor, err := s.findWalSegmentAnchor(ctx, segment, histories)
	if err != nil {
		return time.Time{}, err
	}

	run, err := s.walkToSegment(
		ctx,
		walSegmentWalk{Chain: chain, Anchor: anchor, Histories: histories, Segment: segment},
	)
	if err != nil {
		return time.Time{}, err
	}

	targetTime := anchor.CompletedAt
	for _, runSegment := range run {
		if runSegment.LastTransactionAt == nil {
			continue
		}

		// Inclusive time recovery stops before a later transaction, not at the last timestamp.
		transactionBound := runSegment.LastTransactionAt.Add(-time.Microsecond)
		if transactionBound.After(targetTime) {
			targetTime = transactionBound
		}
	}

	if _, err := s.ResolveRestoreSet(ctx, segment.DatabaseID, &targetTime); err != nil {
		return time.Time{}, err
	}

	return targetTime, nil
}

func (s *Service) findWalSegmentAnchor(
	ctx context.Context,
	segment *catalog.WalSegment,
	histories []*catalog.WalHistoryFile,
) (*ChainView, includedBackup, error) {
	candidates, err := s.listSourceClusterChains(ctx, segment.SourceClusterID)
	if err != nil {
		return nil, includedBackup{}, err
	}

	storedBackupIDs, err := s.copies.Backups.FindStoredBackupIDs(ctx, segment.SourceClusterID, catalog.AnyStoredCopy())
	if err != nil {
		return nil, includedBackup{}, err
	}

	for _, chain := range scopeRestoreCandidates(candidates, histories, storedBackupIDs) {
		full := chain.RootFull
		if chain.Line.IsOffLine || full.StopLSN == nil || full.CompletedAt == nil || *full.StopLSN > segment.StartLSN {
			continue
		}

		if chain.Line.getRangeIndexContaining(segment.TimelineID, segment.StartLSN) < 0 {
			continue
		}

		anchor := includedBackup{StopLSN: *full.StopLSN, CompletedAt: *full.CompletedAt, TimelineID: full.TimelineID}
		for _, incremental := range chain.Incrementals {
			if incremental.Status != catalog.BackupStatusCompleted || incremental.StopLSN == nil ||
				incremental.CompletedAt == nil || *incremental.StopLSN > segment.StartLSN {
				continue
			}

			anchor = includedBackup{
				StopLSN:     *incremental.StopLSN,
				CompletedAt: *incremental.CompletedAt,
				TimelineID:  incremental.TimelineID,
			}
		}

		return chain, anchor, nil
	}

	return nil, includedBackup{}, ErrNoChainForRestore
}

type walSegmentWalk struct {
	Chain     *ChainView
	Anchor    includedBackup
	Histories []*catalog.WalHistoryFile
	Segment   *catalog.WalSegment
}

// walkToSegment is the WAL replay runs from the anchor through the segment, or an error when a gap
// or a segment without a stored copy stops it earlier.
func (s *Service) walkToSegment(ctx context.Context, spec walSegmentWalk) ([]*catalog.WalSegment, error) {
	lineSegments := make([]*catalog.WalSegment, 0)
	if hasFirstTimelineHistory(spec.Chain, spec.Histories) {
		foundSegments, err := s.walSegmentRepository.FindByTimelineLine(
			ctx,
			spec.Segment.SourceClusterID,
			spec.Chain.Line.getSpans(catalog.LSNRange{Start: spec.Chain.Span.Start, End: catalog.LSNMax}),
			catalog.AnyStoredCopy(),
		)
		if err != nil {
			return nil, err
		}

		lineSegments = withoutForkSegmentEvidence(spec.Chain.Line, foundSegments)
	}

	walk := walkTimelineLine(timelineLineWalkSpec{
		Line:                 spec.Chain.Line,
		Segments:             lineSegments,
		LastStopLSN:          spec.Anchor.StopLSN,
		LastBackupTime:       spec.Anchor.CompletedAt,
		LastBackupTimelineID: spec.Anchor.TimelineID,
	})

	segmentIndex := slices.IndexFunc(walk.Run, func(runSegment *catalog.WalSegment) bool {
		return runSegment.ID == spec.Segment.ID
	})
	if segmentIndex < 0 {
		return nil, WalGapBeforeTargetError{LatestRestorableLSN: walk.ReachableLSN}
	}

	return walk.Run[:segmentIndex+1], nil
}
