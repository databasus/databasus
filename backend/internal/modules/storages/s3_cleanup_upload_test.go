package storages_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type cancelStorageRead struct{ cancel context.CancelFunc }

func (r cancelStorageRead) Read([]byte) (int, error) { r.cancel(); return 0, context.Canceled }

func (worker *cleanupWorker) cancelSecondChunk(t *testing.T, failListing string) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var refusedUpload string
	worker.Before = func(r *http.Request) int {
		if r.Method == http.MethodDelete && refusedUpload == "" {
			refusedUpload = r.URL.Query().Get("uploadId")
			return 403
		}
		if r.URL.Query().Has(failListing) {
			return 403
		}
		return 0
	}
	source := io.MultiReader(strings.NewReader(strings.Repeat("x", 16*1024*1024+1)), cancelStorageRead{cancel: cancel})
	err := worker.app.WriteStorageFile(ctx, worker.file, source)
	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, []s3Object{{Key: "backup.part000001", ID: "chunk"}}, worker.Versions)
	require.Equal(t, "backup.part000002", refusedUpload)
	require.True(t, worker.pending(t))
	worker.Before = nil
}

func TestStorageFileCleanupUploads(t *testing.T) {
	t.Parallel()
	firstChunk := s3Object{Key: "backup.part000001", ID: "one"}
	lastChunk := s3Object{Key: "backup.part000002", ID: "two"}
	manifest := s3Object{Key: "backup.parts", ID: "manifest"}

	for _, hold := range []string{"", "chunk"} {
		name := "an unlocked chunk"
		if hold != "" {
			name = "a held chunk"
		}
		t.Run("retries a failed multipart abort after cancellation with "+name, func(t *testing.T) {
			t.Parallel()
			worker := newCleanupWorker(t)
			worker.Held = hold
			if hold != "" {
				worker.cancelSecondChunk(t, "")
				require.Positive(t, worker.Requests["legal-hold"])
			} else {
				worker.cancelSecondChunk(t, "versions")
			}
			require.Len(t, worker.Uploads, 1)
			worker.requireProtected(t)

			worker.run(t)
			if hold != "" {
				worker.requireProtected(t)
				worker.Held = ""
				worker.restart(t)
			}
			worker.requireRemoved(t)
		})
	}

	t.Run("finds a marker left by immediate cleanup despite stale bucket inspection", func(t *testing.T) {
		t.Parallel()
		worker := newCleanupWorker(t)
		worker.Versioning = "Unversioned"
		worker.MarkerSignal = "DeleteMarker"
		worker.cancelSecondChunk(t, "versions")
		require.Len(t, worker.Markers, 1)

		worker.restart(t)
		worker.requireRemoved(t)
		require.Zero(t, worker.Requests["list-type"])
	})

	t.Run("finds the hidden chunk after a worker loses the delete response", func(t *testing.T) {
		t.Parallel()
		worker := newCleanupWorker(t)
		worker.Versioning = "Unversioned"
		worker.MarkerSignal = "silent"
		worker.cancelSecondChunk(t, "list-type")

		worker.AfterDelete = func() { worker.cancel() }
		worker.run(t)
		require.Len(t, worker.Markers, 1)
		require.True(t, worker.pending(t))

		worker.AfterDelete = nil
		worker.restart(t)
		worker.requireRemoved(t)
		require.Zero(t, worker.Requests["list-type"])
	})

	t.Run("rediscovers the upload after a failed abort and a new hold", func(t *testing.T) {
		t.Parallel()
		worker := queuedBackup(t, firstChunk, manifest)
		worker.Uploads = []s3Object{lastChunk}
		worker.Before = refuse("uploadId")
		worker.run(t)
		worker.requireProtected(t)
		require.Positive(t, worker.Requests["uploadId"])

		worker.Before = nil
		worker.Held = firstChunk.ID
		worker.restart(t)
		worker.requireProtected(t)

		worker.Held = ""
		worker.finish(t)
		worker.requireRemoved(t)
	})

	t.Run("does not repeat an abort whose response was lost", func(t *testing.T) {
		t.Parallel()
		worker := queuedBackup(t, firstChunk)
		worker.Uploads = []s3Object{lastChunk}
		worker.Before = func(r *http.Request) int {
			if r.Method == http.MethodDelete {
				worker.Uploads = nil
				worker.cancel()
				return 503
			}
			return 0
		}
		worker.run(t)
		worker.requireProtected(t)
		require.Empty(t, worker.Uploads)
		worker.Before = nil
		worker.restart(t)
		worker.requireRemoved(t)
		require.Zero(t, worker.Requests["uploadId"])
	})
}
