package catalog

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/databases"
)

type SourceClustersDeps struct {
	Repository *SourceClusterRepository
	Databases  databases.Module
	Transactor *database.Transactor
	Clock      clock.Source
}

// SourceClusters answers the current source cluster of a physical database, creating the first one
// from the database's saved identity when its first backup or WAL session needs one.
type SourceClusters struct {
	repository *SourceClusterRepository
	databases  databases.Module
	transactor *database.Transactor
	clock      clock.Source
}

func NewSourceClusters(deps SourceClustersDeps) *SourceClusters {
	return &SourceClusters{
		repository: deps.Repository,
		databases:  deps.Databases,
		transactor: deps.Transactor,
		clock:      deps.Clock,
	}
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

	identity := SourceClusterIdentity{
		DatabaseID:          databaseID,
		SystemIdentifier:    settings.SystemIdentifier,
		PostgresqlVersion:   settings.Version,
		WalSegmentSizeBytes: settings.WalSegmentSizeBytes,
	}

	// A starting backup locks the database row and then creates the first source cluster in the same
	// transaction. A creator that inserted without that lock would hold a pending row of the unique
	// index while waiting for the database row in its foreign key check, and the backup would wait
	// for that pending row: a deadlock. Taking the same lock first orders every creator behind it.
	var created *SourceCluster
	err = s.transactor.Transaction(ctx, func(ctx context.Context) error {
		if err := s.databases.LockDatabaseForBackup(ctx, databaseID); err != nil {
			return err
		}

		var err error
		created, err = s.repository.GetOrCreateCurrent(ctx, identity, s.clock.Now())

		return err
	})
	if err != nil {
		return nil, err
	}

	return created, nil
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
