package walstreaming_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/engines/postgresql/physical/walmath"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/modules/backups"
)

const walStreamManagerJobName = "backups_physical_wal_stream_manager"

var (
	errSegmentsNotQueued    = errors.New("the local queue does not hold the segments yet")
	errSegmentsNotInStorage = errors.New("the segments are not stored in the storage yet")
	errCopiesNotFailing     = errors.New("the copies have not failed yet")
	errCopiesNotStored      = errors.New("the copies are not stored yet")
	errBackupNotFinished    = errors.New("the backup has not finished yet")
	errSegmentsNotCommitted = errors.New("the segments are not committed yet")
	errUploadNotHeld        = errors.New("a claimed segment is uploading past the hold")
)

func TestPhysicalBackupStorageOutages(t *testing.T) {
	t.Parallel()

	t.Run("commits the queued WAL in B without a gap and copies it into A after A returns when B is moved first",
		func(t *testing.T) {
			t.Parallel()
			outage := newWalOutage(t, nil)
			heldInA := outage.storageA.HoldUploads(t, outage.team.Owner, outage.getWalPrefix())
			queuedSegments := outage.queueSegments(t, 20)
			require.NotEmpty(t, drainHeldUploads(heldInA))
			outage.storageA.MakeUnavailable(t, outage.team.Owner)

			outage.team.saveStorages(t, outage.storageB.StorageID, outage.storageA.StorageID)
			outage.team.App.RunJobPass(t, walStreamManagerJobName)

			outage.waitForSegmentsStoredIn(t, queuedSegments, outage.storageB.StorageID)
			outage.team.requireContinuousWal(t)
			for _, walFilename := range queuedSegments {
				assert.Equal(t,
					[]segmentCopyRow{{StorageID: outage.storageB.StorageID.String(), Status: "STORED"}},
					outage.team.listStoredSegmentCopies(t, walFilename))
			}
			outage.waitForSegmentCopiesFailing(t, queuedSegments, outage.storageA.StorageID)

			outage.storageA.MakeAvailable(t, outage.team.Owner)
			nextSegments := outage.queueSegments(t, 1)
			outage.waitForSegmentsStoredIn(t, nextSegments, outage.storageB.StorageID)
			outage.waitForSegmentsStoredIn(t, append(queuedSegments, nextSegments...), outage.storageA.StorageID)
		})

	t.Run("commits the queued WAL in B without a gap and continues the chain there when A is removed",
		func(t *testing.T) {
			t.Parallel()
			outage := newWalOutage(t, nil)
			outage.completeBackup(t, "FULL")
			outage.completeBackup(t, "INCREMENTAL")
			heldInA := outage.storageA.HoldUploads(t, outage.team.Owner, outage.getWalPrefix())
			outage.waitForEveryClaimedSegmentHeld(t, heldInA)
			outage.waitForEveryCopyStoredIn(t, outage.storageB.StorageID)
			queuedSegments := outage.queueSegments(t, 20)

			outage.team.saveStorages(t, outage.storageB.StorageID)
			outage.team.App.RunJobPass(t, walStreamManagerJobName)

			outage.waitForSegmentsStoredIn(t, queuedSegments, outage.storageB.StorageID)
			outage.team.requireContinuousWal(t)
			parentIncrementalID := outage.getNewestBackupID(t, "INCREMENTAL")
			nextIncrementalID := outage.completeBackup(t, "INCREMENTAL")
			assert.Equal(t, parentIncrementalID, outage.getParentBackupID(t, nextIncrementalID))
			assert.Equal(t, []string{outage.storageB.StorageID.String()},
				outage.listStoredBackupStorageIDs(t, nextIncrementalID))
		})

	t.Run("removes the segments stored only in A and continues the chain in B when A is removed",
		func(t *testing.T) {
			t.Parallel()
			outage := newWalOutage(t, nil)
			outage.completeBackup(t, "FULL")
			parentIncrementalID := outage.completeBackup(t, "INCREMENTAL")
			outage.waitForEveryCopyStoredIn(t, outage.storageB.StorageID)
			outage.storageB.MakeUnavailable(t, outage.team.Owner)
			segmentsOnlyInA := outage.commitSegments(t, 5)
			outage.storageA.MakeUnavailable(t, outage.team.Owner)
			outage.storageB.MakeAvailable(t, outage.team.Owner)
			queuedSegments := outage.queueSegments(t, 3)

			outage.team.saveStorages(t, outage.storageB.StorageID)
			outage.team.App.RunJobPass(t, walStreamManagerJobName)

			outage.waitForSegmentsStoredIn(t, queuedSegments, outage.storageB.StorageID)
			for _, walFilename := range segmentsOnlyInA {
				assert.Zero(t, outage.countCatalogSegments(t, walFilename), "%s stays in the catalog", walFilename)
			}
			assert.True(t, outage.hasWalRangeWithGapBefore(t), "the restorable ranges show no gap")
			nextIncrementalID := outage.completeBackup(t, "INCREMENTAL")
			assert.Equal(t, parentIncrementalID, outage.getParentBackupID(t, nextIncrementalID))
			assert.Equal(t, []string{outage.storageB.StorageID.String()},
				outage.listStoredBackupStorageIDs(t, nextIncrementalID))
		})

	t.Run("resets the history and takes the next full in B when A is removed while B holds no chain",
		func(t *testing.T) {
			t.Parallel()
			outage := newWalOutage(t, nil)
			outage.storageB.MakeUnavailable(t, outage.team.Owner)
			outage.completeBackup(t, "FULL")
			outage.storageA.MakeUnavailable(t, outage.team.Owner)
			outage.storageB.MakeAvailable(t, outage.team.Owner)
			queuedSegments := outage.queueSegments(t, 3)
			previousBackupIDs := getBackupIDs(outage.team.listBackups(t))

			outage.team.saveStorages(t, outage.storageB.StorageID)

			listedBackupIDs := getBackupIDs(outage.team.listBackups(t))
			for _, previousBackupID := range previousBackupIDs {
				assert.NotContains(t, listedBackupIDs, previousBackupID)
			}
			newFullID := outage.waitForNewCompletedFull(t, previousBackupIDs)
			assert.Equal(t, []string{outage.storageB.StorageID.String()},
				outage.listStoredBackupStorageIDs(t, newFullID))
			for _, walFilename := range queuedSegments {
				assert.False(t, outage.team.isWalQueued(walFilename), "the local queue keeps %s", walFilename)
				assert.Zero(t, outage.countCatalogSegments(t, walFilename), "%s of the reset history is committed",
					walFilename)
			}
		})

	t.Run("commits every queued segment in A without a gap and copies it into B after A returns",
		func(t *testing.T) {
			t.Parallel()
			timings := backups.ProductionWalStreamTimings()
			timings.ForcedRotationInterval = walOutageRotationInterval
			timings.LocalQueuePauseBytes = 64 * walSegmentBytes
			outage := newWalOutage(t, &timings)
			outage.storageA.MakeUnavailable(t, outage.team.Owner)
			queuedSegments := outage.queueSegments(t, 50)

			outage.storageA.MakeAvailable(t, outage.team.Owner)

			outage.waitForSegmentsStoredIn(t, queuedSegments, outage.storageA.StorageID)
			outage.team.requireContinuousWal(t)
			outage.waitForSegmentsStoredIn(t, queuedSegments, outage.storageB.StorageID)
		})

	t.Run("keeps the WAL queued and B without new segments until A returns when both storages fail",
		func(t *testing.T) {
			t.Parallel()
			outage := newWalOutage(t, nil)
			outage.storageA.MakeUnavailable(t, outage.team.Owner)
			outage.storageB.MakeUnavailable(t, outage.team.Owner)
			firstQueuedSegments := outage.queueSegments(t, 3)
			storedInBBefore := outage.team.countSegmentCopies(t, outage.storageB.StorageID, "STORED")

			outage.storageB.MakeAvailable(t, outage.team.Owner)
			queuedSegments := outage.queueSegments(t, len(firstQueuedSegments)+2)
			outage.team.App.RunJobPass(t, copyDeliveryJobName)

			assert.Equal(t, storedInBBefore, outage.team.countSegmentCopies(t, outage.storageB.StorageID, "STORED"))
			for _, walFilename := range queuedSegments {
				assert.Zero(t, outage.countCommittedSegments(t, walFilename), "%s is committed", walFilename)
			}

			outage.storageA.MakeAvailable(t, outage.team.Owner)

			outage.waitForSegmentsStoredIn(t, queuedSegments, outage.storageA.StorageID)
			outage.team.requireContinuousWal(t)
			outage.waitForSegmentsStoredIn(t, queuedSegments, outage.storageB.StorageID)
		})
}

const (
	walSegmentBytes           = 16 * 1024 * 1024
	walOutageRotationInterval = 2 * time.Second
)

// walOutage streams WAL of a database whose list holds the MinIO buckets A and B, so a test can take
// either storage down. One segment is committed in A before the test starts.
type walOutage struct {
	team     *walTeam
	source   *pgx.Conn
	storageA apptest.StorageNamespace
	storageB apptest.StorageNamespace
}

func newWalOutage(t *testing.T, timings *backups.WalStreamTimings) *walOutage {
	t.Helper()

	team := newWalTeam(t, walTeamSpec{Timings: timings})
	outage := &walOutage{
		team:     team,
		storageA: apptest.CreateStorageNamespace(t, team.Owner, team.Workspace.Id),
		storageB: apptest.CreateStorageNamespace(t, team.Owner, team.Workspace.Id),
	}
	team.StorageID = outage.storageA.StorageID
	team.saveStorages(t, outage.storageA.StorageID, outage.storageB.StorageID)
	team.waitForReceiver(t)

	outage.source = team.openSource(t)
	rotateWal(t, outage.source)
	team.waitForWal(t, 1)
	team.App.WaitForPhysicalBackups(t)

	return outage
}

func (outage *walOutage) getWalPrefix() string {
	return outage.team.Database.Id.String() + "-WAL-"
}

// queueSegments rotates WAL until the local queue holds at least the given number of complete
// segments that are not committed, and returns their WAL file names.
func (outage *walOutage) queueSegments(t *testing.T, minimum int) []string {
	t.Helper()

	var queuedSegments []string
	for {
		queuedSegments = outage.listUncommittedQueuedSegments(t)
		if len(queuedSegments) >= minimum {
			return queuedSegments
		}

		previousCount := len(queuedSegments)
		rotateWal(t, outage.source)
		testwait.Until(t, "the receiver queues the rotated segment", func(context.Context) error {
			if len(outage.listUncommittedQueuedSegments(t)) <= previousCount {
				return errSegmentsNotQueued
			}

			return nil
		})
	}
}

func (outage *walOutage) listUncommittedQueuedSegments(t *testing.T) []string {
	t.Helper()

	queueDirectory := filepath.Dir(outage.team.App.GetWalQueueFilePath(outage.team.Database.Id, "segment"))
	var queuedSegments []string
	for _, directory := range []string{queueDirectory, filepath.Join(queueDirectory, "pending-upload")} {
		entries, err := os.ReadDir(directory)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		require.NoError(t, err)

		for _, entry := range entries {
			if !walmath.IsWalFilename(entry.Name(), walmath.DefaultSegmentSizeBytes) {
				continue
			}

			info, err := entry.Info()
			if err != nil || info.Size() != walSegmentBytes {
				continue
			}

			if outage.countCommittedSegments(t, entry.Name()) == 0 && !slices.Contains(queuedSegments, entry.Name()) {
				queuedSegments = append(queuedSegments, entry.Name())
			}
		}
	}
	slices.Sort(queuedSegments)

	return queuedSegments
}

func (outage *walOutage) commitSegments(t *testing.T, count int) []string {
	t.Helper()

	previousSegments := outage.listCommittedSegments(t)
	for range count {
		rotateWal(t, outage.source)
	}

	var newSegments []string
	testwait.Until(t, "the rotated segments are committed", func(context.Context) error {
		newSegments = slices.DeleteFunc(outage.listCommittedSegments(t), func(walFilename string) bool {
			return slices.Contains(previousSegments, walFilename)
		})
		if len(newSegments) < count {
			return fmt.Errorf("%w: %d of %d", errSegmentsNotCommitted, len(newSegments), count)
		}

		return nil
	})

	return newSegments
}

func (outage *walOutage) listCommittedSegments(t *testing.T) []string {
	t.Helper()

	var walFilenames []string
	outage.team.App.QuerySQL(t, &walFilenames, `SELECT wal_filename FROM backups_physical_wal_segments
		WHERE database_id = ? AND committed_at IS NOT NULL ORDER BY start_lsn`, outage.team.Database.Id)

	return walFilenames
}

func (outage *walOutage) countCommittedSegments(t *testing.T, walFilename string) int {
	t.Helper()

	var count int
	outage.team.App.QuerySQL(t, &count, `SELECT count(*) FROM backups_physical_wal_segments
		WHERE database_id = ? AND wal_filename = ? AND committed_at IS NOT NULL`,
		outage.team.Database.Id, walFilename)

	return count
}

func (outage *walOutage) countCatalogSegments(t *testing.T, walFilename string) int {
	t.Helper()

	var count int
	outage.team.App.QuerySQL(t, &count,
		"SELECT count(*) FROM backups_physical_wal_segments WHERE database_id = ? AND wal_filename = ?",
		outage.team.Database.Id, walFilename)

	return count
}

func (outage *walOutage) waitForSegmentsStoredIn(t *testing.T, walFilenames []string, storageID uuid.UUID) {
	t.Helper()

	testwait.Until(t, "the segments are stored in the storage", func(ctx context.Context) error {
		for _, jobName := range []string{walStreamManagerJobName, copyDeliveryJobName} {
			if err := outage.team.App.RunJobPassWithContext(ctx, jobName); err != nil {
				return err
			}
		}

		copyStates := outage.getSegmentCopyStates(t, walFilenames, storageID)
		for _, walFilename := range walFilenames {
			if copyStates[walFilename] != "STORED" {
				return fmt.Errorf("%w: %s is %q", errSegmentsNotInStorage, walFilename, copyStates[walFilename])
			}
		}

		return nil
	})
}

func (outage *walOutage) waitForSegmentCopiesFailing(t *testing.T, walFilenames []string, storageID uuid.UUID) {
	t.Helper()

	testwait.Until(t, "the copies into the storage fail", func(ctx context.Context) error {
		if err := outage.team.App.RunJobPassWithContext(ctx, copyDeliveryJobName); err != nil {
			return err
		}

		copyStates := outage.getSegmentCopyStates(t, walFilenames, storageID)
		for _, walFilename := range walFilenames {
			if copyStates[walFilename] != "FAILING" {
				return fmt.Errorf("%w: %s is %q", errCopiesNotFailing, walFilename, copyStates[walFilename])
			}
		}

		return nil
	})
}

// getSegmentCopyStates reads each segment's copy in the storage with the status the API derives:
// a copy whose last attempt failed and which is not stored yet is failing.
func (outage *walOutage) getSegmentCopyStates(
	t *testing.T,
	walFilenames []string,
	storageID uuid.UUID,
) map[string]string {
	t.Helper()

	var copyStates []struct {
		WalFilename string `gorm:"column:wal_filename"`
		State       string `gorm:"column:state"`
	}
	outage.team.App.QuerySQL(t, &copyStates, `SELECT segment.wal_filename,
			CASE WHEN segment_copy.status = 'STORED' THEN 'STORED'
				WHEN segment_copy.last_failed_at IS NOT NULL THEN 'FAILING'
				ELSE 'PENDING' END AS state
		FROM backups_physical_wal_segments segment
		JOIN backups_physical_wal_segment_copies segment_copy ON segment_copy.wal_segment_id = segment.id
		WHERE segment.database_id = ? AND segment_copy.storage_id = ? AND segment.wal_filename IN ?`,
		outage.team.Database.Id, storageID, walFilenames)

	statesByFilename := make(map[string]string, len(copyStates))
	for _, copyState := range copyStates {
		statesByFilename[copyState.WalFilename] = copyState.State
	}

	return statesByFilename
}

// waitForEveryClaimedSegmentHeld waits until every claimed segment that is not committed waits in the
// held uploads. The hold only redirects the storage endpoint, so an upload that started before it still
// reaches the storage and commits there.
func (outage *walOutage) waitForEveryClaimedSegmentHeld(t *testing.T, held apptest.HeldStorageUploads) {
	t.Helper()

	var heldSegments []string
	testwait.Until(t, "every claimed segment waits in the held uploads", func(context.Context) error {
		for _, objectName := range drainHeldUploads(held) {
			heldSegments = append(heldSegments, outage.team.getWalFilename(objectName))
		}

		var claimedSegments []string
		outage.team.App.QuerySQL(t, &claimedSegments, `SELECT wal_filename FROM backups_physical_wal_segments
			WHERE database_id = ? AND committed_at IS NULL`, outage.team.Database.Id)
		for _, walFilename := range claimedSegments {
			if !slices.Contains(heldSegments, walFilename) {
				return fmt.Errorf("%w: %s", errUploadNotHeld, walFilename)
			}
		}

		return nil
	})
}

// waitForEveryCopyStoredIn waits until every committed artifact of the database is stored in the
// storage: each FULL and INCR with its manifest, each WAL segment and each history file.
func (outage *walOutage) waitForEveryCopyStoredIn(t *testing.T, storageID uuid.UUID) {
	t.Helper()

	testwait.Until(t, "every artifact is stored in the storage", func(ctx context.Context) error {
		if err := outage.team.App.RunJobPassWithContext(ctx, copyDeliveryJobName); err != nil {
			return err
		}

		var unstoredCount int
		outage.team.App.QuerySQL(t, &unstoredCount, `SELECT
			(SELECT count(*) FROM backups_physical backup
				WHERE backup.database_id = ? AND backup.status = 'COMPLETED' AND NOT EXISTS (
					SELECT 1 FROM backups_physical_copies backup_copy
					WHERE backup_copy.backup_id = backup.id AND backup_copy.storage_id = ?
						AND backup_copy.status = 'STORED'))
			+ (SELECT count(*) FROM backups_physical_wal_segments segment
				WHERE segment.database_id = ? AND segment.committed_at IS NOT NULL AND NOT EXISTS (
					SELECT 1 FROM backups_physical_wal_segment_copies segment_copy
					WHERE segment_copy.wal_segment_id = segment.id AND segment_copy.storage_id = ?
						AND segment_copy.status = 'STORED'))`,
			outage.team.Database.Id, storageID, outage.team.Database.Id, storageID)
		if unstoredCount > 0 {
			return fmt.Errorf("%w: %d artifacts", errCopiesNotStored, unstoredCount)
		}

		return nil
	})
}

func (outage *walOutage) completeBackup(t *testing.T, kind string) uuid.UUID {
	t.Helper()

	previousBackupIDs := getBackupIDs(outage.team.listBackups(t))
	outage.team.call(t, apptest.PhysicalStartRequest(outage.team.Database.Id, kind), http.StatusAccepted, nil)

	var completedBackupID uuid.UUID
	testwait.Until(t, "the "+kind+" backup completes", func(context.Context) error {
		for _, backup := range outage.team.listBackups(t) {
			if backup.Type != kind || slices.Contains(previousBackupIDs, backup.ID) {
				continue
			}

			if backup.Status == "IN_PROGRESS" {
				return fmt.Errorf("%w: %s", errBackupNotFinished, backup.ID)
			}

			require.Equal(t, "COMPLETED", backup.Status)
			completedBackupID = backup.ID

			return nil
		}

		return fmt.Errorf("%w: no %s backup is listed", errBackupNotFinished, kind)
	})

	return completedBackupID
}

func (outage *walOutage) waitForNewCompletedFull(t *testing.T, previousBackupIDs []uuid.UUID) uuid.UUID {
	t.Helper()

	var newFullID uuid.UUID
	testwait.Until(t, "a new full backup completes", func(context.Context) error {
		for _, backup := range outage.team.listBackups(t) {
			if backup.Type == "FULL" && backup.Status == "COMPLETED" &&
				!slices.Contains(previousBackupIDs, backup.ID) {
				newFullID = backup.ID

				return nil
			}
		}

		return fmt.Errorf("%w: no new full backup", errBackupNotFinished)
	})

	return newFullID
}

func (outage *walOutage) getNewestBackupID(t *testing.T, kind string) uuid.UUID {
	t.Helper()

	var backupIDs []uuid.UUID
	outage.team.App.QuerySQL(t, &backupIDs, `SELECT id FROM backups_physical
		WHERE database_id = ? AND kind = ? AND status = 'COMPLETED' ORDER BY created_at DESC LIMIT 1`,
		outage.team.Database.Id, kind)
	require.Len(t, backupIDs, 1)

	return backupIDs[0]
}

// getParentBackupID reads the parent of an incremental backup, which the API does not return.
func (outage *walOutage) getParentBackupID(t *testing.T, backupID uuid.UUID) uuid.UUID {
	t.Helper()

	var parentIDs []uuid.UUID
	outage.team.App.QuerySQL(t, &parentIDs,
		"SELECT parent_backup_id FROM backups_physical WHERE id = ?", backupID)
	require.Len(t, parentIDs, 1)

	return parentIDs[0]
}

func (outage *walOutage) listStoredBackupStorageIDs(t *testing.T, backupID uuid.UUID) []string {
	t.Helper()

	var storageIDs []string
	outage.team.App.QuerySQL(t, &storageIDs,
		"SELECT storage_id::text FROM backups_physical_copies WHERE backup_id = ? AND status = 'STORED'",
		backupID)

	return storageIDs
}

func (outage *walOutage) hasWalRangeWithGapBefore(t *testing.T) bool {
	t.Helper()

	var page struct {
		Items []walRangeRow `json:"items"`
	}
	outage.team.call(t, apptest.PhysicalListRequest(outage.team.Database.Id, "?limit=1000"), http.StatusOK, &page)

	return slices.ContainsFunc(page.Items, func(item walRangeRow) bool {
		return item.Type == "WAL" && item.HasGapBefore
	})
}

type walRangeRow struct {
	Type         string `json:"type"`
	HasGapBefore bool   `json:"hasGapBefore"`
}

func drainHeldUploads(held apptest.HeldStorageUploads) []string {
	var objectNames []string
	for {
		select {
		case objectName := <-held.Started:
			objectNames = append(objectNames, objectName)
		default:
			return objectNames
		}
	}
}
