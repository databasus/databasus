package catalog_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
)

func TestRemovePhysicalBackupStorage(t *testing.T) {
	t.Parallel()

	t.Run("removes only the copies in B when a synced B leaves the list", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		secondary := catalog.withSecondStorage(t)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 1, Offset: 0x28})
		incremental := catalog.seedCascadeIncremental(t, full.ID, 2)
		wal := catalog.seedCascadeWal(t, cascadeWalSpec{Segment: 3})
		history := catalog.seedHistory(t, 1)
		secondaryFiles := catalog.insertSecondCopies(t, secondary.StorageID, full.ID, incremental.ID)
		secondaryFiles = append(secondaryFiles, catalog.insertSecondWalCopy(t, secondary.StorageID, wal.ID))
		secondaryFiles = append(secondaryFiles, catalog.insertSecondHistoryCopy(t, secondary.StorageID, history.ID))
		running := catalog.insertFull(t, newInProgressFull(inProgressFullSpec{
			DatabaseID: catalog.DatabaseID, StorageID: catalog.StorageID, TimelineID: 1,
		}))
		generation := catalog.getHistoryGeneration(t)

		catalog.saveStorageList(t, catalog.StorageID)

		catalog.assertFullPresent(t, full.ID)
		catalog.assertIncrementalPresent(t, incremental.ID)
		catalog.assertWalPresent(t, wal.ID)
		catalog.assertHistoryPresent(t, history.ID, true)
		assert.Equal(t, &running.ID, catalog.getRunningBackupID(t))
		assert.Zero(t, catalog.countCopiesIn(t, secondary.StorageID))
		assert.ElementsMatch(t, secondaryFiles, catalog.pendingFiles(t, secondary.StorageID))
		assert.Empty(t, catalog.pendingFiles(t, catalog.StorageID))
		assert.Equal(t, generation, catalog.getHistoryGeneration(t))
	})

	t.Run("turns ten WAL segments stored only in A into a gap when A leaves the list", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		secondary := catalog.withSecondStorage(t)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 1, Offset: 0x28})
		catalog.insertSecondCopies(t, secondary.StorageID, full.ID)
		var lostWal []*apptest.PhysicalWalSegmentSeed
		for segment := 2; segment <= 11; segment++ {
			lostWal = append(lostWal, catalog.seedCascadeWal(t, cascadeWalSpec{Segment: segment}))
		}
		keptWal := catalog.seedCascadeWal(t, cascadeWalSpec{Segment: 12})
		catalog.insertSecondWalCopy(t, secondary.StorageID, keptWal.ID)

		catalog.saveStorageList(t, secondary.StorageID)

		for _, segment := range lostWal {
			catalog.assertWalGone(t, segment.ID)
		}
		catalog.assertWalPresent(t, keptWal.ID)
		catalog.assertFullPresent(t, full.ID)
		for _, segment := range lostWal {
			assert.Contains(t, catalog.pendingFiles(t, catalog.StorageID), *segment.FileName)
		}
	})

	t.Run("removes INCR 2 and 3 and keeps the chain when INCR 2 lies only in A", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		secondary := catalog.withSecondStorage(t)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 1, Offset: 0x28})
		first := catalog.seedChainedIncremental(t, full.ID, nil, 2)
		second := catalog.seedChainedIncremental(t, full.ID, &first.ID, 3)
		third := catalog.seedChainedIncremental(t, full.ID, &second.ID, 4)
		catalog.insertSecondCopies(t, secondary.StorageID, full.ID, first.ID, third.ID)
		generation := catalog.getHistoryGeneration(t)

		catalog.saveStorageList(t, secondary.StorageID)

		catalog.assertFullPresent(t, full.ID)
		catalog.assertIncrementalPresent(t, first.ID)
		catalog.assertIncrementalGone(t, second.ID)
		catalog.assertIncrementalGone(t, third.ID)
		assert.Equal(t, generation, catalog.getHistoryGeneration(t))
		assert.False(t, catalog.getBackupRequests(t).IsFullRequested)
	})

	t.Run("removes an INCR stored only in A on a save that never read the removal impact", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		secondary := catalog.withSecondStorage(t)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 1, Offset: 0x28})
		incremental := catalog.seedCascadeIncremental(t, full.ID, 2)
		catalog.insertSecondCopies(t, secondary.StorageID, full.ID)

		catalog.saveStorageList(t, secondary.StorageID)

		catalog.assertFullPresent(t, full.ID)
		catalog.assertIncrementalGone(t, incremental.ID)
		assert.Contains(t, catalog.pendingFiles(t, catalog.StorageID), *incremental.FileName)
	})

	t.Run("removes the only chain and requests a FULL when B replaces A", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		targetStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		full, incremental, wal := seedOneOfEachType(t, catalog)
		generation := catalog.getHistoryGeneration(t)

		catalog.saveStorageList(t, targetStorageID)

		assert.Empty(t, getBackups(t, catalog, "").Backups)
		catalog.assertWalGone(t, wal.ID)
		assert.Equal(t, generation+1, catalog.getHistoryGeneration(t))
		assert.True(t, catalog.getBackupRequests(t).IsFullRequested)
		pending := catalog.pendingFiles(t, catalog.StorageID)
		for _, name := range []string{*full.FileName, *incremental.FileName, *wal.FileName} {
			assert.Contains(t, pending, name)
		}
	})

	t.Run("keeps the backups and requires a FULL when A is assigned again after clearing", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		full, incremental, wal := seedOneOfEachType(t, catalog)
		catalog.clearStorageList(t)
		generation := catalog.getHistoryGeneration(t)

		catalog.saveStorageList(t, catalog.StorageID)

		catalog.assertFullPresent(t, full.ID)
		catalog.assertIncrementalPresent(t, incremental.ID)
		catalog.assertWalPresent(t, wal.ID)
		assert.Equal(t, generation+1, catalog.getHistoryGeneration(t))
		assert.True(t, catalog.getBackupRequests(t).IsFullRequested)
		assert.Empty(t, catalog.pendingFiles(t, catalog.StorageID))
	})

	t.Run("deletes the copies in A and requires a FULL when B is assigned after clearing A, B", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		secondary := catalog.withSecondStorage(t)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 1, Offset: 0x28})
		catalog.insertSecondCopies(t, secondary.StorageID, full.ID)
		catalog.clearStorageList(t)
		generation := catalog.getHistoryGeneration(t)

		catalog.saveStorageList(t, secondary.StorageID)

		catalog.assertFullPresent(t, full.ID)
		assert.Zero(t, catalog.countCopiesIn(t, catalog.StorageID))
		assert.Contains(t, catalog.pendingFiles(t, catalog.StorageID), *full.FileName)
		assert.Equal(t, generation+1, catalog.getHistoryGeneration(t))
		assert.True(t, catalog.getBackupRequests(t).IsFullRequested)
	})

	t.Run("moves the copies to the new list rows and stores the copy in B when A, B returns after clearing "+
		"during the copy", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		full := catalog.seedStoredFull(t, storedFullSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive copied across a cleared list"),
			IsEncrypted: false, CreatedAt: time.Time{},
		})
		heldUpload := catalog.Second.HoldNextUpload(t, catalog.Owner, catalog.DatabaseID.String())
		catalog.App.RunJobPass(t, copyDeliveryJobName)
		<-heldUpload.Started
		catalog.clearStorageList(t)
		heldUpload.Release()
		catalog.waitUntilNoCopyRuns(t, catalog.Second.StorageID)

		catalog.saveStorageList(t, catalog.StorageID, catalog.Second.StorageID)

		assert.Equal(t, catalog.getListRowID(t, catalog.StorageID),
			catalog.getCopyListRowID(t, full.Copies, catalog.StorageID))
		assert.Equal(t, catalog.getListRowID(t, catalog.Second.StorageID),
			catalog.getCopyListRowID(t, full.Copies, catalog.Second.StorageID))
		catalog.App.Clock.Advance(time.Minute)
		catalog.deliverCopyUntil(t, full.Copies, catalog.Second.StorageID, "STORED")
	})

	t.Run("keeps F2 with its WAL and history and removes F1, the WAL and history only in A and the running "+
		"FULL when B replaces A, B", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		secondary := catalog.withSecondStorage(t)
		formerFull := catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 1, TimelineID: 1, Offset: 0x28})
		formerWal := catalog.seedCascadeWal(t, cascadeWalSpec{Segment: 1, TimelineID: 1})
		formerHistory := catalog.seedHistory(t, 1)
		survivingFull := secondary.seedCascadeFull(t, cascadeFullSpec{Segment: 4, TimelineID: 2, Offset: 0x28})
		boundaryWal := secondary.seedCascadeWal(t, cascadeWalSpec{Segment: 4, TimelineID: 2})
		laterWal := secondary.seedCascadeWal(t, cascadeWalSpec{Segment: 5, TimelineID: 2})
		survivingHistory := secondary.seedHistory(t, 2)
		for _, copies := range []artifactCopies{
			backupCopiesOf(survivingFull.ID), walCopiesOf(boundaryWal.ID), walCopiesOf(laterWal.ID),
			historyCopiesOf(survivingHistory.ID),
		} {
			catalog.planPendingCopies(t, copies)
		}
		running := catalog.insertFull(t, newInProgressFull(inProgressFullSpec{
			DatabaseID: catalog.DatabaseID, StorageID: catalog.StorageID, TimelineID: 2,
		}))

		catalog.saveStorageList(t, secondary.StorageID)

		catalog.assertFullGone(t, formerFull.ID)
		catalog.assertFullGone(t, running.ID)
		assert.Nil(t, catalog.getRunningBackupID(t))
		catalog.assertWalGone(t, formerWal.ID)
		catalog.assertHistoryPresent(t, formerHistory.ID, false)
		catalog.assertFullPresent(t, survivingFull.ID)
		catalog.assertWalPresent(t, boundaryWal.ID)
		catalog.assertWalPresent(t, laterWal.ID)
		catalog.assertHistoryPresent(t, survivingHistory.ID, true)
		assert.Zero(t, catalog.countCopiesIn(t, catalog.StorageID))
		pending := catalog.pendingFiles(t, catalog.StorageID)
		for _, name := range []string{*formerFull.FileName, *formerWal.FileName, formerHistory.FileName} {
			assert.Contains(t, pending, name)
		}
		assert.Empty(t, catalog.pendingFiles(t, secondary.StorageID))
	})
}

func (catalog *catalogFixture) seedChainedIncremental(
	t *testing.T,
	fullID uuid.UUID,
	parentIncrementalID *uuid.UUID,
	segment int,
) *apptest.PhysicalIncrementalBackupSeed {
	t.Helper()

	incremental := newIncrementalSeed(incrementalSeedSpec{
		DatabaseID: catalog.DatabaseID, StorageID: catalog.StorageID, RootFullBackupID: fullID,
		ParentIncrementalBackupID: parentIncrementalID, TimelineID: 1,
		StartLSN: catalogLSN(segment), StopLSN: catalogLSN(segment + 1),
	})
	incremental.ManifestFileName = new(*incremental.FileName + ".manifest")

	return catalog.insertIncremental(t, incremental)
}

func (catalog *catalogFixture) insertSecondHistoryCopy(t *testing.T, storageID, historyID uuid.UUID) string {
	t.Helper()

	fileName := "second-" + uuid.NewString()
	catalog.App.InsertPhysicalWalHistoryFileCopy(t, apptest.PhysicalArtifactCopySeed{
		ArtifactID: historyID, DatabaseID: catalog.DatabaseID, StorageID: storageID, FileName: fileName,
	})

	return fileName
}

func (catalog *catalogFixture) clearStorageList(t *testing.T) {
	t.Helper()

	cleared := catalog.saveStorageSelection(t, nil)
	require.Equal(t, http.StatusOK, cleared.StatusCode(), "%s", cleared.Body)
}

func (catalog *catalogFixture) getHistoryGeneration(t *testing.T) int64 {
	t.Helper()

	var generation int64
	catalog.App.QuerySQL(t, &generation, "SELECT history_generation FROM backups_configs WHERE database_id = ?",
		catalog.DatabaseID)

	return generation
}

func (catalog *catalogFixture) countCopiesIn(t *testing.T, storageID uuid.UUID) int {
	t.Helper()

	var count int
	catalog.App.QuerySQL(t, &count, `SELECT
			(SELECT count(*) FROM backups_physical_copies JOIN backups_physical
				ON backups_physical.id = backups_physical_copies.backup_id
				WHERE backups_physical.database_id = @databaseID AND backups_physical_copies.storage_id = @storageID) +
			(SELECT count(*) FROM backups_physical_wal_segment_copies JOIN backups_physical_wal_segments
				ON backups_physical_wal_segments.id = backups_physical_wal_segment_copies.wal_segment_id
				WHERE backups_physical_wal_segments.database_id = @databaseID
					AND backups_physical_wal_segment_copies.storage_id = @storageID) +
			(SELECT count(*) FROM backups_physical_wal_history_file_copies JOIN backups_physical_wal_history_files
				ON backups_physical_wal_history_files.id = backups_physical_wal_history_file_copies.wal_history_file_id
				WHERE backups_physical_wal_history_files.database_id = @databaseID
					AND backups_physical_wal_history_file_copies.storage_id = @storageID)`,
		map[string]any{"databaseID": catalog.DatabaseID, "storageID": storageID})

	return count
}

func (catalog *catalogFixture) getListRowID(t *testing.T, storageID uuid.UUID) uuid.UUID {
	t.Helper()

	var rowIDs []uuid.UUID
	catalog.App.QuerySQL(t, &rowIDs, "SELECT id FROM backups_config_storages WHERE database_id = ? AND storage_id = ?",
		catalog.DatabaseID, storageID)
	require.Len(t, rowIDs, 1)

	return rowIDs[0]
}

func (catalog *catalogFixture) getCopyListRowID(t *testing.T, copies artifactCopies, storageID uuid.UUID) uuid.UUID {
	t.Helper()

	var rowIDs []uuid.UUID
	catalog.App.QuerySQL(t, &rowIDs, "SELECT config_storage_id FROM "+copies.Table+" WHERE "+copies.ArtifactColumn+
		" = ? AND storage_id = ?", copies.ArtifactID, storageID)
	require.Len(t, rowIDs, 1)

	return rowIDs[0]
}
