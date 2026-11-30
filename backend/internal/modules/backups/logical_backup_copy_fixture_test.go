package backups_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testwait"
)

const logicalBackupCopyDeliveryJobName = "backups_logical_copy_delivery"

var (
	errCopyNotInStatus   = errors.New("the copy has not reached the status")
	errUploadNotCanceled = errors.New("the held upload is still running")
)

// The second storage is a MinIO bucket, so a test can make it fail or hold its uploads.
type copiedDatabase struct {
	databaseID       uuid.UUID
	sourceName       string
	primaryStorageID uuid.UUID
	bucket           apptest.StorageNamespace
}

func newCopiedDatabase(
	t *testing.T,
	tm team,
	server restoreServer,
	encryption apiclient.BackupEncryption,
) copiedDatabase {
	t.Helper()

	sourceName := server.createSourceDatabase(t)
	createdDatabase := apptest.CreateDatabase(t, tm.owner, tm.workspace.Id, server.newDatabaseSettings(t, sourceName))
	database := copiedDatabase{
		databaseID:       createdDatabase.Id,
		sourceName:       sourceName,
		primaryStorageID: tm.createLocalStorage(t),
		bucket:           apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id),
	}

	saveStorageList(t, tm, database.databaseID, encryption, database.listInputs())

	return database
}

func (d copiedDatabase) listInputs() []apiclient.BackupConfigStorageInput {
	return apptest.ToStorageInputs(d.primaryStorageID, d.bucket.StorageID)
}

func saveStorageList(
	t *testing.T,
	tm team,
	databaseID uuid.UUID,
	encryption apiclient.BackupEncryption,
	storageInputs []apiclient.BackupConfigStorageInput,
) apiclient.BackupConfig {
	t.Helper()

	response := requestStorageListSave(t, tm, databaseID, encryption, storageInputs)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	return *response.JSON200
}

func requestStorageListSave(
	t *testing.T,
	tm team,
	databaseID uuid.UUID,
	encryption apiclient.BackupEncryption,
	storageInputs []apiclient.BackupConfigStorageInput,
) *apiclient.UpdateBackupConfigResponse {
	t.Helper()

	return updateBackupConfig(t, tm.owner, databaseID, apiclient.BackupConfigInput{
		IsBackupsEnabled: true,
		Storages:         storageInputs,
		Encryption:       encryption,
		Settings:         fromLogicalBackupSettings(t, newLogicalBackupSettings()),
	})
}

func getCopyStatuses(
	t *testing.T,
	session apptest.Session,
	backupID uuid.UUID,
) map[uuid.UUID]apiclient.LogicalBackupCopyStatus {
	t.Helper()

	statuses := map[uuid.UUID]apiclient.LogicalBackupCopyStatus{}
	for _, backupCopy := range requestLogicalBackup(t, session, backupID).JSON200.Copies {
		statuses[backupCopy.StorageId] = backupCopy.Status
	}

	return statuses
}

func deliverCopyUntil(
	t *testing.T,
	tm team,
	copiedBackup uuid.UUID,
	storageID uuid.UUID,
	status apiclient.LogicalBackupCopyStatus,
) {
	t.Helper()

	testwait.Until(t, "the copy becomes "+string(status), func(ctx context.Context) error {
		if err := tm.app.RunJobPassWithContext(ctx, logicalBackupCopyDeliveryJobName); err != nil {
			return err
		}

		currentStatus, isListed := getCopyStatuses(t, tm.owner, copiedBackup)[storageID]
		if !isListed || currentStatus != status {
			return fmt.Errorf("%w: %s", errCopyNotInStatus, currentStatus)
		}

		return nil
	})
}

func getStoredCopyFileName(t *testing.T, tm team, backupID, storageID uuid.UUID) string {
	t.Helper()

	var fileNames []string
	tm.app.QuerySQL(t, &fileNames,
		"SELECT file_name FROM backups_logical_copies WHERE backup_id = ? AND storage_id = ? AND status = 'STORED'",
		backupID, storageID)
	require.Len(t, fileNames, 1)

	return fileNames[0]
}

func readBucketObject(t *testing.T, bucket apptest.StorageNamespace, fileName string) []byte {
	t.Helper()

	object, err := bucket.Client.GetObject(t.Context(), bucket.Bucket, fileName, minio.GetObjectOptions{})
	require.NoError(t, err)
	defer func() {
		_ = object.Close()
	}()

	content, err := io.ReadAll(object)
	require.NoError(t, err)

	return content
}

func listBucketObjects(t *testing.T, bucket apptest.StorageNamespace) []string {
	t.Helper()

	var objectNames []string
	for object := range bucket.Client.ListObjects(t.Context(), bucket.Bucket, minio.ListObjectsOptions{Recursive: true}) {
		require.NoError(t, object.Err)
		objectNames = append(objectNames, object.Key)
	}

	return objectNames
}

func listPendingDeletionFileNames(t *testing.T, tm team, storageID uuid.UUID) []string {
	t.Helper()

	var fileNames []string
	tm.app.QuerySQL(t, &fileNames,
		"SELECT file_name FROM storages_pending_file_deletions WHERE storage_id = ? ORDER BY file_name", storageID)

	return fileNames
}

func countCopyRows(t *testing.T, tm team, backupID uuid.UUID) int {
	t.Helper()

	return countRows(t, tm, "SELECT count(*) FROM backups_logical_copies WHERE backup_id = ?", backupID)
}

// The upload stays held until the test ends, so only an interruption by Databasus ends it.
func waitUntilUploadCanceled(t *testing.T, heldUpload apptest.HeldStorageUpload) {
	t.Helper()

	testwait.Until(t, "the held copy upload is interrupted", func(context.Context) error {
		select {
		case <-heldUpload.Canceled:
			return nil
		default:
			return errUploadNotCanceled
		}
	})
}
