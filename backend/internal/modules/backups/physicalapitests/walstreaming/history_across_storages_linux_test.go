package walstreaming_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

func TestPhysicalHistoryPublicationAcrossStorages(t *testing.T) {
	t.Parallel()

	t.Run("publishes history in flight into the storage it started in when the list is reordered", func(t *testing.T) {
		t.Parallel()

		fixture := newHistoryStoragesFixture(t, slog.DiscardHandler)
		fixture.team.saveStorages(t, fixture.firstStorage.StorageID, fixture.secondStorage.StorageID)
		fixture.archiveFirstWal(t)

		held := fixture.firstStorage.HoldNextUpload(t, fixture.team.Owner, fixture.team.Database.Id.String()+"-HIST-")
		fixture.promote(t)
		heldFileName := waitForHeldUpload(t, held)

		fixture.team.App.PausePhysicalJobs(t)
		fixture.team.saveStorages(t, fixture.secondStorage.StorageID, fixture.firstStorage.StorageID)
		held.Release()

		testwait.Until(t, "the history in flight is published", func(context.Context) error {
			if len(fixture.team.getPublishedHistory(t)) == 0 {
				return fmt.Errorf("no published history")
			}
			return nil
		})

		histories := fixture.team.getPublishedHistory(t)
		require.Len(t, histories, 1)
		assert.Equal(t, fixture.firstStorage.StorageID, histories[0].StorageID)
		assert.Equal(t, heldFileName, histories[0].FileName)
		assert.Equal(t, []historyCopyRow{
			{StorageID: fixture.firstStorage.StorageID.String(), Status: "STORED"},
			{StorageID: fixture.secondStorage.StorageID.String(), Status: "PENDING"},
		}, fixture.listHistoryCopies(t))
	})

	t.Run("reuses history stored only in another storage for a full on the new timeline", func(t *testing.T) {
		t.Parallel()

		fixture := newHistoryStoragesFixture(t, slog.DiscardHandler)
		fixture.team.saveStorages(t, fixture.secondStorage.StorageID, fixture.firstStorage.StorageID)
		fixture.archiveFirstWal(t)
		fixture.promote(t)

		testwait.Until(t, "the history is published into the primary storage", func(context.Context) error {
			histories := fixture.team.getPublishedHistory(t)
			if len(histories) != 1 || histories[0].StorageID != fixture.secondStorage.StorageID {
				return fmt.Errorf("the history is not published into the primary storage")
			}
			return nil
		})
		publishedHistories := fixture.team.getPublishedHistory(t)

		fixture.team.saveStorages(t, fixture.firstStorage.StorageID, fixture.secondStorage.StorageID)
		status, body := fixture.team.App.CallPhysicalAPI(
			t,
			fixture.team.Owner,
			apptest.PhysicalStartRequest(fixture.team.Database.Id, "FULL"),
		)
		require.Equal(t, http.StatusAccepted, status, "%s", body)

		testwait.Until(t, "a full on timeline 2 is stored in the new primary storage", func(context.Context) error {
			fixture.team.App.RunJobPass(t, "backups_physical_scheduler")

			var fullCount int
			fixture.team.App.QuerySQL(t, &fullCount, `SELECT count(*) FROM backups_physical backup
				JOIN backups_physical_copies backup_copy ON backup_copy.backup_id=backup.id
				WHERE backup.database_id=? AND backup.kind='FULL' AND backup.status='COMPLETED'
				AND backup.timeline_id=2 AND backup_copy.storage_id=? AND backup_copy.status='STORED'`,
				fixture.team.Database.Id, fixture.firstStorage.StorageID)
			if fullCount == 0 {
				return fmt.Errorf("no full on timeline 2 in the new primary storage")
			}
			return nil
		})

		assert.Equal(t, publishedHistories, fixture.team.getPublishedHistory(t))
		assert.Equal(t, []historyCopyRow{
			{StorageID: fixture.firstStorage.StorageID.String(), Status: "PENDING"},
			{StorageID: fixture.secondStorage.StorageID.String(), Status: "STORED"},
		}, fixture.listHistoryCopies(t))
	})

	t.Run("drops history in flight and refuses the published history after a history reset", func(t *testing.T) {
		t.Parallel()

		observer := historyObserver{Handler: slog.DiscardHandler, events: make(chan string, 1024)}
		fixture := newHistoryStoragesFixture(t, observer)
		team := fixture.team
		otherInstance := team.App.StartConcurrentInstance(t)
		otherOwner := team.Owner
		otherOwner.Client = otherInstance.NewSessionClient(t, team.Owner.Token)
		t.Cleanup(func() {
			team.App.Stop(t)
			otherInstance.Stop(t)
		})

		team.saveStorages(t, fixture.firstStorage.StorageID, fixture.secondStorage.StorageID)
		fixture.archiveFirstWal(t)

		held := fixture.firstStorage.HoldNextUpload(t, team.Owner, team.Database.Id.String()+"-HIST-")
		fixture.promote(t)
		heldFileName := waitForHeldUpload(t, held)
		team.App.PausePhysicalJobs(t)

		apptest.SaveBackupConfigWithStorage(t, otherOwner, apptest.StorageUse{
			DatabaseID: team.Database.Id, StorageID: fixture.secondStorage.StorageID,
		})
		status, body := otherInstance.CallPhysicalAPI(
			t,
			otherOwner,
			apptest.PhysicalStartRequest(team.Database.Id, "FULL"),
		)
		require.Equal(t, http.StatusAccepted, status, "%s", body)
		otherInstance.RunJobPass(t, "backups_physical_scheduler")
		otherInstance.WaitForPhysicalBackups(t)

		testwait.Until(t, "the reset history publishes its own history", func(context.Context) error {
			histories := team.getPublishedHistory(t)
			if len(histories) != 1 || histories[0].StorageID != fixture.secondStorage.StorageID {
				return fmt.Errorf("the reset history has not published history")
			}
			return nil
		})
		publishedHistories := team.getPublishedHistory(t)

		held.Release()
		observer.Wait(t, "history upload failed; will retry next tick")
		observer.Wait(t, "history upload failed; will retry next tick")

		assert.Equal(t, publishedHistories, team.getPublishedHistory(t))
		require.FileExists(t, team.App.GetWalQueueFilePath(team.Database.Id, "00000002.history"),
			"the old history must not acknowledge the published history")

		var discardedCount int
		team.App.QuerySQL(t, &discardedCount,
			"SELECT count(*) FROM storages_pending_file_deletions WHERE storage_id=? AND file_name=? AND generation>0",
			fixture.firstStorage.StorageID, heldFileName)
		assert.Equal(t, 1, discardedCount)
	})

	t.Run("publishes no history in flight when the history resets while its storage stays listed", func(t *testing.T) {
		t.Parallel()

		observer := historyObserver{Handler: slog.DiscardHandler, events: make(chan string, 1024)}
		fixture := newHistoryStoragesFixture(t, observer)
		reset := fixture.resetHistoryDuringUploadToFirstStorage(t)

		reset.held.Release()

		require.Equal(t, "history upload failed; will retry next tick", waitForNextHistoryEvent(t, observer),
			"an upload started before the reset must not publish")
		var historyCount int
		fixture.team.App.QuerySQL(t, &historyCount,
			"SELECT count(*) FROM backups_physical_wal_history_files WHERE database_id=? AND timeline_id=2",
			fixture.team.Database.Id)
		assert.Zero(t, historyCount)
		assert.Equal(t, 1, fixture.countDiscardedFirstStorageFiles(t, reset.heldFileName))
		assert.FileExists(t, fixture.team.App.GetWalQueueFilePath(fixture.team.Database.Id, "00000002.history"))
	})

	t.Run("refuses to reuse the history published after a reset while the storage stays listed", func(t *testing.T) {
		t.Parallel()

		observer := historyObserver{Handler: slog.DiscardHandler, events: make(chan string, 1024)}
		fixture := newHistoryStoragesFixture(t, observer)
		team := fixture.team
		reset := fixture.resetHistoryDuringUploadToFirstStorage(t)

		status, body := reset.otherInstance.CallPhysicalAPI(
			t,
			reset.otherOwner,
			apptest.PhysicalStartRequest(team.Database.Id, "FULL"),
		)
		require.Equal(t, http.StatusAccepted, status, "%s", body)
		reset.otherInstance.RunJobPass(t, "backups_physical_scheduler")
		reset.otherInstance.WaitForPhysicalBackups(t)

		testwait.Until(t, "the reset history publishes its own history", func(context.Context) error {
			histories := team.getPublishedHistory(t)
			if len(histories) != 1 || histories[0].StorageID != fixture.firstStorage.StorageID {
				return fmt.Errorf("the reset history has not published history")
			}
			return nil
		})
		publishedHistories := team.getPublishedHistory(t)
		require.NotEqual(t, reset.heldFileName, publishedHistories[0].FileName)

		reset.held.Release()

		require.Equal(t, "history upload failed; will retry next tick", waitForNextHistoryEvent(t, observer),
			"an upload started before the reset must not acknowledge the published history")
		require.Equal(t, "history upload failed; will retry next tick", waitForNextHistoryEvent(t, observer),
			"a retry of an upload started before the reset must not reuse the published history")
		assert.Equal(t, publishedHistories, team.getPublishedHistory(t))
		assert.FileExists(t, team.App.GetWalQueueFilePath(team.Database.Id, "00000002.history"))
		assert.Equal(t, 1, fixture.countDiscardedFirstStorageFiles(t, reset.heldFileName))
	})
}

type historyResetDuringUpload struct {
	otherInstance *apptest.App
	otherOwner    apptest.Session
	held          apptest.HeldStorageUpload
	heldFileName  string
}

// resetHistoryDuringUploadToFirstStorage holds a history upload to the first storage while every chain
// is stored only in the second, then removes the second. The history resets while the first storage
// keeps its list row, so only the history generation can refuse the held upload. Another instance
// saves the list, so the cancellation after that commit does not reach the held upload.
func (fixture historyStoragesFixture) resetHistoryDuringUploadToFirstStorage(t *testing.T) historyResetDuringUpload {
	t.Helper()

	team := fixture.team
	otherInstance := team.App.StartConcurrentInstance(t)
	otherOwner := team.Owner
	otherOwner.Client = otherInstance.NewSessionClient(t, team.Owner.Token)
	t.Cleanup(func() {
		team.App.Stop(t)
		otherInstance.Stop(t)
	})

	team.saveStorages(t, fixture.secondStorage.StorageID)
	fixture.archiveFirstWal(t)
	fixture.waitForFullStoredIn(t, fixture.secondStorage.StorageID)

	team.saveStorages(t, fixture.firstStorage.StorageID, fixture.secondStorage.StorageID)
	fixture.waitForStreamedWalIn(t, fixture.firstStorage.StorageID)

	held := fixture.firstStorage.HoldNextUpload(t, team.Owner, team.Database.Id.String()+"-HIST-")
	fixture.promote(t)
	heldFileName := waitForHeldUpload(t, held)
	team.App.PausePhysicalJobs(t)

	firstListRowID := fixture.getListRowID(t, fixture.firstStorage.StorageID)
	require.NotEmpty(t, firstListRowID)
	historyGeneration := fixture.getHistoryGeneration(t)
	apptest.SaveBackupConfigWithStorage(t, otherOwner, apptest.StorageUse{
		DatabaseID: team.Database.Id, StorageID: fixture.firstStorage.StorageID,
	})
	require.Equal(t, firstListRowID, fixture.getListRowID(t, fixture.firstStorage.StorageID),
		"the first storage must keep the list row the held upload writes under")
	require.Equal(t, historyGeneration+1, fixture.getHistoryGeneration(t),
		"removing the only storage with a stored chain must reset the history")

	return historyResetDuringUpload{
		otherInstance: otherInstance,
		otherOwner:    otherOwner,
		held:          held,
		heldFileName:  heldFileName,
	}
}

func (fixture historyStoragesFixture) waitForFullStoredIn(t *testing.T, storageID uuid.UUID) {
	t.Helper()

	testwait.Until(t, "a full is stored in the storage", func(context.Context) error {
		fixture.team.App.RunJobPass(t, "backups_physical_scheduler")

		var fullCount int
		fixture.team.App.QuerySQL(t, &fullCount, `SELECT count(*) FROM backups_physical backup
			JOIN backups_physical_copies backup_copy ON backup_copy.backup_id=backup.id
			WHERE backup.database_id=? AND backup.kind='FULL' AND backup.status='COMPLETED'
			AND backup_copy.storage_id=? AND backup_copy.status='STORED'`,
			fixture.team.Database.Id, storageID)
		if fullCount == 0 {
			return fmt.Errorf("no full stored in the storage")
		}
		return nil
	})
}

// waitForStreamedWalIn waits for the streamer to commit WAL into the storage. Copies are delivered only
// by an explicit pass of their job, so a stored WAL copy there comes from the streamer.
func (fixture historyStoragesFixture) waitForStreamedWalIn(t *testing.T, storageID uuid.UUID) {
	t.Helper()

	primaryTeam := *fixture.team
	primaryTeam.Source = fixture.primary
	primarySource := primaryTeam.openSource(t)
	testwait.Until(t, "the streamer commits WAL into the storage", func(context.Context) error {
		rotateWal(t, primarySource)

		var walCount int
		fixture.team.App.QuerySQL(t, &walCount,
			"SELECT count(*) FROM backups_physical_wal_segment_copies WHERE storage_id=? AND status='STORED'",
			storageID)
		if walCount == 0 {
			return fmt.Errorf("no WAL streamed into the storage")
		}
		return nil
	})
}

func (fixture historyStoragesFixture) getListRowID(t *testing.T, storageID uuid.UUID) string {
	t.Helper()

	var listRowID string
	fixture.team.App.QuerySQL(t, &listRowID,
		"SELECT id::text FROM backups_config_storages WHERE database_id=? AND storage_id=?",
		fixture.team.Database.Id, storageID)

	return listRowID
}

func (fixture historyStoragesFixture) getHistoryGeneration(t *testing.T) int64 {
	t.Helper()

	var historyGeneration int64
	fixture.team.App.QuerySQL(t, &historyGeneration,
		"SELECT history_generation FROM backups_configs WHERE database_id=?", fixture.team.Database.Id)

	return historyGeneration
}

func (fixture historyStoragesFixture) countDiscardedFirstStorageFiles(t *testing.T, fileName string) int {
	t.Helper()

	var discardedCount int
	fixture.team.App.QuerySQL(t, &discardedCount,
		"SELECT count(*) FROM storages_pending_file_deletions WHERE storage_id=? AND file_name=? AND generation>0",
		fixture.firstStorage.StorageID, fileName)

	return discardedCount
}

func waitForNextHistoryEvent(t *testing.T, observer historyObserver) string {
	t.Helper()

	var event string
	testwait.Until(t, "the history upload reports its outcome", func(context.Context) error {
		select {
		case event = <-observer.events:
			return nil
		default:
			return fmt.Errorf("the history upload has not reported its outcome")
		}
	})

	return event
}

type historyStoragesFixture struct {
	team          *walTeam
	primary       containers.Endpoint
	firstStorage  apptest.StorageNamespace
	secondStorage apptest.StorageNamespace
}

type historyCopyRow struct {
	StorageID string `gorm:"column:storage_id"`
	Status    string `gorm:"column:status"`
}

// newHistoryStoragesFixture streams WAL from a standby, so promoting it starts timeline 2.
func newHistoryStoragesFixture(t *testing.T, logSink slog.Handler) historyStoragesFixture {
	t.Helper()

	primary, standby := containers.StartPhysicalPrimaryWithStandby(t, "postgres:17")
	team := newWalTeam(t, walTeamSpec{SourceEndpoint: &standby, LogSink: logSink})

	return historyStoragesFixture{
		team:          team,
		primary:       primary,
		firstStorage:  apptest.CreateStorageNamespace(t, team.Owner, team.Workspace.Id),
		secondStorage: apptest.CreateStorageNamespace(t, team.Owner, team.Workspace.Id),
	}
}

func (fixture historyStoragesFixture) archiveFirstWal(t *testing.T) {
	t.Helper()

	fixture.team.waitForReceiver(t)
	primaryTeam := *fixture.team
	primaryTeam.Source = fixture.primary
	rotateWal(t, primaryTeam.openSource(t))
	fixture.team.waitForWal(t, 1)
	fixture.team.App.WaitForPhysicalBackups(t)
}

func (fixture historyStoragesFixture) promote(t *testing.T) {
	t.Helper()

	source := fixture.team.openSource(t)
	var isPromoted bool
	require.NoError(t, source.QueryRow(t.Context(), "SELECT pg_promote()").Scan(&isPromoted))
	require.True(t, isPromoted)
	rotateWal(t, source)
}

func (fixture historyStoragesFixture) listHistoryCopies(t *testing.T) []historyCopyRow {
	t.Helper()

	var copies []historyCopyRow
	fixture.team.App.QuerySQL(t, &copies, `SELECT history_copy.storage_id::text,history_copy.status
		FROM backups_physical_wal_history_files history
		JOIN backups_physical_wal_history_file_copies history_copy ON history_copy.wal_history_file_id=history.id
		WHERE history.database_id=? AND history.timeline_id=2 ORDER BY history_copy.storage_id=? DESC`,
		fixture.team.Database.Id, fixture.firstStorage.StorageID)

	return copies
}

func waitForHeldUpload(t *testing.T, held apptest.HeldStorageUpload) string {
	t.Helper()

	var fileName string
	testwait.Until(t, "the storage holds the history upload", func(context.Context) error {
		select {
		case fileName = <-held.Started:
			return nil
		default:
			return fmt.Errorf("the history upload has not reached the storage")
		}
	})

	return fileName
}
