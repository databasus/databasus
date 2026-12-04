package catalog

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/modules/databases"
)

type SourceClustersDeps struct {
	Repository *SourceClusterRepository
	Databases  databases.Module
	Clock      clock.Source
}

// SourceClusters answers the current source cluster of a physical database, creating the first one
// from the database's saved identity when its first backup or WAL session needs one.
type SourceClusters struct {
	repository *SourceClusterRepository
	databases  databases.Module
	clock      clock.Source
}

func NewSourceClusters(deps SourceClustersDeps) *SourceClusters {
	return &SourceClusters{repository: deps.Repository, databases: deps.Databases, clock: deps.Clock}
}

func (s *SourceClusters) GetCurrent(ctx context.Context, databaseID uuid.UUID) (*SourceCluster, error) {
	current, isFound, err := s.repository.FindCurrent(ctx, databaseID)
	if err != nil || isFound {
		return current, err
	}

	settings, err := s.databases.GetPostgresqlPhysicalConnectionSettings(ctx, databaseID)
	if err != nil {
		return nil, fmt.Errorf("read the saved identity of the physical database: %w", err)
	}

	return s.repository.GetOrCreateCurrent(ctx, SourceClusterIdentity{
		DatabaseID:          databaseID,
		SystemIdentifier:    settings.SystemIdentifier,
		PostgresqlVersion:   settings.Version,
		WalSegmentSizeBytes: settings.WalSegmentSizeBytes,
	}, s.clock.Now())
}

func (s *SourceClusters) GetByID(ctx context.Context, sourceClusterID uuid.UUID) (*SourceCluster, error) {
	sourceCluster, isFound, err := s.repository.FindByID(ctx, sourceClusterID)
	if err != nil {
		return nil, err
	}

	if !isFound {
		return nil, ErrSourceClusterNotFound
	}

	return sourceCluster, nil
}

// GetFirst returns the oldest source cluster of the database, which holds the history recorded
// before source clusters existed.
func (s *SourceClusters) GetFirst(ctx context.Context, databaseID uuid.UUID) (*SourceCluster, error) {
	sourceClusters, err := s.repository.ListByDatabase(ctx, databaseID)
	if err != nil {
		return nil, err
	}

	if len(sourceClusters) == 0 {
		return s.GetCurrent(ctx, databaseID)
	}

	return sourceClusters[0], nil
}
