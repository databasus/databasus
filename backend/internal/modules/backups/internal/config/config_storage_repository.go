package config

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/database"
)

// positionShift moves the kept rows out of the way of the final positions, so rewriting the order
// never meets the uniqueness of (database_id, position) halfway.
const positionShift = 1_000_000

type configStorageRow struct {
	ID         uuid.UUID `gorm:"column:id"`
	DatabaseID uuid.UUID `gorm:"column:database_id"`
	StorageID  uuid.UUID `gorm:"column:storage_id"`
}

type storageSyncRow struct {
	DatabaseID         uuid.UUID `gorm:"column:database_id"`
	StorageID          uuid.UUID `gorm:"column:storage_id"`
	StoredBackupCount  int64     `gorm:"column:stored_backup_count"`
	PendingBackupCount int64     `gorm:"column:pending_backup_count"`
	FailingBackupCount int64     `gorm:"column:failing_backup_count"`
}

type completedBackupCountRow struct {
	DatabaseID           uuid.UUID `gorm:"column:database_id"`
	CompletedBackupCount int64     `gorm:"column:completed_backup_count"`
}

// A storage already in the list keeps its selection ID, a new one gets a new ID, and a dropped one
// loses its row.
func (r *Repository) SaveConfigStorages(
	ctx context.Context,
	databaseID uuid.UUID,
	configStorages []ConfigStorage,
) ([]ConfigStorage, error) {
	currentStorages, err := r.listConfigStorages(ctx, []uuid.UUID{databaseID})
	if err != nil {
		return nil, err
	}

	selectionIDs := make(map[uuid.UUID]uuid.UUID, len(currentStorages[databaseID]))
	for _, currentStorage := range currentStorages[databaseID] {
		selectionIDs[currentStorage.StorageID] = currentStorage.ID
	}

	keptStorageIDs := make([]uuid.UUID, 0, len(configStorages))
	for _, configStorage := range configStorages {
		keptStorageIDs = append(keptStorageIDs, configStorage.StorageID)
	}

	if err := r.deleteDroppedConfigStorages(ctx, databaseID, keptStorageIDs); err != nil {
		return nil, err
	}

	err = database.Conn(ctx, r.db).
		Exec("UPDATE backups_config_storages SET position = position + ? WHERE database_id = ?",
			positionShift, databaseID).
		Error
	if err != nil {
		return nil, fmt.Errorf("shift the storage positions of the backup config: %w", err)
	}

	savedStorages := make([]ConfigStorage, 0, len(configStorages))
	for position, configStorage := range configStorages {
		selectionID, isListed := selectionIDs[configStorage.StorageID]
		if !isListed {
			selectionID = uuid.New()
		}

		err := database.Conn(ctx, r.db).
			Exec(`INSERT INTO backups_config_storages (id, database_id, storage_id, position)
			VALUES (?, ?, ?, ?)
			ON CONFLICT (id) DO UPDATE SET position = EXCLUDED.position`,
				selectionID, databaseID, configStorage.StorageID, position,
			).
			Error
		if err != nil {
			return nil, fmt.Errorf("save a storage of the backup config: %w", err)
		}

		configStorage.ID = selectionID
		savedStorages = append(savedStorages, configStorage)
	}

	return savedStorages, nil
}

func (r *Repository) deleteDroppedConfigStorages(
	ctx context.Context,
	databaseID uuid.UUID,
	keptStorageIDs []uuid.UUID,
) error {
	query := "DELETE FROM backups_config_storages WHERE database_id = ?"
	values := []any{databaseID}

	if len(keptStorageIDs) > 0 {
		query += " AND storage_id NOT IN ?"
		values = append(values, keptStorageIDs)
	}

	if err := database.Conn(ctx, r.db).Exec(query, values...).Error; err != nil {
		return fmt.Errorf("delete the dropped storages of the backup config: %w", err)
	}

	return nil
}

func (r *Repository) IsConfigStorageSelected(ctx context.Context, configStorageID uuid.UUID) (bool, error) {
	var count int64

	err := database.Conn(ctx, r.db).
		Raw("SELECT count(*) FROM backups_config_storages WHERE id = ?", configStorageID).
		Scan(&count).Error
	if err != nil {
		return false, fmt.Errorf("check the storage selection of the backup config: %w", err)
	}

	return count > 0, nil
}

func (r *Repository) listConfigStorages(
	ctx context.Context,
	databaseIDs []uuid.UUID,
) (map[uuid.UUID][]ConfigStorage, error) {
	configStorages := make(map[uuid.UUID][]ConfigStorage, len(databaseIDs))
	if len(databaseIDs) == 0 {
		return configStorages, nil
	}

	var rows []configStorageRow

	err := database.Conn(ctx, r.db).
		Raw(`SELECT id, database_id, storage_id FROM backups_config_storages
			WHERE database_id IN ? ORDER BY database_id, position`, databaseIDs).
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list the storages of the backup configs: %w", err)
	}

	for _, row := range rows {
		configStorages[row.DatabaseID] = append(configStorages[row.DatabaseID], ConfigStorage{
			ID:        row.ID,
			StorageID: row.StorageID,
			Sync:      StorageSync{},
		})
	}

	return configStorages, nil
}

// A copy that is not stored counts as failing once an attempt failed. The summary of a physical config
// counts its completed full and incremental backups.
func (r *Repository) listStorageSyncs(ctx context.Context, databaseIDs []uuid.UUID) ([]storageSyncRow, error) {
	var rows []storageSyncRow

	err := database.Conn(ctx, r.db).Raw(`SELECT database_id, storage_id,
			count(*) FILTER (WHERE status = 'STORED') AS stored_backup_count,
			count(*) FILTER (WHERE status <> 'STORED' AND last_failed_at IS NULL) AS pending_backup_count,
			count(*) FILTER (WHERE status <> 'STORED' AND last_failed_at IS NOT NULL) AS failing_backup_count
		FROM (
			SELECT backups_logical.database_id, backups_logical_copies.storage_id,
				backups_logical_copies.status, backups_logical_copies.last_failed_at
			FROM backups_logical_copies
			JOIN backups_logical ON backups_logical.id = backups_logical_copies.backup_id
			WHERE backups_logical.database_id IN @databaseIDs AND backups_logical.status = 'COMPLETED'
			UNION ALL
			SELECT backups_physical.database_id, backups_physical_copies.storage_id,
				backups_physical_copies.status, backups_physical_copies.last_failed_at
			FROM backups_physical_copies
			JOIN backups_physical ON backups_physical.id = backups_physical_copies.backup_id
			WHERE backups_physical.database_id IN @databaseIDs AND backups_physical.status = 'COMPLETED'
		) AS completed_backup_copies
		GROUP BY database_id, storage_id`, map[string]any{"databaseIDs": databaseIDs},
	).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("count the backup copies of each storage: %w", err)
	}

	return rows, nil
}

func (r *Repository) listCompletedBackupCounts(
	ctx context.Context,
	databaseIDs []uuid.UUID,
) (map[uuid.UUID]int64, error) {
	var rows []completedBackupCountRow

	err := database.Conn(ctx, r.db).Raw(`SELECT database_id, count(*) AS completed_backup_count
		FROM (
			SELECT database_id FROM backups_logical WHERE database_id IN @databaseIDs AND status = 'COMPLETED'
			UNION ALL
			SELECT database_id FROM backups_physical WHERE database_id IN @databaseIDs AND status = 'COMPLETED'
		) AS completed_backups
		GROUP BY database_id`, map[string]any{"databaseIDs": databaseIDs},
	).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("count the completed backups: %w", err)
	}

	counts := make(map[uuid.UUID]int64, len(rows))
	for _, row := range rows {
		counts[row.DatabaseID] = row.CompletedBackupCount
	}

	return counts, nil
}

func (r *Repository) CountBackupsStoredOnlyIn(
	ctx context.Context,
	databaseID uuid.UUID,
	storageIDs []uuid.UUID,
) (int64, error) {
	var count int64

	err := database.Conn(ctx, r.db).Raw(`SELECT count(*) FROM backups_logical
		WHERE backups_logical.database_id = ? AND backups_logical.status = 'COMPLETED'
		AND EXISTS (SELECT 1 FROM backups_logical_copies
			WHERE backups_logical_copies.backup_id = backups_logical.id
			AND backups_logical_copies.status = 'STORED')
		AND NOT EXISTS (SELECT 1 FROM backups_logical_copies
			WHERE backups_logical_copies.backup_id = backups_logical.id
			AND backups_logical_copies.status = 'STORED'
			AND backups_logical_copies.storage_id NOT IN ?)`, databaseID, storageIDs,
	).Scan(&count).Error
	if err != nil {
		return 0, fmt.Errorf("count the backups stored only in the storages: %w", err)
	}

	return count, nil
}

func (r *Repository) attachConfigStorages(ctx context.Context, configs []BackupConfig) error {
	databaseIDs := make([]uuid.UUID, 0, len(configs))
	for _, backupConfig := range configs {
		databaseIDs = append(databaseIDs, backupConfig.DatabaseID)
	}

	configStorages, err := r.listConfigStorages(ctx, databaseIDs)
	if err != nil {
		return err
	}

	for index := range configs {
		configs[index].Storages = configStorages[configs[index].DatabaseID]
		if configs[index].Storages == nil {
			configs[index].Storages = []ConfigStorage{}
		}
	}

	return nil
}
