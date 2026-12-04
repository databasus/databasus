package verifications

import (
	"time"

	"github.com/google/uuid"
)

// PhysicalDetails is what a physical verification adds to its run: what it restores and what the
// restored cluster showed.
type PhysicalDetails struct {
	VerificationID uuid.UUID          `gorm:"column:run_id;type:uuid;primaryKey"`
	Method         VerificationMethod `gorm:"column:method;type:text;not null"`

	// BackupID is the backup a manual verification restores. TargetTime is the target time a manual
	// verification of a WAL range restores to. Both are empty for an automatic verification, which
	// restores the latest restorable moment.
	BackupID   *uuid.UUID `gorm:"column:backup_id;type:uuid"`
	TargetTime *time.Time `gorm:"column:target_time"`
	// SourceClusterID is the source cluster whose set the claim planned, so the agent restores the
	// major it was given even when a newer source cluster gains a backup before it opens the set.
	SourceClusterID *uuid.UUID `gorm:"column:source_cluster_id;type:uuid"`

	ExpectedEndLSN  *string          `gorm:"column:expected_end_lsn"`
	ReachedLSN      *string          `gorm:"column:reached_lsn"`
	RestoredToAt    *time.Time       `gorm:"column:restored_to_at"`
	DatabaseCount   *int             `gorm:"column:database_count"`
	ChecksumsStatus *ChecksumsStatus `gorm:"column:checksums_status;type:text"`
}

func (PhysicalDetails) TableName() string {
	return "verification_runs_physical"
}

// GetRestoredToAt is the moment the cluster is restored to. A verification of a WAL range knows it
// from its start, the others once the agent opens their set.
func (d *PhysicalDetails) GetRestoredToAt() *time.Time {
	if d.RestoredToAt != nil {
		return d.RestoredToAt
	}

	return d.TargetTime
}

type ChecksumsStatus string

const (
	ChecksumsStatusVerified         ChecksumsStatus = "VERIFIED"
	ChecksumsStatusDisabledOnSource ChecksumsStatus = "DISABLED_ON_SOURCE"
)
