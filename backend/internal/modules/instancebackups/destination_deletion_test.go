package instancebackups_test

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestDeleteDestinationStorage(t *testing.T) {
	t.Parallel()

	t.Run("refuses with databasus_backup_in_use before database backup references and cleanup", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Shared")
		storageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
		databaseID := owner.App.InsertDatabase(t, workspace.Id)
		owner.App.InsertBackupConfigUsingStorage(t, apptest.StorageUse{DatabaseID: databaseID, StorageID: storageID})
		insertRetainedDatabaseBackup(t, owner, databaseID, storageID)
		pendingFileName := "pending-" + uuid.NewString()
		owner.App.WriteUnpublishedFile(t, storageID, pendingFileName)
		owner.selectDestinations(t, storageID)
		recordsBeforeDeletion := readStorageRecords(t, owner, storageID)

		selectedResponse := deleteStorage(t, owner.RootAdmin, storageID, true)
		owner.selectDestinations(t)
		referencedResponse := deleteStorage(t, owner.RootAdmin, storageID, true)

		requireProblemCode(t, selectedResponse.StatusCode(), selectedResponse.Body,
			http.StatusConflict, apiclient.ProblemCodeDatabasusBackupInUse)
		requireProblemCode(t, referencedResponse.StatusCode(), referencedResponse.Body,
			http.StatusConflict, apiclient.ProblemCodeInUse)
		assert.Equal(t, http.StatusOK, getStorageStatus(t, owner.RootAdmin, storageID))
		assert.Equal(t, recordsBeforeDeletion, readStorageRecords(t, owner, storageID))
		assert.Equal(t, 1, countPendingFileDeletions(t, owner, pendingFileName))
		assert.True(t, owner.App.IsLocalStorageFilePresent(t, pendingFileName))
	})

	t.Run("deletes a deselected storage once its pending cleanup is abandoned", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		storageID := owner.createLocalStorage(t, "Archive")
		owner.App.WriteUnpublishedFile(t, storageID, "pending-"+uuid.NewString())
		owner.selectDestinations(t, storageID)
		selectedResponse := deleteStorage(t, owner.RootAdmin, storageID, false)
		owner.selectDestinations(t)

		pendingResponse := deleteStorage(t, owner.RootAdmin, storageID, false)
		abandonedResponse := deleteStorage(t, owner.RootAdmin, storageID, true)

		requireProblemCode(t, selectedResponse.StatusCode(), selectedResponse.Body,
			http.StatusConflict, apiclient.ProblemCodeDatabasusBackupInUse)
		requireProblemCode(t, pendingResponse.StatusCode(), pendingResponse.Body,
			http.StatusConflict, apiclient.ProblemCodeCleanupPending)
		assert.Equal(t, http.StatusNoContent, abandonedResponse.StatusCode(), string(abandonedResponse.Body))
		assert.Equal(t, http.StatusNotFound, getStorageStatus(t, owner.RootAdmin, storageID))
	})

	t.Run(
		"keeps a selected storage editable and transferable, and still selected after a transfer",
		func(t *testing.T) {
			t.Parallel()
			owner := newInstanceOwner(t)
			storageID := owner.createLocalStorage(t, "Source")
			targetWorkspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Target")
			owner.selectDestinations(t, storageID)

			updateResponse, err := owner.RootAdmin.Client.UpdateStorageWithResponse(t.Context(), storageID,
				apiclient.StorageUpdate{Name: "Renamed archive", Settings: newLocalStorageSettings(t)})
			require.NoError(t, err)
			transferResponse, err := owner.RootAdmin.Client.TransferStorageWithResponse(t.Context(), storageID,
				apiclient.StorageTransfer{TargetWorkspaceId: targetWorkspace.Id})
			require.NoError(t, err)

			assert.Equal(t, http.StatusOK, updateResponse.StatusCode(), string(updateResponse.Body))
			assert.Equal(t, http.StatusNoContent, transferResponse.StatusCode(), string(transferResponse.Body))
			assert.Equal(t, []uuid.UUID{storageID}, owner.getSettings(t).SelectedStorageIds)
		},
	)

	t.Run("lets a workspace member change a selected storage and delivers the next backup there",
		func(t *testing.T) {
			t.Parallel()
			owner := newInstanceOwner(t)
			workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Shared")
			selectedNamespace := apptest.CreateStorageNamespace(t, owner.RootAdmin, workspace.Id)
			changedNamespace := apptest.CreateStorageNamespace(t, owner.RootAdmin,
				apptest.CreateWorkspace(t, owner.RootAdmin, "Other").Id)
			member := owner.App.SignUp(t, apptest.NewTestEmail("member"))
			apptest.AddWorkspaceMember(t, owner.RootAdmin, workspace.Id, member.Email,
				apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER)
			owner.selectDestinations(t, selectedNamespace.StorageID)

			updateStatus := moveStorageToNamespace(t, member, selectedNamespace.StorageID, changedNamespace)
			backup := owner.backUp(t)

			require.Equal(t, http.StatusOK, updateStatus)
			assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED,
				getCopy(t, backup, selectedNamespace.StorageID).Status)
			storedFileName := owner.getStoredFileName(t, backup, selectedNamespace.StorageID)
			changedNamespace.RequireFile(t, storedFileName)
			selectedNamespace.RequireFileAbsent(t, storedFileName)
		})

	t.Run("deletes one of several destinations for a workspace member without root admin", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Team")
		member := owner.addWorkspaceMember(t, workspace.Id)
		memberStorageID := owner.App.CreateLocalStorage(t, member, workspace.Id)
		firstStorageID := owner.createLocalStorage(t, "First")
		secondStorageID := owner.createLocalStorage(t, "Second")

		response := deleteStorage(t, member, memberStorageID, false)

		assert.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.ElementsMatch(t, []uuid.UUID{firstStorageID, secondStorageID},
			getDestinationIDs(getStatus(t, owner.RootAdmin)))
	})

	t.Run("returns cleanup_pending and keeps a non-last destination with queued cleanup", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		pendingStorageID := owner.createLocalStorage(t, "Pending")
		otherStorageID := owner.createLocalStorage(t, "Other")
		owner.App.RunJobPass(t, productionJob)
		pendingFileName := "pending-" + uuid.NewString()
		owner.App.WriteUnpublishedFile(t, pendingStorageID, pendingFileName)

		response := deleteStorage(t, owner.RootAdmin, pendingStorageID, false)

		requireProblemCode(t, response.StatusCode(), response.Body,
			http.StatusConflict, apiclient.ProblemCodeCleanupPending)
		assert.Equal(t, http.StatusOK, getStorageStatus(t, owner.RootAdmin, pendingStorageID))
		assert.ElementsMatch(t, []uuid.UUID{pendingStorageID, otherStorageID},
			getDestinationIDs(getStatus(t, owner.RootAdmin)))
		assert.Equal(t, 1, countPendingFileDeletions(t, owner, pendingFileName))
		assert.True(t, owner.App.IsLocalStorageFilePresent(t, pendingFileName))
		owner.App.RunJobPass(t, productionJob)
		owner.App.RunJobPass(t, deliveryJob)
		assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED,
			getCopy(t, owner.getLatestBackup(t), pendingStorageID).Status)
	})

	t.Run("returns in_use and keeps a non-last destination that database backups use", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Shared")
		usedStorageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
		otherStorageID := owner.createLocalStorage(t, "Other")
		databaseID := owner.App.InsertDatabase(t, workspace.Id)
		owner.App.InsertBackupConfigUsingStorage(
			t,
			apptest.StorageUse{DatabaseID: databaseID, StorageID: usedStorageID},
		)
		insertRetainedDatabaseBackup(t, owner, databaseID, usedStorageID)
		backup := owner.backUp(t)
		pendingFileName := "pending-" + uuid.NewString()
		owner.App.WriteUnpublishedFile(t, usedStorageID, pendingFileName)

		keptResponse := deleteStorage(t, owner.RootAdmin, usedStorageID, false)
		abandoningResponse := deleteStorage(t, owner.RootAdmin, usedStorageID, true)

		requireProblemCode(t, keptResponse.StatusCode(), keptResponse.Body,
			http.StatusConflict, apiclient.ProblemCodeInUse)
		requireProblemCode(t, abandoningResponse.StatusCode(), abandoningResponse.Body,
			http.StatusConflict, apiclient.ProblemCodeInUse)
		assert.ElementsMatch(t, []uuid.UUID{usedStorageID, otherStorageID},
			getDestinationIDs(getStatus(t, owner.RootAdmin)))
		keptCopy := getCopy(t, owner.getBackup(t, backup.Id), usedStorageID)
		assert.True(t, keptCopy.IsDownloadable)
		assert.Equal(t, 1, countPendingFileDeletions(t, owner, pendingFileName))
		assert.True(t, owner.App.IsLocalStorageFilePresent(t, pendingFileName))
	})

	t.Run("returns in_use and keeps a manually selected destination that database backups use", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Shared")
		usedStorageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
		otherStorageID := owner.createLocalStorage(t, "Other")
		databaseID := owner.App.InsertDatabase(t, workspace.Id)
		owner.App.InsertBackupConfigUsingStorage(
			t,
			apptest.StorageUse{DatabaseID: databaseID, StorageID: usedStorageID},
		)
		owner.selectDestinations(t, usedStorageID, otherStorageID)

		response := deleteStorage(t, owner.RootAdmin, usedStorageID, false)

		requireProblemCode(t, response.StatusCode(), response.Body, http.StatusConflict, apiclient.ProblemCodeInUse)
		assert.ElementsMatch(t, []uuid.UUID{usedStorageID, otherStorageID}, owner.getSettings(t).SelectedStorageIds)
		assert.ElementsMatch(t, []uuid.UUID{usedStorageID, otherStorageID},
			getDestinationIDs(getStatus(t, owner.RootAdmin)))
	})

	t.Run("refuses with databasus_backup_in_use when the only storage is the last destination", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		storageID := owner.createLocalStorage(t, "Archive")

		response := deleteStorage(t, owner.RootAdmin, storageID, false)

		requireProblemCode(t, response.StatusCode(), response.Body,
			http.StatusConflict, apiclient.ProblemCodeDatabasusBackupInUse)
		assert.Equal(t, http.StatusOK, getStorageStatus(t, owner.RootAdmin, storageID))
	})

	t.Run("deletes a storage when Databasus backup has no destination", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		storageID := owner.createLocalStorage(t, "Archive")

		response := deleteStorage(t, owner.RootAdmin, storageID, false)

		assert.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
	})

	t.Run("drops an excluded storage from the exclusions when it is deleted", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		owner.createLocalStorage(t, "Kept")
		excludedStorageID := owner.createLocalStorage(t, "Excluded")
		owner.excludeStorages(t, excludedStorageID)

		response := deleteStorage(t, owner.RootAdmin, excludedStorageID, false)

		assert.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Empty(t, owner.getSettings(t).ExcludedStorageIds)
	})

	t.Run("deletes only one of the last two destinations when both are deleted at once", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		firstStorageID := owner.createLocalStorage(t, "First")
		secondStorageID := owner.createLocalStorage(t, "Second")
		owner.App.RunJobPass(t, productionJob)

		var firstResponse, secondResponse *apiclient.DeleteStorageResponse
		var waitGroup sync.WaitGroup
		waitGroup.Go(func() { firstResponse = deleteStorage(t, owner.RootAdmin, firstStorageID, false) })
		waitGroup.Go(func() { secondResponse = deleteStorage(t, owner.RootAdmin, secondStorageID, false) })
		waitGroup.Wait()

		refusedResponse := secondResponse
		if firstResponse.StatusCode() != http.StatusNoContent {
			refusedResponse = firstResponse
		}
		assert.ElementsMatch(t, []int{http.StatusNoContent, http.StatusConflict},
			[]int{firstResponse.StatusCode(), secondResponse.StatusCode()})
		requireProblemCode(t, refusedResponse.StatusCode(), refusedResponse.Body,
			http.StatusConflict, apiclient.ProblemCodeDatabasusBackupInUse)
		assert.Len(t, getStatus(t, owner.RootAdmin).Destinations, 1)
	})

	t.Run("deletes both tracked destinations at once while a storage without delivery state remains",
		func(t *testing.T) {
			t.Parallel()
			owner := newEveryStorageOwner(t)
			firstStorageID := owner.createLocalStorage(t, "First")
			secondStorageID := owner.createLocalStorage(t, "Second")
			owner.App.RunJobPass(t, productionJob)
			untrackedStorageID := owner.createLocalStorage(t, "Untracked")

			var firstStatus, secondStatus int
			var waitGroup sync.WaitGroup
			waitGroup.Go(func() { firstStatus = deleteStorage(t, owner.RootAdmin, firstStorageID, false).StatusCode() })
			waitGroup.Go(
				func() { secondStatus = deleteStorage(t, owner.RootAdmin, secondStorageID, false).StatusCode() },
			)
			waitGroup.Wait()

			assert.Equal(t, http.StatusNoContent, firstStatus)
			assert.Equal(t, http.StatusNoContent, secondStatus)
			assert.Equal(t, []uuid.UUID{untrackedStorageID}, getDestinationIDs(getStatus(t, owner.RootAdmin)))
		})

	t.Run("refuses deleting the last destination an exclusion saved first left", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		excludedStorageID := owner.createLocalStorage(t, "Excluded")
		remainingStorageID := owner.createLocalStorage(t, "Remaining")
		owner.backUp(t)

		owner.excludeStorages(t, excludedStorageID)
		response := deleteStorage(t, owner.RootAdmin, remainingStorageID, false)

		requireProblemCode(t, response.StatusCode(), response.Body,
			http.StatusConflict, apiclient.ProblemCodeDatabasusBackupInUse)
		assert.Equal(t, []uuid.UUID{remainingStorageID}, getDestinationIDs(getStatus(t, owner.RootAdmin)))
	})

	t.Run("stops protection when an exclusion follows the deletion of the other destination", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		excludedStorageID := owner.createLocalStorage(t, "Excluded")
		deletedStorageID := owner.createLocalStorage(t, "Deleted")
		owner.backUp(t)

		response := deleteStorage(t, owner.RootAdmin, deletedStorageID, false)
		owner.excludeStorages(t, excludedStorageID)
		status := getStatus(t, owner.RootAdmin)

		assert.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Equal(t, apiclient.InstanceBackupHealthSTOPPED, status.Health)
		require.NotNil(t, status.Incident)
		assert.Equal(t, apiclient.InstanceBackupIncidentKindSTOPPED, status.Incident.Kind)
	})

	t.Run("rejects a late upload after its destination storage was deleted", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		localStorageID := owner.createLocalStorage(t, "Local")
		namespace := apptest.CreateStorageNamespace(t, owner.RootAdmin,
			apptest.CreateWorkspace(t, owner.RootAdmin, "Remote").Id)
		owner.selectDestinations(t, localStorageID, namespace.StorageID)
		owner.App.RunJobPass(t, productionJob)
		heldUpload := namespace.HoldNextUpload(t, owner.RootAdmin, "databasus-backups-")
		deliveryDone := owner.runDeliveryInBackground(t.Context(), t)
		<-heldUpload.Started

		response := deleteStorage(t, owner.RootAdmin, namespace.StorageID, true)
		heldUpload.Release()
		require.NoError(t, <-deliveryDone)

		assert.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		backup := owner.getLatestBackup(t)
		detachedCopyCount := 0
		for _, backupCopy := range backup.Copies {
			if backupCopy.StorageId == nil {
				detachedCopyCount++
				assert.NotEqual(t, apiclient.InstanceBackupCopyStatusSTORED, backupCopy.Status)
				assert.False(t, backupCopy.IsDownloadable)
			}
		}
		assert.Equal(t, 1, detachedCopyCount)
		assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED, getCopy(t, backup, localStorageID).Status)
	})

	t.Run("ends a retrying copy without a deadlock after its destination storage was deleted", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		localStorageID := owner.createLocalStorage(t, "Local")
		namespace := apptest.CreateStorageNamespace(t, owner.RootAdmin,
			apptest.CreateWorkspace(t, owner.RootAdmin, "Remote").Id)
		namespace.MakeUnavailable(t, owner.RootAdmin)
		owner.selectDestinations(t, localStorageID, namespace.StorageID)
		owner.backUp(t)

		response := deleteStorage(t, owner.RootAdmin, namespace.StorageID, true)
		owner.App.Clock.Advance(time.Hour)
		owner.App.RunJobPass(t, deliveryJob)

		assert.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		backup := owner.getLatestBackup(t)
		assert.Equal(t, apiclient.InstanceBackupStatusValuePARTIAL, backup.Status)
		assert.Equal(t, []uuid.UUID{localStorageID}, getDestinationIDs(getStatus(t, owner.RootAdmin)))
	})

	t.Run("detaches a published copy when its destination storage is deleted after publication",
		func(t *testing.T) {
			t.Parallel()
			owner := newInstanceOwner(t)
			keptStorageID := owner.createLocalStorage(t, "Kept")
			deletedStorageID := owner.createLocalStorage(t, "Deleted")
			owner.selectDestinations(t, keptStorageID, deletedStorageID)
			publishedBackup := owner.backUp(t)

			response := deleteStorage(t, owner.RootAdmin, deletedStorageID, true)

			require.Equal(t, apiclient.InstanceBackupCopyStatusSTORED,
				getCopy(t, publishedBackup, deletedStorageID).Status)
			assert.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
			backup := owner.getBackup(t, publishedBackup.Id)
			requireOneDetachedCopy(t, backup)
			assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED, getCopy(t, backup, keptStorageID).Status)
		})

	t.Run("either publishes or refuses a copy when its destination storage is deleted during delivery",
		func(t *testing.T) {
			t.Parallel()

			for range 5 {
				owner := newInstanceOwner(t)
				keptStorageID := owner.createLocalStorage(t, "Kept")
				deletedStorageID := owner.createLocalStorage(t, "Deleted")
				owner.selectDestinations(t, keptStorageID, deletedStorageID)
				owner.App.RunJobPass(t, productionJob)
				var deliveryErr error
				var deletionStatus int
				var waitGroup sync.WaitGroup

				waitGroup.Go(func() { deliveryErr = owner.App.RunJobPassWithContext(t.Context(), deliveryJob) })
				waitGroup.Go(func() {
					deletionStatus = deleteStorage(t, owner.RootAdmin, deletedStorageID, true).StatusCode()
				})
				waitGroup.Wait()

				require.NoError(t, deliveryErr)
				assert.Equal(t, http.StatusNoContent, deletionStatus)
				backup := owner.getLatestBackup(t)
				requireOneDetachedCopy(t, backup)
				assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED, getCopy(t, backup, keptStorageID).Status)
				assert.Equal(t, []uuid.UUID{keptStorageID}, getDestinationIDs(getStatus(t, owner.RootAdmin)))
			}
		})

	t.Run("either keeps the last destination or stops protection when exclusion and deletion race",
		func(t *testing.T) {
			t.Parallel()

			for range 5 {
				owner := newEveryStorageOwner(t)
				excludedStorageID := owner.createLocalStorage(t, "Excluded")
				deletedStorageID := owner.createLocalStorage(t, "Deleted")
				owner.backUp(t)
				var exclusionStatus int
				var deletionResponse *apiclient.DeleteStorageResponse
				var waitGroup sync.WaitGroup

				waitGroup.Go(func() { exclusionStatus = requestExclusion(t, owner, excludedStorageID) })
				waitGroup.Go(func() { deletionResponse = deleteStorage(t, owner.RootAdmin, deletedStorageID, false) })
				waitGroup.Wait()
				status := getStatus(t, owner.RootAdmin)

				assert.Equal(t, http.StatusOK, exclusionStatus)
				if deletionResponse.StatusCode() == http.StatusConflict {
					requireProblemCode(t, deletionResponse.StatusCode(), deletionResponse.Body,
						http.StatusConflict, apiclient.ProblemCodeDatabasusBackupInUse)
					assert.Equal(t, []uuid.UUID{deletedStorageID}, getDestinationIDs(status))
				} else {
					assert.Equal(t, http.StatusNoContent, deletionResponse.StatusCode(), string(deletionResponse.Body))
					assert.Empty(t, getDestinationIDs(status))
					require.NotNil(t, status.Incident)
					assert.Equal(t, apiclient.InstanceBackupIncidentKindSTOPPED, status.Incident.Kind)
				}
			}
		})

	t.Run("either selects or deletes a storage when both race, never both", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)

		for range 5 {
			storageID := owner.createLocalStorage(t, "Racing "+uuid.NewString()[:8])
			var selectionStatus, deletionStatus int
			var waitGroup sync.WaitGroup

			waitGroup.Go(func() { selectionStatus = requestSelection(t, owner, storageID) })
			waitGroup.Go(func() { deletionStatus = deleteStorage(t, owner.RootAdmin, storageID, false).StatusCode() })
			waitGroup.Wait()

			isSelected := len(owner.getSettings(t).SelectedStorageIds) == 1
			isDeleted := getStorageStatus(t, owner.RootAdmin, storageID) == http.StatusNotFound
			assert.NotEqual(t, isSelected, isDeleted)
			if isSelected {
				assert.Equal(t, http.StatusOK, selectionStatus)
				assert.Equal(t, http.StatusConflict, deletionStatus)
				owner.selectDestinations(t)
			} else {
				assert.Equal(t, http.StatusBadRequest, selectionStatus)
				assert.Equal(t, http.StatusNoContent, deletionStatus)
			}
		}
	})
}

func TestDeleteWorkspaceWithDestination(t *testing.T) {
	t.Parallel()

	t.Run("refuses in the order of databases, destinations, references and cleanup", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Archive")
		otherWorkspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Other")
		selectedStorageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
		referencedStorageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
		pendingStorageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
		ownDatabaseID := owner.App.InsertDatabase(t, workspace.Id)
		otherDatabaseID := owner.App.InsertDatabase(t, otherWorkspace.Id)
		owner.App.InsertBackupConfigUsingStorage(t, apptest.StorageUse{
			DatabaseID: otherDatabaseID, StorageID: referencedStorageID,
		})
		owner.App.WriteUnpublishedFile(t, pendingStorageID, "pending-"+uuid.NewString())
		owner.selectDestinations(t, selectedStorageID)

		withDatabaseResponse := deleteWorkspace(t, owner.RootAdmin, workspace.Id)
		deleteDatabase(t, owner.RootAdmin, ownDatabaseID)
		selectedResponse := deleteWorkspace(t, owner.RootAdmin, workspace.Id)
		owner.selectDestinations(t, selectedStorageID, owner.createLocalStorage(t, "Outside"))
		referencedResponse := deleteWorkspace(t, owner.RootAdmin, workspace.Id)
		deleteDatabase(t, owner.RootAdmin, otherDatabaseID)
		pendingResponse := deleteWorkspace(t, owner.RootAdmin, workspace.Id)
		require.Equal(t, http.StatusNoContent, deleteStorage(t, owner.RootAdmin, pendingStorageID, true).StatusCode())
		deletedResponse := deleteWorkspace(t, owner.RootAdmin, workspace.Id)

		requireProblemCode(t, withDatabaseResponse.StatusCode(), withDatabaseResponse.Body,
			http.StatusConflict, apiclient.ProblemCodeWorkspaceNotEmpty)
		requireProblemCode(t, selectedResponse.StatusCode(), selectedResponse.Body,
			http.StatusConflict, apiclient.ProblemCodeDatabasusBackupInUse)
		requireProblemCode(t, referencedResponse.StatusCode(), referencedResponse.Body,
			http.StatusConflict, apiclient.ProblemCodeInUse)
		requireProblemCode(t, pendingResponse.StatusCode(), pendingResponse.Body,
			http.StatusConflict, apiclient.ProblemCodeCleanupPending)
		assert.Equal(t, http.StatusNoContent, deletedResponse.StatusCode(), string(deletedResponse.Body))
	})

	t.Run("deletes a workspace holding one of several destinations and drops its storages", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Leaving")
		leavingStorageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
		firstStorageID := owner.createLocalStorage(t, "First")
		secondStorageID := owner.createLocalStorage(t, "Second")

		response := deleteWorkspace(t, owner.RootAdmin, workspace.Id)

		assert.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Equal(t, http.StatusNotFound, getStorageStatus(t, owner.RootAdmin, leavingStorageID))
		assert.ElementsMatch(t, []uuid.UUID{firstStorageID, secondStorageID},
			getDestinationIDs(getStatus(t, owner.RootAdmin)))
	})

	t.Run("deletes a workspace when Databasus backup has no destination", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Leaving")
		storageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
		owner.excludeStorages(t, storageID)

		response := deleteWorkspace(t, owner.RootAdmin, workspace.Id)

		assert.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
	})

	t.Run("drops the storages of a deleted workspace from the inactive selection and exclusions",
		func(t *testing.T) {
			t.Parallel()
			owner := newEveryStorageOwner(t)
			owner.createLocalStorage(t, "Kept")
			workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Leaving")
			selectedStorageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
			excludedStorageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
			settings := owner.getSettings(t)
			settings.SelectedStorageIds = []uuid.UUID{selectedStorageID}
			settings.ExcludedStorageIds = []uuid.UUID{excludedStorageID}
			owner.saveSettings(t, settings)

			response := deleteWorkspace(t, owner.RootAdmin, workspace.Id)

			assert.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
			persistedSettings := owner.getSettings(t)
			assert.Empty(t, persistedSettings.SelectedStorageIds)
			assert.Empty(t, persistedSettings.ExcludedStorageIds)
		})

	t.Run("keeps every storage of the workspace when a selected destination refuses", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Archive")
		unusedStorageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
		selectedStorageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
		workspaceNotifier := apptest.CreateNotifier(t, owner.RootAdmin, workspace.Id, newWebhookNotifierSettings(t))
		member := owner.App.SignUp(t, apptest.NewTestEmail("member"))
		apptest.AddWorkspaceMember(t, owner.RootAdmin, workspace.Id, member.Email,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER)
		owner.selectDestinations(t, selectedStorageID)

		response := deleteWorkspace(t, owner.RootAdmin, workspace.Id)

		requireProblemCode(t, response.StatusCode(), response.Body,
			http.StatusConflict, apiclient.ProblemCodeDatabasusBackupInUse)
		assert.Equal(t, http.StatusOK, getStorageStatus(t, owner.RootAdmin, unusedStorageID))
		assert.Equal(t, http.StatusOK, getStorageStatus(t, owner.RootAdmin, selectedStorageID))
		workspaceResponse, err := owner.RootAdmin.Client.GetWorkspaceWithResponse(t.Context(), workspace.Id)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, workspaceResponse.StatusCode(), string(workspaceResponse.Body))
		notifierResponse, err := owner.RootAdmin.Client.GetNotifierWithResponse(t.Context(), workspaceNotifier.Id)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, notifierResponse.StatusCode(), string(notifierResponse.Body))
		assert.Contains(t, listMemberEmails(t, owner.RootAdmin, workspace.Id), member.Email)
	})
}

func deleteStorage(
	t *testing.T,
	session apptest.Session,
	storageID uuid.UUID,
	shouldAbandonCleanup bool,
) *apiclient.DeleteStorageResponse {
	t.Helper()

	response, err := session.Client.DeleteStorageWithResponse(t.Context(), storageID,
		&apiclient.DeleteStorageParams{ShouldAbandonCleanup: &shouldAbandonCleanup})
	require.NoError(t, err)

	return response
}

func deleteWorkspace(t *testing.T, session apptest.Session, workspaceID uuid.UUID) *apiclient.DeleteWorkspaceResponse {
	t.Helper()

	response, err := session.Client.DeleteWorkspaceWithResponse(t.Context(), workspaceID)
	require.NoError(t, err)

	return response
}

func deleteDatabase(t *testing.T, session apptest.Session, databaseID uuid.UUID) {
	t.Helper()

	response, err := session.Client.DeleteDatabaseWithResponse(t.Context(), databaseID)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
}

func getStorageStatus(t *testing.T, session apptest.Session, storageID uuid.UUID) int {
	t.Helper()

	response, err := session.Client.GetStorageWithResponse(t.Context(), storageID)
	require.NoError(t, err)

	return response.StatusCode()
}

func requestSelection(t *testing.T, owner instanceOwner, storageID uuid.UUID) int {
	t.Helper()

	settings := owner.getSettings(t)
	settings.SelectedStorageIds = []uuid.UUID{storageID}

	response, err := owner.RootAdmin.Client.UpdateInstanceBackupSettingsWithResponse(t.Context(), settings)
	require.NoError(t, err)

	return response.StatusCode()
}

func requestExclusion(t *testing.T, owner instanceOwner, storageID uuid.UUID) int {
	t.Helper()

	settings := owner.getSettings(t)
	settings.ExcludedStorageIds = []uuid.UUID{storageID}

	response, err := owner.RootAdmin.Client.UpdateInstanceBackupSettingsWithResponse(t.Context(), settings)
	require.NoError(t, err)

	return response.StatusCode()
}

func requireOneDetachedCopy(t *testing.T, backup apiclient.InstanceBackup) {
	t.Helper()

	detachedCopyCount := 0
	for _, backupCopy := range backup.Copies {
		if backupCopy.StorageId == nil {
			detachedCopyCount++
			assert.False(t, backupCopy.IsDownloadable)
		}
	}

	require.Equal(t, 1, detachedCopyCount)
}

func newLocalStorageSettings(t *testing.T) apiclient.StorageSettings {
	t.Helper()

	var settings apiclient.StorageSettings
	require.NoError(t, settings.FromLocalStorageSettings(apiclient.LocalStorageSettings{
		Type: apiclient.LocalStorageSettingsTypeLOCAL,
	}))

	return settings
}

// insertRetainedDatabaseBackup writes the record directly, because a completed database backup through
// the contract needs a reachable database.
func insertRetainedDatabaseBackup(t *testing.T, owner instanceOwner, databaseID, storageID uuid.UUID) {
	t.Helper()

	backupID := uuid.New()
	owner.App.InsertLogicalBackupRow(t, apptest.LogicalBackupRow{
		ID:         backupID,
		DatabaseID: databaseID,
		StorageID:  storageID,
		Status:     "COMPLETED",
		FileName:   "backup-" + backupID.String(),
	})
}

// readStorageRecords reads every record that refers to the storage, which the API does not return
// as a whole: the storage, its database backups and configurations, and its queued file deletions.
func readStorageRecords(t *testing.T, owner instanceOwner, storageID uuid.UUID) string {
	t.Helper()

	var records string
	owner.App.QuerySQL(t, &records, `SELECT json_build_array(
		(SELECT row_to_json(storage) FROM storages storage WHERE id = ?),
		(SELECT json_agg(backup_copy ORDER BY id) FROM backups_logical_copies backup_copy WHERE storage_id = ?),
		(SELECT json_agg(config_storage ORDER BY id) FROM backups_config_storages config_storage
			WHERE storage_id = ?),
		(SELECT json_agg(pending ORDER BY id) FROM storages_pending_file_deletions pending WHERE storage_id = ?)
	)::text`, storageID, storageID, storageID, storageID)

	return records
}

func countPendingFileDeletions(t *testing.T, owner instanceOwner, fileName string) int {
	t.Helper()

	var pendingCount int
	owner.App.QuerySQL(t, &pendingCount,
		"SELECT count(*) FROM storages_pending_file_deletions WHERE file_name = ?", fileName)

	return pendingCount
}

// moveStorageToNamespace points the S3 storage at the bucket of another namespace, as an editor
// changing the connection of a storage does, and returns the status of the update.
func moveStorageToNamespace(
	t *testing.T,
	editor apptest.Session,
	storageID uuid.UUID,
	target apptest.StorageNamespace,
) int {
	t.Helper()

	storageResponse, err := editor.Client.GetStorageWithResponse(t.Context(), storageID)
	require.NoError(t, err)
	require.NotNil(t, storageResponse.JSON200, string(storageResponse.Body))

	var settings apiclient.StorageSettings
	require.NoError(t, settings.FromS3StorageSettings(apiclient.S3StorageSettings{
		Type:        apiclient.S3StorageSettingsTypeS3,
		S3Bucket:    target.Bucket,
		S3Region:    new(containers.MinioRegion),
		S3Endpoint:  new(target.Client.EndpointURL().String()),
		S3AccessKey: new(containers.MinioRootUser),
		S3SecretKey: new(containers.MinioRootPassword),
	}))

	updateResponse, err := editor.Client.UpdateStorageWithResponse(t.Context(), storageID,
		apiclient.StorageUpdate{Name: storageResponse.JSON200.Name, Settings: settings})
	require.NoError(t, err)

	return updateResponse.StatusCode()
}

func newWebhookNotifierSettings(t *testing.T) apiclient.NotifierSettings {
	t.Helper()

	var settings apiclient.NotifierSettings
	require.NoError(t, settings.FromWebhookNotifierSettings(apiclient.WebhookNotifierSettings{
		Type:               apiclient.WebhookNotifierSettingsTypeWEBHOOK,
		WebhookUrl:         "https://hooks.example.com",
		WebhookMethod:      apiclient.WebhookNotifierSettingsWebhookMethodPOST,
		BodyTemplate:       nil,
		Headers:            []apiclient.WebhookHeader{},
		AcceptedCategories: []apiclient.NotificationCategory{apiclient.NotificationCategoryALL},
	}))

	return settings
}

func listMemberEmails(t *testing.T, session apptest.Session, workspaceID uuid.UUID) []string {
	t.Helper()

	limit := 100

	response, err := session.Client.ListWorkspaceMembersWithResponse(t.Context(),
		&apiclient.ListWorkspaceMembersParams{WorkspaceId: workspaceID, Limit: &limit, After: nil})
	require.NoError(t, err)
	require.NotNil(t, response.JSON200, string(response.Body))

	memberEmails := make([]string, 0, len(response.JSON200.Items))
	for _, member := range response.JSON200.Items {
		memberEmails = append(memberEmails, member.Email)
	}

	return memberEmails
}
