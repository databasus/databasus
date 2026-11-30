package apptest

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	apiclient "databasus-backend/internal/lib/apiclient"
)

// GetBackupConfig reads the backup config of the database through the API and fails the test unless
// the read succeeds.
func GetBackupConfig(tb testing.TB, member Session, databaseID uuid.UUID) apiclient.BackupConfig {
	tb.Helper()

	response, err := member.Client.GetBackupConfigWithResponse(tb.Context(), databaseID)
	if err != nil {
		tb.Fatalf("get the backup config: %v", err)
	}

	if response.StatusCode() != http.StatusOK {
		tb.Fatalf("get the backup config answered %d: %s", response.StatusCode(), response.Body)
	}

	return *response.JSON200
}

// SaveBackupConfigWithStorage saves the database's backup config as read, with backups on and the
// storage named, through the API, and fails the test unless the save succeeds.
func SaveBackupConfigWithStorage(tb testing.TB, member Session, use StorageUse) apiclient.BackupConfig {
	tb.Helper()

	return SaveBackupConfigWithStorages(tb, member, use.DatabaseID, use.StorageID)
}

// SaveBackupConfigWithStorages saves the database's backup config as read, with backups on and the
// storages listed in order, through the API, and fails the test unless the save succeeds. Without a
// storage it clears the list.
func SaveBackupConfigWithStorages(
	tb testing.TB,
	member Session,
	databaseID uuid.UUID,
	storageIDs ...uuid.UUID,
) apiclient.BackupConfig {
	tb.Helper()

	readConfig := GetBackupConfig(tb, member, databaseID)

	response, err := member.Client.UpdateBackupConfigWithResponse(tb.Context(), databaseID,
		apiclient.BackupConfigInput{
			IsBackupsEnabled: true,
			Storages:         ToStorageInputs(storageIDs...),
			Encryption:       readConfig.Encryption,
			Settings:         readConfig.Settings,
		})
	if err != nil {
		tb.Fatalf("save the backup config: %v", err)
	}

	if response.StatusCode() != http.StatusOK {
		tb.Fatalf("save the backup config answered %d: %s", response.StatusCode(), response.Body)
	}

	return *response.JSON200
}

func ToStorageInputs(storageIDs ...uuid.UUID) []apiclient.BackupConfigStorageInput {
	storageInputs := make([]apiclient.BackupConfigStorageInput, 0, len(storageIDs))
	for _, storageID := range storageIDs {
		storageInputs = append(storageInputs, apiclient.BackupConfigStorageInput{
			StorageId: storageID,
		})
	}

	return storageInputs
}

func GetStorageIDs(backupConfig apiclient.BackupConfig) []uuid.UUID {
	storageIDs := make([]uuid.UUID, 0, len(backupConfig.Storages))
	for _, configStorage := range backupConfig.Storages {
		storageIDs = append(storageIDs, configStorage.StorageId)
	}

	return storageIDs
}

func GetPrimaryStorageID(backupConfig apiclient.BackupConfig) *uuid.UUID {
	if len(backupConfig.Storages) == 0 {
		return nil
	}

	return &backupConfig.Storages[0].StorageId
}

func GetCopyStorageIDs(backup apiclient.LogicalBackup) []uuid.UUID {
	storageIDs := make([]uuid.UUID, 0, len(backup.Copies))
	for _, backupCopy := range backup.Copies {
		storageIDs = append(storageIDs, backupCopy.StorageId)
	}

	return storageIDs
}

func GetStorageInputs(backupConfig apiclient.BackupConfig) []apiclient.BackupConfigStorageInput {
	return ToStorageInputs(GetStorageIDs(backupConfig)...)
}

func ToOptionalStorageInputs(storageID *uuid.UUID) []apiclient.BackupConfigStorageInput {
	if storageID == nil {
		return []apiclient.BackupConfigStorageInput{}
	}

	return ToStorageInputs(*storageID)
}
