package backuping_test

import (
	"bytes"
	"net/http"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/modules/storages"
)

func TestPhysicalPrimaryStorageChange(t *testing.T) {
	t.Parallel()

	t.Run("completes a running full in the former primary storage after a reorder", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		firstStorageID := team.StorageID
		secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
		team.saveStorageList(t, firstStorageID, secondStorageID)

		manifest := team.App.HoldLocalWrites(t, apptest.BeforeRegistration, ".manifest")
		team.trigger(t, "full")
		team.App.RunJobPass(t, "backups_physical_scheduler")
		manifest.Wait(t)

		team.saveStorageList(t, secondStorageID, firstStorageID)
		manifest.Release()
		team.App.WaitForBackupRuns(t)

		backups := team.listBackups(t)
		require.Len(t, backups, 1)
		assert.Equal(t, "COMPLETED", backups[0].Status)
		assert.Equal(t, []backupCopyRow{
			{StorageID: firstStorageID.String(), Status: "STORED"},
			{StorageID: secondStorageID.String(), Status: "PENDING"},
		}, team.listBackupCopies(t, backups[0].ID, firstStorageID))
	})

	t.Run("continues the chain with an incremental in the new primary storage after a reorder", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		firstStorageID := team.StorageID
		secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
		team.saveStorageList(t, firstStorageID, secondStorageID)
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)

		team.saveStorageList(t, secondStorageID, firstStorageID)
		incremental := team.runBackup(t, "incremental")

		require.Equal(t, "COMPLETED", incremental.Status)
		require.NotNil(t, incremental.RootFullBackupID)
		assert.Equal(t, full.ID, *incremental.RootFullBackupID)
		assert.Equal(t, []backupCopyRow{
			{StorageID: secondStorageID.String(), Status: "STORED"},
			{StorageID: firstStorageID.String(), Status: "PENDING"},
		}, team.listBackupCopies(t, incremental.ID, secondStorageID))
	})

	t.Run("reads the parent manifest from the new primary storage after a reorder", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		firstStorageID := team.StorageID
		secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
		team.saveStorageList(t, firstStorageID, secondStorageID)
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)
		firstManifestFileName := team.storeBackupCopy(t, full.ID, firstStorageID, secondStorageID)

		team.saveStorageList(t, secondStorageID, firstStorageID)
		require.NoError(t, os.Remove(team.App.GetLocalStorageFilePath(firstManifestFileName)))
		incremental := team.runBackup(t, "incremental")

		require.Equal(t, "COMPLETED", incremental.Status)
		require.NotNil(t, incremental.RootFullBackupID)
		assert.Equal(t, full.ID, *incremental.RootFullBackupID)
	})

	t.Run("reads the parent manifest from the second storage when the primary copy does not open", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		firstStorageID := team.StorageID
		secondStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
		team.saveStorageList(t, firstStorageID, secondStorageID)
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)
		firstManifestFileName := team.storeBackupCopy(t, full.ID, firstStorageID, secondStorageID)

		require.NoError(t, os.Remove(team.App.GetLocalStorageFilePath(firstManifestFileName)))
		incremental := team.runBackup(t, "incremental")

		require.Equal(t, "COMPLETED", incremental.Status)
		require.NotNil(t, incremental.RootFullBackupID)
		assert.Equal(t, full.ID, *incremental.RootFullBackupID)
	})

	t.Run("reads the parent manifest from A and commits the incremental in C added at the front with pending "+
		"copies", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		firstStorageID := team.StorageID
		frontStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)

		team.saveStorageList(t, frontStorageID, firstStorageID)
		require.Equal(t, []backupCopyRow{
			{StorageID: firstStorageID.String(), Status: "STORED"},
			{StorageID: frontStorageID.String(), Status: "PENDING"},
		}, team.listBackupCopies(t, full.ID, firstStorageID))
		incremental := team.runBackup(t, "incremental")

		require.Equal(t, "COMPLETED", incremental.Status)
		require.NotNil(t, incremental.RootFullBackupID)
		assert.Equal(t, full.ID, *incremental.RootFullBackupID)
		assert.Equal(t, []backupCopyRow{
			{StorageID: frontStorageID.String(), Status: "STORED"},
			{StorageID: firstStorageID.String(), Status: "PENDING"},
		}, team.listBackupCopies(t, incremental.ID, frontStorageID))
	})

	t.Run("keeps a running incremental and the chain when a storage is appended", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		firstStorageID := team.StorageID
		appendedStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)

		manifest := holdBackupManifest(t, team)
		team.trigger(t, "incremental")
		team.App.RunJobPass(t, "backups_physical_scheduler")
		manifest.Wait(t)

		team.saveStorageList(t, firstStorageID, appendedStorageID)
		manifest.Release(t)
		team.App.WaitForBackupRuns(t)

		var incremental backupRow
		for _, listedBackup := range team.listBackups(t) {
			if listedBackup.Type == "INCREMENTAL" {
				incremental = listedBackup
			}
		}
		require.Equal(t, "COMPLETED", incremental.Status)
		assert.Equal(t, []backupCopyRow{
			{StorageID: firstStorageID.String(), Status: "STORED"},
			{StorageID: appendedStorageID.String(), Status: "PENDING"},
		}, team.listBackupCopies(t, incremental.ID, firstStorageID))

		next := team.runBackup(t, "auto")
		assert.Equal(t, "INCREMENTAL", next.Type)
		assert.Equal(t, "COMPLETED", next.Status)
		require.NotNil(t, next.RootFullBackupID)
		assert.Equal(t, full.ID, *next.RootFullBackupID)
	})
}

type backupCopyRow struct {
	StorageID string `gorm:"column:storage_id"`
	Status    string `gorm:"column:status"`
}

// saveStorageList saves the storage list in its order and keeps backups enabled. The first storage
// is the primary one.
func (team *backupTeam) saveStorageList(t *testing.T, storageIDs ...uuid.UUID) {
	t.Helper()
	backupConfig := apptest.GetBackupConfig(t, team.Owner, team.Database.Id)
	response, err := team.Owner.Client.UpdateBackupConfigWithResponse(
		t.Context(),
		team.Database.Id,
		apiclient.BackupConfigInput{
			IsBackupsEnabled: true,
			Storages:         apptest.ToStorageInputs(storageIDs...),
			Encryption:       backupConfig.Encryption,
			Settings:         backupConfig.Settings,
		},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)
}

// listBackupCopies lists the copies of a backup, the one in leadingStorageID first.
func (team *backupTeam) listBackupCopies(t *testing.T, backupID, leadingStorageID uuid.UUID) []backupCopyRow {
	t.Helper()

	var copies []backupCopyRow
	team.App.QuerySQL(t, &copies, `SELECT storage_id::text,status FROM backups_physical_copies
		WHERE backup_id=? ORDER BY storage_id=? DESC`, backupID, leadingStorageID)

	return copies
}

// storeBackupCopy stores the backup's pending copy in targetStorageID, as the copy worker does, from
// its copy in sourceStorageID, and returns the manifest file of the source copy.
func (team *backupTeam) storeBackupCopy(t *testing.T, backupID, sourceStorageID, targetStorageID uuid.UUID) string {
	t.Helper()

	var sourceCopy struct {
		FileName         string `gorm:"column:file_name"`
		ManifestFileName string `gorm:"column:manifest_file_name"`
	}
	team.App.QuerySQL(t, &sourceCopy, `SELECT file_name,manifest_file_name FROM backups_physical_copies
		WHERE backup_id=? AND storage_id=? AND status='STORED'`, backupID, sourceStorageID)
	require.NotEmpty(t, sourceCopy.FileName)

	copyFileName := "copy-" + uuid.NewString()
	for sourceFileName, copiedFileName := range map[string]string{
		sourceCopy.FileName:         copyFileName,
		sourceCopy.ManifestFileName: copyFileName + ".manifest",
	} {
		content, err := os.ReadFile(team.App.GetLocalStorageFilePath(sourceFileName))
		require.NoError(t, err)
		team.App.PublishStorageFile(
			t,
			storages.StoredFileReference{StorageID: targetStorageID, FileName: copiedFileName},
			bytes.NewReader(content),
		)
	}

	team.App.ExecuteSQL(t, `UPDATE backups_physical_copies
		SET status='STORED', file_name=?, manifest_file_name=?, stored_at=NOW()
		WHERE backup_id=? AND storage_id=?`, copyFileName, copyFileName+".manifest", backupID, targetStorageID)

	return sourceCopy.ManifestFileName
}
