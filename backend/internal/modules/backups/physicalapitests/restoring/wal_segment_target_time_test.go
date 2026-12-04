package restoring_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetPhysicalWalSegmentTargetTime(t *testing.T) {
	t.Parallel()

	t.Run("targets a microsecond before the last transaction of a range after an incremental", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		timeline := newRestoreTimeline()
		full := catalog.seedRestoreFull(
			t,
			restoreFullSpec{StartLSN: lsnAt(0), StopLSN: lsnAt(1), CompletedAt: timeline.at(0)},
		)
		catalog.seedRestoreIncremental(
			t,
			restoreIncrementalSpec{FullID: full.ID, Segment: 1, CompletedAt: timeline.at(10)},
		)
		catalog.seedRestoreWal(t, restoreWalSpec{Segment: 2, ReceivedAt: timeline.at(12)})
		lastSegment := catalog.seedRestoreWal(t, restoreWalSpec{Segment: 3, ReceivedAt: timeline.at(16)})

		target, isFound := catalog.App.GetPhysicalWalSegmentTargetTime(t, lastSegment.ID)

		require.True(t, isFound)
		assert.Equal(t, catalog.DatabaseID, target.DatabaseID)
		require.NotNil(t, target.TargetTime)
		assert.True(t, timeline.at(16).Equal(*target.TargetTime), "target time %s", target.TargetTime)
	})

	t.Run("counts a range between two incrementals from the first of them", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		timeline := newRestoreTimeline()
		full := catalog.seedRestoreFull(
			t,
			restoreFullSpec{StartLSN: lsnAt(0), StopLSN: lsnAt(1), CompletedAt: timeline.at(0)},
		)
		first := catalog.seedRestoreIncremental(
			t,
			restoreIncrementalSpec{FullID: full.ID, Segment: 1, CompletedAt: timeline.at(10)},
		)
		middleSegment := catalog.seedRestoreWal(t, restoreWalSpec{Segment: 2, ReceivedAt: timeline.at(12)})
		catalog.seedRestoreWal(t, restoreWalSpec{Segment: 3, ReceivedAt: timeline.at(18)})
		catalog.seedRestoreIncremental(
			t,
			restoreIncrementalSpec{FullID: full.ID, ParentID: &first.ID, Segment: 3, CompletedAt: timeline.at(20)},
		)

		target, isFound := catalog.App.GetPhysicalWalSegmentTargetTime(t, middleSegment.ID)

		require.True(t, isFound)
		require.NotNil(t, target.TargetTime)
		assert.True(t, timeline.at(12).Equal(*target.TargetTime), "target time %s", target.TargetTime)
	})

	t.Run("targets the completion of the anchor backup when the range has no transaction", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		timeline := newRestoreTimeline()
		full := catalog.seedRestoreFull(
			t,
			restoreFullSpec{StartLSN: lsnAt(0), StopLSN: lsnAt(1), CompletedAt: timeline.at(0)},
		)
		catalog.seedRestoreIncremental(
			t,
			restoreIncrementalSpec{FullID: full.ID, Segment: 1, CompletedAt: timeline.at(10)},
		)
		quietSegment := catalog.seedRestoreWal(t, restoreWalSpec{Segment: 2, ReceivedAt: timeline.at(12)})
		catalog.App.ExecuteSQL(t, "UPDATE backups_physical_wal_segments SET last_transaction_at = NULL WHERE id = ?",
			quietSegment.ID)

		target, isFound := catalog.App.GetPhysicalWalSegmentTargetTime(t, quietSegment.ID)

		require.True(t, isFound)
		require.NotNil(t, target.TargetTime)
		assert.True(t, timeline.at(10).Equal(*target.TargetTime), "target time %s", target.TargetTime)
	})

	t.Run("has no target time for a segment after a WAL gap no backup closes", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		timeline := newRestoreTimeline()
		catalog.seedRestoreFull(t, restoreFullSpec{StartLSN: lsnAt(0), StopLSN: lsnAt(1), CompletedAt: timeline.at(0)})
		catalog.seedRestoreWal(t, restoreWalSpec{Segment: 1, ReceivedAt: timeline.at(4)})
		segmentAfterGap := catalog.seedRestoreWal(t, restoreWalSpec{Segment: 3, ReceivedAt: timeline.at(8)})

		target, isFound := catalog.App.GetPhysicalWalSegmentTargetTime(t, segmentAfterGap.ID)

		require.True(t, isFound)
		assert.Equal(t, catalog.DatabaseID, target.DatabaseID)
		assert.Nil(t, target.TargetTime)
	})

	t.Run("does not find an unknown segment", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)

		_, isFound := catalog.App.GetPhysicalWalSegmentTargetTime(t, uuid.New())

		assert.False(t, isFound)
	})
}
