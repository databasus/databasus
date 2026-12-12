package files

import (
	"context"

	"github.com/google/uuid"
)

type DiscardedFiles struct {
	PendingDeletionID uuid.UUID
	DatabaseID        uuid.UUID
	References        []StoredFileReference
}

func (s *Store) RequestDiscardedFileDeletions(ctx context.Context, request DiscardedFiles) error {
	if !s.repository.IsInTransaction(ctx) {
		return ErrTransactionRequired
	}

	scopes, err := s.repository.GetOriginalCleanupScopes(ctx, request)
	if err != nil {
		return err
	}

	for _, reference := range request.References {
		reference.IsUnpublished = true
		var scope *CleanupScope
		if originalScope, hasScope := scopes[reference.StorageID]; hasScope {
			scope = &originalScope
		}

		deletion := FileDeletionRequest{References: []StoredFileReference{reference}, Scope: scope}
		if request.PendingDeletionID != uuid.Nil {
			deletion.registrations = map[StoredFileReference]uuid.UUID{reference: request.PendingDeletionID}
		}

		if err := s.requestFileDeletions(ctx, deletion); err != nil {
			return err
		}
	}

	return nil
}
