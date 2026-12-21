package verifications

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"databasus-backend/internal/modules/backups"
)

func TestPlanPhysicalRestore(t *testing.T) {
	t.Parallel()

	walSegmentSizeBytes := int64(16 * 1024 * 1024)
	chainWithWal := backups.PhysicalRestoreSetEstimate{
		HasIncrementals: true, WalSegmentSizeBytes: &walSegmentSizeBytes,
		BackupsSizeMb:        4500,
		WalSegmentsSizeMb:    300,
		WalSegmentCount:      64,
		EmbeddedWal:          &backups.EmbeddedWalSegmentCounts{AllBackups: 2, LastBackup: 1},
		RootFullBackupSizeMb: new(float64(4000)),
		RootFullRawSizeMb:    new(float64(10000)),
	}

	fractionalSet := chainWithWal
	fractionalSet.BackupsSizeMb += 0.125

	unknownWal := chainWithWal
	unknownWal.EmbeddedWal = nil

	for _, scenario := range []struct {
		name       string
		freeDiskMb int64
	}{
		{"withholds work without free disk when embedded WAL is unknown", 0},
		{"withholds work with a negative remainder when embedded WAL is unknown", -1},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			_, isFit := PlanPhysicalRestore(scenario.freeDiskMb, unknownWal, true)

			assert.False(t, isFit)
		})
	}

	checkStaged := func(set backups.PhysicalRestoreSetEstimate, limit int64) {
		t.Helper()
		peak, isFit := PlanPhysicalRestore(limit, set, true)
		assert.Equal(t, limit, peak)
		assert.True(t, isFit)
	}

	checkStaged(chainWithWal, 23134)
	checkStaged(unknownWal, 50000)

	fractionalChain := fractionalSet
	fractionalChain.WalSegmentsSizeMb += 0.1

	checkStaged(fractionalChain, 23135)

	full := chainWithWal
	full.HasIncrementals = false
	full.BackupsSizeMb, full.WalSegmentsSizeMb, full.WalSegmentCount = 4000, 0, 0
	full.EmbeddedWal = &backups.EmbeddedWalSegmentCounts{AllBackups: 256, LastBackup: 256}

	checkStaged(full, 19632)

	full.EmbeddedWal = &backups.EmbeddedWalSegmentCounts{AllBackups: 1, LastBackup: 1}
	full.WalSegmentsSizeMb, full.WalSegmentCount = 500, 512

	checkStaged(full, 27936)

	full.WalSegmentsSizeMb = 8192.25

	checkStaged(full, 27937)

	zeroSizeFull := chainWithWal
	zeroSizeFull.RootFullBackupSizeMb = new(float64(0))
	negativeSizeFull := chainWithWal
	negativeSizeFull.RootFullBackupSizeMb = new(float64(-1))

	testCases := []struct {
		name                string
		freeDiskMb          int64
		estimate            backups.PhysicalRestoreSetEstimate
		walSegmentSizeBytes *int64
		estimateMb          int64
		isFit               bool
	}{
		{
			name:                "rounds up once when two terms contain fractional megabytes",
			freeDiskMb:          34482,
			estimate:            fractionalSet,
			walSegmentSizeBytes: &walSegmentSizeBytes,
			estimateMb:          34483,
			isFit:               false,
		},
		{
			name:                "fits exactly with embedded and separately archived WAL",
			freeDiskMb:          34482,
			estimate:            chainWithWal,
			walSegmentSizeBytes: &walSegmentSizeBytes,
			estimateMb:          34482,
			isFit:               true,
		},
		{
			name:       "counts embedded WAL without separate segments for a chosen incremental",
			freeDiskMb: 50000,
			estimate: backups.PhysicalRestoreSetEstimate{
				BackupsSizeMb:        4500,
				WalSegmentsSizeMb:    0,
				WalSegmentCount:      0,
				EmbeddedWal:          chainWithWal.EmbeddedWal,
				RootFullBackupSizeMb: new(float64(4000)),
				RootFullRawSizeMb:    new(float64(10000)),
			},
			walSegmentSizeBytes: &walSegmentSizeBytes,
			estimateMb:          31834,
			isFit:               true,
		},
		{
			name:                "does not fit an estimate larger than the free disk",
			freeDiskMb:          30000,
			estimate:            chainWithWal,
			walSegmentSizeBytes: &walSegmentSizeBytes,
			estimateMb:          34482,
			isFit:               false,
		},
		{
			name:       "takes the whole free disk when the data size of the full is unknown",
			freeDiskMb: 50000,
			estimate: backups.PhysicalRestoreSetEstimate{
				EmbeddedWal:          chainWithWal.EmbeddedWal,
				BackupsSizeMb:        4500,
				WalSegmentsSizeMb:    300,
				WalSegmentCount:      64,
				RootFullBackupSizeMb: new(float64(4000)),
				RootFullRawSizeMb:    nil,
			},
			walSegmentSizeBytes: &walSegmentSizeBytes,
			estimateMb:          50000,
			isFit:               true,
		},
		{
			name:                "takes the whole free disk when the WAL segment size is not detected yet",
			freeDiskMb:          50000,
			estimate:            chainWithWal,
			walSegmentSizeBytes: nil,
			estimateMb:          50000,
			isFit:               true,
		},
		{"takes all free disk with zero compressed full size", 50000, zeroSizeFull, &walSegmentSizeBytes, 50000, true},
		{
			"takes all free disk with negative compressed full size",
			50000,
			negativeSizeFull,
			&walSegmentSizeBytes,
			50000,
			true,
		},
		{"takes the free disk when embedded WAL is unknown", 50000, unknownWal, &walSegmentSizeBytes, 50000, true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			testCase.estimate.WalSegmentSizeBytes = testCase.walSegmentSizeBytes

			estimateMb, isFit := PlanPhysicalRestore(
				testCase.freeDiskMb,
				testCase.estimate,
				false,
			)

			assert.Equal(t, testCase.estimateMb, estimateMb)
			assert.Equal(t, testCase.isFit, isFit)
		})
	}
}
