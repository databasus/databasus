package copying

import (
	"context"
	"errors"

	"databasus-backend/internal/modules/databases"
)

// publish keeps the copy in one transaction with the lock order of a physical save, without the
// physical-history lock, which a publication never takes. The copy is stored only while its attempt
// is current, its artifact is committed and its selection still names the storage in the config's
// list. Otherwise the receipts stay unspent and the deletion queue removes the written files. A copy
// whose artifact is no longer committed, or whose selection went away because the list was cleared,
// waits as pending.
func (s *Service) publish(ctx context.Context, claimed claimedCopy, written writtenCopy) (bool, error) {
	isPublished := false

	err := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		isPublished = false

		if err := s.configs.LockBackupConfigForPublication(ctx, claimed.DatabaseID); err != nil {
			if errors.Is(err, databases.ErrDatabaseNotFound) {
				return nil
			}

			return err
		}

		isCurrent, err := s.repository.lockCurrentAttempt(ctx, claimed)
		if err != nil || !isCurrent {
			return err
		}

		isCommitted, err := s.repository.isArtifactCommitted(ctx, claimed)
		if err != nil {
			return err
		}

		isSelected, err := s.configs.IsConfigStorageSelected(ctx, claimed.ConfigStorageID)
		if err != nil {
			return err
		}

		if !isCommitted || !isSelected {
			return s.repository.returnToPending(ctx, claimed)
		}

		if err := s.storages.ConfirmFileWrites(ctx, written.Receipts); err != nil {
			return err
		}

		isPublished, err = s.repository.store(ctx, claimed, written.FileNames, s.clock.Now().UTC())

		return err
	})

	return isPublished, err
}
