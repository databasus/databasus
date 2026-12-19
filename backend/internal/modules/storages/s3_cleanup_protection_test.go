package storages_test

import (
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestStorageFileCleanupProtection(t *testing.T) {
	t.Parallel()
	firstChunk := s3Object{Key: "backup.part000001", ID: "one"}
	lastChunk := s3Object{Key: "backup.part000002", ID: "two"}
	manifest := s3Object{Key: "backup.parts", ID: "manifest"}
	hidden := s3Object{Key: "backup", ID: "marker"}

	t.Run("a new hold on an older version blocks the whole file after a crash", func(t *testing.T) {
		t.Parallel()
		older := s3Object{Key: firstChunk.Key, ID: "older"}
		worker := queuedBackup(t, firstChunk, older, lastChunk)
		worker.interruptOn("delete", 1)
		worker.run(t)
		worker.requireProtected(t)
		require.Positive(t, worker.Requests["delete"])

		worker.Held = older.ID
		worker.Before = nil
		worker.restart(t)
		worker.requireProtected(t)
		require.Zero(t, worker.Requests["delete"])

		worker.Held = ""
		worker.finish(t)
		worker.requireRemoved(t)
	})

	t.Run("checks held versions when the bucket returns conflicting Object Lock errors", func(t *testing.T) {
		t.Parallel()
		worker := queuedBackup(t, firstChunk, lastChunk)
		worker.Held = lastChunk.ID
		worker.PolicyOverride = map[string]string{
			"object-lock": "<Code>AccessDenied</Code><Code>ObjectLockConfigurationNotFoundError</Code>",
		}

		worker.run(t)
		worker.requireProtected(t)
		require.Positive(t, worker.Requests["legal-hold"])

		worker.Held = ""
		worker.finish(t)
		worker.requireRemoved(t)
	})

	for _, policy := range []struct{ operation, body string }{
		{"legal-hold", "<Status>ON</Status><Status>OFF</Status>"},
		{"retention", "<Mode>GOVERNANCE</Mode><RetainUntilDate>2099-01-01T00:00:00Z</RetainUntilDate><RetainUntilDate>2000-01-01T00:00:00Z</RetainUntilDate>"},
	} {
		t.Run("defers the whole file on contradictory "+policy.operation, func(t *testing.T) {
			t.Parallel()
			worker := queuedBackup(t, firstChunk, lastChunk)
			worker.PolicyOverride = map[string]string{policy.operation: policy.body}
			worker.run(t)
			worker.requireProtected(t)
			require.Positive(t, worker.Requests[policy.operation])

			worker.PolicyOverride = nil
			worker.finish(t)
			worker.requireRemoved(t)
		})
	}

	for _, protection := range []struct {
		name  string
		apply func(*cleanupWorker)
	}{
		{"a legal hold", func(worker *cleanupWorker) { worker.Held = lastChunk.ID }},
		{"an unreadable retention policy", func(worker *cleanupWorker) {
			worker.Before = func(r *http.Request) int {
				query := r.URL.Query()
				if query.Has("retention") && query.Get("versionId") == lastChunk.ID {
					return 403
				}
				return 0
			}
		}},
	} {
		t.Run("preserves earlier chunks and markers when the last page has "+protection.name, func(t *testing.T) {
			t.Parallel()
			worker := queuedBackup(t, firstChunk, lastChunk)
			worker.Markers = []s3Object{hidden}
			worker.PageSize = 2
			protection.apply(worker)

			worker.run(t)
			worker.requireProtected(t)
			worker.restart(t)
			worker.requireProtected(t)

			worker.Held = ""
			worker.Before = nil
			worker.restart(t)
			worker.requireRemoved(t)
			require.Equal(t, hidden, worker.Deleted[len(worker.Deleted)-1])
		})
	}

	for _, status := range []int{400, 404} {
		t.Run(fmt.Sprintf("waits for retention to expire when legal hold returns %d", status), func(t *testing.T) {
			t.Parallel()
			worker := queuedBackup(t, firstChunk, lastChunk)
			worker.PageSize = 2
			worker.Markers = []s3Object{hidden}
			worker.Retention[lastChunk.ID] = worker.app.Clock.Now().Add(90 * time.Minute)
			hasCheckedRetention := false
			worker.Respond = func(w http.ResponseWriter, r *http.Request) bool {
				query := r.URL.Query()
				if query.Has("legal-hold") {
					w.WriteHeader(status)
					_, _ = io.WriteString(w, "<Error><Code>NoSuchObjectLockConfiguration</Code></Error>")
					return true
				}

				if query.Has("retention") && query.Get("versionId") == lastChunk.ID {
					hasCheckedRetention = true
				}

				return false
			}

			worker.run(t)

			worker.requireProtected(t)
			require.True(t, hasCheckedRetention)
			require.Equal(t, []s3Object{firstChunk, lastChunk}, worker.Versions)

			worker.restart(t)

			worker.requireProtected(t)

			worker.restart(t)

			worker.requireRemoved(t)
		})
	}

	t.Run("keeps all chunks when the last checked version gains a hold between attempts", func(t *testing.T) {
		t.Parallel()
		worker := queuedBackup(t, firstChunk, lastChunk, manifest)
		worker.interruptOn("legal-hold", 3)
		for range 3 {
			worker.restart(t)
			worker.requireProtected(t)
			require.GreaterOrEqual(t, worker.Requests["retention"], 2)
		}

		worker.Held = lastChunk.ID
		worker.Before = nil
		worker.restart(t)
		worker.requireProtected(t)

		worker.Held = ""
		worker.finish(t)
		worker.requireRemoved(t)
	})

	t.Run("checks newly protected versions after an invalid cursor", func(t *testing.T) {
		t.Parallel()
		worker := queuedBackup(t, firstChunk, lastChunk)
		worker.PageSize = 1
		worker.interruptOn("versions", 2)
		worker.run(t)
		worker.requireProtected(t)
		require.Zero(t, worker.Requests["retention"])

		// Removing the page boundary invalidates the continuation issued by S3.
		worker.Versions = []s3Object{{Key: "backup", ID: "new"}, lastChunk}
		worker.Held = "new"
		worker.Before = nil
		worker.restart(t)
		worker.requireProtected(t)
		worker.restart(t)
		worker.requireProtected(t)
		require.Positive(t, worker.Requests["legal-hold"])

		worker.Held = ""
		worker.finish(t)
		worker.requireRemoved(t)
	})

	for _, lookup := range []string{"legal-hold", "retention"} {
		t.Run("confirms absence when a version vanishes during "+lookup, func(t *testing.T) {
			t.Parallel()
			worker := queuedBackup(t, firstChunk)
			worker.Before = func(r *http.Request) int {
				if r.URL.Query().Has(lookup) {
					worker.Versions = nil
					return 404
				}
				return 0
			}
			worker.run(t)
			worker.requireProtected(t)
			require.Empty(t, worker.Versions)

			worker.finish(t)
			require.Positive(t, worker.Requests["versions"])
			require.Empty(t, worker.Deleted)
		})
	}

	t.Run("defers deletion while only one legal hold lookup fits per attempt", func(t *testing.T) {
		t.Parallel()
		worker := queuedBackup(t, firstChunk, lastChunk, manifest)
		worker.interruptOn("legal-hold", 2)
		for range 4 {
			worker.restart(t)
			worker.requireProtected(t)
		}

		worker.Before = nil
		worker.finish(t)
		worker.requireRemoved(t)
	})

	for _, change := range []struct {
		name  string
		apply func(*cleanupWorker)
	}{
		{"a new hold", func(worker *cleanupWorker) { worker.Held = firstChunk.ID }},
		{"new retention", func(worker *cleanupWorker) {
			worker.Retention[firstChunk.ID] = worker.app.Clock.Now().Add(90 * time.Minute)
		}},
		{"a new protected version", func(worker *cleanupWorker) {
			worker.Versions = append(worker.Versions, manifest)
			worker.Held = manifest.ID
		}},
	} {
		t.Run("preserves the whole file when a previously checked page gains "+change.name, func(t *testing.T) {
			t.Parallel()
			worker := queuedBackup(t, firstChunk, lastChunk)
			worker.Before = refuse("uploads")
			worker.run(t)
			worker.requireProtected(t)

			worker.interruptOn("legal-hold", 2)
			worker.restart(t)
			worker.requireProtected(t)
			require.Positive(t, worker.Requests["retention"])

			change.apply(worker)
			worker.Before = nil
			worker.restart(t)
			worker.requireProtected(t)

			worker.Held = ""
			worker.finish(t)
			worker.requireRemoved(t)
		})
	}

	for _, hasChunks := range []bool{false, true} {
		name := "an empty inventory"
		if hasChunks {
			name = "a file with committed chunks"
		}
		t.Run("discovers a protected version after multipart interruption with "+name, func(t *testing.T) {
			t.Parallel()
			worker := queuedBackup(t)
			if hasChunks {
				worker.Versions = []s3Object{firstChunk, lastChunk}
			}
			worker.Before = refuse("uploads")
			worker.run(t)
			worker.interruptOn("uploads", 2)
			worker.restart(t)
			worker.requireProtected(t)

			worker.Before = nil
			worker.Versions = append(worker.Versions, manifest)
			worker.Held = manifest.ID
			worker.restart(t)
			worker.requireProtected(t)
			worker.restart(t)
			worker.requireProtected(t)
			require.Positive(t, worker.Requests["legal-hold"])
		})
	}
}
