package walstreaming_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/modules/backups"
)

const (
	storageWriteIncidentJobName = "backups_storage_write_incidents"
	incidentHeadingFragment     = "does not accept backups"
	recoveryHeadingFragment     = "accepts backups of database"
)

var (
	errNotificationNotReceived = errors.New("the notification has not arrived yet")
	errSegmentNotInStorage     = errors.New("no segment is stored in the storage yet")
)

func TestPhysicalStorageWriteIncidents(t *testing.T) {
	t.Parallel()
	for _, pattern := range []string{"-WAL-", "-HIST-"} {
		t.Run("counts a current "+pattern+" refusal before registration", func(t *testing.T) {
			t.Parallel()
			checkCurrentRefusal(t, pattern)
		})
		t.Run("rejects a replaced "+pattern+" selection with unchanged generation", func(t *testing.T) {
			t.Parallel()
			checkReplacedSelection(t, pattern)
		})
		for _, stage := range []string{apptest.BeforeCreation, apptest.BeforeRegistration} {
			t.Run("ignores an obsolete "+pattern+" upload after a reset before "+stage, func(t *testing.T) {
				t.Parallel()
				checkSupersededUpload(t, pattern, stage)
			})
		}
	}

	t.Run("notifies once that WAL is not written when A refuses the uploads past the threshold and notifies "+
		"the recovery after A returns", func(t *testing.T) {
		t.Parallel()
		incident := newWalIncident(t, false)
		incident.storageA.MakeUnavailable(t, incident.team.Owner)
		rotateWal(t, incident.source)

		incidentNotification := incident.waitForNotification(t, incidentHeadingFragment)
		assert.Contains(t, incidentNotification, incident.getStorageName(t, incident.storageA.StorageID))
		assert.Contains(t, incidentNotification, "WAL")
		incident.checkIncidents(t)
		assert.Len(t, incident.listNotifications(incidentHeadingFragment), 1)

		incident.storageA.MakeAvailable(t, incident.team.Owner)
		rotateWal(t, incident.source)

		recoveryNotification := incident.waitForNotification(t, recoveryHeadingFragment)
		assert.Contains(t, recoveryNotification, incident.getStorageName(t, incident.storageA.StorageID))
		assert.Zero(t, incident.countIncidents(t))
	})

	t.Run("closes the incident without notifications when A is removed from the list during it",
		func(t *testing.T) {
			t.Parallel()
			incident := newWalIncident(t, true)
			incident.storageA.MakeUnavailable(t, incident.team.Owner)
			rotateWal(t, incident.source)
			incident.waitForNotification(t, incidentHeadingFragment)

			incident.team.saveStorages(t, incident.storageBID)
			incident.team.App.RunJobPass(t, walStreamManagerJobName)
			rotateWal(t, incident.source)
			incident.waitForSegmentCommittedIn(t, incident.storageBID)
			incident.checkIncidents(t)

			assert.Zero(t, incident.countIncidents(t))
			assert.Len(t, incident.listNotifications(incidentHeadingFragment), 1)
			assert.Empty(t, incident.listNotifications(recoveryHeadingFragment))
		})

	t.Run("names A and its error in the failed-backup notification when A refuses the full", func(t *testing.T) {
		t.Parallel()
		const storageARefusal = "Bucket of A refuses the request"
		incident := newWalIncident(t, false)
		incident.storageA.MakeUnavailableWithMessage(t, incident.team.Owner, storageARefusal)

		failedFull := incident.runBackup(t, "FULL")

		assert.Equal(t, "ERROR", failedFull.Status)
		failureNotification := incident.waitForNotification(t, "Physical FULL failed")
		assert.Contains(t, failureNotification, incident.getStorageName(t, incident.storageA.StorageID))
		assert.Contains(t, failureNotification, "STORAGE_UPLOAD_FAILED")
		assert.Contains(t, failureNotification, storageARefusal)
	})

	t.Run(
		"fails the incremental and names A with its error when its parent is stored only in the unavailable A and B is primary",
		func(t *testing.T) {
			t.Parallel()
			incident := newWalIncident(t, false)
			storageB := apptest.CreateStorageNamespace(t, incident.team.Owner, incident.team.Workspace.Id)
			storageB.MakeUnavailable(t, incident.team.Owner)
			incident.team.saveStorages(t, incident.storageA.StorageID, storageB.StorageID)
			parentFull := incident.runBackup(t, "FULL")
			require.Equal(t, "COMPLETED", parentFull.Status)
			incident.storageA.MakeUnavailable(t, incident.team.Owner)
			storageB.MakeAvailable(t, incident.team.Owner)
			incident.team.saveStorages(t, storageB.StorageID, incident.storageA.StorageID)
			incident.team.App.RunJobPass(t, walStreamManagerJobName)

			failedIncremental := incident.runBackup(t, "INCREMENTAL")

			assert.Equal(t, "ERROR", failedIncremental.Status)
			failureNotification := incident.waitForNotification(t, "Physical INCR failed")
			assert.Contains(t, failureNotification, incident.getStorageName(t, incident.storageA.StorageID))
			assert.Contains(t, failureNotification, "STORAGE_READ_FAILED")
			// The parent is read with a stat, a HEAD request whose refusal has no body, so the S3
			// client names the refusal by its status instead of the provider's message.
			assert.Contains(t, failureNotification, "Access Denied")
			assert.NotContains(t, failureNotification, incident.getStorageName(t, storageB.StorageID))
		},
	)
}

// walIncident streams WAL of a database whose primary storage is the MinIO bucket A, with
// thresholds short enough for live loops, whose clock a test cannot move.
type walIncident struct {
	team       *walTeam
	source     *pgx.Conn
	storageA   apptest.StorageNamespace
	storageBID uuid.UUID
	inbox      *webhookInbox
}

// newWalIncident lists A alone, or A and a local storage B when isWithSecondStorage is set. One
// segment is committed in A before the test starts.
func newWalIncident(t *testing.T, isWithSecondStorage bool) *walIncident {
	t.Helper()

	team := newWalTeam(t, walTeamSpec{Options: []apptest.Option{
		apptest.WithStorageWriteIncidentTimings(backups.StorageWriteIncidentTimings{
			Threshold:      3 * time.Second,
			RepeatInterval: 24 * time.Hour,
		}),
	}})
	incident := &walIncident{
		team:       team,
		storageA:   apptest.CreateStorageNamespace(t, team.Owner, team.Workspace.Id),
		storageBID: uuid.Nil,
		inbox:      &webhookInbox{},
	}
	team.StorageID = incident.storageA.StorageID
	listedStorageIDs := []uuid.UUID{incident.storageA.StorageID}
	if isWithSecondStorage {
		incident.storageBID = team.App.CreateLocalStorage(t, team.Owner, team.Workspace.Id)
		listedStorageIDs = append(listedStorageIDs, incident.storageBID)
	}
	team.saveStorages(t, listedStorageIDs...)
	team.attachWebhook(t, incident.inbox)
	team.waitForReceiver(t)

	incident.source = team.openSource(t)
	rotateWal(t, incident.source)
	team.waitForWal(t, 1)
	team.App.WaitForPhysicalBackups(t)

	return incident
}

func (incident *walIncident) checkIncidents(t *testing.T) {
	t.Helper()

	incident.team.App.RunJobPass(t, storageWriteIncidentJobName)
	incident.team.App.WaitForNotificationDeliveries(t)
}

// waitForNotification runs the incident job until a notification whose text holds the fragment
// arrives, and returns it.
func (incident *walIncident) waitForNotification(t *testing.T, fragment string) string {
	t.Helper()

	var notification string
	testwait.Until(t, "a notification with "+fragment+" arrives", func(ctx context.Context) error {
		if err := incident.team.App.RunJobPassWithContext(ctx, storageWriteIncidentJobName); err != nil {
			return err
		}

		incident.team.App.WaitForNotificationDeliveries(t)
		notifications := incident.listNotifications(fragment)
		if len(notifications) == 0 {
			return fmt.Errorf("%w: %s", errNotificationNotReceived, fragment)
		}

		notification = notifications[0]

		return nil
	})

	return notification
}

func (incident *walIncident) listNotifications(fragment string) []string {
	return slices.DeleteFunc(incident.inbox.getMessages(), func(message string) bool {
		return !strings.Contains(message, fragment)
	})
}

func (incident *walIncident) countIncidents(t *testing.T) int {
	t.Helper()

	var count int
	incident.team.App.QuerySQL(t, &count, `SELECT count(*) FROM backups_storage_write_incidents incident
		JOIN backups_config_storages selection ON selection.id = incident.config_storage_id
		WHERE selection.database_id = ?`, incident.team.Database.Id)

	return count
}

func (incident *walIncident) getStorageName(t *testing.T, storageID uuid.UUID) string {
	t.Helper()

	response, err := incident.team.Owner.Client.GetStorageWithResponse(t.Context(), storageID)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)

	return response.JSON200.Name
}

func (incident *walIncident) waitForSegmentCommittedIn(t *testing.T, storageID uuid.UUID) {
	t.Helper()

	testwait.Until(t, "a segment is committed in the storage", func(ctx context.Context) error {
		if err := incident.team.App.RunJobPassWithContext(ctx, walStreamManagerJobName); err != nil {
			return err
		}

		if incident.team.countSegmentCopies(t, storageID, "STORED") == 0 {
			return errSegmentNotInStorage
		}

		return nil
	})
}

func (incident *walIncident) runBackup(t *testing.T, kind string) backupRow {
	t.Helper()

	previousBackupIDs := getBackupIDs(incident.team.listBackups(t))
	incident.team.call(t, apptest.PhysicalStartRequest(incident.team.Database.Id, kind), http.StatusAccepted, nil)

	var finishedBackup backupRow
	testwait.Until(t, "the "+kind+" backup ends", func(context.Context) error {
		for _, backup := range incident.team.listBackups(t) {
			if backup.Type != kind || slices.Contains(previousBackupIDs, backup.ID) {
				continue
			}

			if backup.Status == "IN_PROGRESS" {
				return fmt.Errorf("%w: %s", errBackupNotFinished, backup.ID)
			}

			finishedBackup = backup

			return nil
		}

		return fmt.Errorf("%w: no %s backup is listed", errBackupNotFinished, kind)
	})
	incident.team.App.WaitForPhysicalBackups(t)

	return finishedBackup
}
