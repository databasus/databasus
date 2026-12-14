package backups_test

import (
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

const (
	leakedAccessKey = "AKIAINCIDENTLEAK7Q"
	leakedSignature = "incidentSignature0c4f"
	leakedHeaderKey = "AKIAINCIDENTHEADER93"
)

// leakingProviderMessage is a provider error that carries an access key and a signature in a signed
// URL, and the access key of an AWS Signature Version 4 Authorization header.
const leakingProviderMessage = "Access denied for https://bucket.example.com/backup?X-Amz-Credential=" +
	leakedAccessKey + "%2F20261128%2Fus-east-1&X-Amz-Signature=" + leakedSignature +
	" sent with Authorization: AWS4-HMAC-SHA256 Credential=" + leakedHeaderKey + "/20261128/us-east-1/s3/aws4_request, SignedHeaders=host;x-amz-date, Signature=0c4fsignedheader"

//nolint:tparallel // The subtests share one source server and move the clock of their application.
func TestStorageWriteIncidents(t *testing.T) {
	t.Parallel()
	server := startRestoreServer(t, "postgres:17")

	for _, scenario := range []string{"current", "superseded", "unreadable", "failed incident insert"} {
		t.Run("handles a local refusal with "+scenario, func(t *testing.T) {
			tm := newTeam(t, apptest.WithStorageWriteBarriers())
			primary, target := tm.createLocalStorage(t), tm.createLocalStorage(t)
			databaseID := createSubPathSourceDatabase(t, tm, server, primary)
			saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE, apptest.ToStorageInputs(primary, target))
			backup := completeRestorableBackup(t, tm.owner, databaseID)
			barrier := tm.app.HoldLocalWrites(t, apptest.BeforeCreation, "")
			tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
			name := barrier.Wait(t)
			require.NoError(t, os.WriteFile(tm.app.GetLocalStorageFilePath(name), []byte("existing"), 0o600))
			switch scenario {
			case "superseded":
				tm.app.ExecuteSQL(t, "DELETE FROM backups_config_storages WHERE storage_id=?", target)
			case "failed incident insert":
				tm.app.ExecuteSQL(t, "ALTER TABLE backups_storage_write_incidents RENAME TO inaccessible_incidents")
			case "unreadable":
				tm.app.ExecuteSQL(t, "ALTER TABLE backups_config_storages RENAME TO inaccessible_selections")
			}
			barrier.Release()
			tm.app.WaitForBackupRuns(t)
			if scenario == "failed incident insert" {
				tm.app.ExecuteSQL(t, "ALTER TABLE inaccessible_incidents RENAME TO backups_storage_write_incidents")
			}
			if scenario == "unreadable" {
				tm.app.ExecuteSQL(t, "ALTER TABLE inaccessible_selections RENAME TO backups_config_storages")
			}
			var state struct {
				Status    string
				HasFailed bool
			}
			tm.app.QuerySQL(t, &state, `SELECT status,last_failed_at IS NOT NULL AS has_failed
 FROM backups_logical_copies WHERE backup_id=? AND storage_id=?`, backup.Id, target)
			assert.Equal(t, "PENDING", state.Status)
			assert.Equal(t, scenario != "superseded", state.HasFailed)
			incidents := countRows(t, tm, "SELECT count(*) FROM backups_storage_write_incidents")
			if scenario == "current" {
				assert.Equal(t, 1, incidents)
			} else {
				assert.Zero(t, incidents)
			}
			assert.True(t, tm.app.IsLocalStorageFilePresent(t, name))
			if scenario == "failed incident insert" {
				tm.app.Clock.Advance(2 * time.Hour)
				deliverCopyUntil(t, tm, backup.Id, target, apiclient.LogicalBackupCopyStatusSTORED)
				assert.NotEqual(t, name, getStoredCopyFileName(t, tm, backup.Id, target))
				original, err := os.ReadFile(tm.app.GetLocalStorageFilePath(name))
				require.NoError(t, err)
				assert.Equal(t, "existing", string(original))
			}
		})
	}
	t.Run("sends one notification naming the database, workspace, B and the first failure when copies into B fail "+
		"for 15 minutes", func(t *testing.T) {
		tm := newTeam(t)
		database, bucketB := newIncidentDatabase(t, tm, server)
		failedBackup, firstFailedAt := database.failCopyIntoB(t, tm, bucketB)
		retryCopyAfter(t, tm, failedBackup.Id, database.storageBID, 5*time.Minute)
		retryCopyAfter(t, tm, failedBackup.Id, database.storageBID, 5*time.Minute)

		tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold - time.Minute))
		checkIncidents(t, tm)
		require.Empty(t, database.failures.getNotifications())

		tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold))
		checkIncidents(t, tm)
		tm.app.Clock.Advance(time.Minute)
		checkIncidents(t, tm)

		notifications := database.failures.getNotifications()
		require.Len(t, notifications, 1)
		assert.Contains(t, notifications[0].getText(), database.databaseName)
		assert.Contains(t, notifications[0].getText(), tm.workspace.Name)
		assert.Contains(t, notifications[0].getText(), getStorageName(t, tm, database.storageBID))
		assert.Contains(t, notifications[0].getText(), formatFirstFailure(firstFailedAt))
		assert.Contains(t, notifications[0].getText(), "backup copies")
	})

	t.Run("sends no notification when B fails for 10 minutes and then stores the copy", func(t *testing.T) {
		tm := newTeam(t)
		database, bucketB := newIncidentDatabase(t, tm, server)
		failedBackup, firstFailedAt := database.failCopyIntoB(t, tm, bucketB)
		retryCopyAfter(t, tm, failedBackup.Id, database.storageBID, 5*time.Minute)

		tm.app.Clock.Set(firstFailedAt.Add(10 * time.Minute))
		bucketB.MakeAvailable(t, tm.owner)
		deliverCopyUntil(t, tm, failedBackup.Id, database.storageBID, apiclient.LogicalBackupCopyStatusSTORED)
		tm.app.Clock.Set(firstFailedAt.Add(incidentRepeatInterval))
		checkIncidents(t, tm)

		assert.Empty(t, database.failures.getNotifications())
		assert.Empty(t, database.recoveries.getNotifications())
		assert.Zero(t, database.countIncidents(t, tm))
	})

	t.Run("opens the incident 15 minutes after a single failure without further attempts", func(t *testing.T) {
		tm := newTeam(t)
		database, bucketB := newIncidentDatabase(t, tm, server)
		_, firstFailedAt := database.failCopyIntoB(t, tm, bucketB)

		tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold))
		checkIncidents(t, tm)

		assert.Len(t, database.failures.getNotifications(), 1)
	})

	t.Run("opens no incident for B when the backup is only in the unavailable A and its copies cannot read A",
		func(t *testing.T) {
			tm := newTeam(t)
			bucketA := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)
			database := newIncidentDatabaseWith(t, tm, server, incidentStorages{
				storageAID: bucketA.StorageID,
				storageBID: tm.createLocalStorage(t),
			})
			backupOnlyInA := completeRestorableBackup(t, tm.owner, database.databaseID)
			bucketA.MakeUnavailable(t, tm.owner)
			deliverCopyUntil(t, tm, backupOnlyInA.Id, database.storageBID, apiclient.LogicalBackupCopyStatusFAILING)
			runNextCopyAttempt(t, tm, backupOnlyInA.Id, database.storageBID)

			tm.app.Clock.Advance(incidentThreshold)
			checkIncidents(t, tm)

			assert.Empty(t, database.failures.getNotifications())
			assert.Zero(t, database.countIncidents(t, tm))
			assert.Equal(t, apiclient.LogicalBackupCopyStatusFAILING,
				getCopyStatuses(t, tm.owner, backupOnlyInA.Id)[database.storageBID])
		})

	t.Run("starts no incident for B when retention deletes the backup during its copy attempt", func(t *testing.T) {
		tm := newTeam(t)
		database, bucketB := newIncidentDatabase(t, tm, server)
		saveRetainedStorageList(t, tm, database.databaseID, keepingOneDayRetention(),
			apptest.ToStorageInputs(database.storageAID, database.storageBID))
		completeRestorableBackup(t, tm.owner, database.databaseID)
		heldUpload := bucketB.HoldNextUpload(t, tm.owner, "")
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
		<-heldUpload.Started
		tm.app.Clock.Advance(25 * time.Hour)

		tm.app.RunJobPass(t, logicalBackupRetentionJobName)
		waitUntilUploadCanceled(t, heldUpload)
		<-heldUpload.Finished
		tm.app.WaitForBackupRuns(t)
		tm.app.Clock.Advance(incidentThreshold)
		checkIncidents(t, tm)

		assert.Empty(t, listLogicalBackupIDs(t, tm.owner, database.databaseID))
		assert.Zero(t, database.countIncidents(t, tm))
		assert.Empty(t, database.failures.getNotifications())
	})

	t.Run("opens no incident for B when B refuses an attempt that a newer attempt superseded", func(t *testing.T) {
		tm := newTeam(t)
		database, bucketB := newIncidentDatabase(t, tm, server)
		copiedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		heldUpload := bucketB.HoldNextUpload(t, tm.owner, "")
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
		<-heldUpload.Started

		tm.app.ExecuteSQL(t, `UPDATE backups_logical_copies SET attempt_count = attempt_count + 1
			WHERE backup_id = ? AND storage_id = ? AND status = 'COPYING'`, copiedBackup.Id, database.storageBID)
		heldUpload.Refuse()
		<-heldUpload.Finished
		tm.app.WaitForBackupRuns(t)
		tm.app.Clock.Advance(incidentThreshold)
		checkIncidents(t, tm)

		assert.Zero(t, database.countIncidents(t, tm))
		assert.Empty(t, database.failures.getNotifications())
		assert.Zero(t, countRows(t, tm, `SELECT count(*) FROM backups_logical_copies
			WHERE backup_id = ? AND storage_id = ? AND last_failed_at IS NOT NULL`, copiedBackup.Id, database.storageBID))
	})

	t.Run("sends three notifications when B fails for 49 hours", func(t *testing.T) {
		tm := newTeam(t)
		database, bucketB := newIncidentDatabase(t, tm, server)
		_, firstFailedAt := database.failCopyIntoB(t, tm, bucketB)

		for _, check := range []struct {
			elapsed       time.Duration
			expectedCount int
		}{
			{elapsed: incidentThreshold, expectedCount: 1},
			{elapsed: incidentThreshold + incidentRepeatInterval - time.Minute, expectedCount: 1},
			{elapsed: incidentThreshold + incidentRepeatInterval, expectedCount: 2},
			{elapsed: incidentThreshold + 2*incidentRepeatInterval, expectedCount: 3},
			{elapsed: 49 * time.Hour, expectedCount: 3},
		} {
			tm.app.Clock.Set(firstFailedAt.Add(check.elapsed))
			checkIncidents(t, tm)

			assert.Len(t, database.failures.getNotifications(), check.expectedCount, "after %s", check.elapsed)
		}
	})

	t.Run("sends one recovery notification and opens a new incident with its own first failure after B fails again",
		func(t *testing.T) {
			tm := newTeam(t)
			database, bucketB := newIncidentDatabase(t, tm, server)
			failedBackup, firstFailedAt := database.failCopyIntoB(t, tm, bucketB)
			tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold))
			checkIncidents(t, tm)

			bucketB.MakeAvailable(t, tm.owner)
			deliverCopyAfterBackoffUntil(t, tm, failedBackup.Id, database.storageBID,
				apiclient.LogicalBackupCopyStatusSTORED)
			tm.app.WaitForBackupRuns(t)
			tm.app.WaitForNotificationDeliveries(t)

			recoveries := database.recoveries.getNotifications()
			require.Len(t, recoveries, 1)
			assert.Contains(t, recoveries[0].getText(), getStorageName(t, tm, database.storageBID))
			assert.Contains(t, recoveries[0].getText(), database.databaseName)
			assert.Contains(t, recoveries[0].getText(), formatFirstFailure(firstFailedAt))
			assert.Zero(t, database.countIncidents(t, tm))

			_, secondFirstFailedAt := database.failCopyIntoB(t, tm, bucketB)
			tm.app.Clock.Set(secondFirstFailedAt.Add(incidentThreshold))
			checkIncidents(t, tm)

			require.NotEqual(t, formatFirstFailure(firstFailedAt), formatFirstFailure(secondFirstFailedAt))
			failures := database.failures.getNotifications()
			require.Len(t, failures, 2)
			assert.Contains(t, failures[1].getText(), formatFirstFailure(secondFirstFailedAt))
		})

	t.Run("sends no notification while the trigger is off and closes the incident without a recovery notification",
		func(t *testing.T) {
			tm := newTeam(t)
			database, bucketB := newIncidentDatabase(t, tm, server)
			database.saveList(t, tm, false, database.storageAID, database.storageBID)
			failedBackup, firstFailedAt := database.failCopyIntoB(t, tm, bucketB)

			tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold))
			checkIncidents(t, tm)

			assert.Empty(t, database.failures.getNotifications())
			syncOfB := getStorageSync(t, tm, database)
			require.NotNil(t, syncOfB)
			assert.Equal(t, int64(1), syncOfB.FailingBackupCount)

			bucketB.MakeAvailable(t, tm.owner)
			deliverCopyAfterBackoffUntil(t, tm, failedBackup.Id, database.storageBID,
				apiclient.LogicalBackupCopyStatusSTORED)
			tm.app.WaitForBackupRuns(t)
			tm.app.WaitForNotificationDeliveries(t)

			assert.Zero(t, database.countIncidents(t, tm))
			assert.Empty(t, database.recoveries.getNotifications())
		})

	t.Run("sends the notification at the next check after the trigger is turned on 30 minutes into the failure",
		func(t *testing.T) {
			tm := newTeam(t)
			database, bucketB := newIncidentDatabase(t, tm, server)
			database.saveList(t, tm, false, database.storageAID, database.storageBID)
			_, firstFailedAt := database.failCopyIntoB(t, tm, bucketB)
			tm.app.Clock.Set(firstFailedAt.Add(30 * time.Minute))
			checkIncidents(t, tm)
			require.Empty(t, database.failures.getNotifications())

			database.saveList(t, tm, true, database.storageAID, database.storageBID)
			checkIncidents(t, tm)

			notifications := database.failures.getNotifications()
			require.Len(t, notifications, 1)
			assert.Contains(t, notifications[0].getText(), formatFirstFailure(firstFailedAt))
		})

	t.Run("opens the incident 15 minutes after the first failure before a restart 10 minutes into it",
		func(t *testing.T) {
			tm := newTeam(t)
			database, bucketB := newIncidentDatabase(t, tm, server)
			failedBackup, firstFailedAt := database.failCopyIntoB(t, tm, bucketB)
			tm.app.Clock.Set(firstFailedAt.Add(10 * time.Minute))

			tm.app.RestartModules(t)
			retryCopyAfter(t, tm, failedBackup.Id, database.storageBID, time.Minute)
			tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold - time.Minute))
			checkIncidents(t, tm)
			require.Empty(t, database.failures.getNotifications())
			tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold))
			checkIncidents(t, tm)

			notifications := database.failures.getNotifications()
			require.Len(t, notifications, 1)
			assert.Contains(t, notifications[0].getText(), formatFirstFailure(firstFailedAt))
		})

	t.Run("repeats no notification earlier than a day after the first after a restart during the incident",
		func(t *testing.T) {
			tm := newTeam(t)
			database, bucketB := newIncidentDatabase(t, tm, server)
			_, firstFailedAt := database.failCopyIntoB(t, tm, bucketB)
			tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold))
			checkIncidents(t, tm)
			require.Len(t, database.failures.getNotifications(), 1)

			tm.app.RestartModules(t)
			checkIncidents(t, tm)
			tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold + incidentRepeatInterval - time.Minute))
			checkIncidents(t, tm)
			require.Len(t, database.failures.getNotifications(), 1)
			tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold + incidentRepeatInterval))
			checkIncidents(t, tm)

			assert.Len(t, database.failures.getNotifications(), 2)
		})

	t.Run("keeps the incident with its first failure and sends nothing new when A, B is saved as B, A",
		func(t *testing.T) {
			tm := newTeam(t)
			database, bucketB := newIncidentDatabase(t, tm, server)
			_, firstFailedAt := database.failCopyIntoB(t, tm, bucketB)
			tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold))
			checkIncidents(t, tm)

			database.saveList(t, tm, true, database.storageBID, database.storageAID)
			tm.app.Clock.Advance(time.Hour)
			checkIncidents(t, tm)

			keptFirstFailedAt, isOpen := database.getFirstFailedAt(t, tm, database.storageBID)
			require.True(t, isOpen)
			assert.Equal(t, formatFirstFailure(firstFailedAt), formatFirstFailure(keptFirstFailedAt))
			assert.Len(t, database.failures.getNotifications(), 1)
			assert.Empty(t, database.recoveries.getNotifications())
		})

	t.Run("closes the incident without notifications when B leaves the list and then deletes B with 204",
		func(t *testing.T) {
			tm := newTeam(t)
			database, bucketB := newIncidentDatabase(t, tm, server)
			_, firstFailedAt := database.failCopyIntoB(t, tm, bucketB)
			tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold))
			checkIncidents(t, tm)

			database.saveList(t, tm, true, database.storageAID)
			tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold + 2*incidentRepeatInterval))
			checkIncidents(t, tm)

			assert.Zero(t, database.countIncidents(t, tm))
			assert.Len(t, database.failures.getNotifications(), 1)
			assert.Empty(t, database.recoveries.getNotifications())
			bucketB.MakeAvailable(t, tm.owner)
			waitUntilPendingDeletionsProcessed(t, tm, database.storageBID)
			deleted, err := tm.owner.Client.DeleteStorageWithResponse(t.Context(), database.storageBID, nil)
			require.NoError(t, err)
			assert.Equal(t, http.StatusNoContent, deleted.StatusCode(), string(deleted.Body))
		})

	t.Run("deletes the database and sends nothing when it is deleted during the incident", func(t *testing.T) {
		tm := newTeam(t)
		database, bucketB := newIncidentDatabase(t, tm, server)
		_, firstFailedAt := database.failCopyIntoB(t, tm, bucketB)
		tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold))
		checkIncidents(t, tm)

		deleted, err := tm.owner.Client.DeleteDatabaseWithResponse(t.Context(), database.databaseID)
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, deleted.StatusCode(), string(deleted.Body))
		tm.app.Clock.Set(firstFailedAt.Add(incidentThreshold + 2*incidentRepeatInterval))
		checkIncidents(t, tm)

		assert.Zero(t, database.countIncidents(t, tm))
		assert.Len(t, database.failures.getNotifications(), 1)
		assert.Empty(t, database.recoveries.getNotifications())
	})

	t.Run("names B without the key and the URL when B refuses copies with a key in a signed URL", func(t *testing.T) {
		tm := newTeam(t)
		database, bucketB := newIncidentDatabase(t, tm, server)
		failedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		bucketB.MakeUnavailableWithMessage(t, tm.owner, leakingProviderMessage)
		deliverCopyUntil(t, tm, failedBackup.Id, database.storageBID, apiclient.LogicalBackupCopyStatusFAILING)

		tm.app.Clock.Advance(incidentThreshold)
		checkIncidents(t, tm)

		notifications := database.failures.getNotifications()
		require.Len(t, notifications, 1)
		assert.Contains(t, notifications[0].getText(), getStorageName(t, tm, database.storageBID))
		assert.Contains(t, notifications[0].getText(), "backup copies")
		for _, secret := range []string{leakedAccessKey, leakedSignature, leakedHeaderKey, "bucket.example.com"} {
			assert.NotContains(t, notifications[0].getText(), secret)
		}
	})

	t.Run("names A without its secrets in every failed-backup notification and opens no incident when A refuses "+
		"the dumps", func(t *testing.T) {
		tm := newTeam(t)
		bucketA := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)
		database := newIncidentDatabaseWith(t, tm, server, incidentStorages{
			storageAID: bucketA.StorageID,
			storageBID: tm.createLocalStorage(t),
		})
		bucketA.MakeUnavailableWithMessage(t, tm.owner, leakingProviderMessage)
		storageAName := getStorageName(t, tm, database.storageAID)

		for failedDumpCount := 1; failedDumpCount <= 3; failedDumpCount++ {
			failBackupStart(t, tm, database.databaseID)
			tm.app.WaitForBackupRuns(t)
			tm.app.WaitForNotificationDeliveries(t)

			require.Len(t, database.failures.getNotifications(), failedDumpCount)
		}
		tm.app.Clock.Advance(incidentThreshold)
		checkIncidents(t, tm)

		notifications := database.failures.getNotifications()
		require.Len(t, notifications, 3)
		for _, notification := range notifications {
			assert.Contains(t, notification.getText(), fmt.Sprintf("Storage \"%s\"", storageAName))
			assert.Contains(t, notification.getText(), "Access denied")
			for _, secret := range []string{leakedAccessKey, leakedSignature, leakedHeaderKey} {
				assert.NotContains(t, notification.getText(), secret)
			}
		}
		assert.Zero(t, database.countIncidents(t, tm))
	})
}

func getStorageSync(t *testing.T, tm team, database incidentDatabase) *apiclient.BackupStorageSync {
	t.Helper()

	response := getBackupConfig(t, tm.owner, database.databaseID)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	for _, listedStorage := range response.JSON200.Storages {
		if listedStorage.StorageId == database.storageBID {
			return listedStorage.Sync
		}
	}

	return nil
}
