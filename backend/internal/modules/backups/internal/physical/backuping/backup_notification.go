package backuping

import (
	"fmt"
	"strings"

	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/databases"
)

// notificationErrorMaxRunes keeps the error of a notification to the size notifiers show.
const notificationErrorMaxRunes = 2000

type backupNotificationSpec struct {
	Database      databases.Database
	WorkspaceName string
	Backup        *catalog.Backup
	BackupResult  Result
	// FailedStorageNames name the storages of the result's StorageFailure.
	FailedStorageNames []string
}

func classifyBackupNotificationSpec(spec backupNotificationSpec) (config.NotificationTrigger, string, string) {
	kind := "FULL"
	if spec.Backup.Kind == catalog.BackupKindIncremental {
		kind = "INCR"
	}
	switch spec.Backup.Status {
	case catalog.BackupStatusCompleted:
		return config.NotificationTriggerBackupSuccess,
			fmt.Sprintf("Physical %s completed for %q (workspace %q)", kind, spec.Database.Name, spec.WorkspaceName),
			fmt.Sprintf("backup_id=%s size=%.2f MB duration=%dms",
				spec.Backup.ID, spec.BackupResult.BackupSizeMb, spec.BackupResult.BackupDurationMs)

	case catalog.BackupStatusError:
		return config.NotificationTriggerBackupFailed,
			fmt.Sprintf("Physical %s failed for %q (workspace %q)", kind, spec.Database.Name, spec.WorkspaceName),
			describeFailure(spec)

	case catalog.BackupStatusChainBroken:
		return config.NotificationTriggerChainBroken,
			fmt.Sprintf("Physical %s chain-broken for %q (workspace %q)", kind, spec.Database.Name, spec.WorkspaceName),
			describeFailure(spec)
	case catalog.BackupStatusInProgress, catalog.BackupStatusCanceled:
		return "", "", ""
	}

	return "", "", ""
}

// describeFailure names the storage that caused the failure together with its error. Every error
// passes redaction first, so no credential, signed URL or request header reaches a notifier.
func describeFailure(spec backupNotificationSpec) string {
	storageFailure := spec.BackupResult.StorageFailure
	if storageFailure == nil {
		return fmt.Sprintf("backup_id=%s reason=%s message=%s",
			spec.Backup.ID, reasonOrEmpty(spec.Backup.ErrorReason),
			logging.Redact(spec.BackupResult.ErrorMessage))
	}

	quotedNames := make([]string, 0, len(spec.FailedStorageNames))
	for _, storageName := range spec.FailedStorageNames {
		quotedNames = append(quotedNames, fmt.Sprintf("%q", storageName))
	}

	return fmt.Sprintf("backup_id=%s reason=%s storage=%s error=%s",
		spec.Backup.ID, reasonOrEmpty(spec.Backup.ErrorReason), strings.Join(quotedNames, ", "),
		logging.RedactError(storageFailure.Err, notificationErrorMaxRunes))
}
