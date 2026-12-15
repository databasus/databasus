package backups_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testwait"
)

const (
	storageWriteIncidentJobName = "backups_storage_write_incidents"
	incidentThreshold           = 15 * time.Minute
	incidentRepeatInterval      = 24 * time.Hour
	firstFailureLayout          = "2006-01-02 15:04:05 UTC"
)

var errCopyRetryNotFinished = errors.New("the copy retry has not finished")

// receivedNotification is the default JSON body of a webhook notifier.
type receivedNotification struct {
	Heading string `json:"heading"`
	Message string `json:"message"`
}

func (n receivedNotification) getText() string {
	return n.Heading + "\n" + n.Message
}

type notificationInbox struct {
	mutex         sync.Mutex
	notifications []receivedNotification
}

func (inbox *notificationInbox) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	body, err := io.ReadAll(request.Body)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)

		return
	}

	var notification receivedNotification
	if err := json.Unmarshal(body, &notification); err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)

		return
	}

	inbox.mutex.Lock()
	inbox.notifications = append(inbox.notifications, notification)
	inbox.mutex.Unlock()
	writer.WriteHeader(http.StatusNoContent)
}

func (inbox *notificationInbox) getNotifications() []receivedNotification {
	inbox.mutex.Lock()
	defer inbox.mutex.Unlock()

	return append([]receivedNotification{}, inbox.notifications...)
}

// incidentDatabase backs up into the storages A and B in list order. Every notification of the
// failed category reaches failures, every one of the success category reaches recoveries.
type incidentDatabase struct {
	databaseID    uuid.UUID
	databaseName  string
	sourceName    string
	storageAID    uuid.UUID
	storageBID    uuid.UUID
	storageBProxy *apptest.TruncatingS3
	failures      *notificationInbox
	recoveries    *notificationInbox
}

type incidentStorages struct {
	storageAID uuid.UUID
	storageBID uuid.UUID
}

// newIncidentDatabase lists a local storage A and the MinIO bucket B, so a test can take B down.
func newIncidentDatabase(t *testing.T, tm team, server restoreServer) (incidentDatabase, apptest.StorageNamespace) {
	t.Helper()

	bucketB := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)

	return newIncidentDatabaseWith(t, tm, server, incidentStorages{
		storageAID: tm.createLocalStorage(t),
		storageBID: bucketB.StorageID,
	}), bucketB
}

func newIncidentDatabaseWith(
	t *testing.T,
	tm team,
	server restoreServer,
	listedStorages incidentStorages,
) incidentDatabase {
	t.Helper()

	sourceName := server.createSourceDatabase(t)
	databaseSettings := server.newDatabaseSettings(t, sourceName)
	createdDatabase := apptest.CreateDatabase(t, tm.owner, tm.workspace.Id, databaseSettings)
	database := incidentDatabase{
		databaseID:    createdDatabase.Id,
		databaseName:  createdDatabase.Name,
		sourceName:    sourceName,
		storageAID:    listedStorages.storageAID,
		storageBID:    listedStorages.storageBID,
		storageBProxy: nil,
		failures:      &notificationInbox{mutex: sync.Mutex{}, notifications: nil},
		recoveries:    &notificationInbox{mutex: sync.Mutex{}, notifications: nil},
	}

	notifierIDs := []uuid.UUID{
		createInboxNotifier(t, tm, database.failures, apiclient.NotificationCategoryBACKUPFAILED),
		createInboxNotifier(t, tm, database.recoveries, apiclient.NotificationCategoryBACKUPSUCCESS),
	}
	response, err := tm.owner.Client.UpdateDatabaseWithResponse(t.Context(), database.databaseID,
		apiclient.DatabaseUpdate{Name: database.databaseName, NotifierIds: notifierIDs, Settings: databaseSettings})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	database.saveList(t, tm, true, database.storageAID, database.storageBID)

	return database
}

func createInboxNotifier(
	t *testing.T,
	tm team,
	inbox *notificationInbox,
	category apiclient.NotificationCategory,
) uuid.UUID {
	t.Helper()

	endpoint := httptest.NewServer(inbox)
	t.Cleanup(endpoint.Close)

	var settings apiclient.NotifierSettings
	require.NoError(t, settings.FromWebhookNotifierSettings(apiclient.WebhookNotifierSettings{
		Type:               apiclient.WebhookNotifierSettingsTypeWEBHOOK,
		WebhookUrl:         endpoint.URL,
		WebhookMethod:      apiclient.WebhookNotifierSettingsWebhookMethodPOST,
		BodyTemplate:       nil,
		Headers:            []apiclient.WebhookHeader{},
		AcceptedCategories: []apiclient.NotificationCategory{category},
	}))

	return apptest.CreateNotifier(t, tm.owner, tm.workspace.Id, settings).Id
}

// saveList saves the storages in their order, with the BACKUP_FAILED trigger on or off.
func (d incidentDatabase) saveList(t *testing.T, tm team, isNotifyingOnFailure bool, storageIDs ...uuid.UUID) {
	t.Helper()

	settings := newLogicalBackupSettings()
	settings.NotificationTriggers = []apiclient.LogicalNotificationTrigger{}
	if isNotifyingOnFailure {
		settings.NotificationTriggers = []apiclient.LogicalNotificationTrigger{
			apiclient.LogicalNotificationTriggerBACKUPFAILED,
		}
	}

	response := updateBackupConfig(t, tm.owner, d.databaseID, apiclient.BackupConfigInput{
		IsBackupsEnabled: true,
		Storages:         apptest.ToStorageInputs(storageIDs...),
		Encryption:       apiclient.BackupEncryptionNONE,
		Settings:         fromLogicalBackupSettings(t, settings),
	})
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
}

// failCopyIntoB completes a backup in A and lets its copy fail once in the unavailable B. It
// returns the backup and the first failure the incident counts from.
func (d *incidentDatabase) failCopyIntoB(
	t *testing.T,
	tm team,
	bucketB apptest.StorageNamespace,
) (apiclient.LogicalBackup, time.Time) {
	t.Helper()

	completedBackup := completeRestorableBackup(t, tm.owner, d.databaseID)
	if d.storageBProxy == nil {
		d.storageBProxy = bucketB.RouteThroughTruncatingS3(t, tm.owner)
	}

	d.storageBProxy.DenyRequests()
	deliverCopyUntil(t, tm, completedBackup.Id, d.storageBID, apiclient.LogicalBackupCopyStatusFAILING)

	firstFailedAt, isOpen := d.getFirstFailedAt(t, tm, d.storageBID)
	require.True(t, isOpen, "the failed copy counts no write failure of B")

	return completedBackup, firstFailedAt
}

// retryCopyAfter moves the clock and waits until one more attempt of the copy has ended.
func retryCopyAfter(t *testing.T, tm team, backupID, storageID uuid.UUID, delay time.Duration) {
	t.Helper()

	previousAttemptCount := getCopyAttemptCount(t, tm, backupID, storageID)
	tm.app.Clock.Advance(delay)

	testwait.Until(t, "one more copy attempt ends", func(ctx context.Context) error {
		if err := tm.app.RunJobPassWithContext(ctx, logicalBackupCopyDeliveryJobName); err != nil {
			return err
		}

		isCopying := countRows(t, tm,
			"SELECT count(*) FROM backups_logical_copies WHERE backup_id = ? AND storage_id = ? AND status = 'COPYING'",
			backupID, storageID) > 0
		if isCopying || getCopyAttemptCount(t, tm, backupID, storageID) <= previousAttemptCount {
			return errCopyRetryNotFinished
		}

		return nil
	})
}

// checkIncidents runs one pass of the incident job and waits until its notifications are delivered.
func checkIncidents(t *testing.T, tm team) {
	t.Helper()

	tm.app.RunJobPass(t, storageWriteIncidentJobName)
	tm.app.WaitForNotificationDeliveries(t)
}

// getFirstFailedAt reads the first failure of the storage's incident, which the API does not return.
func (d incidentDatabase) getFirstFailedAt(t *testing.T, tm team, storageID uuid.UUID) (time.Time, bool) {
	t.Helper()

	var firstFailures []time.Time
	tm.app.QuerySQL(t, &firstFailures, `SELECT incident.first_failed_at FROM backups_storage_write_incidents incident
		JOIN backups_config_storages selection ON selection.id = incident.config_storage_id
		WHERE selection.database_id = ? AND selection.storage_id = ?`, d.databaseID, storageID)
	if len(firstFailures) == 0 {
		return time.Time{}, false
	}

	return firstFailures[0].UTC(), true
}

func (d incidentDatabase) countIncidents(t *testing.T, tm team) int {
	t.Helper()

	return countRows(t, tm, `SELECT count(*) FROM backups_storage_write_incidents incident
		JOIN backups_config_storages selection ON selection.id = incident.config_storage_id
		WHERE selection.database_id = ?`, d.databaseID)
}

func getStorageName(t *testing.T, tm team, storageID uuid.UUID) string {
	t.Helper()

	response, err := tm.owner.Client.GetStorageWithResponse(t.Context(), storageID)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	return response.JSON200.Name
}

func formatFirstFailure(firstFailedAt time.Time) string {
	return firstFailedAt.UTC().Format(firstFailureLayout)
}
