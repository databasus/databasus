package chains

import (
	"time"

	"databasus-backend/internal/engines/postgresql/physical/walmath"
)

// RestoreSetSummary is what a restore of a set must reach.
type RestoreSetSummary struct {
	// ExpectedEndLSN is the WAL position replay must reach: the start of the segment holding the
	// first record past the target, because the last record of a segment may continue in the next
	// one, which is not archived yet.
	ExpectedEndLSN walmath.LSN
	RestoredToAt   time.Time
}

// SummarizeRestoreSet tells what restoring the set for the subject must reach. A chosen backup
// restores to its stop and its completion, a target time to the segment holding the first
// transaction after it, and the latest moment to the last segment of the set.
func SummarizeRestoreSet(set *RestoreSet, subject RestoreSetSubject) RestoreSetSummary {
	switch {
	case subject.BackupID != nil:
		chosenBackup := set.RootFull
		if len(set.Incrementals) > 0 {
			chosenBackup = set.Incrementals[len(set.Incrementals)-1]
		}

		return RestoreSetSummary{
			ExpectedEndLSN: set.LastIncludedStopLSN,
			RestoredToAt:   derefTime(chosenBackup.CompletedAt),
		}
	case subject.TargetTime != nil:
		for _, segment := range set.WalSegments {
			if segment.LastTransactionAt != nil && segment.LastTransactionAt.After(*subject.TargetTime) {
				return RestoreSetSummary{ExpectedEndLSN: segment.StartLSN, RestoredToAt: *subject.TargetTime}
			}
		}

		return RestoreSetSummary{ExpectedEndLSN: getLastSegmentStart(set), RestoredToAt: *subject.TargetTime}
	default:
		return RestoreSetSummary{ExpectedEndLSN: getLastSegmentStart(set), RestoredToAt: set.ReachableTime}
	}
}

func getLastSegmentStart(set *RestoreSet) walmath.LSN {
	if len(set.WalSegments) == 0 {
		return set.LastIncludedStopLSN
	}

	return set.WalSegments[len(set.WalSegments)-1].StartLSN
}
