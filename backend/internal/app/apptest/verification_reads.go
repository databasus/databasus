package apptest

import (
	"testing"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups"
	"databasus-backend/internal/modules/databases"
)

func (a *App) GetPostgresqlLogicalVersions(tb testing.TB, databaseIDs []uuid.UUID) map[uuid.UUID]string {
	tb.Helper()
	versions, err := a.app.GetPostgresqlLogicalVersions(tb.Context(), databaseIDs)
	if err != nil {
		tb.Fatal(err)
	}
	return versions
}

func (a *App) GetPostgresqlPhysicalVerificationSettings(
	tb testing.TB,
	databaseIDs []uuid.UUID,
) map[uuid.UUID]databases.PostgresqlPhysicalVerificationSettings {
	tb.Helper()
	settings, err := a.app.GetPostgresqlPhysicalVerificationSettings(tb.Context(), databaseIDs)
	if err != nil {
		tb.Fatal(err)
	}
	return settings
}

func (a *App) GetPhysicalRestoreSetEstimates(
	tb testing.TB,
	subjects []backups.PhysicalRestoreSetSubject,
) []*backups.PhysicalRestoreSetEstimate {
	tb.Helper()
	estimates, err := a.app.GetPhysicalRestoreSetEstimates(tb.Context(), subjects)
	if err != nil {
		tb.Fatal(err)
	}
	return estimates
}

func (a *App) GetPhysicalWalSegmentTargetTime(
	tb testing.TB,
	segmentID uuid.UUID,
) (backups.PhysicalWalSegmentTarget, bool) {
	tb.Helper()
	target, isFound, err := a.app.GetPhysicalWalSegmentTargetTime(tb.Context(), segmentID)
	if err != nil {
		tb.Fatal(err)
	}
	return target, isFound
}

// SubscribeToPhysicalBackupCompleted subscribes before the test starts a backup, because the
// handlers are read without a lock while a backup publishes.
func (a *App) SubscribeToPhysicalBackupCompleted(handler backups.PhysicalBackupCompletedHandler) {
	a.app.SubscribeToPhysicalBackupCompleted(handler)
}

func (a *App) GetLatestCompletedLogicalBackups(
	tb testing.TB,
	databaseIDs []uuid.UUID,
) map[uuid.UUID]backups.LogicalBackup {
	tb.Helper()
	completedBackups, err := a.app.GetLatestCompletedLogicalBackups(tb.Context(), databaseIDs)
	if err != nil {
		tb.Fatal(err)
	}
	return completedBackups
}
