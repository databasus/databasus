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
		BackupsSizeMb:        4500,
		WalSegmentsSizeMb:    300,
		WalSegmentCount:      64,
		RootFullBackupSizeMb: new(float64(4000)),
		RootFullRawSizeMb:    new(float64(10000)),
	}

	fractionalSet := chainWithWal
	fractionalSet.WalSegmentsSizeMb -= 0.25

	testCases := []struct {
		name                string
		freeDiskMb          int64
		estimate            backups.PhysicalRestoreSetEstimate
		walSegmentSizeBytes *int64
		estimateMb          int64
		isFit               bool
	}{
		{
			name:                "rounds up when the set contains a fractional megabyte",
			freeDiskMb:          34433,
			estimate:            fractionalSet,
			walSegmentSizeBytes: &walSegmentSizeBytes,
			estimateMb:          34434,
			isFit:               false,
		},
		{
			name:                "sums the set, its unpacked copies, the data directory and the WAL",
			freeDiskMb:          50000,
			estimate:            chainWithWal,
			walSegmentSizeBytes: &walSegmentSizeBytes,
			estimateMb:          34434,
			isFit:               true,
		},
		{
			name:       "leaves out the WAL of a chosen incremental",
			freeDiskMb: 50000,
			estimate: backups.PhysicalRestoreSetEstimate{
				BackupsSizeMb:        4500,
				WalSegmentsSizeMb:    0,
				WalSegmentCount:      0,
				RootFullBackupSizeMb: new(float64(4000)),
				RootFullRawSizeMb:    new(float64(10000)),
			},
			walSegmentSizeBytes: &walSegmentSizeBytes,
			estimateMb:          31786,
			isFit:               true,
		},
		{
			name:                "does not fit an estimate larger than the free disk",
			freeDiskMb:          30000,
			estimate:            chainWithWal,
			walSegmentSizeBytes: &walSegmentSizeBytes,
			estimateMb:          34434,
			isFit:               false,
		},
		{
			name:       "takes the whole free disk when the data size of the full is unknown",
			freeDiskMb: 50000,
			estimate: backups.PhysicalRestoreSetEstimate{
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
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			estimateMb, isFit := PlanPhysicalRestore(
				testCase.freeDiskMb,
				testCase.estimate,
				testCase.walSegmentSizeBytes,
			)

			assert.Equal(t, testCase.estimateMb, estimateMb)
			assert.Equal(t, testCase.isFit, isFit)
		})
	}
}
