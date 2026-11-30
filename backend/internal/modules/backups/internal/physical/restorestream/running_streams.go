package restorestream

import (
	"sync"

	"github.com/google/uuid"
)

// RunningStreams counts the restore streams of each database from the start of a stream, when it
// selects its restore set, to its end. A save that removes copies refuses while the database has one,
// and an issued token whose stream has not started does not count. single-instance-runtime keeps one
// process, so the count needs neither a table nor recovery after a crash.
type RunningStreams struct {
	mu     sync.Mutex
	counts map[uuid.UUID]int
}

func NewRunningStreams() *RunningStreams {
	return &RunningStreams{mu: sync.Mutex{}, counts: make(map[uuid.UUID]int)}
}

// Register counts a stream of the database until the returned function runs. That function may run
// more than once.
func (r *RunningStreams) Register(databaseID uuid.UUID) func() {
	r.mu.Lock()
	r.counts[databaseID]++
	r.mu.Unlock()

	var unregisterOnce sync.Once

	return func() {
		unregisterOnce.Do(func() {
			r.mu.Lock()
			defer r.mu.Unlock()

			r.counts[databaseID]--
			if r.counts[databaseID] <= 0 {
				delete(r.counts, databaseID)
			}
		})
	}
}

func (r *RunningStreams) IsRunning(databaseID uuid.UUID) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.counts[databaseID] > 0
}
