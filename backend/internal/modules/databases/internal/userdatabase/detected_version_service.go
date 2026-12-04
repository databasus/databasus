package userdatabase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/databases/internal/providers"
)

// DetectedVersionChange is a server version a logical backup found on the database's server, next to
// the version the backup read from the record before it connected.
type DetectedVersionChange struct {
	DatabaseID      uuid.UUID
	RecordedVersion string
	DetectedVersion string
}

// RecordDetectedVersion is the trusted path of a logical backup; it has no actor. It writes the
// detected version only while the record still holds the version the backup read, so a version a
// user saved in between stays, and reports whether it wrote. A write records an audit event without
// an author in the same transaction.
func (s *Service) RecordDetectedVersion(ctx context.Context, change DetectedVersionChange) (bool, error) {
	var isRecorded bool

	err := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		foundDatabase, isFound, err := s.repository.get(ctx, change.DatabaseID, noRowLock)
		if err != nil {
			return err
		}

		if !isFound {
			return ErrDatabaseNotFound
		}

		provider, err := s.registry.GetProvider(foundDatabase.Type)
		if err != nil {
			return err
		}

		isRecorded, err = provider.GetRepository().UpdateVersion(ctx, providers.VersionUpdate{
			DatabaseID:      change.DatabaseID,
			RecordedVersion: change.RecordedVersion,
			DetectedVersion: change.DetectedVersion,
		})
		if err != nil || !isRecorded {
			return err
		}

		return s.audit.recordWithoutAuthor(ctx, foundDatabase.WorkspaceID, fmt.Sprintf(
			"Server version of database %q changed from %s to %s",
			foundDatabase.Name, change.RecordedVersion, change.DetectedVersion,
		))
	})
	if err != nil {
		return false, err
	}

	return isRecorded, nil
}
