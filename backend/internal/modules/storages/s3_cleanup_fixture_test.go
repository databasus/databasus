package storages_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

type s3Object = providertest.S3Object

type cleanupWorker struct {
	*providertest.S3Bucket
	app    *apptest.App
	file   storages.StoredFileReference
	cancel context.CancelFunc
}

func newCleanupWorker(t *testing.T) *cleanupWorker {
	t.Helper()
	// A single claim can cover a thousand sequential deletes with persisted checkpoints.
	tm := newTeam(t,
		apptest.WithS3MaxPartsPerObject(1),
		apptest.WithStorageFileTimings(storages.ProductionFileTimings()),
	)

	bucket := &providertest.S3Bucket{HasObjectLock: true}
	id := createCleanupStorage(t, tm, bucket.Start(t).URL)
	return &cleanupWorker{
		S3Bucket: bucket,
		app:      tm.app,
		file:     storages.StoredFileReference{StorageID: id, FileName: "backup"},
	}
}

func queuedBackup(t *testing.T, versions ...s3Object) *cleanupWorker {
	t.Helper()
	worker := newCleanupWorker(t)
	worker.Versions = versions
	worker.app.PublishStorageFile(t, worker.file, strings.NewReader("backup"))
	worker.app.RequestStorageFileDeletions(
		t,
		storages.FileDeletionRequest{References: []storages.StoredFileReference{worker.file}},
	)
	return worker
}

func (worker *cleanupWorker) run(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	worker.cancel = cancel
	clear(worker.Requests)
	err := worker.app.RunJobPassWithContext(ctx, "storage_file_deletion")
	worker.WaitForRequests()
	require.NoError(t, err)
}

func (worker *cleanupWorker) restart(t *testing.T) {
	t.Helper()
	worker.app.RestartModules(t)
	worker.app.Clock.Advance(time.Hour)
	worker.run(t)
}

func (worker *cleanupWorker) pending(t *testing.T) bool {
	t.Helper()
	return countPendingDeletions(t, worker.app, worker.file.StorageID) > 0
}

func (worker *cleanupWorker) finish(t *testing.T) {
	t.Helper()
	for range 40 {
		if !worker.pending(t) {
			return
		}
		worker.restart(t)
	}
	require.False(t, worker.pending(t), "cleanup stalled across restarts")
}

func (worker *cleanupWorker) requireProtected(t *testing.T) {
	t.Helper()
	require.Empty(t, worker.Deleted)
	require.True(t, worker.pending(t))
}

func (worker *cleanupWorker) requireRemoved(t *testing.T) {
	t.Helper()
	require.Empty(t, worker.Versions)
	require.Empty(t, worker.Markers)
	require.Empty(t, worker.Uploads)
	require.False(t, worker.pending(t))
}

func (worker *cleanupWorker) requireRefusal(t *testing.T) {
	t.Helper()
	var causes []string
	worker.app.QuerySQL(
		t,
		&causes,
		"SELECT last_error FROM storages_pending_file_deletions WHERE storage_id=?",
		worker.file.StorageID,
	)

	require.Len(t, causes, 1)
	require.Contains(t, causes[0], "AccessDenied")
	require.NotContains(t, causes[0], "secret")
	require.NotContains(t, causes[0], "https://")
}

func refuse(operation string) func(*http.Request) int {
	return func(r *http.Request) int {
		if r.URL.Query().Has(operation) {
			return http.StatusForbidden
		}
		return 0
	}
}

func (worker *cleanupWorker) interruptOn(operation string, occurrence int) {
	worker.Before = func(r *http.Request) int {
		if r.URL.Query().Has(operation) && worker.Requests[operation] == occurrence {
			worker.cancel()
			return http.StatusServiceUnavailable
		}
		return 0
	}
}

func createCleanupStorage(t *testing.T, tm team, endpoint string) uuid.UUID {
	t.Helper()
	return createStorage(t, tm.owner, apiclient.StorageCreate{
		WorkspaceId: tm.workspace.Id, Name: "Cleanup",
		Settings: newS3Settings(t, apiclient.S3StorageSettings{
			S3Bucket:    "backups",
			S3Region:    new("us-east-1"),
			S3Endpoint:  &endpoint,
			S3AccessKey: new("access"),
			S3SecretKey: new("secret"),
		}),
	}).Id
}

// The job API cannot interrupt the transaction between S3 confirmation and queue release.
func (worker *cleanupWorker) preventRelease(t *testing.T) {
	t.Helper()
	worker.app.ExecuteSQL(
		t,
		`CREATE FUNCTION prevent_release() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NULL; END $$`,
	)
	worker.app.ExecuteSQL(
		t,
		`CREATE TRIGGER prevent_release BEFORE DELETE ON storages_pending_file_deletions FOR EACH ROW EXECUTE FUNCTION prevent_release()`,
	)
}

func (worker *cleanupWorker) allowRelease(t *testing.T) {
	t.Helper()
	worker.app.ExecuteSQL(t, "DROP TRIGGER prevent_release ON storages_pending_file_deletions")
}
