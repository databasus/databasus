package backuping_test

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

const storageChangedFailMessage = "stopped by the storage change"

func TestStaleStoragePublication(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name          string
		storageChange staleStorageChange
	}{
		{
			name:          "does not publish the backup when the history was reset during its execution",
			storageChange: staleByHistoryReset,
		},
		{
			name:          "does not publish the backup when the storage list was cleared during its execution",
			storageChange: staleByClearedStorageList,
		},
		{
			name:          "does not publish the backup when its storage left a two-storage list during its execution",
			storageChange: staleByRemovedPrimaryStorage,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			finishedRun := finishBackupAfterStorageChange(t, testCase.storageChange, func(*backupTeam, backupRow) {})

			runningBackup := findPhysicalBackup(t, finishedRun.team, finishedRun.backup)
			assert.Equal(t, "IN_PROGRESS", runningBackup.Status)
			finishedRun.assertUnpublished(t)

			cancelPhysicalBackup(t, finishedRun.team, finishedRun.backup)

			canceledBackup := findPhysicalBackup(t, finishedRun.team, finishedRun.backup)
			assert.Equal(t, "CANCELED", canceledBackup.Status)
		})
	}

	t.Run("keeps a removed backup removed when its storage publication went stale", func(t *testing.T) {
		t.Parallel()

		finishedRun := finishBackupAfterStorageChange(t, staleByHistoryReset, func(team *backupTeam, backup backupRow) {
			status, body := team.App.CallPhysicalAPI(t, team.Owner, apptest.PhysicalDeleteRequest(backup.ID))
			require.Equal(t, http.StatusNoContent, status, "%s", body)
		})

		for _, listedBackup := range finishedRun.team.listBackups(t) {
			assert.NotEqual(t, finishedRun.backup.ID, listedBackup.ID)
		}

		finishedRun.assertUnpublished(t)
	})

	t.Run("keeps a cancelled backup's message when its storage publication went stale", func(t *testing.T) {
		t.Parallel()

		finishedRun := finishBackupAfterStorageChange(t, staleByHistoryReset, func(team *backupTeam, backup backupRow) {
			team.App.ExecuteSQL(t, "UPDATE backups_physical SET status='CANCELED', fail_message=? WHERE id=?",
				storageChangedFailMessage, backup.ID)
		})

		canceledBackup := findPhysicalBackup(t, finishedRun.team, finishedRun.backup)
		assert.Equal(t, "CANCELED", canceledBackup.Status)
		require.NotNil(t, canceledBackup.FailMessage)
		assert.Equal(t, storageChangedFailMessage, *canceledBackup.FailMessage)
		finishedRun.assertUnpublished(t)
	})
}

type staleStorageRun struct {
	team      *backupTeam
	backup    backupRow
	fileName  string
	failures  *webhookInbox
	successes *webhookInbox
}

// staleStorageChange is the storage change that lands while the backup holds its last write. A
// history reset raises the history generation. Clearing the list or removing a storage deletes the
// backup's list row and keeps the generation, so only the list-row check of the fence catches it.
type staleStorageChange int

const (
	staleByHistoryReset staleStorageChange = iota
	staleByClearedStorageList
	staleByRemovedPrimaryStorage
)

// finishBackupAfterStorageChange holds a full backup at its last write, applies storageChange by SQL
// and lets the run finish. A real storage change would also stop the run before it publishes, so
// that race needs this state. changeBackupRow sets what the storage change did to the row.
func finishBackupAfterStorageChange(
	t *testing.T,
	storageChange staleStorageChange,
	changeBackupRow func(team *backupTeam, backup backupRow),
) staleStorageRun {
	t.Helper()

	team := newBackupTeam(t, backupTeamSpec{})
	failures, successes := &webhookInbox{}, &webhookInbox{}
	team.attachWebhook(t, failures, apiclient.NotificationCategoryBACKUPFAILED)
	team.attachWebhook(t, successes, apiclient.NotificationCategoryBACKUPSUCCESS)
	team.setNotifications(t, apiclient.NotificationTriggerBACKUPFAILED, apiclient.NotificationTriggerBACKUPSUCCESS)

	var keptStorageID uuid.UUID
	if storageChange == staleByRemovedPrimaryStorage {
		keptStorageID = team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
		team.saveStorageList(t, team.StorageID, keptStorageID)
	}

	stage := apptest.AfterRegistration
	if storageChange == staleByHistoryReset {
		stage = apptest.BeforeRegistration
	}
	manifest := &manifestWriteBarrier{write: team.App.HoldLocalWrites(t, stage, ".manifest")}
	team.trigger(t, "full")
	team.App.RunJobPass(t, "backups_physical_scheduler")
	manifest.Wait(t)

	var runningBackup backupRow
	for _, listedBackup := range team.listBackups(t) {
		if listedBackup.Status == "IN_PROGRESS" {
			runningBackup = listedBackup
		}
	}

	require.NotEmpty(t, runningBackup.ID)

	copiedFileName := getAttemptFileName(t, team, runningBackup.ID)
	require.NotEmpty(t, copiedFileName)

	team.applyStaleStorageChange(t, storageChange, keptStorageID)
	changeBackupRow(team, runningBackup)

	manifest.Release(t)
	team.App.WaitForBackupRuns(t)

	if storageChange == staleByHistoryReset {
		assertRejectedWrite(t, team, manifest.write, copiedFileName+".manifest")
	}

	return staleStorageRun{
		team:      team,
		backup:    runningBackup,
		fileName:  copiedFileName,
		failures:  failures,
		successes: successes,
	}
}

func (team *backupTeam) applyStaleStorageChange(
	t *testing.T,
	storageChange staleStorageChange,
	keptStorageID uuid.UUID,
) {
	t.Helper()

	switch storageChange {
	case staleByHistoryReset:
		team.App.ExecuteSQL(t,
			"UPDATE backups_configs SET history_generation=history_generation+1 WHERE database_id=?",
			team.Database.Id)
	case staleByClearedStorageList:
		team.App.ExecuteSQL(t, "DELETE FROM backups_config_storages WHERE database_id=?", team.Database.Id)
	case staleByRemovedPrimaryStorage:
		team.App.ExecuteSQL(t, "DELETE FROM backups_config_storages WHERE database_id=? AND storage_id=?",
			team.Database.Id, team.StorageID)
		team.App.ExecuteSQL(t, "UPDATE backups_config_storages SET position=0 WHERE database_id=? AND storage_id=?",
			team.Database.Id, keptStorageID)
	}
}

func (run staleStorageRun) assertUnpublished(t *testing.T) {
	t.Helper()

	var lastBackupCount int64
	run.team.App.QuerySQL(t, &lastBackupCount,
		"SELECT count(*) FROM databases WHERE id=? AND last_backup_time IS NOT NULL", run.team.Database.Id)
	assert.Zero(t, lastBackupCount)

	// An unconfirmed write also leaves a pending deletion, so only a raised generation tells that the
	// run asked for the deletion itself.
	var requestedDeletionCount int64
	run.team.App.QuerySQL(t, &requestedDeletionCount,
		"SELECT count(*) FROM storages_pending_file_deletions WHERE file_name=? AND generation>0", run.fileName)
	assert.Equal(t, int64(1), requestedDeletionCount)

	run.team.App.Clock.Advance(3 * time.Second)
	run.team.App.RunJobPass(t, "storage_file_deletion")

	assert.Empty(t, run.team.App.ListLocalStorageFiles(t, run.fileName))

	run.team.App.WaitForNotificationDeliveries(t)
	assert.Empty(t, run.failures.getMessages())
	assert.Empty(t, run.successes.getMessages())
}
