package restoring_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/backups"
)

func TestGetPhysicalRestoreSetEstimates(t *testing.T) {
	t.Parallel()

	t.Run("estimates the latest, chosen-backup and target-time sets in the order of the subjects", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		catalog.App.ExecuteSQL(
			t,
			"UPDATE databases_postgresql_physical SET wal_segment_size_bytes = ? WHERE database_id = ?",
			segmentBytes,
			catalog.DatabaseID,
		)
		timeline := newRestoreTimeline()
		full := catalog.seedRestoreFull(
			t,
			restoreFullSpec{StartLSN: lsnAt(0), StopLSN: lsnAt(1), CompletedAt: timeline.at(0)},
		)
		incremental := catalog.seedRestoreIncremental(
			t,
			restoreIncrementalSpec{FullID: full.ID, Segment: 1, CompletedAt: timeline.at(10)},
		)
		for segment := 1; segment <= 3; segment++ {
			catalog.seedRestoreWal(t, restoreWalSpec{Segment: segment, ReceivedAt: timeline.at(segment * 4)})
		}
		catalog.App.ExecuteSQL(t, "UPDATE backups_physical SET backup_size_mb = 100, raw_size_mb = 400 WHERE id = ?",
			full.ID)
		catalog.App.ExecuteSQL(t, "UPDATE backups_physical SET backup_size_mb = 20 WHERE id = ?", incremental.ID)

		estimates := catalog.App.GetPhysicalRestoreSetEstimates(t, []backups.PhysicalRestoreSetSubject{
			{DatabaseID: catalog.DatabaseID, BackupID: &incremental.ID, TargetTime: nil},
			{DatabaseID: catalog.DatabaseID, BackupID: nil, TargetTime: nil},
			{DatabaseID: catalog.DatabaseID, BackupID: nil, TargetTime: new(timeline.at(5))},
		})

		require.Len(t, estimates, 3)
		sourceClusterID := catalog.App.GetCurrentPhysicalSourceClusterID(t, catalog.DatabaseID)
		assert.Equal(t, &backups.PhysicalRestoreSetEstimate{
			HasIncrementals:      true,
			SourceClusterID:      sourceClusterID,
			PostgresqlVersion:    "17",
			WalSegmentSizeBytes:  new(int64(segmentBytes)),
			EmbeddedWal:          &backups.EmbeddedWalSegmentCounts{AllBackups: 2, LastBackup: 1},
			BackupsSizeMb:        120,
			WalSegmentsSizeMb:    0,
			WalSegmentCount:      0,
			RootFullBackupSizeMb: new(float64(100)),
			RootFullRawSizeMb:    new(float64(400)),
		}, estimates[0])
		assert.Equal(t, &backups.PhysicalRestoreSetEstimate{
			HasIncrementals:      true,
			SourceClusterID:      sourceClusterID,
			PostgresqlVersion:    "17",
			WalSegmentSizeBytes:  new(int64(segmentBytes)),
			EmbeddedWal:          &backups.EmbeddedWalSegmentCounts{AllBackups: 2, LastBackup: 1},
			BackupsSizeMb:        120,
			WalSegmentsSizeMb:    32,
			WalSegmentCount:      2,
			RootFullBackupSizeMb: new(float64(100)),
			RootFullRawSizeMb:    new(float64(400)),
		}, estimates[1])
		assert.Equal(t, &backups.PhysicalRestoreSetEstimate{
			HasIncrementals:      false,
			SourceClusterID:      sourceClusterID,
			PostgresqlVersion:    "17",
			WalSegmentSizeBytes:  new(int64(segmentBytes)),
			EmbeddedWal:          &backups.EmbeddedWalSegmentCounts{AllBackups: 1, LastBackup: 1},
			BackupsSizeMb:        100,
			WalSegmentsSizeMb:    48,
			WalSegmentCount:      3,
			RootFullBackupSizeMb: new(float64(100)),
			RootFullRawSizeMb:    new(float64(400)),
		}, estimates[2])
	})

	for _, scenario := range []struct {
		name   string
		stop   fixtureLSN
		counts *backups.EmbeddedWalSegmentCounts
	}{
		{"counts both files when adjacent bytes cross a boundary shared with the incremental", lsnAt(1) + 1, &backups.EmbeddedWalSegmentCounts{AllBackups: 3, LastBackup: 1}},
		{"returns unknown for the chain when the full range is empty", lsnAt(1) - 1, nil},
		{"returns unknown for the chain when the full range is reversed", lsnAt(1) - 2, nil},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			catalog.App.ExecuteSQL(
				t,
				"UPDATE databases_postgresql_physical SET wal_segment_size_bytes = ? WHERE database_id = ?",
				segmentBytes,
				catalog.DatabaseID,
			)
			timeline := newRestoreTimeline()
			full := catalog.seedRestoreFull(
				t,
				restoreFullSpec{StartLSN: lsnAt(1) - 1, StopLSN: scenario.stop, CompletedAt: timeline.at(0)},
			)
			incremental := catalog.seedRestoreIncremental(
				t,
				restoreIncrementalSpec{FullID: full.ID, Segment: 1, CompletedAt: timeline.at(10)},
			)

			estimates := catalog.App.GetPhysicalRestoreSetEstimates(
				t,
				[]backups.PhysicalRestoreSetSubject{{DatabaseID: catalog.DatabaseID, BackupID: &incremental.ID}},
			)

			require.Len(t, estimates, 1)
			require.NotNil(t, estimates[0])
			assert.Equal(t, scenario.counts, estimates[0].EmbeddedWal)
		})
	}

	t.Run("leaves the data size of the full unknown when the catalog has none", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		timeline := newRestoreTimeline()
		full := catalog.seedRestoreFull(
			t,
			restoreFullSpec{StartLSN: lsnAt(0), StopLSN: lsnAt(1), CompletedAt: timeline.at(0)},
		)
		catalog.App.ExecuteSQL(t, "UPDATE backups_physical SET raw_size_mb = NULL WHERE id = ?", full.ID)

		estimates := catalog.App.GetPhysicalRestoreSetEstimates(t, []backups.PhysicalRestoreSetSubject{
			{DatabaseID: catalog.DatabaseID, BackupID: &full.ID, TargetTime: nil},
		})

		require.Len(t, estimates, 1)
		require.NotNil(t, estimates[0])
		assert.Nil(t, estimates[0].RootFullRawSizeMb)
		assert.Nil(t, estimates[0].EmbeddedWal)
	})

	t.Run("answers nil for an incremental deleted with its full and for a database without a full", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		timeline := newRestoreTimeline()
		full := catalog.seedRestoreFull(
			t,
			restoreFullSpec{StartLSN: lsnAt(0), StopLSN: lsnAt(1), CompletedAt: timeline.at(0)},
		)
		incremental := catalog.seedRestoreIncremental(
			t,
			restoreIncrementalSpec{FullID: full.ID, Segment: 1, CompletedAt: timeline.at(10)},
		)
		for _, backupID := range []uuid.UUID{incremental.ID, full.ID} {
			catalog.App.ExecuteSQL(t, "DELETE FROM backups_physical_copies WHERE backup_id = ?", backupID)
			catalog.App.ExecuteSQL(t, "DELETE FROM backups_physical WHERE id = ?", backupID)
		}
		databaseWithoutFullID := catalog.App.InsertPhysicalDatabase(t, catalog.WorkspaceID)

		estimates := catalog.App.GetPhysicalRestoreSetEstimates(t, []backups.PhysicalRestoreSetSubject{
			{DatabaseID: catalog.DatabaseID, BackupID: &incremental.ID, TargetTime: nil},
			{DatabaseID: databaseWithoutFullID, BackupID: nil, TargetTime: nil},
			{DatabaseID: catalog.DatabaseID, BackupID: new(uuid.New()), TargetTime: nil},
		})

		assert.Equal(t, []*backups.PhysicalRestoreSetEstimate{nil, nil, nil}, estimates)
	})
}
