package files

import (
	"context"

	"github.com/google/uuid"
)

type LocalFileRegistering struct {
	DatabaseID        uuid.UUID
	ConfigStorageID   uuid.UUID
	HistoryGeneration *int64
}

type SelectedFile struct {
	PreparedSizeBytes *int64
	Reference         StoredFileReference
	Selection         LocalFileRegistering
}

type RegistrationHandler func(context.Context, LocalFileRegistering) error

func (s *Store) SubscribeToLocalFileRegistering(handler RegistrationHandler) {
	s.registrationHandlers = append(s.registrationHandlers, handler)
}

func (s *Store) registerLocalFile(
	ctx context.Context,
	registration Registration,
	selection LocalFileRegistering,
) (*PendingDeletion, error) {
	if selection.ConfigStorageID == uuid.Nil {
		return s.repository.InsertIfAbsent(ctx, registration)
	}

	var pending *PendingDeletion
	err := s.transactor.Transaction(ctx, func(tx context.Context) error {
		for _, handler := range s.registrationHandlers {
			if err := handler(tx, selection); err != nil {
				return &SelectionCheckError{Err: err}
			}
		}

		var insertErr error
		pending, insertErr = s.repository.InsertIfAbsent(tx, registration)
		return insertErr
	})
	return pending, err
}
