package catalog

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"databasus-backend/internal/lib/database"
)

type SourceClusterRepository struct{ db *gorm.DB }

func NewSourceClusterRepository(db *gorm.DB) *SourceClusterRepository {
	return &SourceClusterRepository{db: db}
}

func (r *SourceClusterRepository) FindByID(ctx context.Context, id uuid.UUID) (*SourceCluster, bool, error) {
	var sourceCluster SourceCluster

	err := database.Conn(ctx, r.db).Where("id = ?", id).First(&sourceCluster).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("find the physical source cluster: %w", err)
	}

	return &sourceCluster, true, nil
}

func (r *SourceClusterRepository) FindCurrent(ctx context.Context, databaseID uuid.UUID) (*SourceCluster, bool, error) {
	var sourceCluster SourceCluster

	err := database.Conn(ctx, r.db).
		Where("database_id = ? AND closed_at IS NULL", databaseID).
		First(&sourceCluster).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("find the current physical source cluster: %w", err)
	}

	return &sourceCluster, true, nil
}

// FindCurrentForUpdate locks the current source cluster, so two adoptions of one database run one
// after the other.
func (r *SourceClusterRepository) FindCurrentForUpdate(
	ctx context.Context,
	databaseID uuid.UUID,
) (*SourceCluster, bool, error) {
	var sourceCluster SourceCluster

	err := database.Conn(ctx, r.db).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("database_id = ? AND closed_at IS NULL", databaseID).
		First(&sourceCluster).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("lock the current physical source cluster: %w", err)
	}

	return &sourceCluster, true, nil
}

// GetOrCreateCurrent creates the first source cluster from the saved identity when the database has
// no current one. Two callers at once create one, guarded by the index on the open source cluster.
func (r *SourceClusterRepository) GetOrCreateCurrent(
	ctx context.Context,
	identity SourceClusterIdentity,
	now time.Time,
) (*SourceCluster, error) {
	if current, isFound, err := r.FindCurrent(ctx, identity.DatabaseID); err != nil || isFound {
		return current, err
	}

	if err := database.Conn(ctx, r.db).Exec(`INSERT INTO backups_physical_source_clusters
		(id, database_id, system_identifier, postgresql_version, wal_segment_size_bytes, adopted_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (database_id) WHERE closed_at IS NULL DO NOTHING`,
		uuid.New(), identity.DatabaseID, identity.SystemIdentifier, identity.PostgresqlVersion,
		identity.WalSegmentSizeBytes, now,
	).Error; err != nil {
		return nil, fmt.Errorf("create the first physical source cluster: %w", err)
	}

	current, isFound, err := r.FindCurrent(ctx, identity.DatabaseID)
	if err != nil {
		return nil, err
	}
	if !isFound {
		return nil, errFirstSourceClusterNotCreated
	}

	return current, nil
}

// ListByDatabase returns the source clusters of the database oldest first. The open cluster is always the
// newest, and a closed one ended when the next was adopted.
func (r *SourceClusterRepository) ListByDatabase(ctx context.Context, databaseID uuid.UUID) ([]*SourceCluster, error) {
	var sourceClusters []*SourceCluster

	if err := database.Conn(ctx, r.db).
		Where("database_id = ?", databaseID).
		Order("closed_at IS NULL, closed_at ASC, adopted_at ASC, id ASC").
		Find(&sourceClusters).Error; err != nil {
		return nil, fmt.Errorf("list the physical source clusters: %w", err)
	}

	return sourceClusters, nil
}

func (r *SourceClusterRepository) Close(ctx context.Context, id uuid.UUID, closedAt time.Time) error {
	return database.Conn(ctx, r.db).
		Model(&SourceCluster{}).
		Where("id = ? AND closed_at IS NULL", id).
		Update("closed_at", closedAt).Error
}

func (r *SourceClusterRepository) Insert(ctx context.Context, sourceCluster *SourceCluster) error {
	if sourceCluster.ID == uuid.Nil {
		sourceCluster.ID = uuid.New()
	}

	if err := database.Conn(ctx, r.db).Create(sourceCluster).Error; err != nil {
		return fmt.Errorf("insert the physical source cluster: %w", err)
	}

	return nil
}
