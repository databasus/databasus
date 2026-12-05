package userdatabase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/databases/internal/providers"
)

// AdoptPhysicalClusterIdentity is the trusted path of physical backups, which found a new cluster of
// another major behind the database's address; it has no actor. It saves the new identity only while
// the database still holds the expected identifier, so two adoptions that race save once, and reports
// whether it saved. A save records an audit event without an author in the same transaction.
func (s *Service) AdoptPhysicalClusterIdentity(
	ctx context.Context,
	change providers.PhysicalClusterIdentityChange,
) (bool, error) {
	var isAdopted bool

	err := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		foundDatabase, isFound, err := s.repository.get(ctx, change.DatabaseID, noRowLock)
		if err != nil {
			return err
		}

		verificationSettings, err := s.physicalDatabases.GetVerificationSettings(ctx, []uuid.UUID{change.DatabaseID})
		if err != nil {
			return err
		}

		savedSettings, isPhysical := verificationSettings[change.DatabaseID]
		if !isFound || !isPhysical {
			return ErrDatabaseNotFound
		}

		isAdopted, err = s.physicalDatabases.AdoptClusterIdentity(ctx, change)
		if err != nil || !isAdopted {
			return err
		}

		return s.audit.recordWithoutAuthor(ctx, foundDatabase.WorkspaceID, fmt.Sprintf(
			"Database %q moved to a new PostgreSQL %s cluster from PostgreSQL %s",
			foundDatabase.Name, change.Version, savedSettings.Version,
		))
	})
	if err != nil {
		return false, err
	}

	return isAdopted, nil
}
