package storages_test

import (
	"context"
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

	t.Run("releases cleanup without batches or version listing after individual deletes", func(t *testing.T) {
		t.Parallel()
		worker := ordinaryBackup(t, firstChunk, lastChunk)
		worker.MarkerSignal = "false"
		worker.Uploads = []s3Object{{Key: "backup", ID: "unfinished"}}

		worker.run(t)

		worker.requireRemoved(t)
		require.Zero(t, worker.Requests["delete"])
		require.Zero(t, worker.Requests["versions"])
		require.Equal(t, []s3Object{{Key: firstChunk.Key}, {Key: lastChunk.Key}}, worker.Deleted)

		worker.restart(t)

		require.Len(t, worker.Deleted, 2)
	})

	t.Run("preserves a legacy marker checkpoint when version listing is unavailable", func(t *testing.T) {
		t.Parallel()
		neighbor := s3Object{Key: "backup2", ID: "other"}
		worker := ordinaryBackup(t, firstChunk, lastChunk, neighbor)
		worker.MarkerSignal = "DeleteMarker"
		worker.Before = refuse("versions")
		worker.DenyDelete = func(obj s3Object) bool { return obj.Key == lastChunk.Key }

		worker.run(t)

		require.Equal(t, []s3Object{{Key: firstChunk.Key}}, worker.Deleted)

		worker.Before = func(r *http.Request) int {
			if r.URL.Query().Has("versions") {
				return http.StatusNotImplemented
			}

			return 0
		}

		worker.restart(t)

		require.Positive(t, worker.Requests["versions"])
		require.True(t, worker.pending(t))

		cause := worker.getPendingError(t)
		require.Contains(t, cause, "inspection")
		require.Contains(t, cause, "HTTP 501")
		require.Len(t, worker.Deleted, 1)
		require.Contains(t, worker.Versions, neighbor)
	})

	t.Run("requires version discovery after an ambiguous delete response", func(t *testing.T) {
		t.Parallel()
		worker := ordinaryBackup(t, firstChunk, lastChunk)
		attempts := 0
		worker.Before = func(r *http.Request) int {
			if r.Method == http.MethodDelete {
				attempts++
				return http.StatusAccepted
			}

			return 0
		}

		worker.run(t)

		worker.requireProtected(t)
		require.Equal(t, 1, attempts)

		worker.Before = nil

		worker.restart(t)

		worker.requireRemoved(t)
		require.Positive(t, worker.Requests["versions"])
		require.Equal(t, []s3Object{firstChunk, lastChunk}, worker.Deleted)
	})

	for _, recovery := range []string{"restored permission", "expiration and denied inspection"} {
		t.Run("resumes a partial refusal after "+recovery, func(t *testing.T) {
			t.Parallel()
			worker := ordinaryBackup(t, firstChunk, lastChunk)
			worker.DenyDelete = func(obj s3Object) bool { return obj.Key == lastChunk.Key }

			worker.run(t)

			worker.requireRefusal(t)
			require.Equal(t, []s3Object{{Key: firstChunk.Key}, {Key: lastChunk.Key}}, worker.Deleted)

			var hasOrdinaryProgress bool
			worker.app.QuerySQL(t, &hasOrdinaryProgress,
				`SELECT is_unversioned AND has_deleted_keys AND NOT requires_versions AND NOT is_deleting
                 FROM storages_file_cleanup_checkpoints`)
			require.True(t, hasOrdinaryProgress)

			worker.DenyDelete = nil
			worker.Deleted = nil

			if recovery == "expiration and denied inspection" {
				worker.Versioning = ""
				worker.Versions = nil
			}

			worker.restart(t)

			worker.requireRemoved(t)
			require.Positive(t, worker.Requests["uploads"])

			if recovery == "restored permission" {
				require.Zero(t, worker.Requests["versions"])
				require.Equal(t, []s3Object{{Key: lastChunk.Key}}, worker.Deleted)
			} else {
				require.Positive(t, worker.Requests["versions"])
				require.Empty(t, worker.Deleted)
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

	t.Run("skips removed chunks after permission restoration and interruption between deletes", func(t *testing.T) {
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
		worker.Deleted = nil
		var checkpoints []bool
		worker.AfterDelete = func() {
			if len(worker.Deleted) == 1 || len(worker.Deleted) == 1000 {
				var isCompact bool
				worker.app.QuerySQL(
					t,
					&isCompact,
					`SELECT is_unversioned AND is_deleting AND cardinality(destination)=32
                        AND has_deleted_keys=? AND cardinality(data)+cardinality(markers)=0
                        AND cardinality(uploads)+cardinality(pending_pages)=0
                     FROM storages_file_cleanup_checkpoints`,
					len(worker.Deleted) > 1,
				)
				checkpoints = append(checkpoints, isCompact)
			}

			if len(worker.Deleted) == 1000 {
				worker.interruptOn("versioning", worker.Requests["versioning"]+1)
			}
		}

		for len(worker.Deleted) < 1000 {
			previous := len(worker.Deleted)
			worker.restart(t)

			require.True(t, worker.pending(t))
			require.Greater(t, len(worker.Deleted), previous)
			require.Len(t, worker.Versions, 1001-len(worker.Deleted))
			require.Zero(t, worker.Requests["versions"])

			if len(worker.Deleted) < 1000 {
				require.Equal(t, context.DeadlineExceeded.Error(), worker.getPendingError(t))
			}
		}

		require.Len(t, worker.Versions, 1)
		require.Equal(t, []bool{true, true}, checkpoints)

		remaining := worker.Versions[0]
		worker.Before = nil
		hasRediscovered := false
		worker.AfterDelete = func() {
			hasRediscovered = worker.Requests["list-type"] > 0 && worker.Requests["uploads"] > 0
		}
		worker.Deleted = nil

		worker.restart(t)

		worker.requireRemoved(t)
		require.True(t, hasRediscovered)
		require.GreaterOrEqual(t, worker.Requests["list-type"], 2)
		require.Zero(t, worker.Requests["versions"])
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
