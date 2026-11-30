package backuping_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestPhysicalBackupNotifications(t *testing.T) {
	t.Parallel()

	t.Run("sends no success notification when its trigger is disabled", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		inbox := &webhookInbox{}
		team.attachWebhook(t, inbox, apiclient.NotificationCategoryBACKUPSUCCESS)
		team.setNotifications(t, apiclient.NotificationTriggerCHAINBROKEN)

		backup := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", backup.Status)

		team.App.WaitForNotificationDeliveries(t)
		assert.Empty(t, inbox.getMessages())
	})
	t.Run("notifies every attached webhook when a full succeeds", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		first := &webhookInbox{}
		second := &webhookInbox{}
		team.attachWebhook(t, first, apiclient.NotificationCategoryBACKUPSUCCESS)
		team.attachWebhook(t, second, apiclient.NotificationCategoryBACKUPSUCCESS)
		team.setNotifications(t, apiclient.NotificationTriggerBACKUPSUCCESS)

		backup := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", backup.Status)

		team.App.WaitForNotificationDeliveries(t)
		require.Len(t, first.getMessages(), 1)
		require.Len(t, second.getMessages(), 1)
		assert.Contains(t, first.getMessages()[0], "completed")
	})
	t.Run("sends a failed notification when a full loses its source", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		inbox := &webhookInbox{}
		team.attachWebhook(t, inbox, apiclient.NotificationCategoryBACKUPFAILED)
		team.setNotifications(t, apiclient.NotificationTriggerBACKUPFAILED)
		team.App.ExecuteSQL(
			t,
			"UPDATE databases_postgresql_physical SET host='127.0.0.1',port=1 WHERE database_id=?",
			team.Database.Id,
		)

		backup := team.runBackup(t, "full")
		require.Equal(t, "ERROR", backup.Status)

		team.App.WaitForNotificationDeliveries(t)
		require.Len(t, inbox.getMessages(), 1)
		assert.Contains(t, inbox.getMessages()[0], "failed")
	})
	t.Run("sends a chain broken notification when a full sees another cluster identity", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		inbox := &webhookInbox{}
		team.attachWebhook(t, inbox, apiclient.NotificationCategoryBACKUPFAILED)
		team.setNotifications(t, apiclient.NotificationTriggerCHAINBROKEN)
		team.App.ExecuteSQL(
			t,
			"UPDATE databases_postgresql_physical SET system_identifier='1' WHERE database_id=?",
			team.Database.Id,
		)

		backup := team.runBackup(t, "full")
		require.Equal(t, "CHAIN_BROKEN", backup.Status)

		team.App.WaitForNotificationDeliveries(t)
		require.Len(t, inbox.getMessages(), 1)
		assert.Contains(t, inbox.getMessages()[0], "chain-broken")
	})
	t.Run("sends a failed notification when an incremental loses its source", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)
		inbox := &webhookInbox{}
		team.attachWebhook(t, inbox, apiclient.NotificationCategoryBACKUPFAILED)
		team.setNotifications(t, apiclient.NotificationTriggerBACKUPFAILED)
		team.App.ExecuteSQL(
			t,
			"UPDATE databases_postgresql_physical SET host='127.0.0.1',port=1 WHERE database_id=?",
			team.Database.Id,
		)

		backup := team.runBackup(t, "incremental")
		require.Equal(t, "ERROR", backup.Status)

		team.App.WaitForNotificationDeliveries(t)
		require.Len(t, inbox.getMessages(), 1)
		assert.Contains(t, inbox.getMessages()[0], "INCR failed")
	})
	t.Run("names the storage and its redacted error when the storage refuses the full", func(t *testing.T) {
		t.Parallel()
		const (
			accessKey = "AKIAPHYSICALEXAMPLE1"
			signature = "physicalFullSignature"
			headerKey = "AKIAPHYSICALHEADER"
		)

		team := newBackupTeam(t, backupTeamSpec{})
		bucket := apptest.CreateStorageNamespace(t, team.Owner, team.Database.WorkspaceId)
		team.StorageID = bucket.StorageID
		apptest.SaveBackupConfigWithStorage(t, team.Owner,
			apptest.StorageUse{DatabaseID: team.Database.Id, StorageID: team.StorageID})
		inbox := &webhookInbox{}
		team.attachWebhook(t, inbox, apiclient.NotificationCategoryBACKUPFAILED)
		team.setNotifications(t, apiclient.NotificationTriggerBACKUPFAILED)
		bucket.SetEndpoint(t, team.Owner, apptest.StartRefusingS3(t, "Access denied for "+
			"https://bucket.example.com/full?X-Amz-Credential="+accessKey+"%2F20261128&X-Amz-Signature="+signature+
			" sent with Authorization: AWS4-HMAC-SHA256 Credential="+headerKey+"/20261128/us-east-1/s3/aws4_request, SignedHeaders=host;x-amz-date, Signature=0c4fsignedheader"))
		storage, err := team.Owner.Client.GetStorageWithResponse(t.Context(), bucket.StorageID)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, storage.StatusCode(), "%s", storage.Body)

		backup := team.runBackup(t, "full")
		require.Equal(t, "ERROR", backup.Status)

		team.App.WaitForNotificationDeliveries(t)
		require.Len(t, inbox.getMessages(), 1)
		assert.Contains(t, inbox.getMessages()[0], storage.JSON200.Name)
		assert.Contains(t, inbox.getMessages()[0], "Access denied")
		for _, secret := range []string{accessKey, signature, headerKey} {
			assert.NotContains(t, inbox.getMessages()[0], secret)
		}
	})
}
