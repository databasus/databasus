package verifications

import (
	"math"

	"databasus-backend/internal/modules/backups"
)

// physicalRestoreReserveMb covers the empty space the cluster needs to start and the files the
// recovery script writes beside the data directory.
const physicalRestoreReserveMb = 1536

// The recovery script keeps the bundle and its unpacked copies alongside the assembled
// cluster and WAL until recovery ends, so they all occupy disk at once.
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

	estimateMb := int64(math.Ceil(
		2*setSizeMb + unpackedBackupsMb + *rootFullRawSizeMb + unpackedWalMb + physicalRestoreReserveMb,
	))

	return estimateMb, estimateMb <= freeDiskMb
}
