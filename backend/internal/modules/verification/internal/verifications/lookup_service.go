package verifications

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/databases"
)

func (s *Service) getDatabase(ctx context.Context, id uuid.UUID) (databases.Database, error) {
	foundDatabases, err := s.databases.GetDatabases(ctx, []uuid.UUID{id})
	if err != nil {
		return databases.Database{}, err
	}
	if len(foundDatabases) == 0 {
		return databases.Database{}, ErrDatabaseNotFound
	}
	return foundDatabases[0], nil
}
