package walstreaming_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/modules/backups"
)

const copyDeliveryJobName = "backups_physical_copy_delivery"

var (
	errWalNotArchivedYet      = errors.New("the WAL is not archived yet")
	errWalNotQueuedYet        = errors.New("the latest segment has not reached the local queue")
	errReceiverRunning        = errors.New("the receiver has not paused")
	errSecondaryCopyNotFailed = errors.New("no copy into the secondary storage has failed yet")
)

func TestPhysicalWalSecondaryStorage(t *testing.T) {
	t.Parallel()

	t.Run(
		"archives WAL and backups in the primary storage while the secondary one stays unavailable",
		func(t *testing.T) {
			t.Parallel()
			team := newWalTeam(t, walTeamSpec{})
			secondary := apptest.CreateStorageNamespace(t, team.Owner, team.Workspace.Id)
			secondary.MakeUnavailable(t, team.Owner)
			team.saveStorages(t, team.StorageID, secondary.StorageID)
			team.waitForReceiver(t)
			source := team.openSource(t)

			for range 3 {
				rotateWal(t, source)
				team.App.RunJobPass(t, copyDeliveryJobName)
			}
			team.call(t, apptest.PhysicalStartRequest(team.Database.Id, "FULL"), http.StatusAccepted, nil)

			testwait.Until(
				t,
				"WAL is archived in the primary storage with an empty queue",
				func(ctx context.Context) error {
					if err := team.App.RunJobPassWithContext(ctx, copyDeliveryJobName); err != nil {
						return err
					}

					if count := team.countSegmentCopies(t, team.StorageID, "STORED"); count < 3 {
						return fmt.Errorf("%w: %d segments in the primary storage", errWalNotArchivedYet, count)
					}

					if queuedBytes := team.live(t).Current.LocalQueueBytes; queuedBytes != 0 {
						return fmt.Errorf("%w: %d bytes queued", errWalNotArchivedYet, queuedBytes)
					}

					return nil
				},
			)
			waitForCompletedFullBackups(t, team, 1)
			assert.Zero(t, team.countSegmentCopies(t, secondary.StorageID, "STORED"))
			testwait.Until(t, "the copies into the secondary storage fail", func(ctx context.Context) error {
				if err := team.App.RunJobPassWithContext(ctx, copyDeliveryJobName); err != nil {
					return err
				}

				var failingCount int
				team.App.QuerySQL(t, &failingCount, `SELECT count(*) FROM backups_physical_wal_segment_copies
					WHERE storage_id = ? AND last_failed_at IS NOT NULL`, secondary.StorageID)
				if failingCount == 0 {
					return errSecondaryCopyNotFailed
				}

				return nil
			})
			assert.Zero(t, team.countSegmentCopies(t, secondary.StorageID, "STORED"))
		},
	)

	t.Run("pauses the receiver on a full queue when only the secondary storage is available", func(t *testing.T) {
		t.Parallel()
		timings := backups.ProductionWalStreamTimings()
		timings.ForcedRotationInterval = 0
		timings.LocalQueuePauseBytes = 3 * 16 * 1024 * 1024
		team := newWalTeam(t, walTeamSpec{Timings: &timings})
		secondary := apptest.CreateStorageNamespace(t, team.Owner, team.Workspace.Id)
		team.useUnavailableStorage(t)
		team.saveStorages(t, team.StorageID, secondary.StorageID)
		team.waitForReceiver(t)
		source := team.openSource(t)

		for queuedBytes := team.live(t).Current.LocalQueueBytes; queuedBytes < timings.LocalQueuePauseBytes; {
			rotateWal(t, source)
			testwait.Until(t, "the receiver queues the rotated segment", func(context.Context) error {
				nextQueuedBytes := team.live(t).Current.LocalQueueBytes
				if nextQueuedBytes <= queuedBytes {
					return errWalNotQueuedYet
				}

				queuedBytes = nextQueuedBytes

				return nil
			})
		}

		testwait.Until(t, "back pressure pauses the receiver", func(ctx context.Context) error {
			if err := team.App.RunJobPassWithContext(ctx, copyDeliveryJobName); err != nil {
				return err
			}

			if reading := team.live(t); reading.Current == nil || reading.Current.IsReceiverRunning {
				return errReceiverRunning
			}

			return nil
		})
		var committedCount int
		team.App.QuerySQL(t, &committedCount,
			"SELECT count(*) FROM backups_physical_wal_segments WHERE database_id = ? AND committed_at IS NOT NULL",
			team.Database.Id)
		assert.Zero(t, committedCount)
		assert.Zero(t, team.countSegmentCopies(t, secondary.StorageID, "STORED"))
		walObjects := secondary.Client.ListObjects(t.Context(), secondary.Bucket,
			minio.ListObjectsOptions{Prefix: team.Database.Id.String() + "-WAL-", Recursive: true})
		for walObject := range walObjects {
			require.NoError(t, walObject.Err)
			assert.Fail(t, "the secondary storage holds WAL", walObject.Key)
		}
	})
}

func (team *walTeam) countSegmentCopies(t *testing.T, storageID uuid.UUID, status string) int {
	t.Helper()

	var count int
	team.App.QuerySQL(t, &count, `SELECT count(*) FROM backups_physical_wal_segment_copies segment_copy
		JOIN backups_physical_wal_segments segment ON segment.id = segment_copy.wal_segment_id
		WHERE segment.database_id = ? AND segment_copy.storage_id = ? AND segment_copy.status = ?`,
		team.Database.Id, storageID, status)

	return count
}
