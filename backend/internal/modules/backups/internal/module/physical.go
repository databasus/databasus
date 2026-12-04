package module

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/physical"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/backups/internal/physical/chains"
)

func (m *Module) GetLatestCompletedPhysicalFullBackups(
	ctx context.Context,
	databaseIDs []uuid.UUID,
) (map[uuid.UUID]catalog.Backup, error) {
	return m.physical.GetLatestCompletedFullBackups(ctx, databaseIDs)
}

func (m *Module) GetPhysicalBackups(ctx context.Context, backupIDs []uuid.UUID) ([]catalog.Backup, error) {
	return m.physical.GetBackupsByIDs(ctx, backupIDs)
}

func (m *Module) GetPhysicalRestoreSetEstimates(
	ctx context.Context,
	subjects []chains.RestoreSetSubject,
) ([]*chains.RestoreSetEstimate, error) {
	return m.physical.GetRestoreSetEstimates(ctx, subjects)
}

func (m *Module) GetPhysicalWalSegmentTargetTime(
	ctx context.Context,
	segmentID uuid.UUID,
) (chains.WalSegmentTarget, bool, error) {
	return m.physical.GetWalSegmentTargetTime(ctx, segmentID)
}

func (m *Module) SubscribeToPhysicalBackupCompleted(handler catalog.BackupCompletedHandler) {
	m.physical.SubscribeToBackupCompleted(handler)
}

func (m *Module) OpenPhysicalRestoreSetForVerification(
	ctx context.Context,
	subject chains.RestoreSetSubject,
) (physical.VerificationRestoreSet, error) {
	return m.physical.OpenRestoreSetForVerification(ctx, subject)
}
