package instancebackups_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/diskusage"
)

const (
	incidentJob = "instancebackups_incidents"
	// overdueGrace is how long a destination may owe a copy before it is overdue.
	overdueGrace = 15 * time.Minute
)

//nolint:tparallel // Each scenario moves its own application's clock between passes.
func TestTrackInstanceBackupHealth(t *testing.T) {
	t.Parallel()

	t.Run("keeps the first overdue deadline of a five-minute schedule that never backs up", func(t *testing.T) {
		owner := newInstanceOwner(t)
		storageID := owner.createLocalStorage(t, "Archive")
		owner.setClockAt(t, 11, 58)
		owner.selectScheduledDestinations(t, everyFiveMinutes(), storageID)
		owner.backUp(t)

		owner.setClockAt(t, 12, 0)
		owner.App.RunJobPass(t, incidentJob)
		owner.setClockAt(t, 12, 7)
		owner.App.RunJobPass(t, incidentJob)
		owner.selectScheduledDestinations(t, apiclient.Schedule{Type: apiclient.ScheduleTypeHOURLY}, storageID)
		owner.setClockAt(t, 12, 14)
		owner.App.RunJobPass(t, incidentJob)
		statusBeforeDeadline := getStatus(t, owner.RootAdmin)
		owner.setClockAt(t, 12, 15)
		owner.App.RunJobPass(t, incidentJob)
		statusAtDeadline := getStatus(t, owner.RootAdmin)

		assert.Equal(t, apiclient.InstanceBackupHealthHEALTHY, statusBeforeDeadline.Health)
		require.Len(t, statusBeforeDeadline.Destinations, 1)
		require.NotNil(t, statusBeforeDeadline.Destinations[0].OverdueAt)
		assert.Equal(t, owner.getClockAt(12, 15), statusBeforeDeadline.Destinations[0].OverdueAt.UTC())
		assert.Nil(t, statusBeforeDeadline.Incident)
		assert.Equal(t, apiclient.InstanceBackupHealthOVERDUE, statusAtDeadline.Health)
		require.NotNil(t, statusAtDeadline.Incident)
		assert.Equal(t, apiclient.InstanceBackupIncidentKindOVERDUE, statusAtDeadline.Incident.Kind)
	})

	t.Run("reports overdue when the first copy misses 15 minutes after the first destination", func(t *testing.T) {
		owner := newInstanceOwner(t)
		storageID := owner.createLocalStorage(t, "Archive")
		owner.setClockAt(t, 12, 0)
		owner.selectDestinations(t, storageID)

		owner.setClockAt(t, 12, 14)
		owner.App.RunJobPass(t, incidentJob)
		statusBeforeDeadline := getStatus(t, owner.RootAdmin)
		owner.setClockAt(t, 12, 15)
		owner.App.RunJobPass(t, incidentJob)
		statusAtDeadline := getStatus(t, owner.RootAdmin)

		assert.Equal(t, apiclient.InstanceBackupHealthINITIALIZING, statusBeforeDeadline.Health)
		assert.Nil(t, statusBeforeDeadline.Incident)
		assert.Equal(t, apiclient.InstanceBackupHealthOVERDUE, statusAtDeadline.Health)
		require.Len(t, statusAtDeadline.Destinations, 1)
		require.NotNil(t, statusAtDeadline.Destinations[0].OverdueAt)
		assert.Equal(t, owner.getClockAt(12, 15), statusAtDeadline.Destinations[0].OverdueAt.UTC())
		require.NotNil(t, statusAtDeadline.Incident)
		assert.Equal(t, apiclient.InstanceBackupIncidentKindOVERDUE, statusAtDeadline.Incident.Kind)
	})

	t.Run("backs up at once with a 15-minute deadline when settings add a second destination",
		func(t *testing.T) {
			owner := newInstanceOwner(t)
			firstStorageID := owner.createLocalStorage(t, "First")
			secondStorageID := owner.createLocalStorage(t, "Second")
			owner.setClockAt(t, 12, 0)
			owner.selectDestinations(t, firstStorageID)
			firstBackup := owner.backUp(t)

			owner.setClockAt(t, 12, 20)
			owner.selectDestinations(t, firstStorageID, secondStorageID)
			statusAfterSave := getStatus(t, owner.RootAdmin)
			addedBackup := owner.backUp(t)

			addedDestination := findDestination(t, statusAfterSave, secondStorageID)
			require.NotNil(t, addedDestination.OverdueAt)
			assert.Equal(t, owner.getClockAt(12, 35), addedDestination.OverdueAt.UTC())
			assert.NotEqual(t, firstBackup.Id, addedBackup.Id)
			assert.Equal(t, apiclient.InstanceBackupTriggerDESTINATIONADDED, addedBackup.Trigger)
			assert.Equal(t, apiclient.InstanceBackupCopyStatusSTORED,
				getCopy(t, addedBackup, secondStorageID).Status)
		})

	t.Run("covers several occurrences with a fresh snapshot but not with a stale late copy", func(t *testing.T) {
		owner := newInstanceOwner(t)
		namespace := apptest.CreateStorageNamespace(
			t,
			owner.RootAdmin,
			apptest.CreateWorkspace(t, owner.RootAdmin, "Remote").Id,
		)
		owner.setClockAt(t, 11, 50)
		owner.selectScheduledDestinations(t, everyFiveMinutes(), namespace.StorageID)
		owner.backUp(t)
		owner.setClockAt(t, 11, 52)
		namespace.MakeUnavailable(t, owner.RootAdmin)
		staleBackup := owner.startBackup(t)
		owner.App.RunJobPass(t, productionJob)
		owner.App.RunJobPass(t, deliveryJob)

		owner.setClockAt(t, 12, 0)
		owner.App.RunJobPass(t, incidentJob)
		namespace.MakeAvailable(t, owner.RootAdmin)
		owner.setClockAt(t, 12, 1)
		owner.App.RunJobPass(t, deliveryJob)
		statusAfterStaleCopy := getStatus(t, owner.RootAdmin)
		owner.setClockAt(t, 12, 12)
		owner.startBackup(t)
		owner.App.RunJobPass(t, productionJob)
		owner.App.RunJobPass(t, deliveryJob)
		owner.setClockAt(t, 12, 16)
		owner.App.RunJobPass(t, incidentJob)
		statusAfterFreshCopy := getStatus(t, owner.RootAdmin)

		assert.Equal(t, apiclient.InstanceBackupStatusValueCOMPLETED, owner.getBackup(t, staleBackup.Id).Status)
		require.Len(t, statusAfterStaleCopy.Destinations, 1)
		require.NotNil(t, statusAfterStaleCopy.Destinations[0].OverdueAt)
		assert.Equal(t, owner.getClockAt(12, 10), statusAfterStaleCopy.Destinations[0].OverdueAt.UTC())
		require.Len(t, statusAfterFreshCopy.Destinations, 1)
		require.NotNil(t, statusAfterFreshCopy.Destinations[0].OverdueAt)
		assert.Equal(t, owner.getClockAt(12, 30), statusAfterFreshCopy.Destinations[0].OverdueAt.UTC())
		assert.Equal(t, apiclient.InstanceBackupHealthHEALTHY, statusAfterFreshCopy.Health)
		assert.Nil(t, statusAfterFreshCopy.Incident)
	})

	t.Run("opens no incident when one of three destinations is overdue", func(t *testing.T) {
		owner := newInstanceOwner(t)
		firstStorageID := owner.createLocalStorage(t, "First")
		secondStorageID := owner.createLocalStorage(t, "Second")
		failingNamespace := owner.createUnavailableNamespace(t, "Failing")
		owner.selectDestinations(t, firstStorageID, secondStorageID, failingNamespace.StorageID)
		owner.backUp(t)
		owner.App.Clock.Advance(overdueGrace + time.Minute)

		owner.App.RunJobPass(t, incidentJob)
		status := getStatus(t, owner.RootAdmin)

		assert.Equal(t, apiclient.InstanceBackupHealthPARTIAL, status.Health)
		assert.Nil(t, status.Incident)
		assert.Equal(t, apiclient.InstanceBackupHealthOVERDUE,
			findDestination(t, status, failingNamespace.StorageID).Health)
		assert.Empty(t, owner.App.Mail.GetMessagesTo(owner.RootAdmin.Email))
	})

	t.Run("opens a partial incident when two of three destinations are overdue", func(t *testing.T) {
		owner := newInstanceOwner(t)
		storageID := owner.createLocalStorage(t, "Healthy")
		firstFailingNamespace := owner.createUnavailableNamespace(t, "First failing")
		secondFailingNamespace := owner.createUnavailableNamespace(t, "Second failing")
		owner.selectDestinations(t, storageID, firstFailingNamespace.StorageID, secondFailingNamespace.StorageID)
		owner.backUp(t)
		owner.App.Clock.Advance(overdueGrace + time.Minute)

		owner.App.RunJobPass(t, incidentJob)
		status := getStatus(t, owner.RootAdmin)

		require.NotNil(t, status.Incident)
		assert.Equal(t, apiclient.InstanceBackupIncidentKindPARTIAL, status.Incident.Kind)
		assert.Len(t, owner.App.Mail.GetMessagesTo(owner.RootAdmin.Email), 1)
	})

	t.Run("opens no incident while a failed attempt waits for its deadline and an overdue one after it",
		func(t *testing.T) {
			owner := newInstanceOwner(t)
			namespace := owner.createUnavailableNamespace(t, "Remote")
			owner.selectDestinations(t, namespace.StorageID)
			owner.backUp(t)

			owner.App.RunJobPass(t, incidentJob)
			statusBeforeDeadline := getStatus(t, owner.RootAdmin)
			owner.App.Clock.Advance(overdueGrace + time.Minute)
			owner.App.RunJobPass(t, deliveryJob)
			owner.App.RunJobPass(t, incidentJob)
			statusAfterDeadline := getStatus(t, owner.RootAdmin)

			assert.Nil(t, statusBeforeDeadline.Incident)
			destinationBeforeDeadline := findDestination(t, statusBeforeDeadline, namespace.StorageID)
			assert.Equal(t, apiclient.InstanceBackupHealthFAILED, destinationBeforeDeadline.Health)
			assert.NotNil(t, destinationBeforeDeadline.LastError)
			require.NotNil(t, statusAfterDeadline.Incident)
			assert.Equal(t, apiclient.InstanceBackupIncidentKindOVERDUE, statusAfterDeadline.Incident.Kind)
		})

	t.Run("opens no incident and sends no mail when a retry a minute later succeeds", func(t *testing.T) {
		owner := newInstanceOwner(t)
		namespace := owner.createUnavailableNamespace(t, "Remote")
		owner.selectDestinations(t, namespace.StorageID)
		owner.backUp(t)
		owner.App.RunJobPass(t, incidentJob)
		statusBeforeRetry := getStatus(t, owner.RootAdmin)

		namespace.MakeAvailable(t, owner.RootAdmin)
		owner.App.Clock.Advance(time.Minute)
		owner.App.RunJobPass(t, deliveryJob)
		owner.App.RunJobPass(t, incidentJob)
		status := getStatus(t, owner.RootAdmin)

		assert.Nil(t, statusBeforeRetry.Incident)
		failedDestination := findDestination(t, statusBeforeRetry, namespace.StorageID)
		assert.Equal(t, apiclient.InstanceBackupHealthFAILED, failedDestination.Health)
		assert.NotNil(t, failedDestination.LastError)
		assert.Nil(t, status.Incident)
		assert.Equal(t, apiclient.InstanceBackupHealthHEALTHY, findDestination(t, status, namespace.StorageID).Health)
		assert.Empty(t, owner.App.Mail.GetMessagesTo(owner.RootAdmin.Email))
	})

	t.Run("resolves the incident once healthy destinations are more than a third", func(t *testing.T) {
		owner := newInstanceOwner(t)
		storageID := owner.createLocalStorage(t, "Healthy")
		recoveringNamespace := owner.createUnavailableNamespace(t, "Recovering")
		failingNamespace := owner.createUnavailableNamespace(t, "Failing")
		owner.selectDestinations(t, storageID, recoveringNamespace.StorageID, failingNamespace.StorageID)
		owner.backUp(t)
		owner.App.Clock.Advance(overdueGrace + time.Minute)
		owner.App.RunJobPass(t, incidentJob)
		statusWithIncident := getStatus(t, owner.RootAdmin)

		recoveringNamespace.MakeAvailable(t, owner.RootAdmin)
		owner.App.RunJobPass(t, deliveryJob)
		owner.App.RunJobPass(t, incidentJob)
		statusAfterRecovery := getStatus(t, owner.RootAdmin)

		require.NotNil(t, statusWithIncident.Incident)
		assert.Equal(t, apiclient.InstanceBackupHealthHEALTHY,
			findDestination(t, statusAfterRecovery, recoveringNamespace.StorageID).Health)
		assert.Nil(t, statusAfterRecovery.Incident)
	})

	t.Run("keeps the stopped incident while a returned destination fails its first attempt", func(t *testing.T) {
		owner := newInstanceOwner(t)
		owner.stopProtection(t, "Archive")
		owner.App.RunJobPass(t, incidentJob)
		namespace := owner.createUnavailableNamespace(t, "Returned")

		owner.selectDestinations(t, namespace.StorageID)
		owner.backUp(t)
		owner.App.RunJobPass(t, incidentJob)
		status := getStatus(t, owner.RootAdmin)

		assert.Equal(t, apiclient.InstanceBackupHealthFAILED,
			findDestination(t, status, namespace.StorageID).Health)
		require.NotNil(t, status.Incident)
		assert.Equal(t, apiclient.InstanceBackupIncidentKindSTOPPED, status.Incident.Kind)
	})

	t.Run("shows a failed dump at once and opens an overdue incident only after the deadline", func(t *testing.T) {
		owner := newInstanceOwner(t, apptest.WithDiskUsage(func(string) (diskusage.Usage, error) {
			return diskusage.Usage{TotalBytes: 1 << 30, UsedBytes: 1 << 30, FreeBytes: 0}, nil
		}))
		storageID := owner.createLocalStorage(t, "Archive")
		owner.selectDestinations(t, storageID)
		owner.backUp(t)

		owner.App.RunJobPass(t, incidentJob)
		statusBeforeDeadline := getStatus(t, owner.RootAdmin)
		owner.App.Clock.Advance(overdueGrace + time.Minute)
		owner.App.RunJobPass(t, incidentJob)
		statusAfterDeadline := getStatus(t, owner.RootAdmin)

		assert.Nil(t, statusBeforeDeadline.Incident)
		destinationBeforeDeadline := findDestination(t, statusBeforeDeadline, storageID)
		assert.Equal(t, apiclient.InstanceBackupHealthFAILED, destinationBeforeDeadline.Health)
		assert.NotNil(t, destinationBeforeDeadline.LastError)
		require.NotNil(t, statusAfterDeadline.Incident)
		assert.Equal(t, apiclient.InstanceBackupIncidentKindOVERDUE, statusAfterDeadline.Incident.Kind)
	})

	t.Run("opens no incident while every destination waits for its first copy", func(t *testing.T) {
		owner := newEveryStorageOwner(t)
		owner.createLocalStorage(t, "First")
		owner.createLocalStorage(t, "Second")

		owner.App.RunJobPass(t, incidentJob)
		status := getStatus(t, owner.RootAdmin)

		assert.Equal(t, apiclient.InstanceBackupHealthINITIALIZING, status.Health)
		assert.Nil(t, status.Incident)
	})

	t.Run("reports partial protection without an incident when one of two destinations fails", func(t *testing.T) {
		owner := newInstanceOwner(t)
		localStorageID := owner.createLocalStorage(t, "Local")
		namespace := apptest.CreateStorageNamespace(
			t,
			owner.RootAdmin,
			apptest.CreateWorkspace(t, owner.RootAdmin, "Remote").Id,
		)
		namespace.MakeUnavailable(t, owner.RootAdmin)
		owner.selectDestinations(t, localStorageID, namespace.StorageID)
		owner.backUp(t)

		owner.App.RunJobPass(t, incidentJob)
		status := getStatus(t, owner.RootAdmin)

		assert.Equal(t, apiclient.InstanceBackupHealthPARTIAL, status.Health)
		assert.Nil(t, status.Incident)
		assert.NotNil(t, findDestination(t, status, namespace.StorageID).LastError)
		assert.Empty(t, owner.App.Mail.GetMessagesTo(owner.RootAdmin.Email))
		destinationHealths := map[uuid.UUID]apiclient.InstanceBackupHealth{}
		for _, destination := range status.Destinations {
			destinationHealths[destination.StorageId] = destination.Health
		}
		assert.Equal(t, apiclient.InstanceBackupHealthHEALTHY, destinationHealths[localStorageID])
		assert.Equal(t, apiclient.InstanceBackupHealthFAILED, destinationHealths[namespace.StorageID])
	})

	t.Run("reports stopped protection at once and keeps it while resuming until a fresh copy", func(t *testing.T) {
		owner := newInstanceOwner(t)
		storageID := owner.createLocalStorage(t, "Archive")
		owner.selectDestinations(t, storageID)
		owner.backUp(t)

		owner.selectDestinations(t)
		stoppedStatus := getStatus(t, owner.RootAdmin)
		owner.selectDestinations(t, storageID)
		owner.App.RunJobPass(t, incidentJob)
		resumingStatus := getStatus(t, owner.RootAdmin)
		owner.backUp(t)
		owner.App.RunJobPass(t, incidentJob)
		protectedStatus := getStatus(t, owner.RootAdmin)

		assert.Equal(t, apiclient.InstanceBackupHealthSTOPPED, stoppedStatus.Health)
		require.NotNil(t, stoppedStatus.Incident)
		assert.Equal(t, apiclient.InstanceBackupIncidentKindSTOPPED, stoppedStatus.Incident.Kind)
		assert.Equal(t, apiclient.InstanceBackupHealthRESUMING, resumingStatus.Health)
		require.NotNil(t, resumingStatus.Incident)
		assert.Equal(t, stoppedStatus.Incident.Id, resumingStatus.Incident.Id)
		assert.Equal(t, apiclient.InstanceBackupHealthHEALTHY, protectedStatus.Health)
		assert.Nil(t, protectedStatus.Incident)
	})

	t.Run("opens no incident when removing the last destination cannot be saved", func(t *testing.T) {
		owner := newInstanceOwner(t)
		storageID := owner.createLocalStorage(t, "Archive")
		settings := owner.selectDestinations(t, storageID)
		owner.backUp(t)
		settings.SelectedStorageIds = []uuid.UUID{}
		settings.RetentionDays = 0

		response, err := owner.RootAdmin.Client.UpdateInstanceBackupSettingsWithResponse(t.Context(), settings)
		require.NoError(t, err)
		owner.App.RunJobPass(t, incidentJob)
		status := getStatus(t, owner.RootAdmin)

		assert.Equal(t, http.StatusBadRequest, response.StatusCode(), string(response.Body))
		assert.Equal(t, apiclient.InstanceBackupHealthHEALTHY, status.Health)
		assert.Nil(t, status.Incident)
		assert.Equal(t, []uuid.UUID{storageID}, owner.getSettings(t).SelectedStorageIds)
	})

	// Issue 933: a daily backup that ran on time opened an OVERDUE incident and an email every day
	// on a server whose time zone was not UTC.
	t.Run("keeps a daily backup on schedule healthy without an incident email on a server west of UTC",
		func(t *testing.T) {
			owner := newInstanceOwner(t)
			owner.backUpDailyAtFour(t)

			owner.setClockAt(t, 7, 16)
			owner.App.RunJobPass(t, incidentJob)
			status := getStatus(t, owner.RootAdmin)

			assert.Equal(t, apiclient.InstanceBackupHealthHEALTHY, status.Health)
			assert.Nil(t, status.Incident)
			assert.Empty(t, owner.App.Mail.GetMessagesTo(owner.RootAdmin.Email))
		})

	// Issue 933: the deadline followed the slot on the server's calendar instead of the UTC one.
	t.Run("sets the next deadline 15 minutes after the next UTC slot on a server west of UTC", func(t *testing.T) {
		owner := newInstanceOwner(t)
		owner.backUpDailyAtFour(t)

		owner.setClockAt(t, 28, 1)
		owner.App.RunJobPass(t, incidentJob)
		status := getStatus(t, owner.RootAdmin)

		require.Len(t, status.Destinations, 1)
		require.NotNil(t, status.Destinations[0].OverdueAt)
		assert.Equal(t, owner.getClockAt(28, 15), status.Destinations[0].OverdueAt.UTC())
	})

	t.Run("returns the last successful snapshot time in UTC on a server west of UTC", func(t *testing.T) {
		owner := newInstanceOwner(t)
		owner.backUpDailyAtFour(t)

		status := getStatus(t, owner.RootAdmin)

		require.Len(t, status.Destinations, 1)
		require.NotNil(t, status.Destinations[0].LastSuccessfulSnapshotAt)
		assert.Equal(t, time.UTC, status.Destinations[0].LastSuccessfulSnapshotAt.Location())
		assert.Equal(t, owner.getClockAt(4, 0), *status.Destinations[0].LastSuccessfulSnapshotAt)
	})

	t.Run("opens no incident on an installation that never selected a destination", func(t *testing.T) {
		owner := newInstanceOwner(t)

		owner.App.Clock.Advance(2 * time.Hour)
		owner.App.RunJobPass(t, incidentJob)
		status := getStatus(t, owner.RootAdmin)

		assert.Equal(t, apiclient.InstanceBackupHealthNOTCONFIGURED, status.Health)
		assert.Nil(t, status.Incident)
	})
}

func everyFiveMinutes() apiclient.Schedule {
	return apiclient.Schedule{
		Type: apiclient.ScheduleTypeCRON, CronExpression: new("*/5 * * * *"),
		DayOfMonth: nil, TimeOfDay: nil, Weekday: nil,
	}
}

func (o instanceOwner) createUnavailableNamespace(t *testing.T, workspaceName string) apptest.StorageNamespace {
	t.Helper()

	namespace := apptest.CreateStorageNamespace(t, o.RootAdmin,
		apptest.CreateWorkspace(t, o.RootAdmin, workspaceName).Id)
	namespace.MakeUnavailable(t, o.RootAdmin)

	return namespace
}

func (o instanceOwner) backUpDailyAtFour(t *testing.T) {
	t.Helper()

	storageID := o.createLocalStorage(t, "Archive")
	o.setClockAt(t, 3, 58)
	o.selectScheduledDestinations(t, apiclient.Schedule{
		Type: apiclient.ScheduleTypeDAILY, TimeOfDay: new("04:00"),
		CronExpression: nil, DayOfMonth: nil, Weekday: nil,
	}, storageID)

	o.setClockAt(t, 4, 0)
	o.backUp(t)
}

// getClockAt is the time of day on the day after the test started, so moving the clock there
// never goes back before the rows the test created.
func (o instanceOwner) getClockAt(hour, minute int) time.Time {
	return o.testDay.Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)
}

func (o instanceOwner) setClockAt(t *testing.T, hour, minute int) {
	t.Helper()

	o.App.Clock.Set(o.getClockAt(hour, minute))
}

func (o instanceOwner) selectScheduledDestinations(
	t *testing.T,
	destinationSchedule apiclient.Schedule,
	storageIDs ...uuid.UUID,
) {
	t.Helper()

	settings := o.getSettings(t)
	settings.Schedule = destinationSchedule
	settings.SelectedStorageIds = append([]uuid.UUID{}, storageIDs...)

	response, err := o.RootAdmin.Client.UpdateInstanceBackupSettingsWithResponse(t.Context(), settings)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200, string(response.Body))
}
