package storages_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestStorageFileCleanupListing(t *testing.T) {
	t.Parallel()
	firstChunk := s3Object{Key: "backup.part000001", ID: "one"}
	manifest := s3Object{Key: "backup.parts", ID: "manifest"}
	hidden := s3Object{Key: "backup", ID: "marker"}

	for _, failure := range []string{"a timeout", "a dropped connection"} {
		t.Run("finishes both inventories despite "+failure+" after each page", func(t *testing.T) {
			t.Parallel()
			neighbors := []s3Object{{Key: "backup-other", ID: "a"}, {Key: "backup.metadata", ID: "b"}}
			worker := queuedBackup(t, append(neighbors, manifest)...)
			worker.Uploads = neighbors
			worker.PageSize = 1
			worker.Before = func(r *http.Request) int {
				query := r.URL.Query()
				if (query.Has("versions") || query.Has("uploads")) &&
					worker.Requests["versions"]+worker.Requests["uploads"] > 1 {
					if failure == "a dropped connection" {
						panic(http.ErrAbortHandler)
					}
					worker.cancel()
					return 503
				}
				return 0
			}

			worker.run(t)
			worker.requireProtected(t)
			worker.finish(t)

			require.Equal(t, []s3Object{manifest}, worker.Deleted)
			require.Equal(t, neighbors, worker.Versions)
			require.Equal(t, neighbors, worker.Uploads)
			require.Positive(t, worker.Requests["versions"]+worker.Requests["uploads"])
		})
	}

	t.Run("discovers a hold after multipart verification crosses a restart", func(t *testing.T) {
		t.Parallel()
		worker := queuedBackup(t, manifest)
		pagesRead := 0
		worker.Before = func(r *http.Request) int {
			query := r.URL.Query()
			if !query.Has("versions") && !query.Has("uploads") {
				return 0
			}
			if worker.Requests["versions"]+worker.Requests["uploads"] > 1 {
				worker.cancel()
				return 503
			}
			pagesRead++
			return 0
		}
		// Three pairs of version and upload pages precede the reverse upload check.
		for range 7 {
			worker.restart(t)
			worker.requireProtected(t)
		}
		require.Equal(t, 7, pagesRead)

		worker.Versions = append(worker.Versions, firstChunk)
		worker.Held = firstChunk.ID
		worker.Before = nil
		worker.restart(t)
		worker.requireProtected(t)
		require.Positive(t, worker.Requests["versions"])
		worker.restart(t)
		worker.requireProtected(t)
		require.Positive(t, worker.Requests["legal-hold"])

		worker.Held = ""
		worker.finish(t)
		worker.requireRemoved(t)
	})

	for _, change := range []struct {
		inventory string
		visit     int
		name      string
	}{
		{"versions", 2, "versions"},
		{"versions", 3, "versions during the final comparison"},
		{"uploads", 2, "uploads"},
		{"uploads", 3, "uploads during the final comparison"},
	} {
		inventory := change.inventory
		t.Run("discovers a new entry behind a saved cursor when comparing "+change.name, func(t *testing.T) {
			t.Parallel()
			neighbors := []s3Object{
				{Key: "backup-other", ID: "a"},
				{Key: "backup.part000001x", ID: "b"},
				{Key: "backup.part000002x", ID: "c"},
			}
			worker := queuedBackup(t)
			worker.PageSize = 1
			if inventory == "versions" {
				worker.Versions = slices.Concat(neighbors, []s3Object{manifest})
			} else {
				worker.Uploads = neighbors
			}
			middleReads := 0
			worker.Before = func(r *http.Request) int {
				q := r.URL.Query()
				if !q.Has(inventory) {
					return 0
				}
				if worker.Requests[inventory] > 1 {
					worker.cancel()
					return 503
				}
				if q.Get("key-marker") == neighbors[0].Key {
					middleReads++
				}
				return 0
			}
			for range 20 {
				worker.restart(t)
				worker.requireProtected(t)
				if middleReads >= change.visit {
					break
				}
			}
			require.GreaterOrEqual(t, middleReads, change.visit)

			if inventory == "uploads" {
				worker.Uploads = append(worker.Uploads, firstChunk)
				worker.finish(t)
				require.Equal(t, []string{firstChunk.ID}, worker.Aborted)
				require.Equal(t, neighbors, worker.Uploads)
				return
			}
			worker.Versions = append(worker.Versions, firstChunk)
			worker.Held = firstChunk.ID
			limit := worker.Before
			checkedNewVersion := false
			worker.Before = func(r *http.Request) int {
				if r.URL.Query().Get("versionId") == firstChunk.ID {
					checkedNewVersion = true
				}
				return limit(r)
			}
			for range 32 {
				worker.restart(t)
				worker.requireProtected(t)
				if checkedNewVersion {
					break
				}
			}
			require.True(t, checkedNewVersion)
			worker.Held = ""
			worker.finish(t)
			require.Equal(t, neighbors, worker.Versions)
		})
	}

	t.Run("retries only the refused marker of a pre-upgrade request", func(t *testing.T) {
		t.Parallel()
		worker := newCleanupWorker(t)
		orphan := s3Object{Key: "backup-other", ID: "orphan"}
		older := s3Object{Key: "backup", ID: "older"}
		worker.Versions = []s3Object{orphan}
		worker.Markers = []s3Object{older, hidden}
		worker.DenyDelete = func(obj s3Object) bool { return obj == hidden }
		worker.app.PublishStorageFile(t, worker.file, strings.NewReader("backup"))
		worker.app.ExecuteSQL(
			t,
			"INSERT INTO storages_pending_file_deletions (storage_id,file_name) VALUES (?,?)",
			worker.file.StorageID,
			worker.file.FileName,
		)
		worker.app.Clock.Advance(time.Hour)
		worker.run(t)
		worker.requireRefusal(t)
		require.Equal(t, []s3Object{hidden}, worker.Markers)

		worker.DenyDelete = nil
		worker.AfterDelete = func() { worker.Before = refuse("versions") }
		worker.restart(t)
		require.Empty(t, worker.Markers)
		require.True(t, worker.pending(t))

		worker.Before = nil
		worker.restart(t)
		require.False(t, worker.pending(t))
		require.Equal(t, []s3Object{orphan}, worker.Versions)
		require.ElementsMatch(t, []s3Object{older, hidden, hidden}, worker.Deleted)
	})
}

func TestStorageFileCleanupMalformedListing(t *testing.T) {
	t.Parallel()

	const finalPage = "<IsTruncated>false</IsTruncated>"
	for _, listing := range []struct{ name, operation, body string }{
		{"wrong key marker", "versions", finalPage + "<KeyMarker>other</KeyMarker>"},
		{"wrong version marker", "versions", finalPage + "<VersionIdMarker>other</VersionIdMarker>"},
		{"wrong upload marker", "uploads", finalPage + "<UploadIdMarker>other</UploadIdMarker>"},
		{"wrong ordinary token", "list-type", finalPage + "<ContinuationToken>other</ContinuationToken>"},
		{"duplicate key marker", "versions", finalPage + "<KeyMarker/><KeyMarker/>"},
		{"duplicate version marker", "versions", finalPage + "<VersionIdMarker/><VersionIdMarker/>"},
		{"duplicate upload marker", "uploads", finalPage + "<UploadIdMarker/><UploadIdMarker/>"},
		{"duplicate ordinary token", "list-type", finalPage + "<ContinuationToken/><ContinuationToken/>"},
		{"unexpected ordinary cursor", "list-type", finalPage + "<NextMarker>backup</NextMarker>"},
		{"duplicate key", "versions", finalPage + "<Version><Key>backup</Key><Key>backup-other</Key><VersionId>data</VersionId></Version>"},
		{"duplicate version ID", "versions", finalPage + "<DeleteMarker><Key>backup-other</Key><VersionId>one</VersionId><VersionId>two</VersionId></DeleteMarker>"},
		{"duplicate upload ID", "uploads", finalPage + "<Upload><Key>backup-other</Key><UploadId>one</UploadId><UploadId>two</UploadId></Upload>"},
		{"duplicate version cursor", "versions", finalPage + "<NextVersionIdMarker>next</NextVersionIdMarker><NextVersionIdMarker/>"},
		{"nested truncation flag", "versions", "<IsTruncated>false<IsTruncated>true</IsTruncated></IsTruncated>"},
		{"empty truncation flag", "versions", "<IsTruncated/>"},
		{"contradictory version cursor", "versions", finalPage + "<NextKeyMarker>backup</NextKeyMarker><NextVersionIdMarker>next</NextVersionIdMarker>"},
		{"empty upload flag", "uploads", "<IsTruncated/>"},
		{"contradictory upload cursor", "uploads", finalPage + "<NextUploadIdMarker>next</NextUploadIdMarker>"},
	} {
		t.Run("keeps cleanup pending with "+listing.name, func(t *testing.T) {
			t.Parallel()
			worker := queuedBackup(t)
			if listing.operation == "list-type" {
				worker.Versioning = "Unversioned"
			}
			worker.ListingOverride = map[string]string{listing.operation: listing.body}

			worker.run(t)
			worker.requireProtected(t)
			require.Positive(t, worker.Requests[listing.operation])
		})
	}
}
