package catalog_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestPhysicalWalRetentionAcrossStorages(t *testing.T) {
	t.Parallel()

	t.Run("queues the files of both copies when retention removes a chain stored in two storages", func(t *testing.T) {
		t.Parallel()
		cleaner := newCleanerCatalog(t)
		secondStorageID := cleaner.withSecondStorage(t).StorageID
		cleaner.listedStorageIDs = []uuid.UUID{cleaner.StorageID, secondStorageID}
		configureRetentionSchedule(&cleaner.Config)
		cleaner.Config.Retention.ChainsCount = 1
		active := cleaner.seedChainFull(t, chainFullSpec{StartSegment: 8, AgeHours: 0})
		kept := cleaner.seedChainFull(t, chainFullSpec{StartSegment: 4, AgeHours: 6})
		removed := cleaner.seedChainFull(t, chainFullSpec{StartSegment: 0, AgeHours: 12})
		removedWal := cleaner.seedCascadeWal(t, cascadeWalSpec{Segment: 1, Age: time.Since(*removed.CompletedAt)})
		removedIncremental := cleaner.seedCascadeIncremental(t, removed.ID, 2)
		cleaner.App.ExecuteSQL(t, "UPDATE backups_physical SET created_at=?, completed_at=? WHERE id=?",
			*removed.CompletedAt, *removed.CompletedAt, removedIncremental.ID)
		primaryFiles := []string{
			*removed.FileName, *removed.FileName + ".manifest", *removedWal.FileName,
			*removedIncremental.FileName, *removedIncremental.ManifestFileName,
		}
		secondaryFiles := cleaner.insertSecondCopies(t, secondStorageID, removed.ID, removedIncremental.ID)
		secondaryFiles = append(secondaryFiles, cleaner.insertSecondWalCopy(t, secondStorageID, removedWal.ID))

		cleaner.clean(t, apiclient.PhysicalRetentionPolicyCHAINS)

		assert.True(t, cleaner.fullExists(t, active.ID))
		assert.True(t, cleaner.fullExists(t, kept.ID))
		assert.False(t, cleaner.fullExists(t, removed.ID))
		assert.False(t, cleaner.walExists(t, removedWal.ID))
		primaryPending := cleaner.pendingFiles(t, cleaner.StorageID)
		for _, fileName := range primaryFiles {
			assert.Contains(t, primaryPending, fileName)
		}
		assert.ElementsMatch(t, secondaryFiles, cleaner.pendingFiles(t, secondStorageID))
	})

	t.Run("keeps timeline 2 wal when its history lies only in the second storage", func(t *testing.T) {
		t.Parallel()
		cleaner := newCleanerCatalog(t)
		secondary := cleaner.withSecondStorage(t)
		cleaner.listedStorageIDs = []uuid.UUID{cleaner.StorageID, secondary.StorageID}
		configureRetentionSchedule(&cleaner.Config)
		cleaner.seedCascadeFull(t, cascadeFullSpec{Segment: 1, Offset: 0x28})
		secondary.seedPromotionHistory(t, promotionHistorySpec{})
		wal := cleaner.seedPromotedWal(t)

		cleaner.clean(t, apiclient.PhysicalRetentionPolicyCHAINS)
		cleaner.App.RunJobPass(t, "storage_file_deletion")

		for _, segment := range wal.PromotedSegments {
			cleaner.assertWalPresent(t, segment.ID)
		}
		cleaner.assertWalPresent(t, wal.FormerSegments[3].ID)
		cleaner.assertWalGone(t, wal.FormerSegments[4].ID)
	})

	t.Run("keeps timeline 2 wal as pending history when its only history copy left with a removed storage",
		func(t *testing.T) {
			t.Parallel()
			cleaner := newCleanerCatalog(t)
			secondary := cleaner.withSecondStorage(t)
			configureRetentionSchedule(&cleaner.Config)
			cleaner.seedCascadeFull(t, cascadeFullSpec{Segment: 1, Offset: 0x28})
			history := secondary.seedPromotionHistory(t, promotionHistorySpec{})
			wal := cleaner.seedPromotedWal(t)
			cleaner.saveStorageList(t, cleaner.StorageID)
			cleaner.assertHistoryPresent(t, history.ID, false)
			for _, segment := range wal.PromotedSegments {
				assert.Equal(t, "STORED", cleaner.getWalCopyStatus(t, segment.ID, cleaner.StorageID))
			}

			cleaner.clean(t, apiclient.PhysicalRetentionPolicyCHAINS)
			cleaner.App.RunJobPass(t, "storage_file_deletion")

			for _, segment := range wal.PromotedSegments {
				cleaner.assertWalPresent(t, segment.ID)
				assert.Equal(t, "STORED", cleaner.getWalCopyStatus(t, segment.ID, cleaner.StorageID))
			}
			cleaner.assertHistoryPresent(t, history.ID, false)
		})
}

func (catalog *catalogFixture) insertSecondCopies(t *testing.T, storageID uuid.UUID, backupIDs ...uuid.UUID) []string {
	t.Helper()

	copyFiles := make([]string, 0, 2*len(backupIDs))
	for _, backupID := range backupIDs {
		fileName := "second-" + uuid.NewString()
		catalog.App.InsertPhysicalBackupCopy(t, apptest.PhysicalArtifactCopySeed{
			ArtifactID: backupID, DatabaseID: catalog.DatabaseID, StorageID: storageID, FileName: fileName,
		})
		copyFiles = append(copyFiles, fileName, fileName+".manifest")
	}

	return copyFiles
}

func (catalog *catalogFixture) insertSecondWalCopy(t *testing.T, storageID, segmentID uuid.UUID) string {
	t.Helper()

	fileName := "second-" + uuid.NewString()
	catalog.App.InsertPhysicalWalSegmentCopy(t, apptest.PhysicalArtifactCopySeed{
		ArtifactID: segmentID, DatabaseID: catalog.DatabaseID, StorageID: storageID, FileName: fileName,
	})

	return fileName
}

func (catalog *catalogFixture) getWalCopyStatus(t *testing.T, segmentID, storageID uuid.UUID) string {
	t.Helper()

	var statuses []string
	catalog.App.QuerySQL(t, &statuses,
		"SELECT status FROM backups_physical_wal_segment_copies WHERE wal_segment_id = ? AND storage_id = ?",
		segmentID, storageID)
	if len(statuses) == 0 {
		return ""
	}

	return statuses[0]
}
