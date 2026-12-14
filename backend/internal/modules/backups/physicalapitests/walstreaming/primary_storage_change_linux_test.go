package walstreaming_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/lib/testwait"
)

func TestPhysicalWalPrimaryStorageChange(t *testing.T) {
	t.Parallel()

	t.Run("commits WAL in flight once from the kept queue when the primary storage changes", func(t *testing.T) {
		t.Parallel()

		team := newWalTeam(t, walTeamSpec{})
		firstStorage := apptest.CreateStorageNamespace(t, team.Owner, team.Workspace.Id)
		secondStorage := apptest.CreateStorageNamespace(t, team.Owner, team.Workspace.Id)
		team.StorageID = firstStorage.StorageID
		team.saveStorages(t, firstStorage.StorageID, secondStorage.StorageID)
		team.waitForReceiver(t)

		source := team.openSource(t)
		rotateWal(t, source)
		team.waitForWal(t, 1)
		team.App.WaitForPhysicalBackups(t)

		walPrefix := team.Database.Id.String() + "-WAL-"
		heldInFirst := firstStorage.HoldUploads(t, team.Owner, walPrefix)
		for range 4 {
			rotateWal(t, source)
		}
		inFlightSegments := team.waitForHeldWalSegments(t, heldInFirst, nil)
		require.Len(t, inFlightSegments, 4)

		heldInSecond := secondStorage.HoldUploads(t, team.Owner, walPrefix)
		team.saveStorages(t, secondStorage.StorageID, firstStorage.StorageID)
		team.App.RunJobPass(t, "backups_physical_wal_stream_manager")

		resentSegments := team.waitForHeldWalSegments(t, heldInSecond, inFlightSegments)
		for _, walFilename := range inFlightSegments {
			assert.Contains(t, resentSegments, walFilename)
			assert.True(t, team.isWalQueued(walFilename), "the local queue keeps %s", walFilename)
		}

		heldInSecond.Release()
		heldInFirst.Release()

		testwait.Until(t, "the WAL in flight is committed in the new primary storage", func(context.Context) error {
			for _, walFilename := range inFlightSegments {
				if len(team.listStoredSegmentCopies(t, walFilename)) == 0 {
					return fmt.Errorf("%s is not committed yet", walFilename)
				}
			}
			return nil
		})
		for _, walFilename := range inFlightSegments {
			assert.Equal(t, []segmentCopyRow{{StorageID: secondStorage.StorageID.String(), Status: "STORED"}},
				team.listStoredSegmentCopies(t, walFilename))
		}
		team.requireContinuousWal(t, inFlightSegments)

		rotateWal(t, source)
		var nextSegment segmentCopyRow
		testwait.Until(t, "WAL after the change is committed in the new primary storage", func(context.Context) error {
			var copies []segmentCopyRow
			team.App.QuerySQL(t, &copies, `SELECT segment.wal_filename,segment_copy.storage_id::text,segment_copy.status
				FROM backups_physical_wal_segments segment
				JOIN backups_physical_wal_segment_copies segment_copy ON segment_copy.wal_segment_id=segment.id
				WHERE segment.database_id=? AND segment_copy.storage_id=? AND segment_copy.status='STORED'
				AND segment.wal_filename NOT IN ? ORDER BY segment.start_lsn DESC LIMIT 1`,
				team.Database.Id, secondStorage.StorageID, inFlightSegments)
			if len(copies) == 0 {
				return fmt.Errorf("no new WAL in the new primary storage")
			}
			nextSegment = copies[0]
			return nil
		})

		testwait.Until(
			t,
			"WAL after the change is copied into the former primary storage",
			func(ctx context.Context) error {
				if err := team.App.RunJobPassWithContext(ctx, "backups_physical_copy_delivery"); err != nil {
					return err
				}

				var copyStatuses []string
				team.App.QuerySQL(
					t,
					&copyStatuses,
					`SELECT segment_copy.status FROM backups_physical_wal_segments segment
				JOIN backups_physical_wal_segment_copies segment_copy ON segment_copy.wal_segment_id=segment.id
				WHERE segment.database_id=? AND segment.wal_filename=? AND segment_copy.storage_id=?`,
					team.Database.Id,
					nextSegment.WalFilename,
					firstStorage.StorageID,
				)
				if !slices.Equal(copyStatuses, []string{"STORED"}) {
					return fmt.Errorf("the copy in the former primary storage is %v", copyStatuses)
				}

				return nil
			},
		)
	})
}

type segmentCopyRow struct {
	WalFilename string `gorm:"column:wal_filename"`
	StorageID   string `gorm:"column:storage_id"`
	Status      string `gorm:"column:status"`
}

// waitForHeldWalSegments collects the WAL file names whose uploads the storage holds. It waits for
// four when nothing is expected, the most a streamer uploads at once, or for every expected one.
func (team *walTeam) waitForHeldWalSegments(
	t *testing.T,
	held apptest.HeldStorageUploads,
	expectedSegments []string,
) []string {
	t.Helper()

	var heldSegments []string
	testwait.Until(t, "the storage holds the WAL uploads", func(context.Context) error {
		for isDraining := true; isDraining; {
			select {
			case objectName := <-held.Started:
				walFilename := team.getWalFilename(objectName)
				if !slices.Contains(heldSegments, walFilename) {
					heldSegments = append(heldSegments, walFilename)
				}
			default:
				isDraining = false
			}
		}

		if expectedSegments == nil && len(heldSegments) < 4 {
			team.App.RunJobPass(t, "backups_physical_wal_stream_manager")
			return fmt.Errorf("%d WAL uploads held, need 4", len(heldSegments))
		}

		for _, walFilename := range expectedSegments {
			if !slices.Contains(heldSegments, walFilename) {
				team.App.RunJobPass(t, "backups_physical_wal_stream_manager")
				return fmt.Errorf("the upload of %s is not held yet", walFilename)
			}
		}
		return nil
	})

	return heldSegments
}

// getWalFilename reads the WAL file name from an object name of the form
// <database>-WAL-tl<timeline>-<wal file name>-<attempt>.zst.
func (team *walTeam) getWalFilename(objectName string) string {
	withoutPrefix := strings.TrimPrefix(objectName, team.Database.Id.String()+"-WAL-")
	nameParts := strings.SplitN(withoutPrefix, "-", 3)

	return nameParts[1]
}

func (team *walTeam) isWalQueued(walFilename string) bool {
	queuedPath := team.App.GetWalQueueFilePath(team.Database.Id, walFilename)
	pendingPath := filepath.Join(filepath.Dir(queuedPath), "pending-upload", walFilename)

	for _, path := range []string{queuedPath, pendingPath} {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}

	return false
}

func (team *walTeam) listStoredSegmentCopies(t *testing.T, walFilename string) []segmentCopyRow {
	t.Helper()

	var copies []segmentCopyRow
	team.App.QuerySQL(t, &copies, `SELECT segment_copy.storage_id::text,segment_copy.status
		FROM backups_physical_wal_segments segment
		JOIN backups_physical_wal_segment_copies segment_copy ON segment_copy.wal_segment_id=segment.id
		WHERE segment.database_id=? AND segment.wal_filename=? AND segment_copy.status='STORED'`,
		team.Database.Id, walFilename)

	return copies
}

// requireContinuousWal checks the committed WAL up to the last of the given segments. Later segments
// may still be uploading, and concurrent uploads commit out of order.
func (team *walTeam) requireContinuousWal(t *testing.T, walFilenames []string) {
	t.Helper()
	require.NotEmpty(t, walFilenames)

	var segments []struct {
		StartLSN string `gorm:"column:start_lsn"`
		EndLSN   string `gorm:"column:end_lsn"`
	}
	team.App.QuerySQL(t, &segments, `SELECT segment.start_lsn::text AS start_lsn,segment.end_lsn::text AS end_lsn
		FROM backups_physical_wal_segments segment
		WHERE segment.database_id=? AND segment.timeline_id=1 AND segment.committed_at IS NOT NULL
		AND segment.wal_filename<=? ORDER BY segment.start_lsn`, team.Database.Id, slices.Max(walFilenames))

	for index := 1; index < len(segments); index++ {
		require.Equal(t, segments[index-1].EndLSN, segments[index].StartLSN, "WAL has a gap")
	}
}
