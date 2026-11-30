package storagewriteincidents

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

type Repositories struct {
	incidents *incidentRepository
}

func NewRepositories(db *gorm.DB) Repositories {
	return Repositories{incidents: &incidentRepository{db: db}}
}

type incidentRepository struct {
	db *gorm.DB
}

type incidentRow struct {
	ConfigStorageID uuid.UUID      `gorm:"column:config_storage_id"`
	DatabaseID      uuid.UUID      `gorm:"column:database_id"`
	StorageID       uuid.UUID      `gorm:"column:storage_id"`
	FirstFailedAt   time.Time      `gorm:"column:first_failed_at"`
	FailedWrites    pq.StringArray `gorm:"column:failed_writes;type:text[]"`
	LastNotifiedAt  *time.Time     `gorm:"column:last_notified_at"`
	IsNotifying     bool           `gorm:"column:is_notifying"`
}

func (r incidentRow) toIncident() Incident {
	failedWrites := make([]WriteKind, 0, len(r.FailedWrites))
	for _, failedWrite := range r.FailedWrites {
		failedWrites = append(failedWrites, WriteKind(failedWrite))
	}

	return Incident{
		ConfigStorageID: r.ConfigStorageID,
		DatabaseID:      r.DatabaseID,
		StorageID:       r.StorageID,
		FirstFailedAt:   r.FirstFailedAt.UTC(),
		FailedWrites:    failedWrites,
		IsNotified:      r.LastNotifiedAt != nil,
		IsNotifying:     r.IsNotifying,
	}
}

// recordFailure keeps the first failure of a running incident and adds the kind to its failed
// writes. A selection deleted meanwhile refuses the row through its foreign key.
func (r *incidentRepository) recordFailure(
	ctx context.Context,
	configStorageID uuid.UUID,
	kind WriteKind,
	failedAt time.Time,
) error {
	return database.Conn(ctx, r.db).Exec(`INSERT INTO backups_storage_write_incidents
			(config_storage_id, first_failed_at, last_failed_at, failed_writes)
		VALUES (?, ?, ?, ARRAY[?]::text[])
		ON CONFLICT (config_storage_id) DO UPDATE SET
			last_failed_at = GREATEST(backups_storage_write_incidents.last_failed_at, EXCLUDED.last_failed_at),
			failed_writes = CASE
				WHEN EXCLUDED.failed_writes[1] = ANY(backups_storage_write_incidents.failed_writes)
					THEN backups_storage_write_incidents.failed_writes
				ELSE backups_storage_write_incidents.failed_writes || EXCLUDED.failed_writes
			END`,
		configStorageID, failedAt, failedAt, string(kind),
	).Error
}

// deleteForSelection closes the incident of the selection, if there is one, and reads whether its
// config still notifies on BACKUP_FAILED.
func (r *incidentRepository) deleteForSelection(
	ctx context.Context,
	configStorageID uuid.UUID,
) (Incident, bool, error) {
	var rows []incidentRow

	err := database.Conn(ctx, r.db).Raw(`DELETE FROM backups_storage_write_incidents incident
		USING backups_config_storages selection
		JOIN backups_configs config ON config.database_id = selection.database_id
		WHERE incident.config_storage_id = ? AND selection.id = incident.config_storage_id
		RETURNING incident.config_storage_id, selection.database_id, selection.storage_id,
			incident.first_failed_at, incident.failed_writes, incident.last_notified_at,
			'BACKUP_FAILED' = ANY(config.notification_triggers) AS is_notifying`,
		configStorageID,
	).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return Incident{}, false, err
	}

	return rows[0].toIncident(), true, nil
}

type dueNotifications struct {
	now            time.Time
	openedBefore   time.Time
	notifiedBefore time.Time
}

// markDueNotified marks the incidents that are due a notification as notified and returns them. An
// incident is due once its threshold passed without a notification, or once the repeat interval
// passed since its last one. The trigger is read here, so an incident of a config without it stays
// unnotified until the trigger is turned on.
func (r *incidentRepository) markDueNotified(ctx context.Context, due dueNotifications) ([]Incident, error) {
	var rows []incidentRow

	err := database.Conn(ctx, r.db).Raw(`UPDATE backups_storage_write_incidents incident
		SET last_notified_at = ?
		FROM backups_config_storages selection
		JOIN backups_configs config ON config.database_id = selection.database_id
		WHERE selection.id = incident.config_storage_id
			AND 'BACKUP_FAILED' = ANY(config.notification_triggers)
			AND ((incident.last_notified_at IS NULL AND incident.first_failed_at <= ?)
				OR incident.last_notified_at <= ?)
		RETURNING incident.config_storage_id, selection.database_id, selection.storage_id,
			incident.first_failed_at, incident.failed_writes, incident.last_notified_at, TRUE AS is_notifying`,
		due.now, due.openedBefore, due.notifiedBefore,
	).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	incidents := make([]Incident, 0, len(rows))
	for _, row := range rows {
		incidents = append(incidents, row.toIncident())
	}

	return incidents, nil
}
