package backups_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testplatform"
)

func TestPhysicalStorageRemovalImpact(t *testing.T) {
	testplatform.Require(t, "internal/modules/backups")
	t.Parallel()

	t.Run("counts the unsynced incrementals and the last hour of wal when the sync is not finished",
		func(t *testing.T) {
			t.Parallel()
			removal := newPhysicalRemovalImpact(t)
			chain := removal.seedChainInPrimary(t, 3)
			removal.copyToSecondary(t, "backups_physical_copies", chain.FullID, chain.IncrementalIDs[0])
			hourAgo := removal.now.Add(-time.Hour)
			removal.seedSegments(t, 1, 10, hourAgo.Add(-time.Hour), true)
			lostSegments := removal.seedSegments(t, 11, 240, hourAgo, false)
			removal.addSecondaryStorage(t)

			response := requestStorageRemovalImpact(t, removal.list.tm.owner, removal.list.DatabaseID,
				removal.list.StorageID)

			require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
			assert.Equal(t, int64(2), response.JSON200.BackupsToDeleteCount)
			assert.Zero(t, response.JSON200.FullBackupsToDeleteCount)
			assert.Equal(t, int64(2), response.JSON200.IncrementalBackupsToDeleteCount)
			assert.Equal(t, int64(240), response.JSON200.LostWalSegmentCount)
			assert.Equal(t, []apiclient.WalStreamTimeRange{
				{From: lostSegments[0], To: lostSegments[len(lostSegments)-1]},
			}, toUTCTimeRanges(response.JSON200.LostWalTimeRanges))
		})

	t.Run("counts the incrementals built on a lost incremental", func(t *testing.T) {
		t.Parallel()
		removal := newPhysicalRemovalImpact(t)
		chain := removal.seedChainInPrimary(t, 3)
		removal.copyToSecondary(t, "backups_physical_copies",
			chain.FullID, chain.IncrementalIDs[0], chain.IncrementalIDs[2])
		removal.addSecondaryStorage(t)

		response := requestStorageRemovalImpact(t, removal.list.tm.owner, removal.list.DatabaseID,
			removal.list.StorageID)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Zero(t, response.JSON200.FullBackupsToDeleteCount)
		assert.Equal(t, int64(2), response.JSON200.IncrementalBackupsToDeleteCount)
		assert.Equal(t, int64(2), response.JSON200.BackupsToDeleteCount)
	})

	t.Run("counts a lost full together with every incremental of its chain", func(t *testing.T) {
		t.Parallel()
		removal := newPhysicalRemovalImpact(t)
		chain := removal.seedChainInPrimary(t, 2)
		removal.copyToSecondary(t, "backups_physical_copies", chain.IncrementalIDs...)
		removal.addSecondaryStorage(t)

		response := requestStorageRemovalImpact(t, removal.list.tm.owner, removal.list.DatabaseID,
			removal.list.StorageID)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Equal(t, int64(1), response.JSON200.FullBackupsToDeleteCount)
		assert.Equal(t, int64(2), response.JSON200.IncrementalBackupsToDeleteCount)
		assert.Equal(t, int64(3), response.JSON200.BackupsToDeleteCount)
	})

	t.Run("returns two wal ranges for a lost segment from yesterday and the lost last hour", func(t *testing.T) {
		t.Parallel()
		removal := newPhysicalRemovalImpact(t)
		yesterday := removal.now.Add(-24 * time.Hour)
		lostYesterday := removal.seedSegments(t, 1, 1, yesterday, false)
		removal.seedSegments(t, 2, 4, yesterday.Add(time.Minute), true)
		lostLastHour := removal.seedSegments(t, 6, 4, removal.now.Add(-time.Hour), false)
		removal.addSecondaryStorage(t)

		response := requestStorageRemovalImpact(t, removal.list.tm.owner, removal.list.DatabaseID,
			removal.list.StorageID)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Equal(t, int64(5), response.JSON200.LostWalSegmentCount)
		assert.Equal(t, []apiclient.WalStreamTimeRange{
			{From: lostLastHour[0], To: lostLastHour[3]},
			{From: lostYesterday[0], To: lostYesterday[0]},
		}, toUTCTimeRanges(response.JSON200.LostWalTimeRanges))
	})

	t.Run("returns the 10 newest wal ranges when more runs are lost", func(t *testing.T) {
		t.Parallel()
		removal := newPhysicalRemovalImpact(t)
		start := removal.now.Add(-time.Hour)
		var lostTimes []time.Time
		for run := range 11 {
			segment := 1 + 2*run
			lostReceivedAt := start.Add(time.Duration(segment) * time.Minute)
			lostTimes = append(lostTimes, removal.seedSegments(t, segment, 1, lostReceivedAt, false)...)
			removal.seedSegments(t, segment+1, 1, lostReceivedAt.Add(time.Minute), true)
		}
		removal.addSecondaryStorage(t)

		response := requestStorageRemovalImpact(t, removal.list.tm.owner, removal.list.DatabaseID,
			removal.list.StorageID)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Equal(t, int64(11), response.JSON200.LostWalSegmentCount)
		var newestRuns []apiclient.WalStreamTimeRange
		for index := len(lostTimes) - 1; index >= 1; index-- {
			newestRuns = append(newestRuns, apiclient.WalStreamTimeRange{From: lostTimes[index], To: lostTimes[index]})
		}
		assert.Equal(t, newestRuns, toUTCTimeRanges(response.JSON200.LostWalTimeRanges))
	})

	t.Run("counts nothing when the remaining storage holds every artifact", func(t *testing.T) {
		t.Parallel()
		removal := newPhysicalRemovalImpact(t)
		chain := removal.seedChainInPrimary(t, 1)
		backupIDs := append([]uuid.UUID{chain.FullID}, chain.IncrementalIDs...)
		removal.copyToSecondary(t, "backups_physical_copies", backupIDs...)
		removal.seedSegments(t, 1, 5, removal.now.Add(-time.Hour), true)
		removal.addSecondaryStorage(t)

		response := requestStorageRemovalImpact(t, removal.list.tm.owner, removal.list.DatabaseID,
			removal.secondaryStorageID)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Equal(t, apiclient.BackupConfigStorageRemovalImpact{
			BackupsToDeleteCount: 0, FullBackupsToDeleteCount: 0, IncrementalBackupsToDeleteCount: 0,
			LostWalSegmentCount: 0, LostWalTimeRanges: []apiclient.WalStreamTimeRange{},
		}, *response.JSON200)
	})

	t.Run("returns zeros and no wal ranges for a logical config", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		databaseID := tm.insertLogicalDatabase(t)
		storageID := tm.createLocalStorage(t)
		saveStorageList(t, tm, databaseID, apiclient.BackupEncryptionNONE, apptest.ToStorageInputs(storageID))
		insertCopiedBackup(t, tm, databaseID, 1,
			seededCopy{storageID: storageID, status: apiclient.LogicalBackupCopyStatusSTORED})

		response := requestStorageRemovalImpact(t, tm.owner, databaseID, storageID)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Equal(t, apiclient.BackupConfigStorageRemovalImpact{
			BackupsToDeleteCount: 1, FullBackupsToDeleteCount: 0, IncrementalBackupsToDeleteCount: 0,
			LostWalSegmentCount: 0, LostWalTimeRanges: []apiclient.WalStreamTimeRange{},
		}, *response.JSON200)
	})

	t.Run("returns 404 when the physical database belongs to another workspace", func(t *testing.T) {
		t.Parallel()
		removal := newPhysicalRemovalImpact(t)
		removal.seedChainInPrimary(t, 1)
		stranger := removal.list.tm.app.CreateNonAdminUser(t, removal.list.tm.admin)

		response := requestStorageRemovalImpact(t, stranger, removal.list.DatabaseID, removal.list.StorageID)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusNotFound, apiclient.ProblemCodeNotFound)
		assert.Nil(t, response.JSON200)
	})
}

// physicalRemovalImpact seeds artifacts in the primary storage A of a physical list, stores some of
// them in a second storage B too, and then adds B to the list, which plans a PENDING copy in B of the
// rest. Those PENDING copies do not keep an artifact.
type physicalRemovalImpact struct {
	list               physicalStorageList
	secondaryStorageID uuid.UUID
	now                time.Time
}

func newPhysicalRemovalImpact(t *testing.T) physicalRemovalImpact {
	t.Helper()

	list := newPhysicalStorageList(t)

	return physicalRemovalImpact{
		list:               list,
		secondaryStorageID: list.tm.createLocalStorage(t),
		now:                time.Now().UTC().Truncate(time.Second),
	}
}

type removalImpactChain struct {
	FullID         uuid.UUID
	IncrementalIDs []uuid.UUID
}

// seedChainInPrimary seeds a FULL with incrementalCount INCRs, each built on the one before it.
func (removal physicalRemovalImpact) seedChainInPrimary(t *testing.T, incrementalCount int) removalImpactChain {
	t.Helper()

	app := removal.list.tm.app
	full := app.InsertPhysicalFullBackup(t, apptest.PhysicalFullBackupSeed{
		DatabaseID: removal.list.DatabaseID, StorageID: removal.list.StorageID, TimelineID: 1,
		Status: "COMPLETED", FileName: new("full-" + uuid.NewString()),
		StartLSN: new(physicalSegmentLSN(1)), StopLSN: new(physicalSegmentLSN(2)),
	})

	chain := removalImpactChain{FullID: full.ID}
	var parentID *uuid.UUID
	for index := range incrementalCount {
		incremental := app.InsertPhysicalIncrementalBackup(t, apptest.PhysicalIncrementalBackupSeed{
			DatabaseID: removal.list.DatabaseID, StorageID: removal.list.StorageID, RootFullBackupID: full.ID,
			ParentIncrementalBackupID: parentID, TimelineID: 1, Status: "COMPLETED",
			FileName: new("incremental-" + uuid.NewString()),
			StartLSN: new(physicalSegmentLSN(3 + 2*index)), StopLSN: new(physicalSegmentLSN(4 + 2*index)),
		})
		chain.IncrementalIDs = append(chain.IncrementalIDs, incremental.ID)
		parentID = &incremental.ID
	}

	return chain
}

// seedSegments seeds count continuous segments on timeline 1 from firstSegment on, received 15 seconds
// apart from firstReceivedAt, and returns their receive times. A synced segment is stored in B too.
func (removal physicalRemovalImpact) seedSegments(
	t *testing.T,
	firstSegment, count int,
	firstReceivedAt time.Time,
	isSynced bool,
) []time.Time {
	t.Helper()

	receivedTimes := make([]time.Time, 0, count)
	for index := range count {
		segment := firstSegment + index
		receivedAt := firstReceivedAt.Add(time.Duration(index) * 15 * time.Second)
		wal := removal.list.tm.app.InsertPhysicalWalSegment(t, apptest.PhysicalWalSegmentSeed{
			DatabaseID: removal.list.DatabaseID, StorageID: removal.list.StorageID, TimelineID: 1,
			FileName: new("wal-" + uuid.NewString()), WalFilename: fmt.Sprintf("%08X%016X", 1, segment),
			StartLSN: physicalSegmentLSN(segment), EndLSN: physicalSegmentLSN(segment + 1),
			ReceivedAt: receivedAt,
		})
		if isSynced {
			removal.copyToSecondary(t, "backups_physical_wal_segment_copies", wal.ID)
		}
		receivedTimes = append(receivedTimes, receivedAt)
	}

	return receivedTimes
}

func (removal physicalRemovalImpact) copyToSecondary(t *testing.T, table string, artifactIDs ...uuid.UUID) {
	t.Helper()

	for _, artifactID := range artifactIDs {
		removal.list.insertStoredCopy(t, table, artifactID, removal.secondaryStorageID)
	}
}

func (removal physicalRemovalImpact) addSecondaryStorage(t *testing.T) {
	t.Helper()

	removal.list.requireSaved(t, removal.list.StorageID, removal.secondaryStorageID)
}

func toUTCTimeRanges(timeRanges []apiclient.WalStreamTimeRange) []apiclient.WalStreamTimeRange {
	utcRanges := make([]apiclient.WalStreamTimeRange, 0, len(timeRanges))
	for _, timeRange := range timeRanges {
		utcRanges = append(utcRanges, apiclient.WalStreamTimeRange{From: timeRange.From.UTC(), To: timeRange.To.UTC()})
	}

	return utcRanges
}
