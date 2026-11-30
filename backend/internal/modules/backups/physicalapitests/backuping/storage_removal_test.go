package backuping_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestRemovePhysicalBackupStorage(t *testing.T) {
	t.Parallel()

	t.Run("continues the chain from INCR 1 in B when A leaves holding the only copy of INCR 2", func(t *testing.T) {
		t.Parallel()
		team := newBackupTeam(t, backupTeamSpec{})
		firstStorageID := team.StorageID
		secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
		team.saveStorageList(t, firstStorageID, secondStorageID)
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)
		team.storeBackupCopy(t, full.ID, firstStorageID, secondStorageID)
		firstIncremental := team.runBackup(t, "incremental")
		require.Equal(t, "COMPLETED", firstIncremental.Status)
		team.storeBackupCopy(t, firstIncremental.ID, firstStorageID, secondStorageID)
		secondIncremental := team.runBackup(t, "incremental")
		require.Equal(t, "COMPLETED", secondIncremental.Status)

		team.saveStorageList(t, secondStorageID)

		assert.ElementsMatch(t, []uuid.UUID{full.ID, firstIncremental.ID}, getBackupIDs(team.listBackups(t)))
		next := team.runBackup(t, "incremental")
		require.Equal(t, "COMPLETED", next.Status)
		require.NotNil(t, next.RootFullBackupID)
		assert.Equal(t, full.ID, *next.RootFullBackupID)
		assert.Equal(t, firstIncremental.ID, team.getParentBackupID(t, next.ID))
		assert.Equal(t, []backupCopyRow{{StorageID: secondStorageID.String(), Status: "STORED"}},
			team.listBackupCopies(t, next.ID, secondStorageID))
	})

	t.Run("continues the chain in B when the synced primary A leaves", func(t *testing.T) {
		t.Parallel()
		team := newBackupTeam(t, backupTeamSpec{})
		firstStorageID := team.StorageID
		secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
		team.saveStorageList(t, firstStorageID, secondStorageID)
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)
		team.storeBackupCopy(t, full.ID, firstStorageID, secondStorageID)

		team.saveStorageList(t, secondStorageID)

		incremental := team.runBackup(t, "auto")
		assert.Equal(t, "INCREMENTAL", incremental.Type)
		require.Equal(t, "COMPLETED", incremental.Status)
		require.NotNil(t, incremental.RootFullBackupID)
		assert.Equal(t, full.ID, *incremental.RootFullBackupID)
		assert.False(t, team.hasFullBackupRequest(t))
	})

	t.Run("makes the next backup a FULL in B when B replaces A holding the only chain", func(t *testing.T) {
		t.Parallel()
		team := newBackupTeam(t, backupTeamSpec{})
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)
		secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)

		team.saveStorageList(t, secondStorageID)

		assert.Empty(t, team.listBackups(t))
		replacement := team.runBackup(t, "auto")
		assert.Equal(t, "FULL", replacement.Type)
		assert.Equal(t, "COMPLETED", replacement.Status)
		assert.Equal(t, []backupCopyRow{{StorageID: secondStorageID.String(), Status: "STORED"}},
			team.listBackupCopies(t, replacement.ID, secondStorageID))
	})

	t.Run("deletes a running INCR in A whose parent's only copy lies in the removed B", func(t *testing.T) {
		t.Parallel()
		team := newBackupTeam(t, backupTeamSpec{})
		firstStorageID := team.StorageID
		secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
		team.saveStorageList(t, firstStorageID, secondStorageID)
		team.moveFullToStorage(t, firstStorageID, secondStorageID)
		manifest := holdBackupManifest(t, team)
		team.trigger(t, "incremental")
		team.App.RunJobPass(t, "backups_physical_scheduler")
		manifest.Wait(t)

		team.saveStorageList(t, firstStorageID)
		manifest.Release(t)
		team.App.WaitForBackupRuns(t)

		assert.Empty(t, team.listBackups(t))
		assert.True(t, team.hasFullBackupRequest(t))
	})

	t.Run("deletes a running INCR 3 in A with its parent INCR 2 kept only in the removed B and continues from INCR 1",
		func(t *testing.T) {
			t.Parallel()
			team := newBackupTeam(t, backupTeamSpec{})
			failures, successes := &webhookInbox{}, &webhookInbox{}
			team.attachWebhook(t, failures, apiclient.NotificationCategoryBACKUPFAILED)
			team.attachWebhook(t, successes, apiclient.NotificationCategoryBACKUPSUCCESS)
			team.setNotifications(
				t,
				apiclient.NotificationTriggerBACKUPFAILED,
				apiclient.NotificationTriggerBACKUPSUCCESS,
				apiclient.NotificationTriggerCHAINBROKEN,
			)
			firstStorageID := team.StorageID
			secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
			team.saveStorageList(t, firstStorageID, secondStorageID)
			full := team.runBackup(t, "full")
			require.Equal(t, "COMPLETED", full.Status)
			team.storeBackupCopy(t, full.ID, firstStorageID, secondStorageID)
			firstIncremental := team.runBackup(t, "incremental")
			require.Equal(t, "COMPLETED", firstIncremental.Status)
			team.storeBackupCopy(t, firstIncremental.ID, firstStorageID, secondStorageID)
			secondIncremental := team.runBackup(t, "incremental")
			require.Equal(t, "COMPLETED", secondIncremental.Status)
			team.storeBackupCopy(t, secondIncremental.ID, firstStorageID, secondStorageID)
			team.App.ExecuteSQL(t, "DELETE FROM backups_physical_copies WHERE backup_id=? AND storage_id=?",
				secondIncremental.ID, firstStorageID)
			manifest := holdBackupManifest(t, team)
			team.trigger(t, "incremental")
			team.App.RunJobPass(t, "backups_physical_scheduler")
			manifest.Wait(t)
			thirdIncremental := team.findRunningBackup(t)
			require.Equal(t, secondIncremental.ID, team.getParentBackupID(t, thirdIncremental.ID))
			thirdArchiveFileName := team.getCopyFileName(t, thirdIncremental.ID, firstStorageID)
			require.NotEmpty(t, thirdArchiveFileName)
			team.App.WaitForNotificationDeliveries(t)
			failureCount, successCount := len(failures.getMessages()), len(successes.getMessages())

			team.saveStorageList(t, firstStorageID)
			manifest.Release(t)
			team.App.WaitForBackupRuns(t)

			assert.ElementsMatch(t, []uuid.UUID{full.ID, firstIncremental.ID}, getBackupIDs(team.listBackups(t)))
			var removedRowCount int64
			team.App.QuerySQL(t, &removedRowCount, "SELECT count(*) FROM backups_physical WHERE id IN ?",
				[]uuid.UUID{secondIncremental.ID, thirdIncremental.ID})
			assert.Zero(t, removedRowCount)
			var requestedDeletionFileNames []string
			team.App.QuerySQL(t, &requestedDeletionFileNames, `SELECT file_name FROM storages_pending_file_deletions
				WHERE storage_id=? AND file_name=? AND generation>0`, firstStorageID, thirdArchiveFileName)
			assert.Equal(t, []string{thirdArchiveFileName}, requestedDeletionFileNames)
			team.App.WaitForNotificationDeliveries(t)
			assert.Len(t, failures.getMessages(), failureCount)
			assert.Len(t, successes.getMessages(), successCount)

			next := team.runBackup(t, "incremental")
			require.Equal(t, "COMPLETED", next.Status)
			require.NotNil(t, next.RootFullBackupID)
			assert.Equal(t, full.ID, *next.RootFullBackupID)
			assert.Equal(t, firstIncremental.ID, team.getParentBackupID(t, next.ID))
		})

	t.Run("cancels a running FULL and makes the next backup a FULL in A when B leaves with the only chain",
		func(t *testing.T) {
			t.Parallel()
			team := newBackupTeam(t, backupTeamSpec{})
			firstStorageID := team.StorageID
			secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
			team.saveStorageList(t, firstStorageID, secondStorageID)
			full := team.moveFullToStorage(t, firstStorageID, secondStorageID)
			manifest := holdBackupManifest(t, team)
			team.trigger(t, "full")
			team.App.RunJobPass(t, "backups_physical_scheduler")
			manifest.Wait(t)

			team.saveStorageList(t, firstStorageID)
			manifest.Release(t)
			team.App.WaitForBackupRuns(t)

			listedBackups := team.listBackups(t)
			require.Len(t, listedBackups, 1)
			assert.NotEqual(t, full.ID, listedBackups[0].ID)
			assert.Equal(t, "CANCELED", listedBackups[0].Status)
			replacement := team.runAutomaticBackup(t)
			assert.Equal(t, "FULL", replacement.Type)
			assert.Equal(t, "COMPLETED", replacement.Status)
			assert.Equal(t, []backupCopyRow{{StorageID: firstStorageID.String(), Status: "STORED"}},
				team.listBackupCopies(t, replacement.ID, firstStorageID))
		})

	t.Run("makes the first backup after enabling a FULL when B leaves with the only chain while backups are "+
		"disabled", func(t *testing.T) {
		t.Parallel()
		team := newBackupTeam(t, backupTeamSpec{})
		firstStorageID := team.StorageID
		secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
		team.saveStorageList(t, firstStorageID, secondStorageID)
		team.moveFullToStorage(t, firstStorageID, secondStorageID)
		setBackupsEnabled(t, team, false)

		disabledSave := team.saveStorage(t, storageConfigSave{StorageID: &firstStorageID, IsEnabled: false})
		require.Equal(t, http.StatusOK, disabledSave.StatusCode(), "%s", disabledSave.Body)

		assert.Empty(t, team.listBackups(t))
		assert.False(t, team.hasFullBackupRequest(t))
		team.assertNoScheduledBackup(t)
		setBackupsEnabled(t, team, true)
		replacement := team.runAutomaticBackup(t)
		assert.Equal(t, "FULL", replacement.Type)
		assert.Equal(t, "COMPLETED", replacement.Status)
	})
}

// moveFullToStorage runs a full backup and leaves its only stored copy in targetStorageID.
func (team *backupTeam) moveFullToStorage(t *testing.T, sourceStorageID, targetStorageID uuid.UUID) backupRow {
	t.Helper()

	full := team.runBackup(t, "full")
	require.Equal(t, "COMPLETED", full.Status)
	team.storeBackupCopy(t, full.ID, sourceStorageID, targetStorageID)
	team.App.ExecuteSQL(t, "DELETE FROM backups_physical_copies WHERE backup_id=? AND storage_id=?",
		full.ID, sourceStorageID)

	return full
}

func (team *backupTeam) findRunningBackup(t *testing.T) backupRow {
	t.Helper()

	for _, listedBackup := range team.listBackups(t) {
		if listedBackup.Status == "IN_PROGRESS" {
			return listedBackup
		}
	}

	require.FailNow(t, "no backup is running")

	return backupRow{}
}

func (team *backupTeam) getCopyFileName(t *testing.T, backupID, storageID uuid.UUID) string {
	t.Helper()

	var fileNames []string
	team.App.QuerySQL(t, &fileNames, "SELECT file_name FROM backups_physical_copies WHERE backup_id=? AND storage_id=?",
		backupID, storageID)
	require.Len(t, fileNames, 1)

	return fileNames[0]
}

func (team *backupTeam) getParentBackupID(t *testing.T, backupID uuid.UUID) uuid.UUID {
	t.Helper()

	var parentIDs []uuid.UUID
	team.App.QuerySQL(t, &parentIDs, "SELECT parent_backup_id FROM backups_physical WHERE id=?", backupID)
	require.Len(t, parentIDs, 1)

	return parentIDs[0]
}

func getBackupIDs(backups []backupRow) []uuid.UUID {
	backupIDs := make([]uuid.UUID, 0, len(backups))
	for _, backup := range backups {
		backupIDs = append(backupIDs, backup.ID)
	}

	return backupIDs
}
