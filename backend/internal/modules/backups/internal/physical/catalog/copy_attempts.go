package catalog

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/database"
)

// CopyAttempts holds the cancel function of every running copy attempt by the ID of its copy. The copy
// worker registers each attempt. A transaction that deletes a copy, with its artifact or with its
// storage, cancels the attempt once it commits, so the attempt publishes nothing and the file it wrote
// stays with the deletion queue.
type CopyAttempts struct {
	registry *background.CancellationRegistry
}

func NewCopyAttempts() *CopyAttempts {
	return &CopyAttempts{registry: background.NewCancellationRegistry()}
}

// Register replaces the cancel function of an attempt registered under the same copy.
func (a *CopyAttempts) Register(copyID uuid.UUID, cancel func()) {
	a.registry.Register(copyID, cancel)
}

func (a *CopyAttempts) Unregister(copyID uuid.UUID) {
	a.registry.Unregister(copyID)
}

// CancelAfterCommit cancels the attempts of the copies once the transaction in ctx commits. A rolled
// back deletion keeps its copies, so their attempts go on.
func (a *CopyAttempts) CancelAfterCommit(ctx context.Context, copyIDs []uuid.UUID) error {
	if len(copyIDs) == 0 {
		return nil
	}

	return database.AfterCommit(ctx, func(context.Context) {
		for _, copyID := range copyIDs {
			a.registry.Cancel(copyID)
		}
	})
}

type AttemptedCopy interface {
	GetID() uuid.UUID
	IsCopying() bool
}

func GetCopyingIDs[Copy AttemptedCopy](copies []Copy) []uuid.UUID {
	var copyingIDs []uuid.UUID

	for _, artifactCopy := range copies {
		if artifactCopy.IsCopying() {
			copyingIDs = append(copyingIDs, artifactCopy.GetID())
		}
	}

	return copyingIDs
}
