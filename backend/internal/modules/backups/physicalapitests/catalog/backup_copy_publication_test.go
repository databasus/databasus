package catalog_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestPhysicalBackupCopyPublication(t *testing.T) {
	t.Parallel()

	for _, isTransferred := range []bool{false, true} {
		scenario := "stores no copy in a storage removed during the copy and deletes its file"
		if isTransferred {
			scenario = "stores no copy in a storage removed and transferred to another workspace during the copy"
		}

		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			catalog := newCopyDeliveryCatalog(t)
			full := catalog.seedStoredFull(t, storedFullSpec{
				StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive of a removed storage"),
				IsEncrypted: false, CreatedAt: time.Time{},
			})
			heldUpload := catalog.Second.HoldNextUpload(t, catalog.Owner, catalog.DatabaseID.String())
			catalog.App.RunJobPass(t, copyDeliveryJobName)
			heldFileName := <-heldUpload.Started

			catalog.saveStorageList(t, catalog.StorageID)
			if isTransferred {
				workspace := apptest.CreateWorkspace(t, catalog.Owner, "Transferred copy storage")
				transferred, err := catalog.Owner.Client.TransferStorageWithResponse(
					t.Context(),
					catalog.Second.StorageID,
					apiclient.StorageTransfer{TargetWorkspaceId: workspace.Id},
				)
				require.NoError(t, err)
				require.Equal(t, http.StatusNoContent, transferred.StatusCode(), "%s", transferred.Body)
			}
			<-heldUpload.Canceled
			catalog.waitUntilNoCopyRuns(t, catalog.Second.StorageID)

			removedCopy := catalog.getCopyState(t, full.Copies, catalog.Second.StorageID)
			assert.NotEqual(t, "STORED", removedCopy.Status)
			assert.Equal(t, []string{heldFileName}, catalog.listPendingDeletionFileNames(t, catalog.Second.StorageID))
			catalog.App.Clock.Advance(2 * time.Hour)
			catalog.waitUntilBucketHoldsNone(t, catalog.Second)
			catalog.App.RunJobPass(t, copyDeliveryJobName)
			assert.Equal(t, removedCopy.AttemptCount,
				catalog.getCopyState(t, full.Copies, catalog.Second.StorageID).AttemptCount)
			assert.Empty(t, listBucketObjects(t, catalog.Second))
		})
	}

	t.Run("plans a new copy and publishes no old one in a storage removed and added again during the copy",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCopyDeliveryCatalog(t)
			full := catalog.seedStoredFull(t, storedFullSpec{
				StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive of a storage added again"),
				IsEncrypted: false, CreatedAt: time.Time{},
			})
			heldUpload := catalog.Second.HoldNextUpload(t, catalog.Owner, catalog.DatabaseID.String())
			catalog.App.RunJobPass(t, copyDeliveryJobName)
			heldFileName := <-heldUpload.Started

			catalog.saveStorageList(t, catalog.StorageID)
			catalog.saveStorageList(t, catalog.StorageID, catalog.Second.StorageID)
			<-heldUpload.Canceled
			catalog.waitUntilNoCopyRuns(t, catalog.Second.StorageID)

			newCopy := catalog.getCopyState(t, full.Copies, catalog.Second.StorageID)
			assert.Equal(t, "PENDING", newCopy.Status)
			assert.Zero(t, newCopy.AttemptCount)
			assert.Equal(t, []string{heldFileName}, catalog.listPendingDeletionFileNames(t, catalog.Second.StorageID))
			catalog.App.Clock.Advance(2 * time.Hour)
			catalog.waitUntilBucketHoldsNone(t, catalog.Second)
			storedCopy := catalog.deliverCopyUntil(t, full.Copies, catalog.Second.StorageID, "STORED")
			assert.ElementsMatch(t, []string{storedCopy.FileName, storedCopy.ManifestFileName},
				listBucketObjects(t, catalog.Second))
		})

	t.Run("leaves no files of a full deleted during its copy", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		full := catalog.seedStoredFull(t, storedFullSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive deleted during its copy"),
			IsEncrypted: false, CreatedAt: time.Time{},
		})
		heldUpload := catalog.Second.HoldNextUpload(t, catalog.Owner, catalog.DatabaseID.String())
		catalog.App.RunJobPass(t, copyDeliveryJobName)
		<-heldUpload.Started

		catalog.deleteFull(t, full.Copies.ArtifactID)

		<-heldUpload.Canceled
		catalog.waitUntilNoCopyRuns(t, catalog.Second.StorageID)
		assert.Equal(t, copyState{}, catalog.getCopyState(t, full.Copies, catalog.Second.StorageID))
		catalog.waitUntilBucketHoldsNone(t, catalog.Second)
	})

	t.Run("returns the copy to pending without a failure when the list is cleared during the copy", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		full := catalog.seedStoredFull(t, storedFullSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive of a cleared list"),
			IsEncrypted: false, CreatedAt: time.Time{},
		})
		heldUpload := catalog.Second.HoldNextUpload(t, catalog.Owner, catalog.DatabaseID.String())
		catalog.App.RunJobPass(t, copyDeliveryJobName)
		<-heldUpload.Started

		cleared := catalog.saveStorageSelection(t, nil)
		require.Equal(t, http.StatusOK, cleared.StatusCode(), "%s", cleared.Body)
		heldUpload.Release()
		catalog.waitUntilNoCopyRuns(t, catalog.Second.StorageID)

		clearedCopy := catalog.getCopyState(t, full.Copies, catalog.Second.StorageID)
		assert.Equal(t, "PENDING", clearedCopy.Status)
		assert.Equal(t, "PENDING", catalog.getListedCopyStatus(t, full.Copies.ArtifactID, catalog.Second.StorageID))
		assert.Empty(t, clearedCopy.LastError)
		assert.Len(t, catalog.listPendingDeletionFileNames(t, catalog.Second.StorageID), 2)
		catalog.App.Clock.Advance(time.Minute)
		catalog.waitUntilBucketHoldsNone(t, catalog.Second)
	})

	t.Run("counts no storage write failure when the target refuses an attempt that a newer attempt superseded",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCopyDeliveryCatalog(t)
			full := catalog.seedStoredFull(t, storedFullSpec{
				StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive of a superseded attempt"),
				IsEncrypted: false, CreatedAt: time.Time{},
			})
			heldUpload := catalog.Second.HoldNextUpload(t, catalog.Owner, catalog.DatabaseID.String())
			catalog.App.RunJobPass(t, copyDeliveryJobName)
			<-heldUpload.Started

			catalog.App.ExecuteSQL(t, `UPDATE backups_physical_copies SET attempt_count = attempt_count + 1
				WHERE backup_id = ? AND storage_id = ? AND status = 'COPYING'`,
				full.Copies.ArtifactID, catalog.Second.StorageID)
			heldUpload.Refuse()
			<-heldUpload.Finished
			catalog.App.WaitForBackupRuns(t)

			var incidentCount int
			catalog.App.QuerySQL(t, &incidentCount, `SELECT count(*) FROM backups_storage_write_incidents incident
				JOIN backups_config_storages selection ON selection.id = incident.config_storage_id
				WHERE selection.database_id = ?`, catalog.DatabaseID)
			assert.Zero(t, incidentCount)
			supersededCopy := catalog.getCopyState(t, full.Copies, catalog.Second.StorageID)
			assert.Equal(t, "PENDING", supersededCopy.ReportedStatus)
			assert.Empty(t, supersededCopy.LastError)
		})

	t.Run("returns the copy to pending without a failure when its full stops being completed during the copy",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCopyDeliveryCatalog(t)
			full := catalog.seedStoredFull(t, storedFullSpec{
				StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive that stops being completed"),
				IsEncrypted: false, CreatedAt: time.Time{},
			})
			heldUpload := catalog.Second.HoldNextUpload(t, catalog.Owner, catalog.DatabaseID.String())
			catalog.App.RunJobPass(t, copyDeliveryJobName)
			<-heldUpload.Started

			catalog.App.ExecuteSQL(t, "UPDATE backups_physical SET status = 'CHAIN_BROKEN' WHERE id = ?",
				full.Copies.ArtifactID)
			heldUpload.Release()
			catalog.waitUntilNoCopyRuns(t, catalog.Second.StorageID)

			uncommittedCopy := catalog.getCopyState(t, full.Copies, catalog.Second.StorageID)
			assert.Equal(t, "PENDING", uncommittedCopy.Status)
			assert.Equal(t, "PENDING", uncommittedCopy.ReportedStatus)
			assert.Empty(t, uncommittedCopy.LastError)
			assert.Empty(t, uncommittedCopy.FileName)
			assert.Empty(t, uncommittedCopy.ManifestFileName)
			assert.Len(t, catalog.listPendingDeletionFileNames(t, catalog.Second.StorageID), 2)
			catalog.App.Clock.Advance(time.Minute)
			catalog.waitUntilBucketHoldsNone(t, catalog.Second)
		})
}
