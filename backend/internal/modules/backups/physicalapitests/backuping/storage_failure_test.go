package backuping_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func (team *backupTeam) useDenyingStorage(t *testing.T) {
	t.Helper()

	var settings apiclient.StorageSettings
	require.NoError(
		t,
		settings.FromS3StorageSettings(
			apiclient.S3StorageSettings{
				Type:        apiclient.S3StorageSettingsTypeS3,
				S3Bucket:    "backups",
				S3Region:    new("us-east-1"),
				S3Endpoint:  new(apptest.StartDenyingS3(t)),
				S3AccessKey: new("test-access"),
				S3SecretKey: new("test-secret"),
			},
		),
	)

	response, err := team.Owner.Client.CreateStorageWithResponse(
		t.Context(),
		apiclient.StorageCreate{Name: "Denying S3", WorkspaceId: team.Database.WorkspaceId, Settings: settings},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, response.StatusCode(), "%s", response.Body)

	team.StorageID = response.JSON201.Id
	apptest.SaveBackupConfigWithStorage(
		t,
		team.Owner,
		apptest.StorageUse{DatabaseID: team.Database.Id, StorageID: team.StorageID},
	)
}

func TestPhysicalBackupStorageFailure(t *testing.T) {
	t.Parallel()

	t.Run("reports storage upload failure when the S3 storage denies the upload", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		team.useDenyingStorage(t)

		backup := team.runBackup(t, "full")
		require.Equal(t, "ERROR", backup.Status)

		team.assertTerminalDetails(t, backup, "STORAGE_UPLOAD_FAILED")
		team.assertNoRunningBackup(t)
		assert.NotNil(t, backup.FailMessage)
	})

	t.Run(
		"fails an INCR with a storage read failure naming A when A breaks off its parent manifest",
		func(t *testing.T) {
			t.Parallel()

			team := newBackupTeam(t, backupTeamSpec{})
			bucket := apptest.CreateStorageNamespace(t, team.Owner, team.Database.WorkspaceId)
			team.StorageID = bucket.StorageID
			apptest.SaveBackupConfigWithStorage(t, team.Owner,
				apptest.StorageUse{DatabaseID: team.Database.Id, StorageID: team.StorageID})

			inbox := &webhookInbox{}
			team.attachWebhook(t, inbox, apiclient.NotificationCategoryBACKUPFAILED)
			team.setNotifications(
				t,
				apiclient.NotificationTriggerBACKUPFAILED,
				apiclient.NotificationTriggerCHAINBROKEN,
			)

			storage, err := team.Owner.Client.GetStorageWithResponse(t.Context(), bucket.StorageID)
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, storage.StatusCode(), "%s", storage.Body)

			full := team.runBackup(t, "full")
			require.Equal(t, "COMPLETED", full.Status)

			truncating := bucket.RouteThroughTruncatingS3(t, team.Owner)
			truncating.TruncateNextRead(64)

			incremental := team.runBackup(t, "incremental")

			require.True(t, truncating.HasCut())
			require.Equal(t, "ERROR", incremental.Status)
			team.assertTerminalDetails(t, incremental, "STORAGE_READ_FAILED")

			team.App.WaitForNotificationDeliveries(t)
			require.Len(t, inbox.getMessages(), 1)
			assert.Contains(t, inbox.getMessages()[0], "INCR failed")
			assert.Contains(t, inbox.getMessages()[0], storage.JSON200.Name)
		},
	)
}
