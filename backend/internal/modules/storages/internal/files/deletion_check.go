package files

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages/internal/providers"
)

type checkedFilesKey struct{}

type deletionChecker interface {
	CheckDeletion(context.Context, providers.FileAccess) error
}

func (s *Store) GetDeletableFiles(ctx context.Context, references []StoredFileReference) map[StoredFileReference]bool {
	return s.getDeletableFiles(ctx, references, false)
}

type CheckedDeletions map[StoredFileReference]bool

// A copy can publish while S3 is answering.
func (checked CheckedDeletions) WithContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, checkedFilesKey{}, checked)
}

func (s *Store) CheckFileDeletions(ctx context.Context, references []StoredFileReference) (CheckedDeletions, error) {
	checked := s.getDeletableFiles(ctx, references, true)
	if checked == nil || ctx.Err() != nil {
		return nil, ErrDeletionBlocked
	}
	return checked, nil
}

func RequireCheckedDeletions(ctx context.Context, references []StoredFileReference) error {
	checked, _ := ctx.Value(checkedFilesKey{}).(CheckedDeletions)
	for _, reference := range references {
		if reference.FileName != "" && !reference.IsUnpublished && !checked[reference] {
			return ErrDeletionBlocked
		}
	}
	return nil
}

func (s *Store) getDeletableFiles(
	ctx context.Context,
	references []StoredFileReference,
	stopOnFailure bool,
) map[StoredFileReference]bool {
	checked := make(map[StoredFileReference]bool, len(references))
	groups := make(map[uuid.UUID][]StoredFileReference)
	for _, ref := range references {
		if !ref.IsUnpublished && ref.FileName != "" {
			groups[ref.StorageID] = append(groups[ref.StorageID], ref)
		}
	}

	for storageID, group := range groups {
		located, err := s.locator.LocateStorage(ctx, storageID)
		for _, ref := range group {
			if checked[ref] {
				continue
			}
			if err == nil && s.canDelete(ctx, located, ref) {
				checked[ref] = true
			} else if stopOnFailure {
				return nil
			}
		}
	}
	return checked
}

func (s *Store) canDelete(ctx context.Context, located LocatedStorage, ref StoredFileReference) bool {
	settings, bound := located.Location.Settings.(boundSettings)
	if !bound {
		return true
	}

	checker, ok := located.Provider.(deletionChecker)
	access := located.getFileAccess(ref.FileName, s.logger)
	hasRequestedLock, err := s.checkDestination(ctx, ref, settings)
	access.HasRequestedLock = hasRequestedLock

	return ok && err == nil && checker.CheckDeletion(ctx, access) == nil
}

func (s *Store) checkDestination(
	ctx context.Context,
	ref StoredFileReference,
	settings boundSettings,
) (bool, error) {
	address, isFound, err := s.repository.getDestination(ctx, ref)
	if err != nil {
		return false, err
	}

	if !isFound || !settings.MatchesDestination(address.FileDestination) {
		return false, errDestinationChanged
	}

	return address.HasRequestedLock, nil
}
