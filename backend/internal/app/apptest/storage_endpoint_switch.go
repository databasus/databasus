package apptest

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/testwait"
)

// endpointHold is what a holding endpoint tells switchEndpoint: which uploads it holds, and how to
// refuse them once the namespace moves to another endpoint.
type endpointHold struct {
	IsHeld            func(fileName string) bool
	RefuseHeldUploads func()
}

// currentEndpointHold is the hold of the endpoint the namespace was last switched to, shared by every
// copy of the namespace.
type currentEndpointHold struct {
	mutex sync.Mutex
	hold  *endpointHold
}

func (c *currentEndpointHold) replace(hold *endpointHold) *endpointHold {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	previousHold := c.hold
	c.hold = hold

	return previousHold
}

// switchEndpoint points the storage at the endpoint and waits until every write that started before
// has settled, or waits in the new endpoint when its hold says so. A write locates its storage once,
// after it records its pending deletion, so without the wait it keeps writing into the bucket and can
// still publish there after the change. The uploads an earlier hold of the namespace still holds are
// refused, as a storage that went away fails the requests in flight. A nil hold means the endpoint
// holds nothing.
func (namespace StorageNamespace) switchEndpoint(
	t *testing.T,
	owner Session,
	endpoint string,
	hold *endpointHold,
) {
	t.Helper()

	namespace.SetEndpoint(t, owner, endpoint)

	if previousHold := namespace.endpointHold.replace(hold); previousHold != nil {
		previousHold.RefuseHeldUploads()
	}

	var earlierWrites []storageWrite
	for _, write := range namespace.listWrites(t) {
		if !write.isSettled(namespace.app.getClockNow()) {
			earlierWrites = append(earlierWrites, write)
		}
	}

	if len(earlierWrites) == 0 {
		return
	}

	testwait.Until(t, "the writes that started before the endpoint change settle", func(context.Context) error {
		currentWrites := make(map[uuid.UUID]storageWrite)
		for _, write := range namespace.listWrites(t) {
			currentWrites[write.ID] = write
		}

		now := namespace.app.getClockNow()
		for _, earlierWrite := range earlierWrites {
			currentWrite, isRecorded := currentWrites[earlierWrite.ID]
			if !isRecorded || currentWrite.Generation != earlierWrite.Generation || currentWrite.isSettled(now) {
				continue
			}

			if hold != nil && hold.IsHeld(currentWrite.FileName) {
				continue
			}

			return fmt.Errorf("%w: %s", errStorageWriteNotSettled, currentWrite.FileName)
		}

		return nil
	})
}

// storageWrite is a file of the storage whose pending deletion still stands. Its row disappears when
// a publication spends the write receipt, and its generation rises when cleanup or a deletion request
// takes the file, which voids the receipt.
type storageWrite struct {
	ID         uuid.UUID `gorm:"column:id"`
	FileName   string    `gorm:"column:file_name"`
	Generation int       `gorm:"column:generation"`
	NotBefore  time.Time `gorm:"column:not_before"`
	// IsWriting is whether the file store still holds the write protection lock of the file, which it
	// takes before recording the pending deletion and releases when the upload ends.
	IsWriting bool `gorm:"column:is_writing"`
}

// isSettled tells a write that can no longer publish: it ended and its pending deletion is due, which
// is how the file store marks a failed upload at once and an unpublished one after the commit window.
func (w storageWrite) isSettled(now time.Time) bool {
	return !w.IsWriting && !w.NotBefore.After(now)
}

func (namespace StorageNamespace) listWrites(t *testing.T) []storageWrite {
	t.Helper()

	var writes []storageWrite
	namespace.app.QuerySQL(t, &writes, `SELECT pending.id, pending.file_name, pending.generation,
			pending.not_before, EXISTS (
				SELECT 1 FROM pg_locks write_lock
				WHERE write_lock.locktype = 'advisory' AND write_lock.granted AND write_lock.objsubid = 1
					AND write_lock.database = (SELECT oid FROM pg_database WHERE datname = current_database())
					AND write_lock.classid::bigint = (write_key.value >> 32) & 4294967295
					AND write_lock.objid::bigint = write_key.value & 4294967295
			) AS is_writing
		FROM storages_pending_file_deletions pending
		CROSS JOIN LATERAL (
			SELECT hashtextextended('storages-file-write:' || pending.storage_id::text || ':' || pending.file_name, 0)
				AS value
		) write_key
		WHERE pending.storage_id = ?`, namespace.StorageID)

	return writes
}

// getClockNow reads the application's clock: the manual one the test moves, or the system clock of
// an application with live physical jobs.
func (a *App) getClockNow() time.Time {
	if a.Clock == nil {
		return time.Now()
	}

	return a.Clock.Now()
}
