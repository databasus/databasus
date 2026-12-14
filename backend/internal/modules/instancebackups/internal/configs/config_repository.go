package configs

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

const configColumns = "schedule_type, schedule_time_of_day, schedule_weekday, schedule_day_of_month, " +
	"schedule_cron_expression, retention_days, protection_state, next_destination_generation, should_back_up_every_storage, is_run_requested, " +
	"acknowledged_master_key_sha256, master_key_acknowledged_at, " +
	"recovered_by_operation_id, recovered_at, archive_namespace"

// Repositories are the repositories of the package. module.go builds them from the pool, so the
// services never hold it.
type Repositories struct {
	configs          *configRepository
	destinations     *destinationRepository
	selectedStorages *storageListRepository
	excludedStorages *storageListRepository
}

func NewRepositories(db *gorm.DB) Repositories {
	return Repositories{
		configs:      &configRepository{db: db},
		destinations: &destinationRepository{db: db},
		selectedStorages: &storageListRepository{
			db:            db,
			table:         "instancebackups_selected_storages",
			addedAtColumn: "selected_at",
		},
		excludedStorages: &storageListRepository{
			db:            db,
			table:         "instancebackups_excluded_storages",
			addedAtColumn: "excluded_at",
		},
	}
}

type configRepository struct {
	db *gorm.DB
}

func (r *configRepository) get(ctx context.Context) (Config, error) {
	return r.read(ctx, "")
}

// getForUpdate serializes every change of the settings and of the destinations.
func (r *configRepository) getForUpdate(ctx context.Context) (Config, error) {
	return r.read(ctx, " FOR UPDATE")
}

func (r *configRepository) read(ctx context.Context, lock string) (Config, error) {
	var configs []Config

	err := database.Conn(ctx, r.db).
		Raw("SELECT " + configColumns + " FROM instancebackups_configs WHERE id" + lock).
		Scan(&configs).Error
	if err != nil {
		return Config{}, fmt.Errorf("get the Databasus backup settings: %w", err)
	}

	if len(configs) == 0 {
		return Config{}, errConfigMissing
	}

	return configs[0], nil
}

func (r *configRepository) updateScheduleAndRetention(ctx context.Context, config Config) error {
	err := database.Conn(ctx, r.db).Exec(`UPDATE instancebackups_configs SET
		schedule_type = ?, schedule_time_of_day = ?, schedule_weekday = ?, schedule_day_of_month = ?,
		schedule_cron_expression = ?, retention_days = ?
		WHERE id`,
		config.ScheduleType, config.ScheduleTimeOfDay, config.ScheduleWeekday, config.ScheduleDayOfMonth,
		config.ScheduleCronExpression, config.RetentionDays,
	).Error
	if err != nil {
		return fmt.Errorf("update the Databasus backup schedule: %w", err)
	}

	return nil
}

func (r *configRepository) updateProtectionState(ctx context.Context, state ProtectionState) error {
	err := database.Conn(ctx, r.db).
		Exec("UPDATE instancebackups_configs SET protection_state = ? WHERE id", state).Error
	if err != nil {
		return fmt.Errorf("update the Databasus backup protection state: %w", err)
	}

	return nil
}

func (r *configRepository) updateNextDestinationGeneration(ctx context.Context, generation int64) error {
	err := database.Conn(ctx, r.db).
		Exec("UPDATE instancebackups_configs SET next_destination_generation = ? WHERE id", generation).Error
	if err != nil {
		return fmt.Errorf("update the next Databasus backup destination generation: %w", err)
	}

	return nil
}

func (r *configRepository) updateShouldBackUpEveryStorage(ctx context.Context, shouldBackUpEveryStorage bool) error {
	err := database.Conn(ctx, r.db).Exec(
		"UPDATE instancebackups_configs SET should_back_up_every_storage = ? WHERE id", shouldBackUpEveryStorage,
	).Error
	if err != nil {
		return fmt.Errorf("update the Databasus backup mode: %w", err)
	}

	return nil
}

func (r *configRepository) updateIsRunRequested(ctx context.Context, isRunRequested bool) error {
	err := database.Conn(ctx, r.db).
		Exec("UPDATE instancebackups_configs SET is_run_requested = ? WHERE id", isRunRequested).Error
	if err != nil {
		return fmt.Errorf("update the Databasus backup run request: %w", err)
	}

	return nil
}

// updateMasterKeyAcknowledgment sets both columns in one statement, because the schema requires
// them to be set together.
func (r *configRepository) updateMasterKeyAcknowledgment(
	ctx context.Context,
	masterKeySha256 *string,
	acknowledgedAt *time.Time,
) error {
	err := database.Conn(ctx, r.db).Exec(`UPDATE instancebackups_configs
		SET acknowledged_master_key_sha256 = ?, master_key_acknowledged_at = ? WHERE id`,
		masterKeySha256, acknowledgedAt,
	).Error
	if err != nil {
		return fmt.Errorf("update the master key acknowledgment: %w", err)
	}

	return nil
}

// countRows reads how many settings rows a database of any schema version holds, without creating
// the table.
func (r *configRepository) countRows(ctx context.Context) (int64, error) {
	isPresent, err := database.HasTable(ctx, r.db, "public.instancebackups_configs")
	if err != nil || !isPresent {
		return 0, err
	}

	var count int64

	err = database.Conn(ctx, r.db).Raw("SELECT count(*) FROM instancebackups_configs").Scan(&count).Error
	if err != nil {
		return 0, fmt.Errorf("count the Databasus backup settings: %w", err)
	}

	return count, nil
}

// updateRecoveryMarker sets both columns in one statement, because the schema requires them to be
// set together.
func (r *configRepository) updateRecoveryMarker(
	ctx context.Context,
	operationID *uuid.UUID,
	recoveredAt *time.Time,
) error {
	err := database.Conn(ctx, r.db).Exec(`UPDATE instancebackups_configs
		SET recovered_by_operation_id = ?, recovered_at = ? WHERE id`,
		operationID, recoveredAt,
	).Error
	if err != nil {
		return fmt.Errorf("update the recovery marker: %w", err)
	}

	return nil
}

func (r *configRepository) isEnabled(ctx context.Context) (bool, error) {
	var enabled []bool
	err := database.Conn(ctx, r.db).Raw(`SELECT should_back_up_every_storage OR EXISTS (
 SELECT 1 FROM instancebackups_selected_storages
 ) FROM instancebackups_configs WHERE id`).Scan(&enabled).Error
	if err != nil {
		return false, fmt.Errorf("read Databasus backup enablement: %w", err)
	}
	if len(enabled) == 0 {
		return false, errConfigMissing
	}

	return enabled[0], nil
}
