package verifications

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/engines/postgresql/physical/walmath"
	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/schedule"
	"databasus-backend/internal/modules/backups"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/verification/internal/configs"
)

// physicalMethod verifies a physical PostgreSQL database by restoring a restore set of its full,
// incremental and WAL backups into a cluster.
type physicalMethod struct{ deps *MethodDeps }

func (m *physicalMethod) getMethod() VerificationMethod { return VerificationMethodPhysical }

func (m *physicalMethod) getDefaultConfig(databaseID uuid.UUID) configs.Config {
	return configs.Config{
		DatabaseID:                     databaseID,
		IsAutomaticVerificationEnabled: false,
		ScheduleType:                   configs.VerificationScheduleInterval,
		Schedule: schedule.Schedule{
			Type:           schedule.TypeDaily,
			TimeOfDay:      new("04:00"),
			Weekday:        nil,
			DayOfMonth:     nil,
			CronExpression: nil,
		},
		AfterBackupKinds:     []configs.BackupKind{configs.BackupKindFull},
		NotificationTriggers: []configs.VerificationNotificationType{configs.NotificationVerificationFailed},
	}
}

func (m *physicalMethod) validateConfig(config configs.Config) []apierror.FieldError {
	for _, kind := range config.AfterBackupKinds {
		if kind != configs.BackupKindFull && kind != configs.BackupKindIncremental {
			return []apierror.FieldError{{Field: "afterBackupKinds", Detail: "must be FULL or INCREMENTAL"}}
		}
	}

	isAfterBackup := config.IsAutomaticVerificationEnabled &&
		config.ScheduleType == configs.VerificationScheduleAfterBackup
	if isAfterBackup && len(config.AfterBackupKinds) == 0 {
		return []apierror.FieldError{
			{Field: "afterBackupKinds", Detail: "must name at least one backup kind to verify after"},
		}
	}

	return nil
}

func (m *physicalMethod) isVerifiedAfter(config configs.Config, kind configs.BackupKind) bool {
	return config.IsAutomaticVerificationEnabled &&
		config.ScheduleType == configs.VerificationScheduleAfterBackup &&
		slices.Contains(config.AfterBackupKinds, kind)
}

func (m *physicalMethod) newPending(
	databaseID uuid.UUID,
	trigger VerificationTrigger,
	details PhysicalDetails,
) *Verification {
	details.Method = VerificationMethodPhysical

	return newPendingVerification(m.deps.Clock.Now(), pendingSpec{
		DatabaseID: databaseID,
		Method:     VerificationMethodPhysical,
		BackupID:   nil,
		Physical:   &details,
		Trigger:    trigger,
	})
}

func (m *physicalMethod) getScheduledVerifications(
	ctx context.Context,
	scheduledDatabases []databases.Database,
) (map[uuid.UUID]*Verification, error) {
	latestFullBackups, err := m.deps.Backups.GetLatestCompletedPhysicalFullBackups(
		ctx,
		getDatabaseIDs(scheduledDatabases),
	)
	if err != nil {
		return nil, err
	}

	scheduled := make(map[uuid.UUID]*Verification, len(latestFullBackups))
	for databaseID := range latestFullBackups {
		scheduled[databaseID] = m.newPending(databaseID, VerificationTriggerScheduled, PhysicalDetails{})
	}

	return scheduled, nil
}

func (m *physicalMethod) getManualStart(ctx context.Context, target ManualTarget) (*manualStart, error) {
	if target.WalSegmentID != nil {
		return m.getWalRangeStart(ctx, *target.WalSegmentID)
	}

	foundBackups, err := m.deps.Backups.GetPhysicalBackups(ctx, []uuid.UUID{*target.BackupID})
	if err != nil || len(foundBackups) == 0 {
		return nil, err
	}

	backup := foundBackups[0]
	start := &manualStart{
		Verification: m.newPending(backup.DatabaseID, VerificationTriggerManual, PhysicalDetails{BackupID: &backup.ID}),
		Refusal:      nil,
	}
	if backup.Status != backups.PhysicalBackupStatusCompleted {
		start.Refusal = ErrBackupNotCompleted
	}

	return start, nil
}

// getWalRangeStart fixes the moment the verification restores to when it starts, so WAL archived
// later does not move it.
func (m *physicalMethod) getWalRangeStart(ctx context.Context, walSegmentID uuid.UUID) (*manualStart, error) {
	target, isFound, err := m.deps.Backups.GetPhysicalWalSegmentTargetTime(ctx, walSegmentID)
	if err != nil || !isFound {
		return nil, err
	}

	start := &manualStart{
		Verification: m.newPending(
			target.DatabaseID,
			VerificationTriggerManual,
			PhysicalDetails{TargetTime: target.TargetTime},
		),
		Refusal: nil,
	}
	if target.TargetTime == nil {
		start.Refusal = ErrNoRestorableBackup
	}

	return start, nil
}

func (m *physicalMethod) planClaims(ctx context.Context, batch claimBatch) (claimPlans, error) {
	plans := claimPlans{Plans: map[uuid.UUID]claimPlan{}, Failures: nil}
	if !batch.CanVerifyPhysicalBackups {
		return plans, nil
	}

	databaseIDs := make([]uuid.UUID, len(batch.Verifications))
	subjects := make([]backups.PhysicalRestoreSetSubject, len(batch.Verifications))
	for index, verification := range batch.Verifications {
		databaseIDs[index] = verification.DatabaseID
		subjects[index] = getClaimRestoreSetSubject(verification)
	}

	settings, err := m.deps.Databases.GetPostgresqlPhysicalVerificationSettings(ctx, databaseIDs)
	if err != nil {
		return claimPlans{}, err
	}

	estimates, err := m.deps.Backups.GetPhysicalRestoreSetEstimates(ctx, subjects)
	if err != nil {
		return claimPlans{}, err
	}

	freeDiskMb := int64(batch.Capacity.MaxDiskGb)*1024 - batch.ReservedDiskMb
	for index, verification := range batch.Verifications {
		database, isDatabaseFound := batch.Databases[verification.DatabaseID]
		databaseSettings, hasSettings := settings[verification.DatabaseID]
		if !isDatabaseFound || !hasSettings {
			continue
		}

		estimate := estimates[index]
		if estimate == nil {
			plans.Failures = append(plans.Failures, getNoRestorableSetFailure(verification))
			continue
		}

		budgetMb, isFit := PlanPhysicalRestore(freeDiskMb, *estimate, estimate.WalSegmentSizeBytes)
		if !isFit {
			continue
		}

		plans.Plans[verification.ID] = claimPlan{
			DiskBudgetMb: budgetMb,
			Assignment: VerificationAssignment{
				VerificationID:     verification.ID,
				BackupID:           verification.Physical.BackupID,
				BackupSizeMb:       estimate.BackupsSizeMb + estimate.WalSegmentsSizeMb,
				MaxContainerDiskMb: float64(budgetMb),
				ParallelJobs:       1,
				TargetTime:         verification.Physical.TargetTime,
				Database: AssignedDatabase{
					Type:              database.Type,
					PostgresqlLogical: nil,
					PostgresqlPhysical: &AssignedPostgresqlPhysical{
						Version:  estimate.PostgresqlVersion,
						Username: databaseSettings.Username,
					},
				},
				TimescaledbVersion: "",
			},
			PhysicalSourceClusterID: &estimate.SourceClusterID,
		}
	}

	return plans, nil
}

// getRestoreSetSubject is what the verification restores: its chosen backup, the target time of its
// WAL range or, for an automatic one, the latest moment, inside the source cluster its claim pinned.
func getRestoreSetSubject(verification *Verification) backups.PhysicalRestoreSetSubject {
	return backups.PhysicalRestoreSetSubject{
		DatabaseID:      verification.DatabaseID,
		BackupID:        verification.Physical.BackupID,
		TargetTime:      verification.Physical.TargetTime,
		SourceClusterID: verification.Physical.SourceClusterID,
	}
}

// getClaimRestoreSetSubject ignores a pin of an earlier claim, so a requeued verification plans the
// set the catalog answers now.
func getClaimRestoreSetSubject(verification *Verification) backups.PhysicalRestoreSetSubject {
	subject := getRestoreSetSubject(verification)
	subject.SourceClusterID = nil

	return subject
}

func getNoRestorableSetFailure(verification *Verification) VerificationFailure {
	message := "the database has no restorable backup"
	switch {
	case verification.Physical.BackupID != nil:
		message = "the chosen backup is no longer available"
	case verification.Physical.TargetTime != nil:
		message = "the chosen WAL is no longer restorable"
	}

	return VerificationFailure{
		Verification: verification,
		Reason:       FailureReasonNoRestorableSet,
		Message:      &message,
		Diagnostic:   nil,
	}
}

func (m *physicalMethod) openStream(ctx context.Context, verification *Verification) (io.ReadCloser, error) {
	restoreSet, err := m.deps.Backups.OpenPhysicalRestoreSetForVerification(ctx, getRestoreSetSubject(verification))
	if err != nil {
		if errors.Is(err, backups.ErrPhysicalRestoreSetGone) {
			return nil, &restoreSetGoneError{Failure: getNoRestorableSetFailure(verification)}
		}
		//nolint:errorlint // The agent contract must not expose another module's Problem code.
		return nil, fmt.Errorf("open verification restore set: %v", err)
	}

	if err := m.deps.Repositories.verifications.WritePhysicalSummary(ctx, PhysicalSummary{
		VerificationID: verification.ID,
		ExpectedEndLSN: restoreSet.Summary.ExpectedEndLSN.String(),
		RestoredToAt:   &restoreSet.Summary.RestoredToAt,
	}); err != nil {
		_ = restoreSet.Body.Close()

		return nil, err
	}

	return restoreSet.Body, nil
}

// checkSuccessReport fails a restore whose WAL replay stopped before the set's expected end, which
// means a damaged or missing record in the WAL it shipped.
func (m *physicalMethod) checkSuccessReport(
	ctx context.Context,
	verification *Verification,
	report *ReportRequest,
) (*VerificationFailure, error) {
	if report.Physical == nil {
		message := "the agent reported no summary of the restored cluster"

		return &VerificationFailure{
			Verification: verification,
			Reason:       FailureReasonAgentSetupFailed,
			Message:      &message,
			Diagnostic:   nil,
		}, nil
	}

	if err := m.deps.Repositories.verifications.WritePhysicalOutcome(ctx, PhysicalOutcome{
		VerificationID:  verification.ID,
		ReachedLSN:      report.Physical.ReachedLSN,
		DatabaseCount:   &report.Physical.DatabaseCount,
		ChecksumsStatus: &report.Physical.ChecksumsStatus,
	}); err != nil {
		return nil, err
	}

	return getEarlyReplayStopFailure(verification, report.Physical.ReachedLSN), nil
}

func (m *physicalMethod) onTerminal(_ context.Context, _ *Verification, _ VerificationStatus) {}

func (m *physicalMethod) getNotificationLines(verification *Verification) []string {
	details := verification.Physical
	lines := []string{"restore set: latest restorable moment"}
	switch {
	case details.BackupID != nil:
		lines = []string{fmt.Sprintf("backup id: %s", *details.BackupID)}
	case details.TargetTime != nil:
		lines = []string{"restore set: WAL range"}
	}

	if restoredToAt := details.GetRestoredToAt(); restoredToAt != nil {
		lines = append(lines, fmt.Sprintf("restored to: %s", restoredToAt.UTC().Format(time.RFC3339Nano)))
	}

	return lines
}

// getEarlyReplayStopFailure is the failure of a restore that ended before the set's expected end.
// PostgreSQL takes a damaged WAL record for the end of WAL and promotes without an error, so only
// the reached position shows it.
func getEarlyReplayStopFailure(verification *Verification, reachedLSNText string) *VerificationFailure {
	if verification.Physical.ExpectedEndLSN == nil {
		return nil
	}

	expectedEndLSN, expectedErr := walmath.ParseLSN(*verification.Physical.ExpectedEndLSN)
	reachedLSN, reachedErr := walmath.ParseLSN(reachedLSNText)
	if expectedErr != nil || reachedErr != nil {
		message := fmt.Sprintf("the agent reported an unreadable WAL position %q", reachedLSNText)

		return &VerificationFailure{
			Verification: verification,
			Reason:       FailureReasonAgentSetupFailed,
			Message:      &message,
			Diagnostic:   nil,
		}
	}

	if reachedLSN >= expectedEndLSN {
		return nil
	}

	message := fmt.Sprintf(
		"WAL replay stopped at %s before the expected end %s: a WAL segment of the set is damaged or incomplete",
		reachedLSN, expectedEndLSN,
	)

	return &VerificationFailure{
		Verification: verification,
		Reason:       FailureReasonBackupRejected,
		Message:      &message,
		Diagnostic:   nil,
	}
}
