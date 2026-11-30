// Package configs owns the Databasus backup settings: the shared schedule and retention, the mode,
// the manual selection and the exclusions, the delivery state of every destination with its
// generation, the protection lifecycle, the setup reminder and the acknowledgment that root admin
// saved the current master key.
package configs

import (
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/schedule"
)

// ProtectionState is the persisted lifecycle of protection. Health combines it with the outcomes
// of each destination.
type ProtectionState string

const (
	// ProtectionStateNotConfigured is a new installation that never selected a destination.
	ProtectionStateNotConfigured ProtectionState = "NOT_CONFIGURED"
	// ProtectionStateInitializing waits for the first successful copy after the first destination appeared.
	ProtectionStateInitializing ProtectionState = "INITIALIZING"
	// ProtectionStateProtected had a successful copy since destinations were selected.
	ProtectionStateProtected ProtectionState = "PROTECTED"
	// ProtectionStateStopped lost its last destination.
	ProtectionStateStopped ProtectionState = "STOPPED"
	// ProtectionStateResuming waits for the first successful copy after a stop.
	ProtectionStateResuming ProtectionState = "RESUMING"
)

const (
	DefaultRetentionDays = 30
)

// Config is the singleton row of the settings.
type Config struct {
	ScheduleType              schedule.Type   `gorm:"column:schedule_type"`
	ScheduleTimeOfDay         *string         `gorm:"column:schedule_time_of_day"`
	ScheduleWeekday           *int            `gorm:"column:schedule_weekday"`
	ScheduleDayOfMonth        *int            `gorm:"column:schedule_day_of_month"`
	ScheduleCronExpression    *string         `gorm:"column:schedule_cron_expression"`
	RetentionDays             int             `gorm:"column:retention_days"`
	ProtectionState           ProtectionState `gorm:"column:protection_state"`
	NextDestinationGeneration int64           `gorm:"column:next_destination_generation"`
	// ShouldBackUpEveryStorage starts as the upgrade decided from the number of storages, so
	// IsDefault leaves it out.
	ShouldBackUpEveryStorage    bool       `gorm:"column:should_back_up_every_storage"`
	IsRunRequested              bool       `gorm:"column:is_run_requested"`
	AcknowledgedMasterKeySha256 *string    `gorm:"column:acknowledged_master_key_sha256"`
	MasterKeyAcknowledgedAt     *time.Time `gorm:"column:master_key_acknowledged_at"`
	// RecoveredByOperationID is the recovery that produced this database. Publication checks it to
	// recognize its own staged database after a crash.
	RecoveredByOperationID *uuid.UUID `gorm:"column:recovered_by_operation_id"`
	RecoveredAt            *time.Time `gorm:"column:recovered_at"`
	// ArchiveNamespace prefixes the file names of this installation's Databasus backups, so
	// retention never touches another installation's files in a shared storage. It is random,
	// so IsDefault leaves it out.
	ArchiveNamespace uuid.UUID `gorm:"column:archive_namespace"`
}

func (c Config) GetSchedule() schedule.Schedule {
	return schedule.Schedule{
		Type:           c.ScheduleType,
		TimeOfDay:      c.ScheduleTimeOfDay,
		Weekday:        c.ScheduleWeekday,
		DayOfMonth:     c.ScheduleDayOfMonth,
		CronExpression: c.ScheduleCronExpression,
	}
}

// IsDefault reports whether the row still holds the values a migration creates it with, so an
// installation whose owner never changed them counts as automatically initialized.
func (c Config) IsDefault() bool {
	return c.ScheduleType == schedule.TypeHourly &&
		c.ScheduleTimeOfDay == nil &&
		c.ScheduleWeekday == nil &&
		c.ScheduleDayOfMonth == nil &&
		c.ScheduleCronExpression == nil &&
		c.RetentionDays == DefaultRetentionDays &&
		c.ProtectionState == ProtectionStateNotConfigured &&
		c.NextDestinationGeneration == 1 &&
		!c.IsRunRequested &&
		c.AcknowledgedMasterKeySha256 == nil &&
		c.MasterKeyAcknowledgedAt == nil &&
		c.RecoveredByOperationID == nil &&
		c.RecoveredAt == nil
}

// Settings are the fields root admin edits. While ShouldBackUpEveryStorage is on, every storage
// except ExcludedStorageIDs is a destination; otherwise SelectedStorageIDs are. Both lists are kept
// whichever mode is on.
type Settings struct {
	Schedule                 schedule.Schedule
	RetentionDays            int
	ShouldBackUpEveryStorage bool
	SelectedStorageIDs       []uuid.UUID
	ExcludedStorageIDs       []uuid.UUID
}

// Destination is the delivery state of one storage while it is a destination. The row only
// records deliveries; the mode, the exclusions and the manual selection decide the destinations.
// It owns no provider settings.
type Destination struct {
	StorageID                uuid.UUID  `gorm:"column:storage_id"`
	DestinationGeneration    int64      `gorm:"column:destination_generation"`
	DestinationSince         time.Time  `gorm:"column:destination_since"`
	OutstandingDueAt         *time.Time `gorm:"column:outstanding_due_at"`
	LastSuccessfulSnapshotAt *time.Time `gorm:"column:last_successful_snapshot_at"`
	LastError                *string    `gorm:"column:last_error"`
}

func (Destination) TableName() string {
	return "instancebackups_destination_states"
}

// GetOutstandingDueAt is the earliest scheduled occurrence the destination still owes a copy for. A
// due occurrence nothing recorded yet, such as while no job runs, counts from the destination's last
// successful snapshot or the moment it became a destination.
func (d Destination) GetOutstandingDueAt(destinationSchedule schedule.Schedule, now time.Time) *time.Time {
	if d.OutstandingDueAt != nil {
		return d.OutstandingDueAt
	}

	nextOccurrence := destinationSchedule.GetNextOccurrence(d.getCoveredUntil())
	if nextOccurrence.IsZero() || nextOccurrence.After(now) {
		return nil
	}

	return &nextOccurrence
}

func (d Destination) getCoveredUntil() time.Time {
	if d.LastSuccessfulSnapshotAt != nil && d.LastSuccessfulSnapshotAt.After(d.DestinationSince) {
		return *d.LastSuccessfulSnapshotAt
	}

	return d.DestinationSince
}

// DeliveryOutcome is the result of one copy at the destination it was made for. A nil LastError is a
// success, whose snapshot covers every occurrence the destination owed up to SnapshotAt.
type DeliveryOutcome struct {
	StorageID             uuid.UUID
	DestinationGeneration int64
	SnapshotAt            time.Time
	LastError             *string
}
