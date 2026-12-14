package backuping_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSavePhysicalBackupConfigStorages(t *testing.T) {
	t.Parallel()

	t.Run("plans a copy of a running FULL in a storage added during it once the FULL completes", func(t *testing.T) {
		t.Parallel()
		team := newBackupTeam(t, backupTeamSpec{})
		firstStorageID := team.StorageID
		addedStorageID := team.App.CreateLocalStorage(t, team.Owner, team.Database.WorkspaceId)
		manifest := holdBackupManifest(t, team)
		team.trigger(t, "full")
		team.App.RunJobPass(t, "backups_physical_scheduler")
		manifest.Wait(t)

		team.saveStorageList(t, firstStorageID, addedStorageID)
		manifest.Release(t)
		team.App.WaitForBackupRuns(t)

		backups := team.listBackups(t)
		require.Len(t, backups, 1)
		assert.Equal(t, "COMPLETED", backups[0].Status)
		assert.Equal(t, []backupCopyRow{
			{StorageID: firstStorageID.String(), Status: "STORED"},
			{StorageID: addedStorageID.String(), Status: "PENDING"},
		}, team.listBackupCopies(t, backups[0].ID, firstStorageID))
	})
}
