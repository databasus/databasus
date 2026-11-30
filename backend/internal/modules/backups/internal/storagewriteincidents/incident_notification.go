package storagewriteincidents

import (
	"fmt"
	"strings"
	"time"

	"databasus-backend/internal/modules/notifiers"
)

const firstFailureTimeLayout = "2006-01-02 15:04:05 UTC"

// incidentNames are the names a notification shows. The provider's error never reaches it: the
// error stays in the log, so no credential, signed URL or request header leaves the instance.
type incidentNames struct {
	DatabaseName  string
	WorkspaceName string
	StorageName   string
}

func buildIncidentNotification(incident Incident, names incidentNames) notifiers.Notification {
	return notifiers.Notification{
		Category: notifiers.CategoryBackupFailed,
		Heading: fmt.Sprintf("❌ Storage \"%s\" does not accept backups of database \"%s\" (workspace \"%s\")",
			names.StorageName, names.DatabaseName, names.WorkspaceName),
		Message: fmt.Sprintf(
			"Databasus has failed to write %s of database \"%s\" into storage \"%s\" since %s. "+
				"It keeps retrying. Check the storage, or put another storage first in the database's "+
				"storage list or remove this one.",
			describeFailedWrites(incident.FailedWrites), names.DatabaseName, names.StorageName,
			formatFirstFailure(incident.FirstFailedAt),
		),
	}
}

func buildRecoveryNotification(incident Incident, names incidentNames) notifiers.Notification {
	return notifiers.Notification{
		Category: notifiers.CategoryBackupSuccess,
		Heading: fmt.Sprintf("✅ Storage \"%s\" accepts backups of database \"%s\" again (workspace \"%s\")",
			names.StorageName, names.DatabaseName, names.WorkspaceName),
		Message: fmt.Sprintf(
			"Writes of database \"%s\" into storage \"%s\" had failed since %s. The latest write succeeded.",
			names.DatabaseName, names.StorageName, formatFirstFailure(incident.FirstFailedAt),
		),
	}
}

func describeFailedWrites(failedWrites []WriteKind) string {
	if len(failedWrites) == 0 {
		return WriteKindBackupCopy.getDescription()
	}

	descriptions := make([]string, 0, len(failedWrites))
	for _, failedWrite := range failedWrites {
		descriptions = append(descriptions, failedWrite.getDescription())
	}

	return strings.Join(descriptions, ", ")
}

func formatFirstFailure(firstFailedAt time.Time) string {
	return firstFailedAt.UTC().Format(firstFailureTimeLayout)
}
