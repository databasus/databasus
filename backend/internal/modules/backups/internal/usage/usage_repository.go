package usage

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

type Repositories struct {
	usage *usageRepository
}

type usageRepository struct {
	db *gorm.DB
}

func NewRepositories(db *gorm.DB) Repositories {
	return Repositories{usage: &usageRepository{db: db}}
}

func (r *usageRepository) getDatabaseUsage(ctx context.Context, databaseID uuid.UUID) (float64, error) {
	return r.getTotal(ctx, usageScope{
		LogicalColumn: "backups_logical.database_id", PhysicalColumn: "backups_physical.database_id",
		WalColumn: "backups_physical_wal_segments.database_id",
	}, databaseID)
}

func (r *usageRepository) getStorageUsage(ctx context.Context, storageID uuid.UUID) (float64, error) {
	return r.getTotal(ctx, usageScope{
		LogicalColumn: "backups_logical_copies.storage_id", PhysicalColumn: "backups_physical_copies.storage_id",
		WalColumn: "backups_physical_wal_segment_copies.storage_id",
	}, storageID)
}

type usageScope struct {
	LogicalColumn  string
	PhysicalColumn string
	WalColumn      string
}

// A backup or a WAL segment counts once per stored copy: it takes space in each storage.
func (r *usageRepository) getTotal(ctx context.Context, scope usageScope, scopeID uuid.UUID) (float64, error) {
	query := fmt.Sprintf(`SELECT COALESCE(SUM(size_mb), 0) FROM (
		SELECT backups_logical.backup_size_mb AS size_mb FROM backups_logical_copies
		JOIN backups_logical ON backups_logical.id = backups_logical_copies.backup_id
		WHERE %s = @scopeID AND backups_logical.status = 'COMPLETED'
		AND backups_logical_copies.status = 'STORED'
		UNION ALL
		SELECT backups_physical.backup_size_mb AS size_mb FROM backups_physical_copies
		JOIN backups_physical ON backups_physical.id = backups_physical_copies.backup_id
		WHERE %s = @scopeID AND backups_physical.status = 'COMPLETED'
		AND backups_physical_copies.status = 'STORED'
		UNION ALL
		SELECT backups_physical_wal_segments.compressed_size_mb AS size_mb FROM backups_physical_wal_segment_copies
		JOIN backups_physical_wal_segments
			ON backups_physical_wal_segments.id = backups_physical_wal_segment_copies.wal_segment_id
		WHERE %s = @scopeID AND backups_physical_wal_segments.committed_at IS NOT NULL
		AND backups_physical_wal_segment_copies.status = 'STORED'
	) AS stored_backups`, scope.LogicalColumn, scope.PhysicalColumn, scope.WalColumn)
	var totalUsageMb float64

	err := database.Conn(ctx, r.db).Raw(query, map[string]any{"scopeID": scopeID}).Scan(&totalUsageMb).Error
	if err != nil {
		return 0, fmt.Errorf("read recorded backup usage: %w", err)
	}

	return totalUsageMb, nil
}
