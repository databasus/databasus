package files

import (
	"context"
	"slices"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/database"
)

type CleanupScope struct {
	DatabaseID  uuid.UUID
	WorkspaceID uuid.UUID
}

type FileDeletionRequest struct {
	registrations map[StoredFileReference]uuid.UUID
	References    []StoredFileReference
	Scope         *CleanupScope
}

type CleanupSummary struct {
	PendingFileCount int64
	FailedFileCount  int64
}

func (s *Store) RequestScopedFileDeletions(ctx context.Context, request FileDeletionRequest) error {
	if !s.repository.IsInTransaction(ctx) {
		return ErrTransactionRequired
	}

	return s.requestFileDeletions(ctx, request)
}

func (s *Store) requestFileDeletions(ctx context.Context, request FileDeletionRequest) error {
	if len(request.References) == 0 {
		return nil
	}

	if err := s.selectRegistrations(ctx, &request); err != nil {
		return err
	}

	if err := s.repository.InsertOrTake(ctx, request, s.clock.Now()); err != nil {
		return err
	}

	return database.AfterCommit(ctx, func(context.Context) {
		s.requestDeletionPass()
	})
}

func (s *Store) requestDeletionPass() {
	select {
	case s.deletionRequests <- struct{}{}:
	default:
	}
}

func (s *Store) GetCleanupSummaries(
	ctx context.Context,
	scopes []CleanupScope,
) (map[CleanupScope]CleanupSummary, error) {
	return s.repository.GetCleanupSummaries(ctx, scopes)
}

func (s *Store) GetStoragePendingDeletions(ctx context.Context, storageID uuid.UUID) ([]PendingDeletion, error) {
	return s.repository.ListByStorage(ctx, storageID)
}

func (s *Store) selectRegistrations(ctx context.Context, request *FileDeletionRequest) error {
	if request.registrations != nil {
		return nil
	}

	var unfinished []uuid.UUID
	for _, ref := range request.References {
		if ref.IsUnpublished {
			unfinished = append(unfinished, ref.StorageID)
		}
	}
	if len(unfinished) == 0 {
		return nil
	}

	registeredOnly, err := s.repository.GetStorageIDsByType(ctx, unfinished, s.locator.GetRegisteredCleanupTypes())
	if err != nil || len(registeredOnly) == 0 {
		return err
	}

	writes, _ := ctx.Value(primaryWritesKey{}).(*primaryWrites)
	request.registrations = make(map[StoredFileReference]uuid.UUID)
	selected := make([]StoredFileReference, 0, len(request.References))
	for _, ref := range request.References {
		if ref.IsUnpublished && slices.Contains(registeredOnly, ref.StorageID) {
			id, owned := writes.registrationFor(ref)
			if !owned {
				continue
			}
			request.registrations[ref] = id
		}
		selected = append(selected, ref)
	}
	request.References = selected
	return nil
}
