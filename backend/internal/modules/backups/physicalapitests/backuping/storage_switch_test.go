package backuping_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
)

func TestTransferPhysicalBackupStorage(t *testing.T) {
	t.Parallel()

	t.Run("rejects a local archive when a transfer wins before registration", func(t *testing.T) {
		t.Parallel()
		team := newBackupTeam(t, backupTeamSpec{})
		peer := team.App.StartConcurrentInstance(t)
		owner := team.Owner
		owner.Client = peer.NewSessionClient(t, owner.Token)
		workspace := apptest.CreateWorkspace(t, owner, "Transferred backups")
		target := peer.CreateLocalStorage(t, owner, workspace.Id)
		barrier := team.App.HoldLocalWrites(t, apptest.BeforeRegistration, "-FULL-")
		team.startBackup(t, "full")
		name := barrier.Wait(t)
		require.True(t, team.App.IsLocalStorageFilePresent(t, name))

		apptest.TransferToStorage(t, owner, apptest.StorageSwitchTransfer{
			DatabaseID: team.Database.Id, WorkspaceID: workspace.Id, StorageID: target,
		})
		barrier.Release()
		team.App.WaitForBackupRuns(t)
		assertRejectedWrite(t, team, barrier, name)
		assert.Empty(t, team.listBackups(t))
	})

	for _, isSourceUnreachable := range []bool{false, true} {
		scenario := "starts a new full in a separate namespace after transferring old chains"
		if isSourceUnreachable {
			scenario = "starts a new full after transferring chains from unreachable storage"
		}
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			team := newBackupTeam(t, backupTeamSpec{})
			sourceStorage := apptest.CreateStorageNamespace(t, team.Owner, team.Database.WorkspaceId)
			team.StorageID = sourceStorage.StorageID
			apptest.SaveBackupConfigWithStorage(
				t,
				team.Owner,
				apptest.StorageUse{DatabaseID: team.Database.Id, StorageID: team.StorageID},
			)

			firstFull := team.runBackup(t, "full")
			require.Equal(t, "COMPLETED", firstFull.Status)
			incremental := team.runBackup(t, "incremental")
			require.Equal(t, "COMPLETED", incremental.Status)
			secondFull := team.runBackup(t, "full")
			require.Equal(t, "COMPLETED", secondFull.Status)

			if isSourceUnreachable {
				sourceStorage.MakeUnavailable(t, team.Owner)
			}

			targetWorkspace := apptest.CreateWorkspace(t, team.Owner, "Switched physical backups")
			target := apptest.CreateStorageNamespace(t, team.Owner, targetWorkspace.Id)
			apptest.TransferToStorage(t, team.Owner, apptest.StorageSwitchTransfer{
				DatabaseID: team.Database.Id, WorkspaceID: targetWorkspace.Id, StorageID: target.StorageID,
			})

			require.Empty(t, team.listBackups(t), "old chains must leave the catalog at acceptance")
			team.StorageID = target.StorageID
			newFull := team.runAutomaticBackup(t)
			require.Equal(t, "COMPLETED", newFull.Status)
			require.Equal(t, "FULL", newFull.Type)
			assert.NotContains(t, []uuid.UUID{firstFull.ID, incremental.ID, secondFull.ID}, newFull.ID)

			var fileName string
			team.App.QuerySQL(
				t,
				&fileName,
				"SELECT file_name FROM backups_physical_copies WHERE backup_id=? AND storage_id=? AND status='STORED'",
				newFull.ID,
				target.StorageID,
			)

			target.RequireFile(t, fileName)
		})
	}
}

func assertRejectedWrite(t *testing.T, team *backupTeam, barrier *apptest.StorageWriteBarrier, name string) {
	t.Helper()
	assert.False(t, barrier.HasRegistered(name))
	assert.False(t, team.App.IsLocalStorageFilePresent(t, name))
	var count int
	team.App.QuerySQL(t, &count, "SELECT count(*) FROM storages_pending_file_deletions WHERE file_name=?", name)
	assert.Zero(t, count)
	team.App.QuerySQL(t, &count, "SELECT count(*) FROM backups_storage_write_incidents")
	assert.Zero(t, count)
}
