package restoring_test

import (
	"bytes"
	"net/http"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/modules/storages"
)

// saveStorageList saves the storages in their order, the first being the primary one. An empty list
// clears it.
func (catalog *catalogFixture) saveStorageList(t *testing.T, storageIDs ...uuid.UUID) {
	t.Helper()

	response := catalog.trySaveStorageList(t, storageIDs...)
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)
}

func (catalog *catalogFixture) trySaveStorageList(
	t *testing.T,
	storageIDs ...uuid.UUID,
) *apiclient.UpdateBackupConfigResponse {
	t.Helper()

	return catalog.sendStorageList(t, catalog.newStorageListInput(t, storageIDs...))
}

// newStorageListInput reads the config and keeps its settings, so a test can send the save alone.
func (catalog *catalogFixture) newStorageListInput(t *testing.T, storageIDs ...uuid.UUID) apiclient.BackupConfigInput {
	t.Helper()

	config := apptest.GetBackupConfig(t, catalog.Owner, catalog.DatabaseID)
	settings, err := config.Settings.AsPhysicalBackupSettings()
	require.NoError(t, err)
	settings.FullBackupSchedule = apiclient.Schedule{Type: apiclient.ScheduleTypeDAILY, TimeOfDay: new("04:00")}
	settings.IncrementalBackupSchedule = &apiclient.Schedule{Type: apiclient.ScheduleTypeHOURLY}
	var backupSettings apiclient.BackupSettings
	require.NoError(t, backupSettings.FromPhysicalBackupSettings(settings))

	return apiclient.BackupConfigInput{
		IsBackupsEnabled: len(storageIDs) > 0,
		Storages:         apptest.ToStorageInputs(storageIDs...),
		Encryption:       apiclient.BackupEncryptionNONE,
		Settings:         backupSettings,
	}
}

func (catalog *catalogFixture) sendStorageList(
	t *testing.T,
	input apiclient.BackupConfigInput,
) *apiclient.UpdateBackupConfigResponse {
	t.Helper()

	response, err := catalog.Owner.Client.UpdateBackupConfigWithResponse(t.Context(), catalog.DatabaseID, input)
	require.NoError(t, err)

	return response
}

// copyBackupTo stores a copy of the backup's archive and manifest in the storage, as the copy worker
// does, and returns the copy's archive name.
func (catalog *catalogFixture) copyBackupTo(
	t *testing.T,
	backupID uuid.UUID,
	sourceFileName string,
	storageID uuid.UUID,
) string {
	t.Helper()

	copyFileName := "copy-" + uuid.NewString()
	catalog.copyStoredFile(
		t,
		sourceFileName,
		storages.StoredFileReference{StorageID: storageID, FileName: copyFileName},
	)
	catalog.copyStoredFile(t, sourceFileName+".manifest",
		storages.StoredFileReference{StorageID: storageID, FileName: copyFileName + ".manifest"})
	catalog.App.InsertPhysicalBackupCopy(t, apptest.PhysicalArtifactCopySeed{
		ArtifactID: backupID, DatabaseID: catalog.DatabaseID, StorageID: storageID, FileName: copyFileName,
	})

	return copyFileName
}

func (catalog *catalogFixture) copyWalTo(t *testing.T, segment *apptest.PhysicalWalSegmentSeed, storageID uuid.UUID) {
	t.Helper()

	copyFileName := "copy-" + uuid.NewString()
	catalog.copyStoredFile(
		t,
		*segment.FileName,
		storages.StoredFileReference{StorageID: storageID, FileName: copyFileName},
	)
	catalog.App.InsertPhysicalWalSegmentCopy(t, apptest.PhysicalArtifactCopySeed{
		ArtifactID: segment.ID, DatabaseID: catalog.DatabaseID, StorageID: storageID, FileName: copyFileName,
	})
}

// copyStoredFile reads the file from the local storages, which keep every file in one folder.
func (catalog *catalogFixture) copyStoredFile(
	t *testing.T,
	sourceFileName string,
	target storages.StoredFileReference,
) {
	t.Helper()

	content, err := os.ReadFile(catalog.App.GetLocalStorageFilePath(sourceFileName))
	require.NoError(t, err)
	catalog.App.PublishStorageFile(t, target, bytes.NewReader(content))
}
