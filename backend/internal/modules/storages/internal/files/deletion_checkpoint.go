package files

import (
	"context"
	"fmt"

	"databasus-backend/internal/lib/database"
)

type deletionCheckpoint struct {
	store       *Store
	isLiveWrite bool
	pending     PendingDeletion
}

func (c deletionCheckpoint) Load(ctx context.Context) ([]byte, bool, error) {
	return c.store.repository.LoadCheckpoint(database.WithoutTransaction(ctx), c.pending.ID)
}

func (c deletionCheckpoint) Save(ctx context.Context, progress []byte) error {
	return c.store.transactor.Transaction(database.WithoutTransaction(ctx), func(ctx context.Context) error {
		current, err := c.store.repository.LockAttempt(
			ctx,
			AttemptLock{Pending: c.pending, Now: c.store.clock.Now(), ShouldAllowExpired: c.isLiveWrite},
		)
		if err != nil {
			return err
		}
		if !current {
			return fmt.Errorf("cleanup claim expired")
		}

		return c.store.repository.SaveCheckpoint(ctx, c.pending.ID, progress)
	})
}
