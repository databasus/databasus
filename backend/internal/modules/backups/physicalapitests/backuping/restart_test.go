//go:build linux

package backuping_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
)

func TestRecoverPhysicalBackupAfterRestart(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name        string
		hasArtifact bool
	}{
		{name: "fails the interrupted full when modules restart", hasArtifact: false},
		{name: "removes its named artifact after restart recovery fails an interrupted full", hasArtifact: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			team := newBackupTeam(t, backupTeamSpec{})
			full := team.App.InsertPhysicalFullBackup(
				t,
				apptest.PhysicalFullBackupSeed{
					DatabaseID: team.Database.Id,
					StorageID:  team.StorageID,
					TimelineID: 1,
					Status:     "IN_PROGRESS",
					CreatedAt:  time.Now().UTC().Add(-time.Hour),
				},
			)

			fileName := "interrupted-" + full.ID.String()
			if testCase.hasArtifact {
				team.App.ExecuteSQL(
					t,
					"UPDATE backups_physical_copies SET file_name=? WHERE backup_id=?",
					fileName,
					full.ID,
				)
				team.App.WriteUnpublishedFile(t, team.StorageID, fileName)
				require.True(t, team.App.IsLocalStorageFilePresent(t, fileName))
			}

			team.App.RestartModules(t)
			backups := team.listBackups(t)
			require.Len(t, backups, 1)
			assert.Equal(t, "ERROR", backups[0].Status)
			team.assertTerminalDetails(t, backups[0], "APPLICATION_RESTART")
			team.assertNoRunningBackup(t)

			var stored apptest.PhysicalFullBackupSeed
			team.App.QuerySQL(t, &stored, "SELECT * FROM backups_physical WHERE id=?", full.ID)
			require.NotNil(t, stored.FailMessage)

			if testCase.hasArtifact {
				team.App.Clock.Advance(time.Minute)
				team.App.RunJobPass(t, "storage_file_deletion")
				assert.False(t, team.App.IsLocalStorageFilePresent(t, fileName))
			}

			nextFull := team.runBackup(t, "full")
			require.Equal(t, "COMPLETED", nextFull.Status)
			assert.Equal(t, "FULL", nextFull.Type)
			assert.NotEqual(t, full.ID, nextFull.ID)
			assert.Equal(t, "ERROR", findPhysicalBackup(t, team, backupRow{ID: full.ID}).Status)
		})
	}
}
