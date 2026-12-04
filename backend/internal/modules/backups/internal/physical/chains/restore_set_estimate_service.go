package chains

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

// RestoreSetSubject names a restore set: the latest moment when neither BackupID nor TargetTime is
// set, the chosen backup with BackupID and the moment TargetTime otherwise. Setting both is invalid.
type RestoreSetSubject struct {
	DatabaseID uuid.UUID
	BackupID   *uuid.UUID
	TargetTime *time.Time
}

// RestoreSetEstimate is what a restore set holds, read from the catalog, for planning the disk a
// restore of it takes.
type RestoreSetEstimate struct {
	// BackupsSizeMb sums the stored sizes of the set's FULL and INCREMENTAL backups.
	BackupsSizeMb     float64
	WalSegmentsSizeMb float64
	WalSegmentCount   int
	// RootFullBackupSizeMb and RootFullRawSizeMb are the stored and the data size of the set's FULL,
	// nil when the catalog does not know them.
	RootFullBackupSizeMb *float64
	RootFullRawSizeMb    *float64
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
		BackupsSizeMb:        0,
		WalSegmentsSizeMb:    0,
		WalSegmentCount:      len(set.WalSegments),
		RootFullBackupSizeMb: set.RootFull.BackupSizeMb,
		RootFullRawSizeMb:    set.RootFull.RawSizeMb,
	}

	for _, backup := range append([]*catalog.Backup{set.RootFull}, set.Incrementals...) {
		if backup.BackupSizeMb != nil {
			estimate.BackupsSizeMb += *backup.BackupSizeMb
		}
	}

	for _, segment := range set.WalSegments {
		estimate.WalSegmentsSizeMb += segment.CompressedSizeMb
	}

	return estimate
}
