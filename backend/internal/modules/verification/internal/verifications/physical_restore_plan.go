package verifications

import (
	"math"

	"databasus-backend/internal/modules/backups"
)

// physicalRestoreReserveMb covers the empty space the cluster needs to start and the files the
// recovery script writes beside the data directory.
const physicalRestoreReserveMb = 1536

// PlanPhysicalRestore is the disk budget of restoring a set, which the recovery script keeps on disk
// whole until it ends: the set's file and its unpacked copy, the unpacked backups, the combined data
// directory, the unpacked WAL and what replaying it adds. An unknown size makes the budget the
// agent's whole free disk. It reports false when the budget does not fit the free disk.
func PlanPhysicalRestore(
	freeDiskMb int64,
	estimate backups.PhysicalRestoreSetEstimate,
	walSegmentSizeBytes *int64,
) (int64, bool) {
	rootFullBackupSizeMb, rootFullRawSizeMb := estimate.RootFullBackupSizeMb, estimate.RootFullRawSizeMb
	if rootFullBackupSizeMb == nil || *rootFullBackupSizeMb <= 0 || rootFullRawSizeMb == nil ||
		walSegmentSizeBytes == nil {
		return freeDiskMb, freeDiskMb > 0
	}

	setSizeMb := estimate.BackupsSizeMb + estimate.WalSegmentsSizeMb
	unpackedBackupsMb := estimate.BackupsSizeMb * *rootFullRawSizeMb / *rootFullBackupSizeMb
	walSegmentSizeMb := float64(*walSegmentSizeBytes) / (1024 * 1024)
	unpackedWalMb := 2 * float64(estimate.WalSegmentCount) * walSegmentSizeMb

	budgetMb := int64(math.Ceil(
		2*setSizeMb + unpackedBackupsMb + *rootFullRawSizeMb + unpackedWalMb + physicalRestoreReserveMb,
	))

	return budgetMb, budgetMb <= freeDiskMb
}
