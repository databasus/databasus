package catalog_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

const failedCopyError = "copy failed: Access Denied for AKIAIOSFODNN7EXAMPLE"

func TestPhysicalBackupCopyStatuses(t *testing.T) {
	t.Parallel()

	t.Run("lists a full stored in two storages with its pending copy in the third", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		second := catalog.createStorage(t)
		third := catalog.createStorage(t)
		catalog.saveStorageList(t, catalog.StorageID, second, third)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{})
		catalog.insertStoredBackupCopy(t, full.ID, second)
		catalog.planPendingCopies(t, backupCopiesOf(full.ID))

		listedFull := findListedRow(t, listCopyStatuses(t, catalog), full.ID)

		assert.Equal(t, []apiclient.PhysicalBackupCopy{
			{StorageId: catalog.StorageID, Status: apiclient.PhysicalBackupCopyStatusSTORED},
			{StorageId: second, Status: apiclient.PhysicalBackupCopyStatusSTORED},
			{StorageId: third, Status: apiclient.PhysicalBackupCopyStatusPENDING},
		}, listedFull.Copies)
	})

	t.Run("folds a range to pending when 40 of its copies in the second storage wait or run", func(t *testing.T) {
		t.Parallel()
		catalog, second := catalog240SegmentsInTwoStorages(t)
		segmentIDs := catalog.listSegmentIDs(t)
		catalog.setSegmentCopies(t, segmentCopyChange{
			StorageID: second, SegmentIDs: segmentIDs[:39], Status: "PENDING", IsFailed: false,
		})
		catalog.setSegmentCopies(t, segmentCopyChange{
			StorageID: second, SegmentIDs: segmentIDs[39:40], Status: "COPYING", IsFailed: false,
		})

		walRange := requireSingleWalRange(t, catalog)

		assert.Equal(t, 240, *walRange.WalSegmentsCount)
		assert.Equal(t, []apiclient.PhysicalBackupCopy{
			{StorageId: catalog.StorageID, Status: apiclient.PhysicalBackupCopyStatusSTORED},
			{StorageId: second, Status: apiclient.PhysicalBackupCopyStatusPENDING},
		}, walRange.Copies)
	})

	t.Run("folds a range to failing when one copy fails during its retry", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		second := catalog.withSecondStorage(t).StorageID
		catalog.insertContiguousWal(t, contiguousWalSpec{
			TimelineID: 1, FirstSegmentNo: 2, Count: 5, FirstReceivedAt: time.Now().UTC().Add(-time.Hour),
		})
		catalog.copyAllSegmentsTo(t, second)
		catalog.setSegmentCopies(t, segmentCopyChange{
			StorageID: second, SegmentIDs: catalog.listSegmentIDs(t)[2:3], Status: "COPYING", IsFailed: true,
		})

		walRange := requireSingleWalRange(t, catalog)

		assert.Equal(t, []apiclient.PhysicalBackupCopy{
			{StorageId: catalog.StorageID, Status: apiclient.PhysicalBackupCopyStatusSTORED},
			{StorageId: second, Status: apiclient.PhysicalBackupCopyStatusFAILING},
		}, walRange.Copies)
	})

	t.Run("folds a range to failing when one copy fails among 39 pending ones", func(t *testing.T) {
		t.Parallel()
		catalog, second := catalog240SegmentsInTwoStorages(t)
		segmentIDs := catalog.listSegmentIDs(t)
		catalog.setSegmentCopies(t, segmentCopyChange{
			StorageID: second, SegmentIDs: segmentIDs[:39], Status: "PENDING", IsFailed: false,
		})
		catalog.setSegmentCopies(t, segmentCopyChange{
			StorageID: second, SegmentIDs: segmentIDs[39:40], Status: "PENDING", IsFailed: true,
		})

		walRange := requireSingleWalRange(t, catalog)

		assert.Equal(t, []apiclient.PhysicalBackupCopy{
			{StorageId: catalog.StorageID, Status: apiclient.PhysicalBackupCopyStatusSTORED},
			{StorageId: second, Status: apiclient.PhysicalBackupCopyStatusFAILING},
		}, walRange.Copies)
	})

	t.Run("keeps 240 continuous segments one range without the error when the copy of segment 120 fails",
		func(t *testing.T) {
			t.Parallel()
			catalog, second := catalog240SegmentsInTwoStorages(t)
			catalog.setSegmentCopies(t, segmentCopyChange{
				StorageID: second, SegmentIDs: catalog.listSegmentIDs(t)[119:120], Status: "PENDING", IsFailed: true,
			})

			response := listPhysicalBackups(t, catalog, catalog.Owner)
			walRange := requireSingleWalRange(t, catalog)

			assert.Equal(t, 240, *walRange.WalSegmentsCount)
			assert.Equal(t, []apiclient.PhysicalBackupCopy{
				{StorageId: catalog.StorageID, Status: apiclient.PhysicalBackupCopyStatusSTORED},
				{StorageId: second, Status: apiclient.PhysicalBackupCopyStatusFAILING},
			}, walRange.Copies)
			assert.NotContains(t, string(response.Body), "AKIAIOSFODNN7EXAMPLE")
			assert.NotContains(t, string(response.Body), "Access Denied")
		})

	t.Run("lists no copies of a running full, a failed full and a canceled incremental", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		catalog.withSecondStorage(t)
		completed := catalog.seedCascadeFull(t, cascadeFullSpec{Age: time.Hour})
		running := catalog.insertFull(t, newInProgressFull(inProgressFullSpec{
			DatabaseID: catalog.DatabaseID, StorageID: catalog.StorageID, TimelineID: 1,
		}))
		failed := catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 5})
		catalog.App.ExecuteSQL(t, "UPDATE backups_physical SET status = 'ERROR' WHERE id = ?", failed.ID)
		canceled := catalog.seedCascadeIncremental(t, completed.ID, 3)
		catalog.App.ExecuteSQL(t, "UPDATE backups_physical SET status = 'CANCELED' WHERE id = ?", canceled.ID)

		listedRows := listCopyStatuses(t, catalog)

		require.Len(t, findListedRow(t, listedRows, completed.ID).Copies, 1)
		for _, backupID := range []uuid.UUID{running.ID, failed.ID, canceled.ID} {
			assert.Empty(t, findListedRow(t, listedRows, backupID).Copies, "%s", backupID)
		}
	})

	t.Run("lists the copies of a full in the order of the list and then the copy outside it", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		second := catalog.withSecondStorage(t).StorageID
		outside := catalog.createStorage(t)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{})
		catalog.insertStoredBackupCopy(t, full.ID, outside)
		catalog.insertStoredBackupCopy(t, full.ID, second)
		catalog.App.ExecuteSQL(t, `UPDATE backups_physical_copies
			SET status = 'PENDING', stored_at = NULL, last_failed_at = NOW(), last_error = ?
			WHERE backup_id = ? AND storage_id = ?`, failedCopyError, full.ID, second)

		response := listPhysicalBackups(t, catalog, catalog.Owner)
		listedFull := findListedRow(t, response.JSON200.Items, full.ID)

		assert.Equal(t, []apiclient.PhysicalBackupCopy{
			{StorageId: catalog.StorageID, Status: apiclient.PhysicalBackupCopyStatusSTORED},
			{StorageId: second, Status: apiclient.PhysicalBackupCopyStatusFAILING},
			{StorageId: outside, Status: apiclient.PhysicalBackupCopyStatusSTORED},
		}, listedFull.Copies)
		assert.NotContains(t, string(response.Body), "AKIAIOSFODNN7EXAMPLE")
	})

	t.Run("shows pending for a storage added after the 100th segment of a range until every copy is stored",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			firstReceivedAt := time.Now().UTC().Add(-5 * time.Hour)
			catalog.insertContiguousWal(t, contiguousWalSpec{
				TimelineID: 1, FirstSegmentNo: 2, Count: 100, FirstReceivedAt: firstReceivedAt,
			})
			added := catalog.createStorage(t)
			catalog.saveStorageList(t, catalog.StorageID, added)
			for _, segment := range catalog.insertContiguousWal(t, contiguousWalSpec{
				TimelineID: 1, FirstSegmentNo: 102, Count: 140, FirstReceivedAt: firstReceivedAt.Add(100 * time.Minute),
			}) {
				catalog.planPendingCopies(t, walCopiesOf(segment.ID))
			}
			segmentIDs := catalog.listSegmentIDs(t)

			assert.Equal(t, 240, catalog.countCopiesIn(t, added))
			assert.Equal(
				t,
				apiclient.PhysicalBackupCopyStatusPENDING,
				requireSingleWalRange(t, catalog).Copies[1].Status,
			)

			catalog.setSegmentCopies(t, segmentCopyChange{
				StorageID: added, SegmentIDs: segmentIDs[:239], Status: "STORED", IsFailed: false,
			})
			assert.Equal(
				t,
				apiclient.PhysicalBackupCopyStatusPENDING,
				requireSingleWalRange(t, catalog).Copies[1].Status,
			)

			catalog.setSegmentCopies(t, segmentCopyChange{
				StorageID: added, SegmentIDs: segmentIDs[239:], Status: "STORED", IsFailed: false,
			})
			walRange := requireSingleWalRange(t, catalog)

			assert.Equal(t, 240, *walRange.WalSegmentsCount)
			assert.Equal(t, []apiclient.PhysicalBackupCopy{
				{StorageId: catalog.StorageID, Status: apiclient.PhysicalBackupCopyStatusSTORED},
				{StorageId: added, Status: apiclient.PhysicalBackupCopyStatusSTORED},
			}, walRange.Copies)
		})

	t.Run("returns 404 without copies when the user is outside the workspace", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		catalog.withSecondStorage(t)
		catalog.seedCascadeFull(t, cascadeFullSpec{})
		stranger := catalog.App.CreateNonAdminUser(t, catalog.Admin)

		response := listPhysicalBackups(t, catalog, stranger)

		require.Equal(t, http.StatusNotFound, response.StatusCode(), "%s", response.Body)
		assert.Nil(t, response.JSON200)
		assert.NotContains(t, string(response.Body), "copies")
	})
}

func catalog240SegmentsInTwoStorages(t *testing.T) (*catalogFixture, uuid.UUID) {
	t.Helper()

	catalog := newCatalog(t)
	second := catalog.withSecondStorage(t).StorageID
	catalog.insertContiguousWal(t, contiguousWalSpec{
		TimelineID: 1, FirstSegmentNo: 2, Count: 240, FirstReceivedAt: time.Now().UTC().Add(-5 * time.Hour),
	})
	catalog.copyAllSegmentsTo(t, second)

	return catalog, second
}

func (catalog *catalogFixture) createStorage(t *testing.T) uuid.UUID {
	t.Helper()

	return catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
}

func (catalog *catalogFixture) insertStoredBackupCopy(t *testing.T, backupID, storageID uuid.UUID) {
	t.Helper()

	catalog.App.InsertPhysicalBackupCopy(t, apptest.PhysicalArtifactCopySeed{
		ArtifactID: backupID, DatabaseID: catalog.DatabaseID, StorageID: storageID,
		FileName: "copy-" + uuid.NewString(),
	})
}

// copyAllSegmentsTo gives every segment of the database a stored copy in the storage, as the copy
// worker leaves it.
func (catalog *catalogFixture) copyAllSegmentsTo(t *testing.T, storageID uuid.UUID) {
	t.Helper()

	catalog.App.ExecuteSQL(t, `INSERT INTO backups_physical_wal_segment_copies
			(wal_segment_id, storage_id, config_storage_id, file_name, status, stored_at)
		SELECT segments.id, @storageID, listed.id, 'copy-' || segments.id, 'STORED', NOW()
		FROM backups_physical_wal_segments AS segments
		JOIN backups_config_storages AS listed
			ON listed.database_id = segments.database_id AND listed.storage_id = @storageID
		WHERE segments.database_id = @databaseID`,
		map[string]any{"storageID": storageID, "databaseID": catalog.DatabaseID})
}

func (catalog *catalogFixture) listSegmentIDs(t *testing.T) []uuid.UUID {
	t.Helper()

	var segmentIDs []uuid.UUID
	catalog.App.QuerySQL(t, &segmentIDs,
		"SELECT id FROM backups_physical_wal_segments WHERE database_id = ? ORDER BY start_lsn", catalog.DatabaseID)

	return segmentIDs
}

// segmentCopyChange puts the copies of the segments in the storage into a status. A failed copy keeps
// its last failure and error, which the list must never show.
type segmentCopyChange struct {
	StorageID  uuid.UUID
	SegmentIDs []uuid.UUID
	Status     string
	IsFailed   bool
}

func (catalog *catalogFixture) setSegmentCopies(t *testing.T, change segmentCopyChange) {
	t.Helper()

	var lastFailedAt *time.Time
	var lastError *string
	if change.IsFailed {
		lastFailedAt, lastError = new(time.Now().UTC()), new(failedCopyError)
	}

	var storedAt *time.Time
	if change.Status == "STORED" {
		storedAt = new(time.Now().UTC())
	}

	catalog.App.ExecuteSQL(t, `UPDATE backups_physical_wal_segment_copies
		SET status = @status, stored_at = @storedAt, last_failed_at = @lastFailedAt, last_error = @lastError
		WHERE storage_id = @storageID AND wal_segment_id IN @segmentIDs`, map[string]any{
		"status": change.Status, "storedAt": storedAt, "lastFailedAt": lastFailedAt, "lastError": lastError,
		"storageID": change.StorageID, "segmentIDs": change.SegmentIDs,
	})
}

func listPhysicalBackups(
	t *testing.T,
	catalog *catalogFixture,
	session apptest.Session,
) *apiclient.ListPhysicalBackupsResponse {
	t.Helper()

	response, err := session.Client.ListPhysicalBackupsWithResponse(t.Context(), &apiclient.ListPhysicalBackupsParams{
		DatabaseId: catalog.DatabaseID, Type: nil, Status: nil, CreatedBefore: nil, Limit: new(1000), After: nil,
	})
	require.NoError(t, err)

	return response
}

func listCopyStatuses(t *testing.T, catalog *catalogFixture) []apiclient.PhysicalBackupListRow {
	t.Helper()

	response := listPhysicalBackups(t, catalog, catalog.Owner)
	require.NotNil(t, response.JSON200, "%s", response.Body)

	return response.JSON200.Items
}

func findListedRow(
	t *testing.T,
	listedRows []apiclient.PhysicalBackupListRow,
	rowID uuid.UUID,
) apiclient.PhysicalBackupListRow {
	t.Helper()

	for _, listedRow := range listedRows {
		if listedRow.Id == rowID {
			return listedRow
		}
	}

	require.Failf(t, "the row is not listed", "%s", rowID)

	return apiclient.PhysicalBackupListRow{}
}

func requireSingleWalRange(t *testing.T, catalog *catalogFixture) apiclient.PhysicalBackupListRow {
	t.Helper()

	var walRanges []apiclient.PhysicalBackupListRow
	for _, listedRow := range listCopyStatuses(t, catalog) {
		if listedRow.Type == apiclient.PhysicalBackupListRowTypeWAL {
			walRanges = append(walRanges, listedRow)
		}
	}
	require.Len(t, walRanges, 1)
	require.NotNil(t, walRanges[0].WalSegmentsCount)

	return walRanges[0]
}

// getListedCopyStatus reads the status the list shows for the row's copy in the storage, empty when the
// row lists none there. A WAL range row takes the ID of its lowest segment.
func (catalog *catalogFixture) getListedCopyStatus(t *testing.T, rowID, storageID uuid.UUID) string {
	t.Helper()

	for _, listedCopy := range findListedRow(t, listCopyStatuses(t, catalog), rowID).Copies {
		if listedCopy.StorageId == storageID {
			return string(listedCopy.Status)
		}
	}

	return ""
}
