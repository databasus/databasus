package instancebackups_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/modules/backups"
	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/users"
)

const (
	storageWriteIncidentJobName = "backups_storage_write_incidents"
	physicalCopyDeliveryJobName = "backups_physical_copy_delivery"
	incidentThreshold           = 15 * time.Minute
	incidentRepeatInterval      = 24 * time.Hour
	firstFailureLayout          = "2006-01-02 15:04:05 UTC"
)

var (
	errRecoveredCopyNotStored  = errors.New("the recovered copy is not stored yet")
	errRecoveredCopyNotFailing = errors.New("the recovered copy has not failed yet")
)

func TestRecoveredInstallation(t *testing.T) {
	t.Parallel()

	t.Run("shows root admin the completed recovery in the protection status", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t, apptest.WithPublishedRecovery())

		status := getStatus(t, owner.RootAdmin)

		require.NotNil(t, status.Recovery)
		assert.Equal(t, apiclient.InstanceRecoveryStatusCOMPLETED, status.Recovery.Status)
		assert.Equal(t, apiclient.InstanceRecoveryOriginSTARTUP, status.Recovery.Origin)
	})

	t.Run("refuses every session the recovered database held and lets the owner sign in again", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)

		owner.App.RunOnDatabase(t, users.NormalizeRecoveredState)

		readUser, err := owner.RootAdmin.Client.GetUserWithResponse(t.Context(), owner.RootAdmin.UserID)
		require.NoError(t, err)
		requireProblemCode(t, readUser.StatusCode(), readUser.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)
		signedInAgain := signInAgain(t, owner.App, owner.RootAdmin.Email)
		getStatus(t, signedInAgain)
	})

	t.Run("accepts Databasus backup settings changes right after a recovery", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t, apptest.WithPublishedRecovery())
		settings := owner.getSettings(t)
		settings.RetentionDays = 7

		response, err := owner.RootAdmin.Client.UpdateInstanceBackupSettingsWithResponse(t.Context(), settings)

		require.NoError(t, err)
		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Equal(t, 7, owner.getSettings(t).RetentionDays)
	})

	t.Run("ends the physical work and closes without notifications the storage write incidents a recovered "+
		"installation left and copies afterwards", func(t *testing.T) {
		t.Parallel()
		owner := newInstanceOwner(t)
		recovered := newRecoveredPhysicalWork(t, owner, false)

		normalizeRecoveredState(t, owner)

		var copyStatuses []string
		owner.App.QuerySQL(t, &copyStatuses,
			"SELECT status FROM backups_physical_copies WHERE backup_id = ? AND storage_id = ?",
			recovered.CompletedBackupID, recovered.SecondStorageID)
		assert.Equal(t, []string{"PENDING"}, copyStatuses)
		var runningBackupState struct {
			Status      string
			ErrorReason string
			CopyCount   int
		}
		owner.App.QuerySQL(t, &runningBackupState, `SELECT status, error_reason,
				(SELECT count(*) FROM backups_physical_copies WHERE backup_id = backups_physical.id) AS copy_count
			FROM backups_physical WHERE id = ?`, recovered.RunningBackupID)
		assert.Equal(t, "ERROR", runningBackupState.Status)
		assert.Equal(t, "APPLICATION_RESTART", runningBackupState.ErrorReason)
		assert.Zero(t, runningBackupState.CopyCount)
		var claimCount int
		owner.App.QuerySQL(t, &claimCount, "SELECT count(*) FROM backups_physical_wal_segments WHERE id = ?",
			recovered.WalClaimID)
		assert.Zero(t, claimCount)
		var incidentCount int
		owner.App.QuerySQL(t, &incidentCount, "SELECT count(*) FROM backups_storage_write_incidents")
		assert.Zero(t, incidentCount)

		testwait.Until(t, "the recovered copy is stored", func(ctx context.Context) error {
			if err := owner.App.RunJobPassWithContext(ctx, physicalCopyDeliveryJobName); err != nil {
				return err
			}

			var storedStatuses []string
			owner.App.QuerySQL(t, &storedStatuses,
				"SELECT status FROM backups_physical_copies WHERE backup_id = ? AND storage_id = ?",
				recovered.CompletedBackupID, recovered.SecondStorageID)
			if len(storedStatuses) != 1 || storedStatuses[0] != "STORED" {
				return fmt.Errorf("%w: %v", errRecoveredCopyNotStored, storedStatuses)
			}

			return nil
		})
		owner.App.WaitForBackupRuns(t)
		owner.App.Clock.Advance(incidentRepeatInterval)
		checkIncidents(t, owner)
		assert.Empty(t, recovered.Notifications.getMessages())
	})

	t.Run("opens a new incident 15 minutes after the first failure since the recovery when B still refuses",
		func(t *testing.T) {
			t.Parallel()
			owner := newInstanceOwner(t)
			recovered := newRecoveredPhysicalWork(t, owner, true)
			owner.App.Clock.Advance(incidentRepeatInterval + time.Hour)
			normalizeRecoveredState(t, owner)

			newFailureAt := owner.App.Clock.Now().UTC()
			failRecoveredCopy(t, owner, recovered)
			firstFailedAt := recovered.getFirstFailedAt(t, owner)
			require.WithinDuration(t, newFailureAt, firstFailedAt, time.Millisecond)
			owner.App.Clock.Set(firstFailedAt.Add(incidentThreshold - time.Minute))
			checkIncidents(t, owner)
			assert.Empty(t, recovered.Notifications.getMessages())
			owner.App.Clock.Set(firstFailedAt.Add(incidentThreshold))
			checkIncidents(t, owner)

			incidentNotifications := recovered.Notifications.getMessages()
			require.Len(t, incidentNotifications, 1)
			assert.Contains(t, incidentNotifications[0], "does not accept backups")
			assert.Contains(t, incidentNotifications[0], firstFailedAt.Format(firstFailureLayout))
		})
}

// normalizeRecoveredState runs the normalization a recovered installation goes through at the
// application clock's time, before its modules work on the recovered rows.
func normalizeRecoveredState(t *testing.T, owner instanceOwner) {
	t.Helper()

	owner.App.RunOnDatabase(t, func(ctx context.Context, db *gorm.DB) error {
		return backups.NormalizeRecoveredState(ctx, db, owner.App.Clock.Now().UTC())
	})
}

// failRecoveredCopy runs the copy delivery until B has refused the recovered copy and the refusal
// is counted.
func failRecoveredCopy(t *testing.T, owner instanceOwner, recovered recoveredPhysicalWork) {
	t.Helper()

	testwait.Until(t, "the recovered copy fails in B", func(ctx context.Context) error {
		if err := owner.App.RunJobPassWithContext(ctx, physicalCopyDeliveryJobName); err != nil {
			return err
		}

		var failedCopyCount int
		owner.App.QuerySQL(t, &failedCopyCount, `SELECT count(*) FROM backups_physical_copies
			WHERE backup_id = ? AND storage_id = ? AND status = 'PENDING' AND last_failed_at IS NOT NULL`,
			recovered.CompletedBackupID, recovered.SecondStorageID)
		if failedCopyCount == 0 {
			return errRecoveredCopyNotFailing
		}

		return nil
	})
	owner.App.WaitForBackupRuns(t)
}

func checkIncidents(t *testing.T, owner instanceOwner) {
	t.Helper()

	owner.App.RunJobPass(t, storageWriteIncidentJobName)
	owner.App.WaitForNotificationDeliveries(t)
}

// getFirstFailedAt reads the first failure of B's incident, which the API does not return.
func (r recoveredPhysicalWork) getFirstFailedAt(t *testing.T, owner instanceOwner) time.Time {
	t.Helper()

	var firstFailures []time.Time
	owner.App.QuerySQL(t, &firstFailures, `SELECT incident.first_failed_at FROM backups_storage_write_incidents incident
		JOIN backups_config_storages selection ON selection.id = incident.config_storage_id
		WHERE selection.database_id = ? AND selection.storage_id = ?`, r.DatabaseID, r.SecondStorageID)
	require.Len(t, firstFailures, 1, "B has no incident after its refusal")

	return firstFailures[0].UTC()
}

// recoveredPhysicalWork is the physical work of a recovered installation. Every notification of
// its database reaches Notifications.
type recoveredPhysicalWork struct {
	DatabaseID        uuid.UUID
	SecondStorageID   uuid.UUID
	CompletedBackupID uuid.UUID
	RunningBackupID   uuid.UUID
	WalClaimID        uuid.UUID
	Notifications     *webhookInbox
}

// newRecoveredPhysicalWork leaves a physical database the way a stopped instance leaves it in its
// backup: a copy of a completed full in the middle of an attempt, a full still running with the copy
// it writes, a notified write incident in each storage of its list, and a WAL segment claimed but
// never committed. The list's second storage B refuses every write when isSecondStorageRefusing is
// set. The config notifies on BACKUP_FAILED.
func newRecoveredPhysicalWork(t *testing.T, owner instanceOwner, isSecondStorageRefusing bool) recoveredPhysicalWork {
	t.Helper()

	workspace := apptest.CreateWorkspace(t, owner.RootAdmin, "Recovered physical work")
	firstStorageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
	secondStorageID := owner.App.CreateLocalStorage(t, owner.RootAdmin, workspace.Id)
	if isSecondStorageRefusing {
		secondStorageID = createRefusingStorage(t, owner.RootAdmin, workspace.Id)
	}
	databaseID := owner.App.InsertPhysicalDatabase(t, workspace.Id)
	savePhysicalStorageList(t, owner.RootAdmin, databaseID, firstStorageID, secondStorageID)
	notifications := &webhookInbox{mutex: sync.Mutex{}, messages: nil}
	owner.App.AttachNotifierToDatabase(t, apptest.NotifierAttachment{
		DatabaseID: databaseID,
		NotifierID: createInboxNotifier(t, owner.RootAdmin, workspace.Id, notifications),
	})

	completedBackupID := uuid.New()
	fileName := "recovered-full-" + completedBackupID.String()
	manifestFileName := fileName + ".manifest"
	for _, storedFileName := range []string{fileName, manifestFileName} {
		owner.App.PublishStorageFile(
			t,
			storages.StoredFileReference{StorageID: firstStorageID, FileName: storedFileName},
			bytes.NewReader([]byte("content of "+storedFileName)),
		)
	}
	owner.App.InsertPhysicalFullBackup(t, apptest.PhysicalFullBackupSeed{
		ID: completedBackupID, DatabaseID: databaseID, StorageID: firstStorageID, Status: "COMPLETED",
		FileName: &fileName, ManifestFileName: &manifestFileName, StartLSN: new("0/0"), StopLSN: new("0/2000000"),
	})
	owner.App.ExecuteSQL(t, `INSERT INTO backups_physical_copies
			(backup_id, storage_id, config_storage_id, file_name, manifest_file_name, status, attempt_count,
				next_attempt_at, created_at)
		SELECT ?, storage_id, id, '', '', 'COPYING', 1, ?, ? FROM backups_config_storages
		WHERE database_id = ? AND storage_id = ?`,
		completedBackupID, owner.App.Clock.Now(), owner.App.Clock.Now(), databaseID, secondStorageID)

	runningBackup := owner.App.InsertPhysicalFullBackup(t, apptest.PhysicalFullBackupSeed{
		DatabaseID: databaseID, StorageID: firstStorageID, Status: "IN_PROGRESS", StartLSN: new("0/2000000"),
		FileName: new("running-full-" + uuid.NewString()),
	})
	owner.App.ExecuteSQL(t, `INSERT INTO backups_storage_write_incidents
			(config_storage_id, first_failed_at, last_failed_at, last_notified_at, failed_writes)
		SELECT id, ?, ?, ?, ARRAY['WAL_SEGMENT'] FROM backups_config_storages WHERE database_id = ?`,
		owner.App.Clock.Now(), owner.App.Clock.Now(), owner.App.Clock.Now(), databaseID)

	walClaim := owner.App.InsertPhysicalWalSegment(t, apptest.PhysicalWalSegmentSeed{
		DatabaseID: databaseID, StorageID: firstStorageID, WalFilename: "000000010000000000000003",
		StartLSN: "0/3000000", EndLSN: "0/4000000",
	})

	return recoveredPhysicalWork{
		DatabaseID:        databaseID,
		SecondStorageID:   secondStorageID,
		CompletedBackupID: completedBackupID,
		RunningBackupID:   runningBackup.ID,
		WalClaimID:        walClaim.ID,
		Notifications:     notifications,
	}
}

func createRefusingStorage(t *testing.T, session apptest.Session, workspaceID uuid.UUID) uuid.UUID {
	t.Helper()

	var settings apiclient.StorageSettings
	require.NoError(t, settings.FromS3StorageSettings(apiclient.S3StorageSettings{
		Type:        apiclient.S3StorageSettingsTypeS3,
		S3Bucket:    "backups",
		S3Region:    new("us-east-1"),
		S3Endpoint:  new(apptest.StartDenyingS3(t)),
		S3AccessKey: new("test-access"),
		S3SecretKey: new("test-secret"),
	}))

	return apptest.CreateStorage(t, session, workspaceID, settings).Id
}

// webhookInbox collects the text of every notification a webhook notifier delivers.
type webhookInbox struct {
	mutex    sync.Mutex
	messages []string
}

func (inbox *webhookInbox) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	body, err := io.ReadAll(request.Body)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)

		return
	}

	inbox.mutex.Lock()
	inbox.messages = append(inbox.messages, string(body))
	inbox.mutex.Unlock()
	writer.WriteHeader(http.StatusNoContent)
}

func (inbox *webhookInbox) getMessages() []string {
	inbox.mutex.Lock()
	defer inbox.mutex.Unlock()

	return append([]string{}, inbox.messages...)
}

func createInboxNotifier(
	t *testing.T,
	session apptest.Session,
	workspaceID uuid.UUID,
	inbox *webhookInbox,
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
		AcceptedCategories: []apiclient.NotificationCategory{apiclient.NotificationCategoryALL},
	}))

	return apptest.CreateNotifier(t, session, workspaceID, settings).Id
}

func savePhysicalStorageList(t *testing.T, session apptest.Session, databaseID uuid.UUID, storageIDs ...uuid.UUID) {
	t.Helper()

	config := apptest.GetBackupConfig(t, session, databaseID)
	settings, err := config.Settings.AsPhysicalBackupSettings()
	require.NoError(t, err)
	settings.FullBackupSchedule = apiclient.Schedule{Type: apiclient.ScheduleTypeDAILY, TimeOfDay: new("04:00")}
	settings.IncrementalBackupSchedule = &apiclient.Schedule{Type: apiclient.ScheduleTypeHOURLY}
	settings.NotificationTriggers = []apiclient.NotificationTrigger{apiclient.NotificationTriggerBACKUPFAILED}
	var backupSettings apiclient.BackupSettings
	require.NoError(t, backupSettings.FromPhysicalBackupSettings(settings))

	response, err := session.Client.UpdateBackupConfigWithResponse(t.Context(), databaseID, apiclient.BackupConfigInput{
		IsBackupsEnabled: true,
		Storages:         apptest.ToStorageInputs(storageIDs...),
		Encryption:       apiclient.BackupEncryptionNONE,
		Settings:         backupSettings,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)
}
