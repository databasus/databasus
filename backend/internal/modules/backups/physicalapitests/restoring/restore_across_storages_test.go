package restoring_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestPhysicalRestoreAcrossStorages(t *testing.T) {
	t.Parallel()

	t.Run("builds the restore set from the full in the first storage and the wal in the second", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		secondStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		catalog.saveStorageList(t, catalog.StorageID, secondStorageID)
		timeline := newRestoreTimeline()
		full := catalog.seedRestoreFull(
			t,
			restoreFullSpec{StartLSN: lsnAt(0), StopLSN: lsnAt(1), CompletedAt: timeline.at(0)},
		)
		for _, segment := range []int{1, 2} {
			catalog.seedRestoreWal(
				t,
				restoreWalSpec{Segment: segment, ReceivedAt: timeline.at(segment), StorageID: secondStorageID},
			)
		}

		entries := catalog.downloadRestore(t, restoreRequest{})

		assertRestoreArtifacts(t, entries, full.ID, nil, 1, 2)
	})

	t.Run("crosses the fork point through the history and wal that lie only in the second storage",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			secondStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
			catalog.saveStorageList(t, catalog.StorageID, secondStorageID)
			timeline := newRestoreTimeline()
			timeline.base = timeline.base.Truncate(time.Microsecond)
			full := catalog.seedRestoreFull(
				t,
				restoreFullSpec{StartLSN: lsnAt(1), StopLSN: lsnAt(1) + 0x100, CompletedAt: timeline.at(0)},
			)
			catalog.seedRestoreWal(t, restoreWalSpec{TimelineID: 1, Segment: 1, ReceivedAt: timeline.at(1)})
			catalog.seedRestoreWal(t, restoreWalSpec{TimelineID: 1, Segment: 2, ReceivedAt: timeline.at(2)})
			for _, wal := range []restoreWalSpec{
				{TimelineID: 2, Segment: 3, ReceivedAt: timeline.at(4), StorageID: secondStorageID},
				{TimelineID: 2, Segment: 4, ReceivedAt: timeline.at(6), StorageID: secondStorageID},
			} {
				catalog.seedRestoreWal(t, wal)
			}
			catalog.publishForkHistory(t, forkHistorySpec{StorageID: secondStorageID})

			entries := catalog.downloadRestore(t, restoreRequest{TargetTime: new(timeline.at(5))})

			assert.Equal(t, full.ID.String(), entries["full/backup_manifest"])
			assert.ElementsMatch(t, []string{
				shippedSegment(1, 1), shippedSegment(1, 2), shippedSegment(2, 3), shippedSegment(2, 4),
				"wal/00000002.history",
			}, getShippedWal(entries))
			assert.Equal(t, promotedHistoryBody, entries["wal/00000002.history"])
			assert.Equal(t, "2\n", entries["RECOVERY_TARGET_TIMELINE"])
		})

	t.Run("refuses a timeline 2 target with 409 target_time_unreachable when its only history left with a "+
		"removed storage", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		secondStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		catalog.saveStorageList(t, catalog.StorageID, secondStorageID)
		timeline := newRestoreTimeline()
		catalog.seedRestoreFull(
			t,
			restoreFullSpec{StartLSN: lsnAt(1), StopLSN: lsnAt(1) + 0x100, CompletedAt: timeline.at(0)},
		)
		for _, wal := range []restoreWalSpec{
			{TimelineID: 1, Segment: 1, ReceivedAt: timeline.at(1)},
			{TimelineID: 1, Segment: 2, ReceivedAt: timeline.at(2)},
			{TimelineID: 2, Segment: 3, ReceivedAt: timeline.at(4)},
			{TimelineID: 2, Segment: 4, ReceivedAt: timeline.at(6)},
		} {
			catalog.seedRestoreWal(t, wal)
		}
		catalog.publishForkHistory(t, forkHistorySpec{StorageID: secondStorageID})

		catalog.saveStorageList(t, catalog.StorageID)

		var problem apiclient.Problem
		catalog.call(t, catalogCall{
			Request:       apptest.PhysicalPitrTokenRequest(catalog.DatabaseID, new(timeline.at(5))),
			Authorization: "Bearer " + catalog.Owner.Token,
			StatusCode:    http.StatusConflict,
			Destination:   &problem,
		})
		assert.Equal(t, apiclient.ProblemCodeTargetTimeUnreachable, problem.Code)
	})
}
