package walstreaming_test

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

func TestPhysicalHistoryRepublication(t *testing.T) {
	t.Parallel()

	t.Run("republishes history into the remaining storage after its only copy leaves with a removed storage",
		func(t *testing.T) {
			t.Parallel()

			fixture := newHistoryStoragesFixture(t, slog.DiscardHandler)
			team := fixture.team
			team.saveStorages(t, fixture.firstStorage.StorageID, fixture.secondStorage.StorageID)
			fixture.archiveFirstWal(t)
			team.waitForCompletedFull(t)
			fixture.promote(t)
			removedHistory := fixture.waitForHistoryIn(t, fixture.firstStorage.StorageID)

			source := team.openSource(t)
			var targetTime time.Time
			require.NoError(t, source.QueryRow(t.Context(), "SELECT clock_timestamp()").Scan(&targetTime))
			rotateWal(t, source)
			var archivedLSN string
			require.NoError(t, source.QueryRow(t.Context(), "SELECT pg_current_wal_lsn()::text").Scan(&archivedLSN))
			fixture.waitForCopiesUpTo(t, archivedLSN)
			// A restarted streamer fetches the history of its timeline again, so A leaves the list as a
			// secondary storage and only republication can bring the history back.
			team.saveStorages(t, fixture.secondStorage.StorageID, fixture.firstStorage.StorageID)
			fixture.waitForStreamingInto(t, fixture.secondStorage.StorageID)
			// Uploads that started before the switch may commit into A alone. Removing A deletes WAL
			// without a copy elsewhere, so B must hold every committed artifact before A leaves.
			team.waitForEveryCopyStoredIn(t, fixture.secondStorage.StorageID)
			team.App.ExecuteSQL(t, `UPDATE backups_physical_wal_history_file_copies
				SET status='PENDING', stored_at=NULL WHERE wal_history_file_id=? AND storage_id=?`,
				removedHistory.ID, fixture.secondStorage.StorageID)

			team.saveStorages(t, fixture.secondStorage.StorageID)
			republishedHistory := fixture.waitForHistoryIn(t, fixture.secondStorage.StorageID)

			assert.NotEqual(t, removedHistory.ID, republishedHistory.ID)
			fixture.secondStorage.RequireFile(t, republishedHistory.FileName)
			team.call(t, apptest.PhysicalPitrTokenRequest(team.Database.Id, &targetTime), http.StatusCreated, nil)
		})

	t.Run("keeps the history missing and its wal pending history when the source does not serve the timeline",
		func(t *testing.T) {
			t.Parallel()

			observer := republicationObserver{Handler: slog.DiscardHandler, failures: make(chan int, 1024)}
			team := newWalTeam(t, walTeamSpec{LogSink: observer})
			team.enable(t)
			team.waitForReceiver(t)
			orphanedSegment := team.App.InsertPhysicalWalSegment(t, apptest.PhysicalWalSegmentSeed{
				DatabaseID: team.Database.Id, StorageID: team.StorageID, TimelineID: 2,
				FileName: new("wal-" + uuid.NewString()), WalFilename: "0000000200000000000000F0",
				StartLSN: "0/F0000000", EndLSN: "0/F1000000",
			})

			team.App.RunJobPass(t, "backups_physical_wal_stream_manager")
			observer.waitForFailure(t, 2)

			var historyCount int
			team.App.QuerySQL(t, &historyCount,
				"SELECT count(*) FROM backups_physical_wal_history_files WHERE database_id=? AND timeline_id=2",
				team.Database.Id)
			assert.Zero(t, historyCount)
			var segmentCount int
			team.App.QuerySQL(t, &segmentCount, "SELECT count(*) FROM backups_physical_wal_segments WHERE id=?",
				orphanedSegment.ID)
			assert.Equal(t, 1, segmentCount)
		})

	t.Run("publishes history into the remaining storage after the fence rejects its upload into a removed one",
		func(t *testing.T) {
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
			// The other instance saves the list, so the streamer writing into A keeps running and its upload
			// reaches the fence instead of being stopped by the save's reaction.
			apptest.SaveBackupConfigWithStorage(t, otherOwner, apptest.StorageUse{
				DatabaseID: team.Database.Id, StorageID: fixture.secondStorage.StorageID,
			})
			held.Release()
			observer.Wait(t, "history upload failed; will retry next tick")
			require.Empty(t, team.getPublishedHistory(t))
			team.App.ResumePhysicalJobs(t)

			publishedHistory := fixture.waitForHistoryIn(t, fixture.secondStorage.StorageID)

			assert.NotEqual(t, heldFileName, publishedHistory.FileName)
			assert.Equal(t, []historyCopyRow{
				{StorageID: fixture.secondStorage.StorageID.String(), Status: "STORED"},
			}, fixture.listHistoryCopies(t))
			var discardedCount int
			team.App.QuerySQL(
				t,
				&discardedCount,
				"SELECT count(*) FROM storages_pending_file_deletions WHERE storage_id=? AND file_name=? AND generation>0",
				fixture.firstStorage.StorageID,
				heldFileName,
			)
			assert.Equal(t, 1, discardedCount)
		})

	t.Run("keeps reconciling another database and starts no second republication while one stalls",
		func(t *testing.T) {
			t.Parallel()

			fixture := newHistoryStoragesFixture(t, slog.DiscardHandler)
			team := fixture.team
			team.saveStorages(t, fixture.firstStorage.StorageID)
			fixture.archiveFirstWal(t)
			fixture.promote(t)
			removedHistory := fixture.waitForHistoryIn(t, fixture.firstStorage.StorageID)
			other := team.addDatabaseOnSource(t, containers.StartPhysicalPostgres(t, "postgres:17"))

			held := fixture.firstStorage.HoldUploads(t, team.Owner, team.Database.Id.String()+"-HIST-")
			team.App.ExecuteSQL(t, "DELETE FROM backups_physical_wal_history_file_copies WHERE wal_history_file_id=?",
				removedHistory.ID)
			team.App.ExecuteSQL(t, "DELETE FROM backups_physical_wal_history_files WHERE id=?", removedHistory.ID)
			waitForHeldHistoryUpload(t, held)

			other.enable(t)
			passesStartedAt := time.Now()
			for range 3 {
				team.App.RunJobPass(t, "backups_physical_wal_stream_manager")
			}
			// A pass that waited for the stalled run would take until the run gives up after its 30-second
			// limit.
			require.Less(t, time.Since(passesStartedAt), republicationStallWindow)
			other.waitForReceiver(t)
			rotateWal(t, other.openSource(t))
			other.waitForWal(t, 1)

			assert.Empty(t, drainHeldHistoryUploads(held))
			assert.Empty(t, team.getPublishedHistory(t))

			held.Release()
			republishedHistory := fixture.waitForHistoryIn(t, fixture.firstStorage.StorageID)
			assert.NotEqual(t, removedHistory.ID, republishedHistory.ID)
			assert.Len(t, team.getPublishedHistory(t), 1)
		})
}

// republicationStallWindow is shorter than the 30-second limit of one history republication run.
const republicationStallWindow = 15 * time.Second

func waitForHeldHistoryUpload(t *testing.T, held apptest.HeldStorageUploads) {
	t.Helper()

	testwait.Until(t, "the storage holds the history upload", func(context.Context) error {
		if len(drainHeldHistoryUploads(held)) == 0 {
			return fmt.Errorf("no history upload is held")
		}

		return nil
	})
}

func drainHeldHistoryUploads(held apptest.HeldStorageUploads) []string {
	var heldNames []string
	for {
		select {
		case heldName := <-held.Started:
			heldNames = append(heldNames, heldName)
		default:
			return heldNames
		}
	}
}

// waitForHistoryIn runs passes of the WAL stream manager until the history of timeline 2 has a stored
// copy in the storage.
func (fixture historyStoragesFixture) waitForHistoryIn(t *testing.T, storageID uuid.UUID) historyRow {
	t.Helper()

	var publishedHistory historyRow
	testwait.Until(t, "the history of timeline 2 is stored in the storage", func(context.Context) error {
		fixture.team.App.RunJobPass(t, "backups_physical_wal_stream_manager")

		for _, history := range fixture.team.getPublishedHistory(t) {
			if history.StorageID == storageID {
				publishedHistory = history

				return nil
			}
		}

		return fmt.Errorf("the history of timeline 2 is not stored in %s", storageID)
	})

	return publishedHistory
}

// waitForCopiesUpTo copies into the second storage until it stores every completed backup and every
// committed WAL segment that ends at the LSN or before it, once timeline 2 is archived up to the LSN
// without a gap.
func (fixture historyStoragesFixture) waitForCopiesUpTo(t *testing.T, lsn string) {
	t.Helper()

	testwait.Until(
		t,
		"the second storage stores the backups and the wal up to the lsn",
		func(ctx context.Context) error {
			if err := fixture.team.App.RunJobPassWithContext(ctx, "backups_physical_copy_delivery"); err != nil {
				return err
			}

			var unstoredCount int
			fixture.team.App.QuerySQL(t, &unstoredCount, `SELECT
			(SELECT count(*) FROM backups_physical backup
				LEFT JOIN backups_physical_copies backup_copy
					ON backup_copy.backup_id=backup.id AND backup_copy.storage_id=@storageID
				WHERE backup.database_id=@databaseID AND backup.status='COMPLETED'
				AND backup_copy.status IS DISTINCT FROM 'STORED') +
			(SELECT count(*) FROM backups_physical_wal_segments segment
				LEFT JOIN backups_physical_wal_segment_copies segment_copy
					ON segment_copy.wal_segment_id=segment.id AND segment_copy.storage_id=@storageID
				WHERE segment.database_id=@databaseID AND segment.committed_at IS NOT NULL
				AND segment.end_lsn<=CAST(@lsn AS pg_lsn) AND segment_copy.status IS DISTINCT FROM 'STORED')`,
				map[string]any{
					"databaseID": fixture.team.Database.Id, "storageID": fixture.secondStorage.StorageID, "lsn": lsn,
				})
			if unstoredCount > 0 {
				return fmt.Errorf("%d artifacts are not stored in the second storage", unstoredCount)
			}

			var isTimelineArchived bool
			fixture.team.App.QuerySQL(t, &isTimelineArchived, `SELECT COALESCE(max(end_lsn)=CAST(@lsn AS pg_lsn)
				AND sum(end_lsn-start_lsn)=CAST(@lsn AS pg_lsn)-min(start_lsn), false)
			FROM backups_physical_wal_segments
			WHERE database_id=@databaseID AND timeline_id=2 AND committed_at IS NOT NULL
			AND end_lsn<=CAST(@lsn AS pg_lsn)`,
				map[string]any{"databaseID": fixture.team.Database.Id, "lsn": lsn})
			if !isTimelineArchived {
				return fmt.Errorf("the wal of timeline 2 up to %s is not committed without a gap", lsn)
			}

			return nil
		},
	)
}

// waitForStreamingInto waits until the streamer commits new WAL into the storage and has published
// the history file its restart fetched.
func (fixture historyStoragesFixture) waitForStreamingInto(t *testing.T, storageID uuid.UUID) {
	t.Helper()

	source := fixture.team.openSource(t)
	rotateWal(t, source)
	var switchedLSN string
	require.NoError(t, source.QueryRow(t.Context(), "SELECT pg_current_wal_lsn()::text").Scan(&switchedLSN))
	historyPath := fixture.team.App.GetWalQueueFilePath(fixture.team.Database.Id, "00000002.history")

	testwait.Until(t, "the streamer commits wal into the storage", func(context.Context) error {
		fixture.team.App.RunJobPass(t, "backups_physical_wal_stream_manager")

		var committedCount int
		fixture.team.App.QuerySQL(t, &committedCount, `SELECT count(*) FROM backups_physical_wal_segments segment
			JOIN backups_physical_wal_segment_copies segment_copy ON segment_copy.wal_segment_id=segment.id
			WHERE segment.database_id=? AND segment.end_lsn>=CAST(? AS pg_lsn) AND segment_copy.storage_id=?
			AND segment_copy.status='STORED'`, fixture.team.Database.Id, switchedLSN, storageID)
		if committedCount == 0 {
			return fmt.Errorf("no wal up to %s is committed into %s", switchedLSN, storageID)
		}

		if _, err := os.Stat(historyPath); !os.IsNotExist(err) {
			return fmt.Errorf("the history file of the restarted streamer is still queued")
		}

		return nil
	})
}

func (team *walTeam) waitForCompletedFull(t *testing.T) {
	t.Helper()

	testwait.Until(t, "a full backup completes", func(context.Context) error {
		for _, backup := range team.listBackups(t) {
			if backup.Type == "FULL" && backup.Status == "COMPLETED" {
				return nil
			}
		}

		return fmt.Errorf("no completed full backup")
	})
}

// republicationObserver reports the timelines whose missing history a pass of the WAL stream manager
// failed to republish.
type republicationObserver struct {
	slog.Handler
	failures chan int
}

func (observer republicationObserver) Handle(_ context.Context, record slog.Record) error {
	if record.Message != "missing timeline history not republished" {
		return nil
	}

	record.Attrs(func(attribute slog.Attr) bool {
		if attribute.Key == "timeline_id" {
			select {
			case observer.failures <- int(attribute.Value.Int64()):
			default:
			}
		}

		return true
	})

	return nil
}

func (observer republicationObserver) WithAttrs(attrs []slog.Attr) slog.Handler {
	observer.Handler = observer.Handler.WithAttrs(attrs)
	return observer
}

func (observer republicationObserver) WithGroup(name string) slog.Handler {
	observer.Handler = observer.Handler.WithGroup(name)
	return observer
}

func (observer republicationObserver) waitForFailure(t *testing.T, timelineID int) {
	t.Helper()

	testwait.Until(t, "the manager fails to republish the missing history", func(context.Context) error {
		for {
			select {
			case failedTimelineID := <-observer.failures:
				if failedTimelineID == timelineID {
					return nil
				}
			default:
				return fmt.Errorf("no failed republication of timeline %d", timelineID)
			}
		}
	})
}
