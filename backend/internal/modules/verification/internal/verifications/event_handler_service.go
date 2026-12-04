package verifications

import (
	"context"

	"databasus-backend/internal/modules/backups"
	"databasus-backend/internal/modules/databases"
)

func (s *Service) OnLogicalBackupCompleted(ctx context.Context, event backups.LogicalBackupCompleted) error {
	return s.scheduleVerificationForCompletedLogicalBackup(ctx, event.DatabaseID)
}

func (s *Service) OnPhysicalBackupCompleted(ctx context.Context, event backups.PhysicalBackupCompleted) error {
	return s.scheduleVerificationForCompletedPhysicalBackup(ctx, event)
}

func (s *Service) OnLogicalBackupsDeleting(ctx context.Context, event backups.LogicalBackupsDeleting) error {
	return s.verificationRepository.DeleteByBackupIDs(ctx, event.BackupIDs)
}

// OnDatabaseDeleting deletes the database's verifications with their details. A physical
// verification references no backup, so no backup deletion takes it along.
func (s *Service) OnDatabaseDeleting(ctx context.Context, event databases.DatabaseDeleting) error {
	return s.verificationRepository.DeleteByDatabaseID(ctx, event.DatabaseID)
}
