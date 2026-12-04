package backuping

import (
	"context"
	"fmt"
	"log/slog"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/backups/internal/physical/clusteradoption"
	"databasus-backend/internal/modules/backups/internal/physical/timelines"
)

// settleDifferentCluster decides a backup whose identity check reached another cluster. An adopted
// cluster ends the attempt, which belongs to the previous source cluster, with a reason that does not
// pause scheduling, and the FULL the adoption requested starts the new chain. A cluster of an
// unsupported major keeps the mismatch and names the version found and the supported ones.
func settleDifferentCluster(
	ctx context.Context,
	common CommonBackupSpec,
	decision *timelines.TimelineDecision,
	refusal Result,
) Result {
	if decision.LiveVersion != "" && !decision.LiveVersion.IsPhysicalBackupSupported() {
		return withUnsupportedMajor(refusal, decision.LiveVersion)
	}

	adoption, err := common.ClusterAdopter.AdoptIfMajorChanged(ctx, clusteradoption.Adoption{
		DatabaseID:              common.Publication.Publication.DatabaseID,
		Source:                  common.SourceDB,
		ReachedSystemIdentifier: decision.LiveSystemIdentifier,
	})
	if err != nil {
		common.Logger.WarnContext(ctx, "failed to check the cluster behind the address for adoption",
			slog.Any("error", err))

		return refusal
	}

	switch adoption.Outcome {
	case clusteradoption.OutcomeAdopted:
		reason := catalog.BackupErrorSourceClusterChanged

		return Result{
			Status:      catalog.BackupStatusChainBroken,
			ErrorReason: &reason,
			ErrorMessage: fmt.Sprintf(
				"the address reached a new PostgreSQL %s cluster, which became the database's source cluster; "+
					"a full backup of it was requested",
				adoption.LiveVersion,
			),
		}

	case clusteradoption.OutcomeUnsupportedMajor:
		return withUnsupportedMajor(refusal, adoption.LiveVersion)

	case clusteradoption.OutcomeNotAdopted:
		return refusal
	}

	return refusal
}

func withUnsupportedMajor(refusal Result, liveVersion pgshared.Version) Result {
	refusal.ErrorMessage += fmt.Sprintf(
		"; the connected cluster runs PostgreSQL %s, and physical backups support %s",
		liveVersion, pgshared.GetPhysicalBackupVersionRange(),
	)

	return refusal
}

func isDifferentCluster(decision *timelines.TimelineDecision) bool {
	return decision.Kind == timelines.TimelineDifferentCluster
}
