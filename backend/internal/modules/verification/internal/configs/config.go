package configs

import (
	"github.com/google/uuid"

	"databasus-backend/internal/lib/schedule"
)

type Config struct {
	DatabaseID                     uuid.UUID
	IsAutomaticVerificationEnabled bool
	ScheduleType                   VerificationScheduleType
	Schedule                       schedule.Schedule
	// AfterBackupKinds are the kinds of physical backups whose completion starts a verification in
	// the after-backup mode. A logical database has none.
	AfterBackupKinds     []BackupKind
	NotificationTriggers []VerificationNotificationType
}

type VerificationNotificationType string

const (
	NotificationVerificationSuccess VerificationNotificationType = "VERIFICATION_SUCCESS"
	NotificationVerificationFailed  VerificationNotificationType = "VERIFICATION_FAILED"
)

type VerificationScheduleType string

const (
	VerificationScheduleInterval    VerificationScheduleType = "INTERVAL"
	VerificationScheduleAfterBackup VerificationScheduleType = "AFTER_BACKUP"
)

// BackupKind is the kind of a physical backup whose completion can start a verification.
type BackupKind string

const (
	BackupKindFull        BackupKind = "FULL"
	BackupKindIncremental BackupKind = "INCREMENTAL"
)
