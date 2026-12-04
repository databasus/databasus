package verifications

import (
	"time"

	"github.com/google/uuid"
)

type Verification struct {
	ID         uuid.UUID          `gorm:"column:id;type:uuid;primaryKey"`
	DatabaseID uuid.UUID          `gorm:"column:database_id;type:uuid;not null"`
	Method     VerificationMethod `gorm:"column:method;type:text;not null"`
	// BackupID names the logical backup a logical verification restores. A physical verification
	// keeps its chosen backup in Physical.
	BackupID *uuid.UUID `gorm:"column:backup_id;type:uuid"`
	AgentID  *uuid.UUID `gorm:"column:agent_id;type:uuid"`

	Trigger VerificationTrigger `gorm:"column:trigger;type:text;not null"`
	Status  VerificationStatus  `gorm:"column:status;type:text;not null"`

	AttemptCount int `gorm:"column:attempt_count;type:integer;not null;default:1"`

	CreatedAt  time.Time  `gorm:"column:created_at"`
	StartedAt  *time.Time `gorm:"column:started_at"`
	FinishedAt *time.Time `gorm:"column:finished_at"`

	RestoreDurationMs *int64 `gorm:"column:restore_duration_ms"`
	VerifyDurationMs  *int64 `gorm:"column:verify_duration_ms"`

	PgRestoreExitCode         *int    `gorm:"column:pg_restore_exit_code"`
	RestoredDatabaseSizeBytes *int64  `gorm:"column:db_size_bytes_after_restore"`
	TableCount                *int    `gorm:"column:table_count"`
	SchemaCount               *int    `gorm:"column:schema_count"`
	FailMessage               *string `gorm:"column:fail_message"`

	FailureDiagnosticOutput      *string `gorm:"column:failure_diagnostic_output"`
	IsFailureDiagnosticTruncated bool    `gorm:"column:is_failure_diagnostic_truncated"`

	TableStats []TableStat      `gorm:"-"`
	Physical   *PhysicalDetails `gorm:"-"`
}

// GetChosenBackupID is the backup a verification restores: the logical backup of a logical
// verification, the chosen backup of a manual physical one and nil for a physical verification
// that restores the latest moment or a target time.
func (v *Verification) GetChosenBackupID() *uuid.UUID {
	if v.Physical != nil {
		return v.Physical.BackupID
	}

	return v.BackupID
}

func (Verification) TableName() string {
	return "verification_runs"
}

// VerificationMethod is the backup method of the verified database, which decides how its backups
// restore.
type VerificationMethod string

const (
	VerificationMethodLogical  VerificationMethod = "LOGICAL"
	VerificationMethodPhysical VerificationMethod = "PHYSICAL"
)

type VerificationStatus string

const (
	VerificationStatusPending   VerificationStatus = "PENDING"
	VerificationStatusRunning   VerificationStatus = "RUNNING"
	VerificationStatusCompleted VerificationStatus = "COMPLETED"
	VerificationStatusFailed    VerificationStatus = "FAILED"
	VerificationStatusCanceled  VerificationStatus = "CANCELED"
)

type VerificationTrigger string

const (
	VerificationTriggerManual      VerificationTrigger = "MANUAL"
	VerificationTriggerScheduled   VerificationTrigger = "SCHEDULED"
	VerificationTriggerAfterBackup VerificationTrigger = "AFTER_BACKUP"
)

type pendingSpec struct {
	DatabaseID uuid.UUID
	Method     VerificationMethod
	BackupID   *uuid.UUID
	Physical   *PhysicalDetails
	Trigger    VerificationTrigger
}

func newPendingVerification(now time.Time, spec pendingSpec) *Verification {
	return &Verification{
		ID:                           uuid.New(),
		DatabaseID:                   spec.DatabaseID,
		Method:                       spec.Method,
		BackupID:                     spec.BackupID,
		AgentID:                      nil,
		Trigger:                      spec.Trigger,
		Status:                       VerificationStatusPending,
		AttemptCount:                 1,
		CreatedAt:                    now,
		StartedAt:                    nil,
		FinishedAt:                   nil,
		RestoreDurationMs:            nil,
		VerifyDurationMs:             nil,
		PgRestoreExitCode:            nil,
		RestoredDatabaseSizeBytes:    nil,
		TableCount:                   nil,
		SchemaCount:                  nil,
		FailMessage:                  nil,
		FailureDiagnosticOutput:      nil,
		IsFailureDiagnosticTruncated: false,
		TableStats:                   nil,
		Physical:                     spec.Physical,
	}
}
