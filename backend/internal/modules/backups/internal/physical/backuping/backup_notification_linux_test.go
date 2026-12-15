package backuping

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"databasus-backend/internal/modules/backups/internal/config"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/databases"
)

func TestClassifyBackupNotification(t *testing.T) {
	for _, backupKind := range []string{"full", "incremental"} {
		t.Run(backupKind, func(t *testing.T) {
			for _, testCase := range []struct {
				name            string
				status          catalog.BackupStatus
				expectedTrigger config.NotificationTrigger
				headingFragment string
			}{
				{"returns a success notification when the backup completes", catalog.BackupStatusCompleted, config.NotificationTriggerBackupSuccess, "completed"},
				{"returns a failure notification when the backup fails", catalog.BackupStatusError, config.NotificationTriggerBackupFailed, "failed"},
				{"returns a chain notification when the chain breaks", catalog.BackupStatusChainBroken, config.NotificationTriggerChainBroken, "chain-broken"},
				{"returns no notification when the backup is in progress", catalog.BackupStatusInProgress, "", ""},
				{"returns no notification when the backup is canceled", catalog.BackupStatusCanceled, "", ""},
			} {
				t.Run(testCase.name, func(t *testing.T) {
					backupID := uuid.New()
					spec := backupNotificationSpec{
						Database:      databases.Database{Name: "orders"},
						WorkspaceName: "Production",
						BackupResult: Result{
							BackupSizeMb:     12.5,
							BackupDurationMs: 999,
							ErrorMessage:     "source unavailable",
						},
						Backup: &catalog.Backup{
							Kind: catalog.BackupKindFull, ID: backupID, Status: testCase.status,
							ErrorReason: new(catalog.BackupErrorPgBasebackupFailed),
						},
					}
					if backupKind == "incremental" {
						spec.Backup.Kind = catalog.BackupKindIncremental
					}
					trigger, heading, message := classifyBackupNotificationSpec(spec)

					assert.Equal(t, testCase.expectedTrigger, trigger)
					if testCase.expectedTrigger == "" {
						assert.Empty(t, heading)
						assert.Empty(t, message)
					} else {
						assert.Contains(t, heading, testCase.headingFragment)
						assert.Contains(t, heading, "orders")
						assert.Contains(t, heading, "Production")
						assert.Contains(t, message, backupID.String())
					}
				})
			}
		})
	}

	t.Run("names the storage with its redacted error", func(t *testing.T) {
		const (
			accessKey = "AKIACLASSIFYLEAK"
			signature = "classifySignature"
			headerKey = "AKIACLASSIFYHEADER"
		)
		storageErr := errors.New(
			"access denied for https://bucket.example.com/backup?X-Amz-Credential=" + //nolint:err113 // A provider error the test builds.
				accessKey + "%2F20261128&X-Amz-Signature=" + signature + " with Authorization: AWS4-HMAC-SHA256 Credential=" + headerKey + "/20261128/us-east-1/s3/aws4_request, SignedHeaders=host;x-amz-date, Signature=0c4fsignedheader",
		)

		for _, testCase := range []struct {
			name           string
			kind           catalog.BackupKind
			reason         catalog.BackupErrorReason
			failedStorages []string
		}{
			{
				"names the storage when it refuses the archive", catalog.BackupKindFull,
				catalog.BackupErrorStorageUploadFailed,
				[]string{"Primary S3"},
			},
			{
				"names the storages when none returns the parent manifest", catalog.BackupKindIncremental,
				catalog.BackupErrorStorageReadFailed,
				[]string{"Former S3", "Archive SFTP"},
			},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				trigger, _, message := classifyBackupNotificationSpec(backupNotificationSpec{
					Database:      databases.Database{Name: "orders"},
					WorkspaceName: "Production",
					BackupResult: Result{
						ErrorMessage:   "save to storage: " + storageErr.Error(),
						StorageFailure: &StorageFailure{StorageIDs: nil, Err: storageErr},
					},
					Backup: &catalog.Backup{
						Kind: testCase.kind, ID: uuid.New(), Status: catalog.BackupStatusError,
						ErrorReason: &testCase.reason,
					},
					FailedStorageNames: testCase.failedStorages,
				})

				assert.Equal(t, config.NotificationTriggerBackupFailed, trigger)
				for _, storageName := range testCase.failedStorages {
					assert.Contains(t, message, `"`+storageName+`"`)
				}
				assert.Contains(t, message, "access denied")
				for _, secret := range []string{accessKey, signature, headerKey} {
					assert.NotContains(t, message, secret)
				}
			})
		}
	})
}
