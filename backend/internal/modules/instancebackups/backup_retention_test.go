package instancebackups_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/modules/storages"
)

const storageFileDeletionJob = "storage_file_deletion"

//nolint:tparallel // Each scenario moves its own application's clock between backups.
func TestApplyInstanceBackupRetention(t *testing.T) {
	t.Parallel()

	t.Run("leaves archives untouched when storage deletion is first in line", func(t *testing.T) {
		owner := newInstanceOwner(t)
		removed := owner.createLocalStorage(t, "Removed")
		kept := owner.createLocalStorage(t, "Kept")
		owner.selectRetainedDestinations(t, 1, removed, kept)
		oldest := owner.backUp(t)
		name := owner.getStoredFileName(t, oldest, removed)
		owner.App.Clock.Advance(time.Hour)
		owner.backUp(t)
		owner.App.Clock.Advance(3 * 24 * time.Hour)

		barrier := owner.App.LockStorageRow(t, removed)
		var barrierPID int
		barrier.QuerySQL(t, &barrierPID, "SELECT pg_backend_pid()")
		waitForBlockedOperations := func(count int) {
			testwait.Until(t, "operations wait for the storage row", func(context.Context) error {
				var waiting int
				owner.App.QuerySQL(
					t,
					&waiting,
					`WITH RECURSIVE blocked(pid) AS (
						SELECT ?::integer
						UNION
						SELECT a.pid FROM pg_stat_activity a
						JOIN blocked b ON b.pid = ANY(pg_blocking_pids(a.pid))
						WHERE a.datname = current_database()
					) SELECT count(*) - 1 FROM blocked`, barrierPID,
				)
				if waiting < count {
					return errors.New("still waiting for the storage lock")
				}
				return nil
			})
		}
		var deletion *apiclient.DeleteStorageResponse
		var deleteErr, retentionErr error
		var operations sync.WaitGroup
		operations.Go(func() {
			deletion, deleteErr = owner.RootAdmin.Client.DeleteStorageWithResponse(
				t.Context(),
				removed,
				&apiclient.DeleteStorageParams{},
			)
		})
		waitForBlockedOperations(1)
		operations.Go(func() { retentionErr = owner.App.RunJobPassWithContext(t.Context(), retentionJob) })
		waitForBlockedOperations(2)
		barrier.Commit(t)
		operations.Wait()

		require.NoError(t, deleteErr)
		require.Equal(t, http.StatusNoContent, deletion.StatusCode(), string(deletion.Body))
		require.NoError(t, retentionErr)
		require.Zero(t, countPendingFileDeletions(t, owner, name))
		require.True(t, owner.App.IsLocalStorageFilePresent(t, name))
		require.Equal(
			t,
			apiclient.InstanceBackupCopyStatusDELETED,
			getCopy(t, owner.getBackup(t, oldest.Id), kept).Status,
		)
	})

	for _, scenario := range []struct {
		name            string
		shouldReassign  bool
		extendRetention bool
	}{
		{"keeps the archive when its destination is excluded during inspection", false, false},
		{"keeps the archive when its destination is excluded and added again during inspection", true, false},
		{"keeps the archive when retention is extended during inspection", false, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			owner := newInstanceOwner(t)
			remote := apptest.CreateLockedStorageNamespace(
				t,
				owner.RootAdmin,
				apptest.CreateWorkspace(t, owner.RootAdmin, "Archives").Id,
			)
			checks := remote.ObserveInspections(t, owner.RootAdmin)
			local := owner.createLocalStorage(t, "Local")
			owner.selectRetainedDestinations(t, 1, remote.StorageID, local)
			oldest := owner.backUp(t)
			owner.App.Clock.Advance(2 * time.Hour)
			owner.backUp(t)
			owner.App.Clock.Advance(3 * 24 * time.Hour)

			err := checks.DuringCheck(
				t,
				func() error { return owner.App.RunJobPassWithContext(t.Context(), retentionJob) },
				func() {
					if scenario.extendRetention {
						owner.selectRetainedDestinations(t, 30, remote.StorageID, local)
						return
					}
					owner.selectRetainedDestinations(t, 1, local)
					if scenario.shouldReassign {
						owner.selectRetainedDestinations(t, 1, remote.StorageID, local)
					}
				},
			)
			require.NoError(t, err)
			owner.requireQueuedFiles(t, remote.StorageID)
			owner.App.RunJobPass(t, storageFileDeletionJob)
			require.True(t, getCopy(t, owner.getBackup(t, oldest.Id), remote.StorageID).IsDownloadable)
			remote.RequireFile(t, owner.getStoredFileName(t, oldest, remote.StorageID))
		})
	}

	t.Run("expires only the middle archive when the oldest is held and the newest must stay", func(t *testing.T) {
		owner := newInstanceOwner(t)
		namespace := apptest.CreateLockedStorageNamespace(
			t,
			owner.RootAdmin,
			apptest.CreateWorkspace(t, owner.RootAdmin, "Archives").Id,
		)
		storageID := namespace.StorageID
		checks := namespace.ObserveInspections(t, owner.RootAdmin)
		local := owner.createLocalStorage(t, "Local")
		owner.selectRetainedDestinations(t, 1, storageID, local)
		oldest := owner.backUp(t)
		owner.App.Clock.Advance(time.Hour)
		middle := owner.backUp(t)
		owner.App.Clock.Advance(time.Hour)
		newest := owner.backUp(t)
		name := owner.getStoredFileName(t, oldest, storageID)
		namespace.SetLegalHold(t, name, minio.LegalHoldEnabled)
		download := func(backup apiclient.InstanceBackup, storageID uuid.UUID) []byte {
			token := owner.createDownloadToken(t, backup.Id, getCopy(t, backup, storageID).Id)
			response := downloadBackup(t, owner, token.Token)
			require.Equal(t, 200, response.StatusCode())
			require.NotEmpty(t, response.Body)
			return response.Body
		}
		first, last := download(oldest, storageID), download(newest, storageID)
		owner.App.Clock.Advance(3 * 24 * time.Hour)
		checks.IsRefused.Store(true)
		owner.App.RunJobPass(t, retentionJob)
		require.Equal(
			t,
			apiclient.InstanceBackupCopyStatusSTORED,
			getCopy(t, owner.getBackup(t, middle.Id), storageID).Status,
		)
		require.True(t, getCopy(t, owner.getBackup(t, middle.Id), storageID).IsDownloadable)
		owner.requireQueuedFiles(t, storageID)

		middleName := owner.getStoredFileName(t, middle, storageID)
		checks.IsRefused.Store(false)

		owner.App.RunJobPass(t, retentionJob)

		owner.requireQueuedFiles(t, storageID, middleName)

		owner.App.RunJobPass(t, storageFileDeletionJob)
		namespace.RequireFileAbsent(t, middleName)
		owner.requireQueuedFiles(t, storageID)
		require.Equal(
			t,
			apiclient.InstanceBackupCopyStatusDELETED,
			getCopy(t, owner.getBackup(t, middle.Id), storageID).Status,
		)
		require.Equal(
			t,
			apiclient.InstanceBackupCopyStatusDELETED,
			getCopy(t, owner.getBackup(t, oldest.Id), local).Status,
		)
		require.True(t, getCopy(t, owner.getBackup(t, newest.Id), local).IsDownloadable)
		require.Equal(t, last, download(owner.getBackup(t, newest.Id), local))
		require.Equal(t, first, download(owner.getBackup(t, oldest.Id), storageID))
		require.Equal(t, last, download(owner.getBackup(t, newest.Id), storageID))

		checks.IsPolicyRestricted.Store(true)

		owner.App.RunJobPass(t, retentionJob)

		require.False(t, getCopy(t, owner.getBackup(t, oldest.Id), storageID).IsDownloadable)
		require.True(t, getCopy(t, owner.getBackup(t, newest.Id), storageID).IsDownloadable)
		owner.requireQueuedFiles(t, storageID, name)

		namespace.SetLegalHold(t, name, minio.LegalHoldDisabled)
	})
	t.Run("deletes expired copies but keeps the newest stored copy of a destination", func(t *testing.T) {
		owner := newInstanceOwner(t)
		storageID := owner.createLocalStorage(t, "Archive")
		owner.selectRetainedDestinations(t, 1, storageID)
		oldestBackup := owner.backUp(t)
		oldestFileName := owner.getStoredFileName(t, oldestBackup, storageID)
		owner.App.Clock.Advance(time.Hour)
		newestBackup := owner.backUp(t)
		newestFileName := owner.getStoredFileName(t, newestBackup, storageID)

		owner.App.Clock.Advance(3 * 24 * time.Hour)
		owner.App.RunJobPass(t, retentionJob)
		owner.App.RunJobPass(t, storageFileDeletionJob)

		assert.Equal(t, apiclient.InstanceBackupCopyStatusDELETED,
			getCopy(t, owner.getBackup(t, oldestBackup.Id), storageID).Status)
		assert.False(t, owner.App.IsLocalStorageFilePresent(t, oldestFileName))
		keptCopy := getCopy(t, owner.getBackup(t, newestBackup.Id), storageID)
		assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED, keptCopy.Status)
		assert.True(t, keptCopy.IsDownloadable)
		assert.True(t, owner.App.IsLocalStorageFilePresent(t, newestFileName))
	})

	t.Run("keeps the last stored copy while newer deliveries fail", func(t *testing.T) {
		owner := newInstanceOwner(t)
		namespace := apptest.CreateStorageNamespace(
			t,
			owner.RootAdmin,
			apptest.CreateWorkspace(t, owner.RootAdmin, "Remote").Id,
		)
		owner.selectRetainedDestinations(t, 1, namespace.StorageID)
		storedBackup := owner.backUp(t)
		namespace.MakeUnavailable(t, owner.RootAdmin)
		owner.App.Clock.Advance(3 * 24 * time.Hour)
		failingBackup := owner.backUp(t)

		owner.App.RunJobPass(t, retentionJob)

		assert.Equal(
			t,
			apiclient.InstanceBackupCopyStatusRETRYING,
			getCopy(t, failingBackup, namespace.StorageID).Status,
		)
		assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED,
			getCopy(t, owner.getBackup(t, storedBackup.Id), namespace.StorageID).Status)
	})

	t.Run("leaves database backup files and copies in deselected storages untouched", func(t *testing.T) {
		owner := newInstanceOwner(t)
		selectedStorageID := owner.createLocalStorage(t, "Selected")
		deselectedStorageID := owner.createLocalStorage(t, "Deselected")
		databaseBackupFileName := "database-backup-" + uuid.NewString() + ".dump"
		owner.App.PublishStorageFile(t, storages.StoredFileReference{
			StorageID: selectedStorageID, FileName: databaseBackupFileName,
		}, strings.NewReader("a database backup"))
		owner.selectRetainedDestinations(t, 1, selectedStorageID, deselectedStorageID)
		firstBackup := owner.backUp(t)
		owner.App.Clock.Advance(time.Hour)
		owner.backUp(t)
		owner.selectRetainedDestinations(t, 1, selectedStorageID)

		owner.App.Clock.Advance(3 * 24 * time.Hour)
		owner.App.RunJobPass(t, retentionJob)
		owner.App.RunJobPass(t, storageFileDeletionJob)

		retainedBackup := owner.getBackup(t, firstBackup.Id)
		assert.Equal(t, apiclient.InstanceBackupCopyStatusDELETED, getCopy(t, retainedBackup, selectedStorageID).Status)
		assert.Equal(
			t,
			apiclient.InstanceBackupCopyStatusSTORED,
			getCopy(t, retainedBackup, deselectedStorageID).Status,
		)
		assert.True(t, owner.App.IsLocalStorageFilePresent(t, databaseBackupFileName))
	})
}

func (o instanceOwner) selectRetainedDestinations(t *testing.T, retentionDays int, storageIDs ...uuid.UUID) {
	t.Helper()

	settings := o.getSettings(t)
	settings.RetentionDays = retentionDays
	settings.SelectedStorageIds = append([]uuid.UUID{}, storageIDs...)

	response, err := o.RootAdmin.Client.UpdateInstanceBackupSettingsWithResponse(t.Context(), settings)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200, string(response.Body))
}

func (o instanceOwner) requireQueuedFiles(t *testing.T, storageID uuid.UUID, names ...string) {
	t.Helper()

	var queued []string
	o.App.QuerySQL(t, &queued, "SELECT file_name FROM storages_pending_file_deletions WHERE storage_id=?", storageID)

	require.ElementsMatch(t, names, queued)
}

func (o instanceOwner) getStoredFileName(t *testing.T, backup apiclient.InstanceBackup, storageID uuid.UUID) string {
	t.Helper()

	var storedFileName string
	o.App.QuerySQL(
		t,
		&storedFileName,
		`SELECT file_name FROM instancebackups_copies WHERE id = ?`,
		getCopy(t, backup, storageID).Id,
	)

	return storedFileName
}
