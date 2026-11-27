package instancebackups_test

import (
	"bytes"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestBackUpToEveryStorage(t *testing.T) {
	t.Parallel()

	t.Run("backs up to a storage a member creates as the first one within one production pass", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Team")
		member := owner.addWorkspaceMember(t, workspace.Id)

		storageID := owner.App.CreateLocalStorage(t, member, workspace.Id)
		statusBeforePass := getStatus(t, owner.RootAdmin)
		owner.App.RunJobPass(t, productionJob)
		owner.App.RunJobPass(t, deliveryJob)
		backup := owner.getLatestBackup(t)

		assert.Equal(t, apiclient.InstanceBackupHealthINITIALIZING, statusBeforePass.Health)
		require.Len(t, statusBeforePass.Destinations, 1)
		assert.Equal(t, storageID, statusBeforePass.Destinations[0].StorageId)
		assert.Equal(t, apiclient.InstanceBackupHealthINITIALIZING, statusBeforePass.Destinations[0].Health)
		assert.Equal(t, apiclient.InstanceBackupTriggerDESTINATIONADDED, backup.Trigger)
		assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED, getCopy(t, backup, storageID).Status)
	})

	t.Run("waits for the next scheduled run before a later storage is overdue", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		owner.setClockAt(t, 3, 0)
		firstStorageID := owner.createLocalStorage(t, "First")
		owner.saveSchedule(t, apiclient.Schedule{
			Type: apiclient.ScheduleTypeDAILY, TimeOfDay: new("04:00"),
			CronExpression: nil, DayOfMonth: nil, Weekday: nil,
		})
		owner.backUp(t)
		owner.setClockAt(t, 3, 20)
		laterStorageID := owner.createLocalStorage(t, "Later")
		owner.App.RunJobPass(t, productionJob)

		owner.setClockAt(t, 4, 10)
		owner.App.RunJobPass(t, incidentJob)
		statusBeforeDeadline := getStatus(t, owner.RootAdmin)
		scheduledBackup := owner.backUp(t)

		laterDestination := findDestination(t, statusBeforeDeadline, laterStorageID)
		assert.Equal(t, apiclient.InstanceBackupHealthINITIALIZING, laterDestination.Health)
		require.NotNil(t, laterDestination.OverdueAt)
		assert.Equal(t, owner.getClockAt(4, 15), laterDestination.OverdueAt.UTC())
		assert.Nil(t, statusBeforeDeadline.Incident)
		assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED, getCopy(t, scheduledBackup, laterStorageID).Status)
		assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED, getCopy(t, scheduledBackup, firstStorageID).Status)
	})

	t.Run("starts protection after an upgrade switched an unconfigured installation to every storage",
		func(t *testing.T) {
			t.Parallel()
			owner := newInstanceOwner(t)
			storageID := owner.createLocalStorage(t, "Existing")
			secondStorageID := owner.createLocalStorage(t, "Second existing")
			owner.App.ExecuteSQL(t, "UPDATE instancebackups_configs SET should_back_up_every_storage = TRUE")

			statusAfterUpgrade := getStatus(t, owner.RootAdmin)
			owner.App.RunJobPass(t, productionJob)
			owner.App.RunJobPass(t, deliveryJob)

			assert.Equal(t, apiclient.InstanceBackupHealthINITIALIZING, statusAfterUpgrade.Health)
			assert.ElementsMatch(t, []uuid.UUID{storageID, secondStorageID}, getDestinationIDs(statusAfterUpgrade))
			for _, destination := range statusAfterUpgrade.Destinations {
				assert.Equal(t, apiclient.InstanceBackupHealthINITIALIZING, destination.Health)
			}
			assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED,
				getCopy(t, owner.getLatestBackup(t), storageID).Status)
			assert.Equal(t, apiclient.InstanceBackupHealthHEALTHY, getStatus(t, owner.RootAdmin).Health)
		})

	t.Run("resumes protection after an upgrade switched a stopped installation to every storage",
		func(t *testing.T) {
			t.Parallel()
			owner := newInstanceOwner(t)
			storageID := owner.stopProtection(t, "Archive")
			owner.App.ExecuteSQL(t, "UPDATE instancebackups_configs SET should_back_up_every_storage = TRUE")

			owner.App.RunJobPass(t, productionJob)
			statusAfterPass := getStatus(t, owner.RootAdmin)
			owner.App.RunJobPass(t, deliveryJob)

			assert.Equal(t, apiclient.InstanceBackupHealthRESUMING, statusAfterPass.Health)
			assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED,
				getCopy(t, owner.getLatestBackup(t), storageID).Status)
		})

	t.Run("keeps a member's copy encrypted and the Databasus backup API closed to that member", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Team")
		member := owner.addWorkspaceMember(t, workspace.Id)
		storageID := owner.App.CreateLocalStorage(t, member, workspace.Id)
		owner.App.RunJobPass(t, productionJob)
		owner.App.RunJobPass(t, deliveryJob)
		backup := owner.getLatestBackup(t)

		storedContent, err := os.ReadFile(
			owner.App.GetLocalStorageFilePath(owner.getStoredFileName(t, backup, storageID)),
		)
		require.NoError(t, err)
		historyResponse, err := member.Client.ListInstanceBackupsWithResponse(t.Context(), nil)
		require.NoError(t, err)
		tokenResponse, err := member.Client.CreateInstanceBackupDownloadTokenWithResponse(t.Context(), backup.Id,
			apiclient.InstanceBackupDownloadTokenCreate{CopyId: getCopy(t, backup, storageID).Id})
		require.NoError(t, err)
		exportResponse, err := member.Client.CreateMasterKeyExportWithResponse(t.Context(),
			apiclient.MasterKeyExportCreate{Code: nil})
		require.NoError(t, err)

		assert.True(t, bytes.HasPrefix(storedContent, []byte("DBSINST1")))
		assert.NotContains(t, string(storedContent), "PGDMP")
		assert.NotContains(t, string(storedContent), member.Email)
		assert.NotContains(t, string(storedContent), owner.RootAdmin.Email)
		requireProblemCode(t, historyResponse.StatusCode(), historyResponse.Body,
			http.StatusForbidden, apiclient.ProblemCodePermissionDenied)
		requireProblemCode(t, tokenResponse.StatusCode(), tokenResponse.Body,
			http.StatusForbidden, apiclient.ProblemCodePermissionDenied)
		requireProblemCode(t, exportResponse.StatusCode(), exportResponse.Body,
			http.StatusForbidden, apiclient.ProblemCodePermissionDenied)
	})

	t.Run("keeps the copies of an excluded storage out of retention and downloadable", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		keptStorageID := owner.createLocalStorage(t, "Kept")
		excludedStorageID := owner.createLocalStorage(t, "Excluded")
		oldBackup := owner.backUp(t)
		owner.excludeStorages(t, excludedStorageID)
		owner.App.Clock.Advance(31 * 24 * time.Hour)
		owner.backUp(t)

		owner.App.RunJobPass(t, retentionJob)
		excludedCopy := getCopy(t, owner.getBackup(t, oldBackup.Id), excludedStorageID)

		assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED, excludedCopy.Status)
		assert.True(t, excludedCopy.IsDownloadable)
		assert.Equal(t, apiclient.InstanceBackupCopyStatusDELETED,
			getCopy(t, owner.getBackup(t, oldBackup.Id), keptStorageID).Status)
	})

	t.Run("rejects a late upload after its storage was excluded during delivery", func(t *testing.T) {
		t.Parallel()
		owner := newEveryStorageOwner(t)
		owner.createLocalStorage(t, "Local")
		namespace := apptest.CreateStorageNamespace(t, owner.RootAdmin,
			apptest.CreateWorkspace(t, owner.RootAdmin, "Remote").Id)
		owner.App.RunJobPass(t, productionJob)
		heldUpload := namespace.HoldNextUpload(t, owner.RootAdmin, "databasus-backups-")
		deliveryDone := owner.runDeliveryInBackground(t.Context(), t)
		<-heldUpload.Started

		owner.excludeStorages(t, namespace.StorageID)
		heldUpload.Release()
		require.NoError(t, <-deliveryDone)

		backup := owner.getLatestBackup(t)
		assert.Equal(t, apiclient.InstanceBackupCopyStatusFAILED, getCopy(t, backup, namespace.StorageID).Status)
		for _, destination := range getStatus(t, owner.RootAdmin).Destinations {
			assert.NotEqual(t, namespace.StorageID, destination.StorageId)
		}
	})
}

func newEveryStorageOwner(t *testing.T) instanceOwner {
	t.Helper()

	return newInstanceOwner(t, apptest.WithEveryStorageDatabasusBackups())
}

func (o instanceOwner) addWorkspaceMember(t *testing.T, workspaceID uuid.UUID) apptest.Session {
	t.Helper()

	member := o.App.SignUp(t, apptest.NewTestEmail("member"))
	apptest.AddWorkspaceMember(
		t,
		o.RootAdmin,
		workspaceID,
		member.Email,
		apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER,
	)

	return member
}

func (o instanceOwner) excludeStorages(t *testing.T, storageIDs ...uuid.UUID) apiclient.InstanceBackupSettings {
	t.Helper()

	settings := o.getSettings(t)
	settings.ShouldBackUpEveryStorage = true
	settings.ExcludedStorageIds = append([]uuid.UUID{}, storageIDs...)

	response, err := o.RootAdmin.Client.UpdateInstanceBackupSettingsWithResponse(t.Context(), settings)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200, string(response.Body))

	return *response.JSON200
}

func (o instanceOwner) saveSchedule(t *testing.T, backupSchedule apiclient.Schedule) {
	t.Helper()

	settings := o.getSettings(t)
	settings.Schedule = backupSchedule

	response, err := o.RootAdmin.Client.UpdateInstanceBackupSettingsWithResponse(t.Context(), settings)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200, string(response.Body))
}

func findDestination(
	t *testing.T,
	status apiclient.InstanceBackupStatus,
	storageID uuid.UUID,
) apiclient.InstanceBackupDestinationHealth {
	t.Helper()

	for _, destination := range status.Destinations {
		if destination.StorageId == storageID {
			return destination
		}
	}

	require.Failf(t, "destination is missing", "storage %s is not a destination", storageID)

	return apiclient.InstanceBackupDestinationHealth{}
}
