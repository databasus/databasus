package verifications

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/google/uuid"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/schedule"
	"databasus-backend/internal/modules/backups"
	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/verification/internal/configs"
)

// logicalMethod verifies a logical PostgreSQL database by restoring one of its logical backups.
type logicalMethod struct{ deps *MethodDeps }

func (m *logicalMethod) getMethod() VerificationMethod { return VerificationMethodLogical }

func (m *logicalMethod) getDefaultConfig(databaseID uuid.UUID) configs.Config {
	return configs.Config{
		DatabaseID:                     databaseID,
		IsAutomaticVerificationEnabled: false,
		ScheduleType:                   configs.VerificationScheduleAfterBackup,
		Schedule: schedule.Schedule{
			Type:           schedule.TypeWeekly,
			TimeOfDay:      new("04:00"),
			Weekday:        new(0),
			DayOfMonth:     nil,
			CronExpression: nil,
		},
		AfterBackupKinds:     []configs.BackupKind{},
		NotificationTriggers: []configs.VerificationNotificationType{configs.NotificationVerificationFailed},
	}
}

func (m *logicalMethod) validateConfig(config configs.Config) []apierror.FieldError {
	if len(config.AfterBackupKinds) > 0 {
		return []apierror.FieldError{
			{Field: "afterBackupKinds", Detail: "a logical database has no physical backup kinds"},
		}
	}

	return nil
}

func (m *logicalMethod) getScheduledVerifications(
	ctx context.Context,
	scheduledDatabases []databases.Database,
) (map[uuid.UUID]*Verification, error) {
	databaseIDs := getDatabaseIDs(scheduledDatabases)

	versions, err := m.deps.Databases.GetPostgresqlLogicalVersions(ctx, databaseIDs)
	if err != nil {
		return nil, err
	}

	latestBackups, err := m.deps.Backups.GetLatestCompletedLogicalBackups(ctx, databaseIDs)
	if err != nil {
		return nil, err
	}

	scheduled := make(map[uuid.UUID]*Verification, len(latestBackups))
	for _, database := range scheduledDatabases {
		backup, hasBackup := latestBackups[database.ID]
		if !hasBackup || versions[database.ID] == "" {
			continue
		}

		scheduled[database.ID] = m.newPending(backup, VerificationTriggerScheduled)
	}

	return scheduled, nil
}

func (m *logicalMethod) getManualStart(ctx context.Context, target ManualTarget) (*manualStart, error) {
	if target.BackupID == nil {
		return nil, nil
	}

	foundBackups, err := m.deps.Backups.GetLogicalBackups(ctx, []uuid.UUID{*target.BackupID})
	if err != nil || len(foundBackups) == 0 {
		return nil, err
	}

	backup := foundBackups[0]
	start := &manualStart{Verification: m.newPending(backup, VerificationTriggerManual), Refusal: nil}
	if backup.Status != backups.LogicalBackupStatusCompleted {
		start.Refusal = ErrBackupNotCompleted
	}

	return start, nil
}

func (m *logicalMethod) planClaims(ctx context.Context, batch claimBatch) (claimPlans, error) {
	backupIDs := make([]uuid.UUID, 0, len(batch.Verifications))
	databaseIDs := make([]uuid.UUID, 0, len(batch.Verifications))
	for _, verification := range batch.Verifications {
		backupIDs = append(backupIDs, *verification.BackupID)
		databaseIDs = append(databaseIDs, verification.DatabaseID)
	}

	foundBackups, err := m.deps.Backups.GetLogicalBackups(ctx, backupIDs)
	if err != nil {
		return claimPlans{}, err
	}

	versions, err := m.deps.Databases.GetPostgresqlLogicalVersions(ctx, databaseIDs)
	if err != nil {
		return claimPlans{}, err
	}

	backupsByID := make(map[uuid.UUID]backups.LogicalBackup, len(foundBackups))
	for _, backup := range foundBackups {
		backupsByID[backup.ID] = backup
	}

	plans := make(map[uuid.UUID]claimPlan, len(batch.Verifications))
	for _, verification := range batch.Verifications {
		backup, isBackupFound := backupsByID[*verification.BackupID]
		database, isDatabaseFound := batch.Databases[verification.DatabaseID]
		version := versions[verification.DatabaseID]
		if !isBackupFound || !isDatabaseFound || version == "" {
			continue
		}

		restorePlan, isFit := PlanRestore(batch.Capacity, batch.ReservedDiskMb, backup)
		if !isFit {
			continue
		}

		plans[verification.ID] = claimPlan{
			DiskBudgetMb: restorePlan.DiskBudgetMb,
			Assignment: VerificationAssignment{
				VerificationID:     verification.ID,
				BackupID:           &backup.ID,
				BackupSizeMb:       backup.BackupSizeMb,
				MaxContainerDiskMb: float64(restorePlan.DiskBudgetMb),
				ParallelJobs:       restorePlan.ParallelJobs,
				TargetTime:         nil,
				Database: AssignedDatabase{
					Type:               database.Type,
					PostgresqlLogical:  &AssignedPostgresql{Version: pgshared.Version(version)},
					PostgresqlPhysical: nil,
				},
				TimescaledbVersion: backup.TimescaledbVersion,
			},
		}
	}

	return claimPlans{Plans: plans, Failures: nil}, nil
}

func (m *logicalMethod) openStream(ctx context.Context, verification *Verification) (io.ReadCloser, error) {
	stream, err := m.deps.Backups.OpenLogicalBackupFile(ctx, *verification.BackupID)
	if err != nil {
		var problem *apierror.Problem
		if errors.As(err, &problem) && problem.Code == apierror.CodeNotFound {
			return nil, ErrVerificationGone
		}
		//nolint:errorlint // The agent contract must not expose another module's Problem code.
		return nil, fmt.Errorf("open verification backup: %v", err)
	}

	return stream, nil
}

func (m *logicalMethod) checkSuccessReport(
	ctx context.Context,
	verification *Verification,
	report *ReportRequest,
) (*VerificationFailure, error) {
	if report.RestoredDatabaseSizeBytes == nil {
		return nil, nil
	}

	foundBackups, err := m.deps.Backups.GetLogicalBackups(ctx, []uuid.UUID{*verification.BackupID})
	if err != nil || len(foundBackups) == 0 || foundBackups[0].BackupRawDbSizeMb <= 0 {
		return nil, nil
	}

	rawDbSizeBytes := int64(foundBackups[0].BackupRawDbSizeMb * 1024 * 1024)
	minAcceptableBytes := int64(float64(rawDbSizeBytes) * minRestoredSizeRatio)
	if *report.RestoredDatabaseSizeBytes >= minAcceptableBytes {
		return nil, nil
	}

	message := fmt.Sprintf(
		"restored database is %d bytes, which is less than %.0f%% of the original size (%d bytes)",
		*report.RestoredDatabaseSizeBytes, minRestoredSizeRatio*100, rawDbSizeBytes,
	)

	return &VerificationFailure{
		Verification: verification,
		Reason:       FailureReasonRestoredTooSmall,
		Message:      &message,
		Diagnostic:   nil,
	}, nil
}

func (m *logicalMethod) onTerminal(ctx context.Context, verification *Verification, terminalStatus VerificationStatus) {
	var status backups.LogicalBackupVerificationStatus

	switch terminalStatus {
	case VerificationStatusCompleted:
		status = backups.LogicalBackupVerificationStatusVerifiedSuccessful
	case VerificationStatusFailed:
		status = backups.LogicalBackupVerificationStatusVerificationFailed
	case VerificationStatusPending, VerificationStatusRunning, VerificationStatusCanceled:
		return
	}

	if err := m.deps.Backups.SetLogicalBackupVerificationStatus(ctx, *verification.BackupID, status); err != nil {
		m.deps.Logger.ErrorContext(
			ctx,
			"failed to sync backup restore-verification status",
			slog.Any("error", err),
			slog.Any("verification_id", verification.ID),
			slog.Any("backup_id", verification.BackupID),
		)
	}
}

func (m *logicalMethod) getNotificationLines(verification *Verification) []string {
	return []string{fmt.Sprintf("backup id: %s", *verification.BackupID)}
}

// getAfterBackupVerification is the verification of the database's latest completed backup, or
// false when the database has no such backup or its server version is unknown.
func (m *logicalMethod) getAfterBackupVerification(
	ctx context.Context,
	databaseID uuid.UUID,
) (*Verification, bool, error) {
	backup, isFound, err := m.deps.Backups.GetLatestCompletedLogicalBackup(ctx, databaseID)
	if err != nil || !isFound {
		return nil, false, err
	}

	versions, err := m.deps.Databases.GetPostgresqlLogicalVersions(ctx, []uuid.UUID{databaseID})
	if err != nil || versions[databaseID] == "" {
		return nil, false, err
	}

	return m.newPending(backup, VerificationTriggerAfterBackup), true, nil
}

func (m *logicalMethod) newPending(backup backups.LogicalBackup, trigger VerificationTrigger) *Verification {
	return newPendingVerification(m.deps.Clock.Now(), pendingSpec{
		DatabaseID: backup.DatabaseID,
		Method:     VerificationMethodLogical,
		BackupID:   &backup.ID,
		Physical:   nil,
		Trigger:    trigger,
	})
}

func getDatabaseIDs(foundDatabases []databases.Database) []uuid.UUID {
	databaseIDs := make([]uuid.UUID, len(foundDatabases))
	for index, database := range foundDatabases {
		databaseIDs[index] = database.ID
	}

	return databaseIDs
}
