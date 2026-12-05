package timelines

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	pgphysical "databasus-backend/internal/engines/postgresql/physical"
	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/databases"
)

type TimelineDecisionKind int

const (
	TimelineContinue TimelineDecisionKind = iota
	// TimelineContinueAcrossPromotion: the live timeline is newer than the chain's newest backup,
	// and the chain's timeline line reaches it, so an INCREMENTAL continues the chain.
	TimelineContinueAcrossPromotion
	TimelineFailoverDetected
	TimelineRegression
	TimelineDifferentCluster
)

type TimelineDecision struct {
	Kind                     TimelineDecisionKind
	ExpectedTimelineID       int
	LiveTimelineID           int
	ExpectedSystemIdentifier string
	LiveSystemIdentifier     string
	// LiveVersion is the major of the live cluster, which decides whether a different cluster is
	// adopted.
	LiveVersion pgshared.Version
}

type timelineComparison struct {
	ExpectedSystemIdentifier *string
	Live                     pgphysical.LiveTimeline
	ExpectedTimelineID       int
}

func CheckFullTimelineCompatibility(
	ctx context.Context,
	conn *pgphysical.Inspection,
	db databases.PostgresqlPhysicalConnectionSettings,
	sourceClusterID uuid.UUID,
	backupRepo *catalog.BackupRepository,
	historyRepo *catalog.WalHistoryRepository,
) (*TimelineDecision, error) {
	liveTimeline, err := conn.ReadLiveTimeline(ctx)
	if err != nil {
		return nil, err
	}

	decision := decideTimelineCompatibility(timelineComparison{
		ExpectedSystemIdentifier: db.SystemIdentifier,
		Live:                     liveTimeline,
	})
	if decision.Kind == TimelineDifferentCluster {
		return decision, nil
	}

	knownTimelineID, err := newestKnownTimeline(ctx, sourceClusterID, backupRepo, historyRepo)
	if err != nil {
		return nil, err
	}

	return decideTimelineCompatibility(timelineComparison{
		ExpectedSystemIdentifier: db.SystemIdentifier,
		Live:                     liveTimeline,
		ExpectedTimelineID:       knownTimelineID,
	}), nil
}

func CheckIncrementalTimelineCompatibility(
	ctx context.Context,
	conn *pgphysical.Inspection,
	db databases.PostgresqlPhysicalConnectionSettings,
	rootFullTimelineID int,
) (*TimelineDecision, error) {
	liveTimeline, err := conn.ReadLiveTimeline(ctx)
	if err != nil {
		return nil, err
	}

	return decideTimelineCompatibility(timelineComparison{
		ExpectedSystemIdentifier: db.SystemIdentifier,
		Live:                     liveTimeline,
		ExpectedTimelineID:       rootFullTimelineID,
	}), nil
}

func decideTimelineCompatibility(comparison timelineComparison) *TimelineDecision {
	decision := &TimelineDecision{
		Kind:                     TimelineContinue,
		ExpectedTimelineID:       comparison.ExpectedTimelineID,
		LiveTimelineID:           comparison.Live.TimelineID,
		LiveSystemIdentifier:     comparison.Live.SystemIdentifier,
		ExpectedSystemIdentifier: "",
		LiveVersion:              comparison.Live.Version,
	}

	if comparison.ExpectedSystemIdentifier != nil {
		decision.ExpectedSystemIdentifier = *comparison.ExpectedSystemIdentifier
		if *comparison.ExpectedSystemIdentifier != comparison.Live.SystemIdentifier {
			decision.Kind = TimelineDifferentCluster

			return decision
		}
	}

	if comparison.ExpectedTimelineID == 0 {
		return decision
	}

	if comparison.Live.TimelineID < comparison.ExpectedTimelineID {
		decision.Kind = TimelineRegression

		return decision
	}

	if comparison.Live.TimelineID > comparison.ExpectedTimelineID {
		decision.Kind = TimelineFailoverDetected
	}

	return decision
}

func newestKnownTimeline(
	ctx context.Context,
	sourceClusterID uuid.UUID,
	backupRepo *catalog.BackupRepository,
	historyRepo *catalog.WalHistoryRepository,
) (int, error) {
	fulls, err := backupRepo.FindCompletedFullNewestFirstBySourceCluster(ctx, sourceClusterID)
	if err != nil {
		return 0, fmt.Errorf("load full backups: %w", err)
	}

	historyRows, err := historyRepo.FindAllBySourceCluster(ctx, sourceClusterID)
	if err != nil {
		return 0, fmt.Errorf("load history rows: %w", err)
	}

	maxTL := 0
	for _, full := range fulls {
		if full.TimelineID > maxTL {
			maxTL = full.TimelineID
		}
	}

	for _, row := range historyRows {
		if row.TimelineID > maxTL {
			maxTL = row.TimelineID
		}
	}

	return maxTL, nil
}
