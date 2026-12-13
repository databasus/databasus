package storages_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func ordinaryBackup(t *testing.T, versions ...s3Object) *cleanupWorker {
	t.Helper()
	worker := queuedBackup(t, versions...)
	worker.Versioning = "Unversioned"
	return worker
}

func TestStorageFileCleanupRetry(t *testing.T) {
	t.Parallel()
	firstChunk := s3Object{Key: "backup.part000001", ID: "one"}
	lastChunk := s3Object{Key: "backup.part000002", ID: "two"}
	hidden := s3Object{Key: "backup", ID: "marker"}

	t.Run("uses versions when inspection is denied before any successful removal", func(t *testing.T) {
		t.Parallel()
		worker := ordinaryBackup(t, firstChunk)
		worker.Before = refuse("list-type")
		worker.run(t)
		worker.requireProtected(t)

		worker.Versioning = ""
		worker.Before = nil
		worker.Markers = []s3Object{{Key: firstChunk.Key, ID: "hidden"}}
		worker.restart(t)
		worker.requireRemoved(t)
		require.Equal(t, firstChunk, worker.Deleted[0])
	})

	t.Run("returns to ordinary deletion after inspection and version listing recover separately", func(t *testing.T) {
		t.Parallel()
		worker := ordinaryBackup(t, firstChunk)
		worker.interruptOn("versioning", 2)
		worker.run(t)
		worker.requireProtected(t)

		worker.Versioning = ""
		worker.Before = refuse("versions")
		worker.restart(t)
		worker.requireProtected(t)
		require.Positive(t, worker.Requests["versions"])

		worker.Versioning = "Unversioned"
		worker.restart(t)
		worker.requireRemoved(t)
		require.Equal(t, []s3Object{{Key: firstChunk.Key}}, worker.Deleted)
	})

	for _, failure := range []struct {
		name        string
		afterDelete bool
		status      int
	}{
		{"a temporary refusal before deletion", false, 503},
		{"a forbidden final inspection", true, 403},
		{"an unavailable final inspection", true, 503},
	} {
		t.Run("retries ordinary cleanup after "+failure.name, func(t *testing.T) {
			t.Parallel()
			worker := ordinaryBackup(t, firstChunk)
			worker.Before = func(r *http.Request) int {
				if r.URL.Query().Has("versioning") && worker.Requests["list-type"] > 0 &&
					(len(worker.Deleted) > 0) == failure.afterDelete {
					return failure.status
				}
				return 0
			}
			worker.run(t)
			require.True(t, worker.pending(t))
			require.Equal(t, failure.afterDelete, len(worker.Deleted) > 0)

			worker.Before = refuse("versions")
			worker.restart(t)
			worker.requireRemoved(t)
			require.Len(t, worker.Deleted, 1)
		})
	}

	t.Run("remembers version history when inspection later reports stale settings", func(t *testing.T) {
		t.Parallel()
		worker := queuedBackup(t, firstChunk)
		worker.Markers = []s3Object{{Key: firstChunk.Key, ID: "hidden"}}
		worker.DenyDelete = func(s3Object) bool { return true }
		worker.run(t)
		worker.requireRefusal(t)

		worker.Versioning = "Unversioned"
		worker.DenyDelete = nil
		worker.restart(t)
		worker.requireRemoved(t)
		require.Zero(t, worker.Requests["list-type"])
	})

	for _, failure := range []struct {
		name      string
		interrupt func(*cleanupWorker)
	}{
		{"a lost ordinary response", func(worker *cleanupWorker) {
			worker.AfterDelete = func() { panic(http.ErrAbortHandler) }
		}},
		{"a bucket mode change", func(worker *cleanupWorker) {
			worker.AfterDelete = func() { worker.Versioning = "Enabled" }
		}},
		{"an interrupted final confirmation", func(worker *cleanupWorker) {
			worker.AfterDelete = func() { worker.interruptOn("versioning", worker.Requests["versioning"]+1) }
		}},
	} {
		t.Run("removes hidden data despite stale inspection after "+failure.name, func(t *testing.T) {
			t.Parallel()
			worker := ordinaryBackup(t, firstChunk)
			worker.MarkerSignal = "silent"
			failure.interrupt(worker)
			worker.run(t)
			require.True(t, worker.pending(t))
			require.Len(t, worker.Deleted, 1)
			require.Len(t, worker.Markers, 1)

			worker.Before = nil
			worker.AfterDelete = nil
			worker.Versioning = "Unversioned"
			worker.restart(t)
			worker.requireRemoved(t)
			require.Equal(
				t,
				[]s3Object{{Key: firstChunk.Key}, firstChunk, {Key: firstChunk.Key, ID: "hidden"}},
				worker.Deleted,
			)
		})
	}

	for _, signal := range []string{"", "DeleteMarker"} {
		name := "one successful delete"
		if signal != "" {
			name = "one new marker"
		}
		t.Run("retains the permission failure after a mixed batch with "+name, func(t *testing.T) {
			t.Parallel()
			worker := ordinaryBackup(t, firstChunk, lastChunk)
			worker.MarkerSignal = signal
			worker.DenyDelete = func(obj s3Object) bool { return obj.Key == lastChunk.Key }
			worker.run(t)
			worker.requireRefusal(t)
			require.Len(t, worker.Deleted, 2)

			worker.DenyDelete = nil
			if signal == "" {
				worker.Versioning = ""
				worker.Versions = nil // The remaining object expired before the next attempt.
			}
			worker.restart(t)
			worker.requireRemoved(t)
			require.Positive(t, worker.Requests["versions"])
			require.Positive(t, worker.Requests["uploads"])
			if signal == "" {
				require.Len(t, worker.Deleted, 2)
			}
		})
	}

	t.Run("confirms absence without another delete after losing the final response", func(t *testing.T) {
		t.Parallel()
		worker := queuedBackup(t)
		worker.Markers = []s3Object{hidden}
		worker.AfterDelete = func() { worker.cancel() }
		worker.run(t)
		require.True(t, worker.pending(t))
		require.Empty(t, worker.Markers)

		worker.AfterDelete = nil
		worker.restart(t)
		worker.requireRemoved(t)
		require.Positive(t, worker.Requests["versions"])
		require.Positive(t, worker.Requests["uploads"])
		require.Equal(t, []s3Object{hidden}, worker.Deleted)
	})

	t.Run("skips removed chunks after permission restoration and interruption between batches", func(t *testing.T) {
		t.Parallel()
		worker := ordinaryBackup(t)
		for index := 1; index <= 1001; index++ {
			worker.Versions = append(worker.Versions, s3Object{Key: fmt.Sprintf("backup.part%06d", index)})
		}
		worker.PageSize = 1000
		worker.DenyDelete = func(s3Object) bool { return true }
		worker.run(t)
		worker.requireRefusal(t)
		require.Len(t, worker.Versions, 1001)

		worker.DenyDelete = nil
		worker.AfterDelete = func() { worker.Before = func(*http.Request) int { worker.cancel(); return 503 } }
		worker.restart(t)
		require.True(t, worker.pending(t))
		require.Len(t, worker.Versions, 1)

		remaining := worker.Versions[0]
		worker.Before = nil
		worker.AfterDelete = nil
		worker.Deleted = nil
		worker.restart(t)
		worker.requireRemoved(t)
		require.Equal(t, []s3Object{remaining}, worker.Deleted)
	})
}

func TestStorageFileCleanupVerification(t *testing.T) {
	t.Parallel()
	firstChunk := s3Object{Key: "backup.part000001", ID: "one"}

	for _, interruption := range []struct {
		name, operation string
		occurrence      int
	}{
		{"ordinary verification", "list-type", 1},
		{"final confirmation", "versioning", 2},
	} {
		t.Run("remembers a successful deletion across outages during "+interruption.name, func(t *testing.T) {
			t.Parallel()
			worker := ordinaryBackup(t, firstChunk)
			worker.interruptOn("list-type", 2)
			worker.run(t)
			require.True(t, worker.pending(t))
			require.Empty(t, worker.Versions)

			worker.Versioning = ""
			worker.Before = refuse("versions")
			worker.restart(t)
			require.True(t, worker.pending(t))
			require.Positive(t, worker.Requests["versions"])

			worker.Versioning = "Unversioned"
			worker.interruptOn(interruption.operation, interruption.occurrence)
			worker.restart(t)
			require.True(t, worker.pending(t))

			if interruption.operation == "list-type" {
				worker.Versioning = ""
			}
			worker.Before = nil
			worker.restart(t)
			worker.requireRemoved(t)
			require.Positive(t, worker.Requests["versions"])
			require.Len(t, worker.Deleted, 1)
		})
	}

	t.Run("preserves a protected version added after the last empty scan", func(t *testing.T) {
		t.Parallel()
		worker := queuedBackup(t)
		worker.Before = refuse("uploads")
		worker.run(t)
		worker.requireProtected(t)
		worker.Before = nil
		worker.preventRelease(t)
		worker.restart(t)
		worker.requireProtected(t)
		worker.allowRelease(t)

		worker.Versions = []s3Object{firstChunk}
		worker.Held = firstChunk.ID
		worker.restart(t)
		worker.requireProtected(t)
		require.Positive(t, worker.Requests["legal-hold"])
	})

	t.Run("rechecks absence after confirmation succeeds but the queue entry survives", func(t *testing.T) {
		t.Parallel()
		worker := ordinaryBackup(t, firstChunk)
		worker.preventRelease(t)
		worker.run(t)
		require.True(t, worker.pending(t))
		require.Empty(t, worker.Versions)
		worker.allowRelease(t)

		worker.Versioning = ""
		worker.restart(t)
		worker.requireRemoved(t)
		require.Positive(t, worker.Requests["versions"])
		require.Positive(t, worker.Requests["uploads"])
		require.Len(t, worker.Deleted, 1)
	})
}
