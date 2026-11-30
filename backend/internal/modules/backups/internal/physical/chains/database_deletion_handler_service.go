package chains

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/databases"
)

func (s *Service) OnDatabaseDeleting(ctx context.Context, event databases.DatabaseDeleting) error {
	references, err := s.repository.GetDatabaseFileReferences(ctx, event.DatabaseID)
	if err != nil {
		return err
	}
	if err := s.storages.RequestFileDeletions(ctx, references); err != nil {
		return err
	}
	return s.deleteDatabaseRows(ctx, event.DatabaseID)
}

func (s *Service) deleteDatabaseRows(ctx context.Context, databaseID uuid.UUID) error {
	copyingIDs, err := s.repository.DeleteDatabaseRows(ctx, databaseID)
	if err != nil {
		return err
	}

	return s.copies.Attempts.CancelAfterCommit(ctx, copyingIDs)
}
