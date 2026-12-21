package verifications

import (
	"math"

	"databasus-backend/internal/modules/backups"
)

// physicalRestoreReserveMb covers the empty space the cluster needs to start and the files the
// recovery script writes beside the data directory.
const physicalRestoreReserveMb = 1536

func PlanPhysicalRestore(
	freeDiskMb int64,
	estimate backups.PhysicalRestoreSetEstimate,
	canUseStagedPhysicalRestore bool,
) (int64, bool) {
	walSegmentSizeBytes := estimate.WalSegmentSizeBytes
	rootFullBackupSizeMb, rootFullRawSizeMb := estimate.RootFullBackupSizeMb, estimate.RootFullRawSizeMb
	if rootFullBackupSizeMb == nil || *rootFullBackupSizeMb <= 0 || rootFullRawSizeMb == nil ||
		walSegmentSizeBytes == nil || *walSegmentSizeBytes <= 0 || estimate.EmbeddedWal == nil {
		return freeDiskMb, freeDiskMb > 0
	}

	setSizeMb := estimate.BackupsSizeMb + estimate.WalSegmentsSizeMb
	unpackedBackupsMb := estimate.BackupsSizeMb * *rootFullRawSizeMb / *rootFullBackupSizeMb
	walSegmentSizeMb := float64(*walSegmentSizeBytes) / (1024 * 1024)
	archivedWalMb := float64(estimate.WalSegmentCount) * walSegmentSizeMb
	inputsMb := unpackedBackupsMb + float64(estimate.EmbeddedWal.AllBackups)*walSegmentSizeMb
	clusterMb := *rootFullRawSizeMb + float64(estimate.EmbeddedWal.LastBackup)*walSegmentSizeMb

	peakMb := 2*setSizeMb + inputsMb + clusterMb + 2*archivedWalMb
	if canUseStagedPhysicalRestore {
		peakMb = max(setSizeMb+inputsMb, clusterMb+estimate.WalSegmentsSizeMb+archivedWalMb, clusterMb+2*archivedWalMb)
		if estimate.HasIncrementals {
			peakMb = max(peakMb, inputsMb+clusterMb+estimate.WalSegmentsSizeMb)
		}
	}

	estimateMb := int64(math.Ceil(peakMb + physicalRestoreReserveMb))

	return estimateMb, estimateMb <= freeDiskMb
}
