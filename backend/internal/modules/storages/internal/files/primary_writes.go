package files

import (
	"context"
	"sync"

	"github.com/google/uuid"
)

type primaryWritesKey struct{}

// The dump and manifest writers can return an error without a receipt. Keep the IDs
// that actually committed so terminal cleanup cannot take another attempt's registration.
type primaryWrites struct {
	mu  sync.Mutex
	ids map[StoredFileReference]uuid.UUID
}

func WithPrimaryWrites(ctx context.Context) context.Context {
	return context.WithValue(ctx, primaryWritesKey{}, &primaryWrites{ids: make(map[StoredFileReference]uuid.UUID)})
}

func trackRegistration(ctx context.Context, ref StoredFileReference, id uuid.UUID) {
	if writes, ok := ctx.Value(primaryWritesKey{}).(*primaryWrites); ok {
		writes.mu.Lock()
		defer writes.mu.Unlock()
		ref.IsUnpublished = true
		writes.ids[ref] = id
	}
}

// A cascade or restart can take any registration for the planned name. A live
// primary run may take only its own.
func (w *primaryWrites) registrationFor(ref StoredFileReference) (uuid.UUID, bool) {
	if w == nil {
		return uuid.Nil, true
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	id, ok := w.ids[ref]
	return id, ok
}
