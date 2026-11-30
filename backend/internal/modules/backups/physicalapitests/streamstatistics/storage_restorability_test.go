package streamstatistics_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestPhysicalStorageRestorability(t *testing.T) {
	t.Parallel()

	t.Run("reports 1200 seconds behind for a second storage whose last segment waits", func(t *testing.T) {
		t.Parallel()
		restorability := newRestorabilityCatalog(t, 2)
		first, second := restorability.StorageIDs[0], restorability.StorageIDs[1]
		restorability.seedFull(t, 0, first, second)
		for segment := 1; segment <= 4; segment++ {
			restorability.seedSegment(t, segment, first, second)
		}
		restorability.seedSegment(t, 5, first)

		statistics := restorability.getStatistics(t)

		restorability.requireLatestRestorableAt(t, statistics.LatestRestorableAt, 5)
		requireStorageOrder(t, statistics, restorability.StorageIDs)
		restorability.requireLatestRestorableAt(t, statistics.StorageRestorability[0].LatestRestorableAt, 5)
		assert.Equal(t, new(int64(0)), statistics.StorageRestorability[0].SecondsBehindLatestRestorable)
		restorability.requireLatestRestorableAt(t, statistics.StorageRestorability[1].LatestRestorableAt, 4)
		assert.Equal(t, new(int64(1200)), statistics.StorageRestorability[1].SecondsBehindLatestRestorable)
	})

	t.Run("ends the range of a storage at a segment without its stored copy while the overall moment goes on",
		func(t *testing.T) {
			t.Parallel()
			restorability := newRestorabilityCatalog(t, 2)
			first, second := restorability.StorageIDs[0], restorability.StorageIDs[1]
			restorability.seedFull(t, 0, first, second)
			restorability.seedSegment(t, 1, first, second)
			restorability.seedSegment(t, 2, first)
			for segment := 3; segment <= 5; segment++ {
				restorability.seedSegment(t, segment, first, second)
			}

			statistics := restorability.getStatistics(t)

			restorability.requireLatestRestorableAt(t, statistics.LatestRestorableAt, 5)
			restorability.requireLatestRestorableAt(t, statistics.StorageRestorability[1].LatestRestorableAt, 1)
			assert.Equal(t, new(int64(4*20*60)), statistics.StorageRestorability[1].SecondsBehindLatestRestorable)
		})

	t.Run("returns null for a storage without a stored full", func(t *testing.T) {
		t.Parallel()
		restorability := newRestorabilityCatalog(t, 3)
		first, second, third := restorability.StorageIDs[0], restorability.StorageIDs[1], restorability.StorageIDs[2]
		restorability.seedFull(t, 0, first, second)
		restorability.seedSegment(t, 1, first, second, third)

		statistics := restorability.getStatistics(t)

		requireStorageOrder(t, statistics, restorability.StorageIDs)
		restorability.requireLatestRestorableAt(t, statistics.StorageRestorability[1].LatestRestorableAt, 1)
		assert.Equal(t, apiclient.WalStreamStorageRestorability{
			StorageId: third, LatestRestorableAt: nil, SecondsBehindLatestRestorable: nil,
		}, statistics.StorageRestorability[2])
	})

	t.Run("keeps the overall range through a segment stored only in the second storage", func(t *testing.T) {
		t.Parallel()
		restorability := newRestorabilityCatalog(t, 2)
		first, second := restorability.StorageIDs[0], restorability.StorageIDs[1]
		restorability.seedFull(t, 0, first, second)
		restorability.seedSegment(t, 1, first, second)
		restorability.seedSegment(t, 2, second)
		restorability.seedSegment(t, 3, first, second)

		statistics := restorability.getStatistics(t)

		restorability.requireLatestRestorableAt(t, statistics.LatestRestorableAt, 3)
		require.Len(t, statistics.RestorableRanges, 1)
		restorability.requireLatestRestorableAt(t, statistics.StorageRestorability[0].LatestRestorableAt, 1)
		restorability.requireLatestRestorableAt(t, statistics.StorageRestorability[1].LatestRestorableAt, 3)
	})

	t.Run("ends the overall range at a segment stored in no storage", func(t *testing.T) {
		t.Parallel()
		restorability := newRestorabilityCatalog(t, 2)
		first, second := restorability.StorageIDs[0], restorability.StorageIDs[1]
		restorability.seedFull(t, 0, first, second)
		restorability.seedSegment(t, 1, first, second)
		unstoredSegment := restorability.seedSegment(t, 2)
		restorability.App.ExecuteSQL(t, `UPDATE backups_physical_wal_segment_copies
			SET attempt_count = 1, last_failed_at = ?, last_error = 'storage unavailable'
			WHERE wal_segment_id = ? AND storage_id = ?`,
			restorability.App.Clock.Now(), unstoredSegment.ID, second)
		restorability.seedSegment(t, 3, first, second)

		statistics := restorability.getStatistics(t)

		restorability.requireLatestRestorableAt(t, statistics.LatestRestorableAt, 1)
		require.Len(t, statistics.RestorableRanges, 1)
		restorability.requireLatestRestorableAt(t, &statistics.RestorableRanges[0].To, 1)
	})

	t.Run("extends the overall coverage on timeline 2 through history stored only in the second storage",
		func(t *testing.T) {
			t.Parallel()
			restorability := newRestorabilityCatalog(t, 2)
			first, second := restorability.StorageIDs[0], restorability.StorageIDs[1]
			full := restorability.seedFull(t, 0, first, second)
			segment := restorability.seedSegment(t, 1, first)
			restorability.App.ExecuteSQL(t, "UPDATE backups_physical SET timeline_id = 2 WHERE id = ?", full.ID)
			restorability.App.ExecuteSQL(t, "UPDATE backups_physical_wal_segments SET timeline_id = 2 WHERE id = ?",
				segment.ID)
			restorability.App.InsertPhysicalWalHistoryFile(t, apptest.PhysicalWalHistoryFileSeed{
				DatabaseID: restorability.DatabaseID, StorageID: second, TimelineID: 2,
				FileName: "history-" + uuid.NewString(), HistoryFilename: "00000002.history",
			})

			statistics := restorability.getStatistics(t)

			restorability.requireLatestRestorableAt(t, statistics.LatestRestorableAt, 1)
			require.NotNil(t, statistics.StorageRestorability[0].LatestRestorableAt)
			assert.True(t, restorability.Timeline.at(0).Equal(*statistics.StorageRestorability[0].LatestRestorableAt))
		})

	t.Run("returns 404 without storage values when the user is outside the workspace", func(t *testing.T) {
		t.Parallel()
		restorability := newRestorabilityCatalog(t, 2)
		restorability.seedFull(t, 0, restorability.StorageIDs...)
		stranger := restorability.App.CreateNonAdminUser(t, restorability.Admin)

		response, err := stranger.Client.GetWalStreamStatisticsWithResponse(t.Context(), restorability.DatabaseID,
			&apiclient.GetWalStreamStatisticsParams{Period: apiclient.WalStreamStatisticsPeriodHOUR})
		require.NoError(t, err)

		require.Equal(t, http.StatusNotFound, response.StatusCode(), "%s", response.Body)
		assert.Nil(t, response.JSON200)
		assert.NotContains(t, string(response.Body), "storageRestorability")
	})
}

// restorabilityCatalog lists storageCount local storages, the catalog's own one first. Segment n is
// received and carries its last transaction at minute 20*n of the timeline.
type restorabilityCatalog struct {
	*catalogFixture
	StorageIDs []uuid.UUID
	Timeline   *restoreTimeline
}

func newRestorabilityCatalog(t *testing.T, storageCount int) restorabilityCatalog {
	t.Helper()

	catalog := newCoverageCatalog(t)
	storageIDs := []uuid.UUID{catalog.StorageID}
	for len(storageIDs) < storageCount {
		storageIDs = append(storageIDs, catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID))
	}
	apptest.SaveBackupConfigWithStorages(t, catalog.Owner, catalog.DatabaseID, storageIDs...)

	timeline := newRestoreTimeline()
	timeline.base = timeline.base.Truncate(time.Microsecond)

	return restorabilityCatalog{catalogFixture: catalog, StorageIDs: storageIDs, Timeline: timeline}
}

// seedFull completes a FULL at minute 0 and stores it in storedIn, with a pending copy in every
// other storage of the list.
func (restorability restorabilityCatalog) seedFull(
	t *testing.T,
	segmentNo int,
	storedIn ...uuid.UUID,
) *apptest.PhysicalFullBackupSeed {
	t.Helper()

	full := seedCoverageFull(t, restorability.catalogFixture, segmentNo, restorability.Timeline.at(0))
	restorability.placeCopies(t, artifactCopyTable{
		Table: "backups_physical_copies", ArtifactColumn: "backup_id", ArtifactID: full.ID,
		NameColumns: []string{"file_name", "manifest_file_name"},
	}, storedIn)

	return full
}

// seedSegment commits segment n and stores it in storedIn, with a pending copy in every other
// storage of the list.
func (restorability restorabilityCatalog) seedSegment(
	t *testing.T,
	segmentNo int,
	storedIn ...uuid.UUID,
) *apptest.PhysicalWalSegmentSeed {
	t.Helper()

	segmentAt := restorability.Timeline.at(20 * segmentNo)
	segment := seedCoverageSegment(t, restorability.catalogFixture, segmentNo, segmentAt)
	restorability.App.ExecuteSQL(t, "UPDATE backups_physical_wal_segments SET last_transaction_at = ? WHERE id = ?",
		segmentAt, segment.ID)
	restorability.placeCopies(t, artifactCopyTable{
		Table: "backups_physical_wal_segment_copies", ArtifactColumn: "wal_segment_id", ArtifactID: segment.ID,
		NameColumns: []string{"file_name"},
	}, storedIn)

	return segment
}

type artifactCopyTable struct {
	Table          string
	ArtifactColumn string
	ArtifactID     uuid.UUID
	NameColumns    []string
}

// placeCopies turns the copy a seed stores in the first storage pending unless storedIn names it,
// and gives every other storage of the list a stored or a pending copy.
func (restorability restorabilityCatalog) placeCopies(
	t *testing.T,
	copies artifactCopyTable,
	storedIn []uuid.UUID,
) {
	t.Helper()

	for _, storageID := range restorability.StorageIDs {
		status, storedAt := "PENDING", (*time.Time)(nil)
		if slices.Contains(storedIn, storageID) {
			status, storedAt = "STORED", new(time.Now().UTC())
		}

		if storageID == restorability.StorageID {
			restorability.App.ExecuteSQL(t, "UPDATE "+copies.Table+" SET status = ?, stored_at = ? WHERE "+
				copies.ArtifactColumn+" = ?", status, storedAt, copies.ArtifactID)

			continue
		}

		nameValues := strings.Repeat(", 'copy-' || gen_random_uuid()", len(copies.NameColumns))
		restorability.App.ExecuteSQL(t, "INSERT INTO "+copies.Table+" ("+copies.ArtifactColumn+
			", storage_id, config_storage_id, status, stored_at, "+strings.Join(copies.NameColumns, ", ")+`)
			SELECT @artifactID, @storageID, id, @status, @storedAt`+nameValues+`
			FROM backups_config_storages WHERE database_id = @databaseID AND storage_id = @storageID`,
			map[string]any{
				"artifactID": copies.ArtifactID, "storageID": storageID, "status": status, "storedAt": storedAt,
				"databaseID": restorability.DatabaseID,
			})
	}
}

func (restorability restorabilityCatalog) getStatistics(t *testing.T) *apiclient.WalStreamStatistics {
	t.Helper()

	response, err := restorability.Owner.Client.GetWalStreamStatisticsWithResponse(
		t.Context(),
		restorability.DatabaseID,
		&apiclient.GetWalStreamStatisticsParams{Period: apiclient.WalStreamStatisticsPeriodHOUR},
	)
	require.NoError(t, err)
	require.NotNil(t, response.JSON200, "%s", response.Body)

	return response.JSON200
}

// requireLatestRestorableAt expects the inclusive bound before the last transaction of segment n.
func (restorability restorabilityCatalog) requireLatestRestorableAt(
	t *testing.T,
	latestRestorableAt *time.Time,
	segmentNo int,
) {
	t.Helper()

	require.NotNil(t, latestRestorableAt)
	expectedAt := restorability.Timeline.at(20 * segmentNo).Add(-time.Microsecond)
	assert.True(t, expectedAt.Equal(*latestRestorableAt), "expected %s, got %s", expectedAt, *latestRestorableAt)
}

func requireStorageOrder(t *testing.T, statistics *apiclient.WalStreamStatistics, storageIDs []uuid.UUID) {
	t.Helper()

	listedStorageIDs := make([]uuid.UUID, 0, len(statistics.StorageRestorability))
	for _, restorability := range statistics.StorageRestorability {
		listedStorageIDs = append(listedStorageIDs, restorability.StorageId)
	}
	require.Equal(t, storageIDs, listedStorageIDs)
}
