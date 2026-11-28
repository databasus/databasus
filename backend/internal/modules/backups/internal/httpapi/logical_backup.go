package httpapi

import "databasus-backend/internal/modules/backups/internal/logical"

func toLogicalBackupBody(backup logical.LogicalBackup) LogicalBackup {
	return LogicalBackup{
		Id:                 backup.ID,
		DatabaseId:         backup.DatabaseID,
		Copies:             toLogicalBackupCopyBodies(backup.Copies),
		Status:             LogicalBackupStatus(backup.Status),
		FailMessage:        backup.FailMessage,
		SizeMb:             backup.BackupSizeMb,
		RawDatabaseSizeMb:  backup.BackupRawDbSizeMb,
		DurationMs:         backup.BackupDurationMs,
		Encryption:         BackupEncryption(backup.Encryption),
		VerificationStatus: LogicalBackupVerificationStatus(backup.RestoreVerificationStatus),
		CreatedAt:          backup.CreatedAt,
	}
}

func toLogicalBackupCopyBodies(copies []logical.BackupCopy) []LogicalBackupCopy {
	copyBodies := make([]LogicalBackupCopy, 0, len(copies))
	for _, backupCopy := range copies {
		copyBodies = append(copyBodies, LogicalBackupCopy{
			StorageId: backupCopy.StorageID,
			Status:    LogicalBackupCopyStatus(backupCopy.GetReportedStatus()),
		})
	}

	return copyBodies
}
