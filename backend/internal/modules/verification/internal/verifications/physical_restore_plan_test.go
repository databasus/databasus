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

	testCases := []struct {
		name                string
		freeDiskMb          int64
		estimate            backups.PhysicalRestoreSetEstimate
		walSegmentSizeBytes *int64
		budgetMb            int64
		isFit               bool
	}{
		{
			name:                "sums the set, its unpacked copies, the data directory and the WAL",
			freeDiskMb:          50000,
			estimate:            chainWithWal,
			walSegmentSizeBytes: &walSegmentSizeBytes,
			budgetMb:            34434,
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
			budgetMb:            31786,
			isFit:               true,
		},
		{
			name:                "does not fit a budget larger than the free disk",
			freeDiskMb:          30000,
			estimate:            chainWithWal,
			walSegmentSizeBytes: &walSegmentSizeBytes,
			budgetMb:            34434,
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
			budgetMb:            50000,
			isFit:               true,
		},
		{
			name:                "takes the whole free disk when the WAL segment size is not detected yet",
			freeDiskMb:          50000,
			estimate:            chainWithWal,
			walSegmentSizeBytes: nil,
			budgetMb:            50000,
			isFit:               true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			budgetMb, isFit := PlanPhysicalRestore(testCase.freeDiskMb, testCase.estimate, testCase.walSegmentSizeBytes)

			assert.Equal(t, testCase.budgetMb, budgetMb)
			assert.Equal(t, testCase.isFit, isFit)
		})
	}
}
