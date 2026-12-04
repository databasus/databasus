package verifications

import (
	"time"

	"github.com/google/uuid"
)

type VerificationAssignment struct {
	VerificationID uuid.UUID
	// BackupID is the logical backup a logical verification restores, nil for a physical one.
	BackupID           *uuid.UUID
	BackupSizeMb       float64
	MaxContainerDiskMb float64
	ParallelJobs       int
	// TargetTime is the moment a verification of a WAL range restores to.
	TargetTime         *time.Time
	Database           AssignedDatabase
	TimescaledbVersion string
}
