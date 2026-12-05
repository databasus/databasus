package chains

import (
	"context"
	"errors"
	"slices"
	"sort"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/engines/postgresql/physical/walmath"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

type TimeRange struct {
	From time.Time
	To   time.Time
}

// RestoreCoverage says what the newest chain can restore right now. It is
// empty while no full backup has completed.
type RestoreCoverage struct {
	// LatestRestorableAt is the moment a restore to the latest available point
	// reaches.
	LatestRestorableAt *time.Time

	// RestorableRanges are the stretches of time a restore can target, oldest
	// first. The last one ends at LatestRestorableAt.
	RestorableRanges []TimeRange

	// BlockingGaps are the WAL gaps above the newest completed backup of the
	// chain, which the latest restore cannot cross. A gap below that backup is
	// bridged by it.
	BlockingGaps []catalog.LSNRange

	// StorageRestorability holds, for each storage asked about and in its order, the moment a
	// restore from the stored copies in that storage alone reaches.
	StorageRestorability []StorageRestorability
}

// StorageRestorability is nil-valued when the storage alone cannot restore the database.
type StorageRestorability struct {
	StorageID          uuid.UUID
	LatestRestorableAt *time.Time
}

type restoreAnchor struct {
	stopLSN     walmath.LSN
	completedAt time.Time
}

// GetRestoreCoverage shares the resolution of ResolveRestoreSet, so a screen
// showing it never promises more than the restore delivers. Each of storageIDs
// is resolved by the same rule from its stored copies only.
func (s *Service) GetRestoreCoverage(
	ctx context.Context,
	databaseID uuid.UUID,
	storageIDs []uuid.UUID,
) (*RestoreCoverage, error) {
	sourceClusterID, candidates, err := s.getLatestRestoreCandidates(ctx, databaseID)
	if errors.Is(err, ErrNoChainForRestore) {
		return &RestoreCoverage{
			RestorableRanges:     []TimeRange{},
			StorageRestorability: getUnrestorableStorages(storageIDs),
		}, nil
	}
	if err != nil {
		return nil, err
	}

	coverage, err := s.getOverallRestoreCoverage(ctx, restoreReachSpec{
		SourceClusterID: sourceClusterID, Candidates: candidates, TargetTime: nil, Scope: catalog.AnyStoredCopy(),
	})
	if err != nil {
		return nil, err
	}

	coverage.StorageRestorability = make([]StorageRestorability, 0, len(storageIDs))
	for _, storageID := range storageIDs {
		storageReach, err := s.resolveRestoreReach(ctx, restoreReachSpec{
			SourceClusterID: sourceClusterID, Candidates: candidates, TargetTime: nil,
			Scope: catalog.StoredCopyIn(storageID),
		})
		if err != nil && !errors.Is(err, ErrNoChainForRestore) {
			return nil, err
		}

		restorability := StorageRestorability{StorageID: storageID, LatestRestorableAt: nil}
		if err == nil {
			restorability.LatestRestorableAt = &storageReach.reachableTime
		}

		coverage.StorageRestorability = append(coverage.StorageRestorability, restorability)
	}

	return coverage, nil
}

func getUnrestorableStorages(storageIDs []uuid.UUID) []StorageRestorability {
	restorability := make([]StorageRestorability, 0, len(storageIDs))
	for _, storageID := range storageIDs {
		restorability = append(restorability, StorageRestorability{StorageID: storageID, LatestRestorableAt: nil})
	}

	return restorability
}

func (s *Service) getOverallRestoreCoverage(ctx context.Context, spec restoreReachSpec) (*RestoreCoverage, error) {
	reach, err := s.resolveRestoreReach(ctx, spec)
	if errors.Is(err, ErrNoChainForRestore) {
		return &RestoreCoverage{RestorableRanges: []TimeRange{}}, nil
	}

	if err != nil {
		return nil, err
	}

	blockingGaps := make([]catalog.LSNRange, 0)

	for _, gap := range findGapsBetweenSegments(reach.walSegments) {
		if gap.End > reach.lastStopLSN {
			blockingGaps = append(blockingGaps, gap)
		}
	}

	return &RestoreCoverage{
		LatestRestorableAt: &reach.reachableTime,
		RestorableRanges:   findRestorableRanges(getRestoreAnchors(reach), reach.walSegments),
		BlockingGaps:       blockingGaps,
	}, nil
}

// getRestoreAnchors lists the backups a restore can start from: the full
// backup and the incrementals a latest restore includes.
func getRestoreAnchors(reach *restoreReach) []restoreAnchor {
	anchors := make([]restoreAnchor, 0, len(reach.incrementals)+1)
	anchors = append(anchors, restoreAnchor{
		stopLSN:     *reach.chain.RootFull.StopLSN,
		completedAt: derefTime(reach.chain.RootFull.CompletedAt),
	})

	for _, incremental := range reach.incrementals {
		anchors = append(anchors, restoreAnchor{
			stopLSN:     *incremental.StopLSN,
			completedAt: *incremental.CompletedAt,
		})
	}

	return anchors
}

// findRestorableRanges opens a range at each anchor's completion and ends it
// where walkTimelineLine from that anchor would stop. The run ends are found
// once for all anchors, so the cost does not grow with anchors × segments.
func findRestorableRanges(
	anchors []restoreAnchor,
	segments []*catalog.WalSegment,
) []TimeRange {
	committedSegments := make([]*catalog.WalSegment, 0, len(segments))

	for _, segment := range segments {
		if segment.CommittedAt != nil {
			committedSegments = append(committedSegments, segment)
		}
	}

	runEnds := findContiguousRunEnds(committedSegments)
	transactionTimes := findWalRunTransactionTimes(committedSegments, runEnds)
	ranges := make([]TimeRange, 0, len(anchors))

	for _, anchor := range anchors {
		reachedAt := anchor.completedAt

		firstAfterAnchor := sort.Search(len(committedSegments), func(index int) bool {
			return committedSegments[index].EndLSN > anchor.stopLSN
		})

		if firstAfterAnchor < len(committedSegments) &&
			committedSegments[firstAfterAnchor].StartLSN <= anchor.stopLSN {
			if transactionAt := transactionTimes[firstAfterAnchor]; transactionAt != nil {
				reachedAt = transactionAt.Add(-time.Microsecond)
			}
		}

		if reachedAt.Before(anchor.completedAt) {
			reachedAt = anchor.completedAt
		}

		ranges = append(ranges, TimeRange{From: anchor.completedAt, To: reachedAt})
	}

	return mergeTimeRanges(ranges)
}

func findWalRunTransactionTimes(segments []*catalog.WalSegment, runEnds []int) []*time.Time {
	transactionTimes := make([]*time.Time, len(segments))

	for index := len(segments) - 1; index >= 0; index-- {
		transactionTimes[index] = segments[index].LastTransactionAt
		if index+1 < len(segments) && runEnds[index] == runEnds[index+1] {
			later := transactionTimes[index+1]
			if later != nil && (transactionTimes[index] == nil || later.After(*transactionTimes[index])) {
				transactionTimes[index] = later
			}
		}
	}

	return transactionTimes
}

// findContiguousRunEnds maps each segment to the last segment of the unbroken
// run it starts, by the continuity rule of walkTimelineLine.
func findContiguousRunEnds(segments []*catalog.WalSegment) []int {
	runEnds := make([]int, len(segments))

	for index := len(segments) - 1; index >= 0; index-- {
		runEnds[index] = index

		if index+1 < len(segments) && segments[index+1].StartLSN <= segments[index].EndLSN {
			runEnds[index] = runEnds[index+1]
		}
	}

	return runEnds
}

func mergeTimeRanges(ranges []TimeRange) []TimeRange {
	slices.SortFunc(ranges, func(a, b TimeRange) int { return a.From.Compare(b.From) })

	merged := make([]TimeRange, 0, len(ranges))

	for _, timeRange := range ranges {
		last := len(merged) - 1

		if last >= 0 && !timeRange.From.After(merged[last].To) {
			if timeRange.To.After(merged[last].To) {
				merged[last].To = timeRange.To
			}

			continue
		}

		merged = append(merged, timeRange)
	}

	return merged
}

func findGapsBetweenSegments(segments []*catalog.WalSegment) []catalog.LSNRange {
	if len(segments) < 2 {
		return nil
	}

	gaps := make([]catalog.LSNRange, 0)

	for i := 1; i < len(segments); i++ {
		prev := segments[i-1]
		curr := segments[i]

		if curr.StartLSN > prev.EndLSN {
			gaps = append(gaps, catalog.LSNRange{
				Start: prev.EndLSN,
				End:   curr.StartLSN,
			})
		}
	}

	return gaps
}
