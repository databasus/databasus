package catalog_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

const (
	backupCopiesTable      = "backups_physical_copies"
	walSegmentCopiesTable  = "backups_physical_wal_segment_copies"
	historyFileCopiesTable = "backups_physical_wal_history_file_copies"
)

func TestPhysicalBackupCopyLimits(t *testing.T) {
	t.Parallel()

	t.Run("runs at most one full and three wal copies into one storage at a time", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		seeded := catalog.seedCopyBacklog(t, copyBacklogSpec{FullCount: 3, WalCount: 6})
		heldUploads := catalog.Second.HoldUploads(t, catalog.Owner, "")

		catalog.App.RunJobPass(t, copyDeliveryJobName)

		assert.Equal(t, 1, catalog.countCopying(t, backupCopiesTable, catalog.Second.StorageID))
		assert.Equal(t, 3, catalog.countCopying(t, walSegmentCopiesTable, catalog.Second.StorageID))
		heldUploads.Release()
		catalog.deliverAll(t, seeded)
	})

	t.Run("keeps two databases copying into one storage within its limits together", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		other := *catalog.catalogFixture
		other.DatabaseID = createSecondPhysicalDatabase(t, catalog.catalogFixture).ID
		other.saveStorageList(t, catalog.StorageID, catalog.Second.StorageID)
		seeded := catalog.seedCopyBacklog(t, copyBacklogSpec{FullCount: 2, WalCount: 5})
		otherSeeded := other.seedCopyBacklog(t, copyBacklogSpec{FullCount: 2, WalCount: 5})
		heldUploads := catalog.Second.HoldUploads(t, catalog.Owner, "")

		catalog.App.RunJobPass(t, copyDeliveryJobName)

		assert.Equal(t, 1, catalog.countCopying(t, backupCopiesTable, catalog.Second.StorageID))
		assert.Equal(t, 3, catalog.countCopying(t, walSegmentCopiesTable, catalog.Second.StorageID))
		heldUploads.Release()
		catalog.deliverAll(t, seeded)
		other.deliverAll(t, otherSeeded)
	})

	t.Run("starts pending history and full copies before older pending wal copies", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		seeded := catalog.seedCopyBacklog(t, copyBacklogSpec{FullCount: 0, WalCount: 5})
		createdAt := time.Now().UTC().Add(time.Hour)
		seeded = append(
			seeded,
			catalog.seedStoredHistory(
				t,
				storedHistorySpec{StorageID: catalog.StorageID, TimelineID: 2, CreatedAt: createdAt},
			),
			catalog.seedStoredHistory(
				t,
				storedHistorySpec{StorageID: catalog.StorageID, TimelineID: 3, CreatedAt: createdAt},
			),
			catalog.seedStoredFull(t, storedFullSpec{
				StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive of a newer full"),
				IsEncrypted: false, CreatedAt: createdAt,
			}),
		)
		heldUploads := catalog.Second.HoldUploads(t, catalog.Owner, "")

		catalog.App.RunJobPass(t, copyDeliveryJobName)

		assert.Equal(t, 2, catalog.countCopying(t, historyFileCopiesTable, catalog.Second.StorageID))
		assert.Equal(t, 1, catalog.countCopying(t, backupCopiesTable, catalog.Second.StorageID))
		assert.Equal(t, 1, catalog.countCopying(t, walSegmentCopiesTable, catalog.Second.StorageID))
		heldUploads.Release()
		catalog.deliverAll(t, seeded)
	})

	for _, shouldRefuseIncident := range []bool{false, true} {
		name := "runs one attempt at a time into a storage whose last attempt failed"
		if shouldRefuseIncident {
			name += " when incident persistence fails"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			catalog := newCopyDeliveryCatalog(t)
			catalog.Second.MakeUnavailable(t, catalog.Owner)
			seeded := catalog.seedCopyBacklog(t, copyBacklogSpec{FullCount: 0, WalCount: 4})
			if shouldRefuseIncident {
				catalog.App.ExecuteSQL(
					t,
					"ALTER TABLE backups_storage_write_incidents RENAME TO inaccessible_incidents",
				)
			}
			catalog.App.RunJobPass(t, copyDeliveryJobName)
			catalog.waitUntilNoCopyRuns(t, catalog.Second.StorageID)
			catalog.App.WaitForBackupRuns(t)
			if shouldRefuseIncident {
				catalog.App.ExecuteSQL(
					t,
					"ALTER TABLE inaccessible_incidents RENAME TO backups_storage_write_incidents",
				)
			}
			catalog.Second.MakeAvailable(t, catalog.Owner)
			heldUploads := catalog.Second.HoldUploads(t, catalog.Owner, "")
			catalog.App.Clock.Advance(2 * time.Hour)

			catalog.App.RunJobPass(t, copyDeliveryJobName)
			catalog.App.RunJobPass(t, copyDeliveryJobName)

			assert.Equal(t, 1, catalog.countCopying(t, walSegmentCopiesTable, catalog.Second.StorageID))
			heldUploads.Release()
			catalog.deliverAll(t, seeded)
		})
	}

	t.Run("makes the waiting copies into a storage due right after a copy into it succeeds", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		catalog.Second.MakeUnavailable(t, catalog.Owner)
		failedSegments := catalog.seedCopyBacklog(t, copyBacklogSpec{FullCount: 0, WalCount: 3})
		for _, segment := range failedSegments {
			catalog.deliverCopyUntil(t, segment.Copies, catalog.Second.StorageID, "FAILING")
		}
		catalog.Second.MakeAvailable(t, catalog.Owner)
		newSegment := catalog.seedStoredWal(t, storedWalSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, SegmentNo: 10, ReceivedAt: time.Time{},
		})

		catalog.deliverCopyUntil(t, newSegment.Copies, catalog.Second.StorageID, "STORED")

		for _, segment := range failedSegments {
			assert.False(t, catalog.getCopyState(t, segment.Copies, catalog.Second.StorageID).NextAttemptAt.
				After(catalog.App.Clock.Now()))
		}
		catalog.deliverAll(t, failedSegments)
	})
}

type copyBacklogSpec struct {
	FullCount int
	WalCount  int
}

// seedCopyBacklog stores fulls and WAL segments in the first storage, each with a pending copy in
// the second. The segments are received before the fulls are created.
func (catalog *catalogFixture) seedCopyBacklog(t *testing.T, spec copyBacklogSpec) []storedArtifact {
	t.Helper()

	firstReceivedAt := time.Now().UTC().Add(-time.Hour)
	var seeded []storedArtifact
	for segmentNo := 1; segmentNo <= spec.WalCount; segmentNo++ {
		seeded = append(seeded, catalog.seedStoredWal(t, storedWalSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, SegmentNo: segmentNo,
			ReceivedAt: firstReceivedAt.Add(time.Duration(segmentNo) * time.Second),
		}))
	}

	for range spec.FullCount {
		seeded = append(seeded, catalog.seedStoredFull(t, storedFullSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive of a backlog full"),
			IsEncrypted: false, CreatedAt: time.Time{},
		}))
	}

	return seeded
}

// deliverAll runs copy passes until every artifact has a stored copy in every other storage of the
// list. It never moves the clock, so it also checks that the copies are due.
func (catalog *catalogFixture) deliverAll(t *testing.T, artifacts []storedArtifact) {
	t.Helper()

	var listedStorageIDs []uuid.UUID
	catalog.App.QuerySQL(t, &listedStorageIDs,
		"SELECT storage_id FROM backups_config_storages WHERE database_id = ? AND storage_id <> ?",
		catalog.DatabaseID, catalog.StorageID)
	for _, artifact := range artifacts {
		for _, storageID := range listedStorageIDs {
			catalog.deliverCopyUntil(t, artifact.Copies, storageID, "STORED")
		}
	}
}
