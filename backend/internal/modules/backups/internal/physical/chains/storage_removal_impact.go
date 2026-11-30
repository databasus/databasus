package chains

import (
	"slices"

	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

// maxLostWalTimeRanges keeps the warning readable: the newest losses are the ones a user weighs.
const maxLostWalTimeRanges = 10

// StorageRemovalImpact counts what a removal plan deletes, for the warning before the save.
type StorageRemovalImpact struct {
	FullBackupCount        int64
	IncrementalBackupCount int64
	LostWalSegmentCount    int64
	// LostWalTimeRanges are the newest runs of lost segments, newest first. A run is continuous on one
	// timeline and spans the receive times of its first and last segments, so a lost segment from
	// yesterday and the lost last hour read as two runs and not as a lost day.
	LostWalTimeRanges []TimeRange
}

// GetImpact counts the completed backups of the plan. A running backup it deletes was not usable yet.
func (p StorageRemovalPlan) GetImpact() StorageRemovalImpact {
	impact := StorageRemovalImpact{
		FullBackupCount:        0,
		IncrementalBackupCount: 0,
		LostWalSegmentCount:    int64(len(p.WalSegments)),
		LostWalTimeRanges:      getNewestLostWalTimeRanges(p.WalSegments),
	}

	for _, backup := range p.Backups {
		if backup.Status != catalog.BackupStatusCompleted {
			continue
		}

		if backup.Kind == catalog.BackupKindFull {
			impact.FullBackupCount++
		} else {
			impact.IncrementalBackupCount++
		}
	}

	return impact
}

// getNewestLostWalTimeRanges takes the segments in WAL order on each timeline, as the plan holds them.
// A segment that stays between two lost ones breaks their LSN continuity, so it splits the run.
func getNewestLostWalTimeRanges(segments []*catalog.WalSegment) []TimeRange {
	var timeRanges []TimeRange

	for _, timelineSegments := range splitByTimeline(segments) {
		runEnds := findContiguousRunEnds(timelineSegments)

		for index := 0; index < len(timelineSegments); index = runEnds[index] + 1 {
			timeRanges = append(timeRanges, getReceiveTimeRange(timelineSegments[index:runEnds[index]+1]))
		}
	}

	slices.SortFunc(timeRanges, func(a, b TimeRange) int { return b.To.Compare(a.To) })

	return timeRanges[:min(len(timeRanges), maxLostWalTimeRanges)]
}

func splitByTimeline(segments []*catalog.WalSegment) [][]*catalog.WalSegment {
	var timelines [][]*catalog.WalSegment

	for index, segment := range segments {
		if index == 0 || segment.TimelineID != segments[index-1].TimelineID {
			timelines = append(timelines, nil)
		}

		timelines[len(timelines)-1] = append(timelines[len(timelines)-1], segment)
	}

	return timelines
}

func getReceiveTimeRange(run []*catalog.WalSegment) TimeRange {
	timeRange := TimeRange{From: run[0].ReceivedAt, To: run[0].ReceivedAt}

	for _, segment := range run[1:] {
		if segment.ReceivedAt.Before(timeRange.From) {
			timeRange.From = segment.ReceivedAt
		}
		if segment.ReceivedAt.After(timeRange.To) {
			timeRange.To = segment.ReceivedAt
		}
	}

	return timeRange
}
