package chains

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/engines/postgresql/physical/walmath"
	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

// RestoreSetSubject names a restore set: the latest moment when neither BackupID nor TargetTime is
// set, the chosen backup with BackupID and the moment TargetTime otherwise. Setting both is invalid.
// SourceClusterID keeps a set without BackupID inside that source cluster, otherwise the rule of
// ResolveRestoreSet chooses one.
type RestoreSetSubject struct {
	DatabaseID      uuid.UUID
	BackupID        *uuid.UUID
	TargetTime      *time.Time
	SourceClusterID *uuid.UUID
}

// RestoreSetEstimate is what a restore set holds, read from the catalog, for planning the disk a
// restore of it takes.
type RestoreSetEstimate struct {
	HasIncrementals bool
	// SourceClusterID is the source cluster the set comes from. The restore uses its major and its WAL
	// segment size, nil when the cluster never recorded one.
	SourceClusterID     uuid.UUID
	PostgresqlVersion   pgshared.Version
	WalSegmentSizeBytes *int64

	// BackupsSizeMb sums the stored sizes of the set's FULL and INCREMENTAL backups.
	BackupsSizeMb     float64
	WalSegmentsSizeMb float64
	WalSegmentCount   int
	EmbeddedWal       *EmbeddedWalSegmentCounts
	// RootFullBackupSizeMb and RootFullRawSizeMb are the stored and the data size of the set's FULL,
	// nil when the catalog does not know them.
	RootFullBackupSizeMb *float64
	RootFullRawSizeMb    *float64
}

type EmbeddedWalSegmentCounts struct {
	AllBackups uint64
	LastBackup uint64
}

func (counts *EmbeddedWalSegmentCounts) includeBackup(
	backup *catalog.Backup,
	segmentSize *int64,
) *EmbeddedWalSegmentCounts {
	if counts == nil || segmentSize == nil || *segmentSize <= 0 ||
		backup.StartLSN == nil || backup.StopLSN == nil || *backup.StopLSN <= *backup.StartLSN {
		return nil
	}

	// PostgreSQL fetches whole files and the stop LSN is exclusive.
	first := walmath.NewWalSegmentNo(*backup.StartLSN, uint64(*segmentSize))
	last := walmath.NewWalSegmentNo(*backup.StopLSN-1, uint64(*segmentSize))
	counts.LastBackup = uint64(last-first) + 1
	counts.AllBackups += counts.LastBackup

	return counts
}

// GetRestoreSetEstimates answers in the order of subjects, with nil for a subject that has no
// restore set.
func (s *Service) GetRestoreSetEstimates(
	ctx context.Context,
	subjects []RestoreSetSubject,
) ([]*RestoreSetEstimate, error) {
	estimates := make([]*RestoreSetEstimate, len(subjects))

	for index, subject := range subjects {
		set, err := s.ResolveRestoreSetForSubject(ctx, subject)
		if err != nil {
			if IsNoRestoreSet(err) {
				continue
			}

			return nil, err
		}

		estimates[index] = estimateRestoreSet(set)
	}

	return estimates, nil
}

func (s *Service) ResolveRestoreSetForSubject(ctx context.Context, subject RestoreSetSubject) (*RestoreSet, error) {
	if subject.BackupID != nil {
		return s.ResolveRestoreSetForBackup(ctx, subject.DatabaseID, *subject.BackupID)
	}

	if subject.SourceClusterID != nil {
		return s.ResolveRestoreSetInSourceCluster(ctx, subject.DatabaseID, *subject.SourceClusterID, subject.TargetTime)
	}

	return s.ResolveRestoreSet(ctx, subject.DatabaseID, subject.TargetTime)
}

// IsNoRestoreSet reports whether err means the catalog holds no restore set for the target, as
// opposed to a failure to read it.
func IsNoRestoreSet(err error) bool {
	var walGapError WalGapBeforeTargetError

	return errors.Is(err, ErrNoChainForRestore) || errors.Is(err, ErrTargetBeforeEarliest) ||
		errors.As(err, &walGapError)
}

func estimateRestoreSet(set *RestoreSet) *RestoreSetEstimate {
	estimate := &RestoreSetEstimate{
		HasIncrementals:      len(set.Incrementals) > 0,
		SourceClusterID:      set.SourceCluster.ID,
		PostgresqlVersion:    set.SourceCluster.PostgresqlVersion,
		WalSegmentSizeBytes:  set.SourceCluster.WalSegmentSizeBytes,
		BackupsSizeMb:        0,
		WalSegmentsSizeMb:    0,
		WalSegmentCount:      len(set.WalSegments),
		EmbeddedWal:          &EmbeddedWalSegmentCounts{},
		RootFullBackupSizeMb: set.RootFull.BackupSizeMb,
		RootFullRawSizeMb:    set.RootFull.RawSizeMb,
	}

	for _, backup := range append([]*catalog.Backup{set.RootFull}, set.Incrementals...) {
		estimate.EmbeddedWal = estimate.EmbeddedWal.includeBackup(backup, estimate.WalSegmentSizeBytes)

		if backup.BackupSizeMb != nil {
			estimate.BackupsSizeMb += *backup.BackupSizeMb
		}
	}

	for _, segment := range set.WalSegments {
		estimate.WalSegmentsSizeMb += segment.CompressedSizeMb
	}

	return estimate
}
