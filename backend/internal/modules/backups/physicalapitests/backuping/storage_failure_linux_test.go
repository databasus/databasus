package backuping_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testwait"
)

// archiveHoldPastSourceStallLimit outlasts the 60-second limit on a silent pg_basebackup and the
// server's default wal_sender_timeout, while staying far below the limit on one storage write.
const archiveHoldPastSourceStallLimit = 75 * time.Second

// seedIncompressibleData makes the archive span several 16 MiB parts, so the storage holds a part
// while pg_basebackup still has data to send.
func (team *backupTeam) seedIncompressibleData(t *testing.T, sizeMiB int) {
	t.Helper()
	source := team.openSource(t)

	_, err := source.Exec(t.Context(), "CREATE TABLE incompressible_rows (payload BYTEA NOT NULL)")
	require.NoError(t, err)

	_, err = source.Exec(t.Context(), "ALTER TABLE incompressible_rows ALTER COLUMN payload SET STORAGE EXTERNAL")
	require.NoError(t, err)

	_, err = source.Exec(
		t.Context(),
		`INSERT INTO incompressible_rows
		 SELECT (SELECT string_agg(decode(md5(random()::text || row_number || chunk), 'hex'), ''::bytea)
		         FROM generate_series(1, 65536) AS chunk)
		 FROM generate_series(1, $1) AS row_number`,
		sizeMiB,
	)
	require.NoError(t, err)
}

func getFailMessage(backup backupRow) string {
	if backup.FailMessage == nil {
		return ""
	}

	return *backup.FailMessage
}

func waitForHeldUpload(t *testing.T, heldUploads apptest.HeldStorageUploads) time.Time {
	t.Helper()
	var heldAt time.Time

	testwait.Until(t, "the storage holds an upload of the archive", func(context.Context) error {
		select {
		case <-heldUploads.Started:
			heldAt = time.Now()
			return nil
		default:
			return errors.New("no upload is held yet")
		}
	})

	return heldAt
}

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

	// Issue #948: one slow S3 part upload ended a multi-hour FULL as a network stall.
	t.Run("completes a full when the storage holds its archive upload for longer than a minute", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		bucket := apptest.CreateStorageNamespace(t, team.Owner, team.Database.WorkspaceId)
		team.StorageID = bucket.StorageID
		apptest.SaveBackupConfigWithStorage(t, team.Owner,
			apptest.StorageUse{DatabaseID: team.Database.Id, StorageID: team.StorageID})
		team.seedIncompressibleData(t, 40)
		heldUploads := bucket.HoldUploads(t, team.Owner, team.Database.Id.String()+"-")

		earlierBackupIDs := team.startBackup(t, "full")
		heldAt := waitForHeldUpload(t, heldUploads)

		testwait.Within(2*archiveHoldPastSourceStallLimit).Until(
			t,
			"the storage holds the archive past the source stall limit",
			func(context.Context) error {
				if heldFor := time.Since(heldAt); heldFor < archiveHoldPastSourceStallLimit {
					return fmt.Errorf("the archive is held for %s", heldFor)
				}

				return nil
			},
		)
		heldUploads.Release()
		full := team.waitForNewTerminalBackup(t, earlierBackupIDs)

		require.Equal(t, "COMPLETED", full.Status, "fail message: %s", getFailMessage(full))
		team.assertNoRunningBackup(t)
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
