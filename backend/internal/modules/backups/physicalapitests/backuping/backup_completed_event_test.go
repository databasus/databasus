package backuping_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/backups"
)

func TestPhysicalBackupCompletedEvent(t *testing.T) {
	t.Parallel()

	t.Run("publishes the completion of a full and an incremental backup", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		recorder := &completedEventRecorder{}
		team.App.SubscribeToPhysicalBackupCompleted(recorder.record)

		full := team.runBackup(t, "full")
		incremental := team.runBackup(t, "incremental")

		require.Equal(t, "COMPLETED", full.Status)
		require.Equal(t, "COMPLETED", incremental.Status)
		assert.Equal(t, []backups.PhysicalBackupCompleted{
			{BackupID: full.ID, DatabaseID: team.Database.Id, Kind: "FULL"},
			{BackupID: incremental.ID, DatabaseID: team.Database.Id, Kind: "INCREMENTAL"},
		}, recorder.getEvents())
	})

	t.Run("publishes nothing for a failed backup", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{IsPhysicalReplicationDenied: true})
		recorder := &completedEventRecorder{}
		team.App.SubscribeToPhysicalBackupCompleted(recorder.record)

		backup := team.runBackup(t, "full")

		require.Equal(t, "ERROR", backup.Status)
		assert.Empty(t, recorder.getEvents())
	})

	t.Run("fails the backup instead of completing it when a subscriber fails", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		team.App.SubscribeToPhysicalBackupCompleted(
			func(context.Context, backups.PhysicalBackupCompleted) error {
				return errors.New("subscriber unavailable")
			},
		)

		backup := team.runBackup(t, "full")

		assert.Equal(t, "ERROR", backup.Status)
		require.NotNil(t, backup.FailMessage)
		assert.Contains(t, *backup.FailMessage, "could not be published")
		team.assertNoRunningBackup(t)
	})
}

type completedEventRecorder struct {
	mutex  sync.Mutex
	events []backups.PhysicalBackupCompleted
}

func (r *completedEventRecorder) record(_ context.Context, event backups.PhysicalBackupCompleted) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.events = append(r.events, event)

	return nil
}

func (r *completedEventRecorder) getEvents() []backups.PhysicalBackupCompleted {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	return append([]backups.PhysicalBackupCompleted(nil), r.events...)
}
