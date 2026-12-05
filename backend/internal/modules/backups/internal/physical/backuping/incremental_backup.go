package backuping

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"

	pgphysical "databasus-backend/internal/engines/postgresql/physical"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/backups/internal/physical/chains"
	"databasus-backend/internal/modules/backups/internal/physical/timelines"
)

func prepareIncrementalBackup(ctx context.Context, spec backupExecutionSpec) (backupPreparation, Result, bool) {
	preparation, refusal, canProceed := verifyIncrTimelineCompatibility(ctx, spec)
	if !canProceed {
		return backupPreparation{}, refusal, false
	}

	refusal, canProceed = runSummarizerPreCheck(ctx, spec, preparation.IsAcrossPromotion)
	if !canProceed {
		return backupPreparation{}, refusal, false
	}

	manifestPath, cleanup, err := downloadParentManifest(ctx, spec)
	if err != nil {
		return backupPreparation{}, getParentManifestFailure(spec, err), false
	}

	preparation.ManifestPath = manifestPath
	preparation.Cleanup = cleanup

	return preparation, Result{}, true
}

// verifyIncrTimelineCompatibility compares the live timeline with the timeline of the chain's
// newest backup, the parent of this INCREMENTAL, so a chain that already crossed a promotion is
// not compared with its root FULL's timeline again.
func verifyIncrTimelineCompatibility(
	ctx context.Context,
	spec backupExecutionSpec,
) (backupPreparation, Result, bool) {
	rootFull, _, err := spec.BackupRepo.FindByID(ctx, *spec.Backup.RootFullBackupID)
	if err != nil {
		return backupPreparation{}, errorResult(catalog.BackupErrorNetworkFailure, "load root FULL", err), false
	}

	if rootFull == nil || rootFull.Status != catalog.BackupStatusCompleted {
		return backupPreparation{}, parentMissingResult("root FULL is missing or incomplete"), false
	}

	newestBackup, _, err := spec.BackupRepo.FindByID(ctx, spec.ParentManifest.BackupID)
	if err != nil {
		return backupPreparation{}, errorResult(catalog.BackupErrorNetworkFailure, "load parent backup", err), false
	}

	if newestBackup == nil || newestBackup.Status != catalog.BackupStatusCompleted || newestBackup.StopLSN == nil {
		return backupPreparation{}, parentMissingResult("parent backup is missing or incomplete"), false
	}

	decision, err := checkLiveTimelineAgainst(ctx, spec, newestBackup.TimelineID)
	if err != nil {
		return backupPreparation{}, errorResult(
			catalog.BackupErrorNetworkFailure,
			"timeline compatibility check",
			err,
		), false
	}

	if decision.Kind == timelines.TimelineFailoverDetected {
		decision, err = continueAcrossPromotion(ctx, promotionContinuationSpec{
			Extension: chains.ChainExtension{
				RootFull: rootFull, NewestBackup: newestBackup, LiveTimelineID: decision.LiveTimelineID,
			},
			Decision: decision,
			PublishHistory: func(ctx context.Context, timelineID int) (*catalog.WalHistoryFile, error) {
				return timelines.UploadHistoryFile(ctx, newHistoryUploadSpec(spec.CommonBackupSpec, timelineID))
			},
			LoadHistories: func(ctx context.Context) ([]*catalog.WalHistoryFile, error) {
				return spec.HistoryRepo.FindAllBySourceCluster(ctx, spec.SourceClusterID)
			},
			Logger: spec.Logger,
		})
		if err != nil {
			return backupPreparation{}, errorResult(
				catalog.BackupErrorNetworkFailure,
				"timeline line check",
				err,
			), false
		}
	}

	refusal, canProceed := timelineRefusalResult(decision, true)
	if isDifferentCluster(decision) {
		refusal = settleDifferentCluster(ctx, spec.CommonBackupSpec, decision, refusal)
	}

	return backupPreparation{
		TimelineID:        decision.LiveTimelineID,
		IsAcrossPromotion: decision.Kind == timelines.TimelineContinueAcrossPromotion,
	}, refusal, canProceed
}

func checkLiveTimelineAgainst(
	ctx context.Context,
	spec backupExecutionSpec,
	expectedTimelineID int,
) (*timelines.TimelineDecision, error) {
	conn, err := pgphysical.NewSource(spec.SourceDB.Engine).OpenInspection(ctx)
	if err != nil {
		return nil, fmt.Errorf("open inspection connection: %w", err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()

	return timelines.CheckIncrementalTimelineCompatibility(ctx, conn, spec.SourceDB, expectedTimelineID)
}

// getParentManifestFailure breaks the chain only when no storage holds the parent's manifest. A
// storage that failed to return it may come back, so the INCR fails as a backup and names the
// storages it could not read; the chain continues from a storage that holds the parent.
func getParentManifestFailure(spec backupExecutionSpec, downloadErr error) Result {
	if streamErr, isStreamErr := errors.AsType[*parentManifestStreamError](downloadErr); isStreamErr {
		return Result{
			Status:         catalog.BackupStatusError,
			ErrorReason:    new(catalog.BackupErrorStorageReadFailed),
			ErrorMessage:   fmt.Sprintf("read the parent manifest: %v", streamErr.Err),
			StorageFailure: &StorageFailure{StorageIDs: []uuid.UUID{streamErr.StorageID}, Err: streamErr.Err},
		}
	}

	openErr, isOpenErr := errors.AsType[*parentManifestOpenError](downloadErr)
	_, isUnreadable := errors.AsType[*parentManifestUnreadableError](downloadErr)
	if isUnreadable || (isOpenErr && isStoredFileMissingEverywhere(openErr.Err)) {
		return Result{
			Status:       catalog.BackupStatusChainBroken,
			ErrorReason:  new(catalog.BackupErrorParentManifestMissing),
			ErrorMessage: fmt.Sprintf("download parent manifest: %v", downloadErr),
		}
	}

	if !isOpenErr {
		return errorResult(catalog.BackupErrorPgBasebackupFailed, "prepare the parent manifest", downloadErr)
	}

	storageIDs := make([]uuid.UUID, 0, len(spec.ParentManifest.Files))
	for _, reference := range spec.ParentManifest.Files {
		if !slices.Contains(storageIDs, reference.StorageID) {
			storageIDs = append(storageIDs, reference.StorageID)
		}
	}

	return Result{
		Status:         catalog.BackupStatusError,
		ErrorReason:    new(catalog.BackupErrorStorageReadFailed),
		ErrorMessage:   fmt.Sprintf("read the parent manifest: %v", openErr.Err),
		StorageFailure: &StorageFailure{StorageIDs: storageIDs, Err: openErr.Err},
	}
}

func parentMissingResult(message string) Result {
	return Result{
		Status:       catalog.BackupStatusChainBroken,
		ErrorReason:  new(catalog.BackupErrorParentManifestMissing),
		ErrorMessage: message,
	}
}
