package chains

import (
	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

// StorageRemovalPlan says what removing storages from a config's list deletes. The save applies it
// and the storage removal impact reads it, so the warning matches what the save deletes.
//
// The copies in the removed storages go, and so does every
// artifact left without a stored copy. A FULL takes every backup of its chain with it and an INCR
// every INCR built on it. A WAL segment or history with a stored copy left stays, even when only a
// deleted chain needed it, because retention removes such WAL by its own rules.
type StorageRemovalPlan struct {
	Removal       catalog.StorageRemoval
	RemovedCopies RemovedCopies
	// Backups is in deletion order, leaves first. Besides the completed backups it holds the running
	// backups that write into a removed storage and the backups of any status built on a deleted one.
	Backups      []*catalog.Backup
	WalSegments  []*catalog.WalSegment
	HistoryFiles []*catalog.WalHistoryFile
}

type RemovedCopies struct {
	Backups      []catalog.BackupCopy
	WalSegments  []catalog.WalSegmentCopy
	HistoryFiles []catalog.WalHistoryFileCopy
}

func (p StorageRemovalPlan) IsRemovingCopies() bool {
	return len(p.RemovedCopies.Backups) > 0 || len(p.RemovedCopies.WalSegments) > 0 ||
		len(p.RemovedCopies.HistoryFiles) > 0
}

// GetRunningBackupIDs lists the deleted backups that are still running, so the caller stops them once
// the removal commits.
func (p StorageRemovalPlan) GetRunningBackupIDs() []uuid.UUID {
	var runningIDs []uuid.UUID

	for _, backup := range p.Backups {
		if backup.Status == catalog.BackupStatusInProgress {
			runningIDs = append(runningIDs, backup.ID)
		}
	}

	return runningIDs
}

// storageRemovalCatalog is what the plan is computed from, loaded in the save's transaction.
type storageRemovalCatalog struct {
	Backups                  []*catalog.Backup
	BackupIDsLosingCopies    []uuid.UUID
	RemovedCopies            RemovedCopies
	WalSegmentsLosingCopies  []*catalog.WalSegment
	HistoryFilesLosingCopies []*catalog.WalHistoryFile
}

func planStorageRemoval(removal catalog.StorageRemoval, removalCatalog storageRemovalCatalog) StorageRemovalPlan {
	removedRootIDs := make(map[uuid.UUID]bool, len(removalCatalog.BackupIDsLosingCopies))
	for _, backupID := range removalCatalog.BackupIDsLosingCopies {
		removedRootIDs[backupID] = true
	}

	backupsByID := make(map[uuid.UUID]*catalog.Backup, len(removalCatalog.Backups))
	for _, backup := range removalCatalog.Backups {
		backupsByID[backup.ID] = backup
	}

	// A running backup's only copy is the one it writes, so a copy of it in a removed storage means it
	// writes there and can never publish.
	for _, backupCopy := range removalCatalog.RemovedCopies.Backups {
		backup, isFound := backupsByID[backupCopy.BackupID]
		if isFound && backup.Status == catalog.BackupStatusInProgress {
			removedRootIDs[backup.ID] = true
		}
	}

	return StorageRemovalPlan{
		Removal:       removal,
		RemovedCopies: removalCatalog.RemovedCopies,
		Backups:       orderBackupsWithDependents(removalCatalog.Backups, removedRootIDs),
		WalSegments:   removalCatalog.WalSegmentsLosingCopies,
		HistoryFiles:  removalCatalog.HistoryFilesLosingCopies,
	}
}

// orderBackupsWithDependents adds to the removed backups every backup built on one of them and orders
// them leaves first, FULLs last, so the RESTRICT foreign keys on the parent and the root FULL hold at
// every step.
func orderBackupsWithDependents(backups []*catalog.Backup, removedIDs map[uuid.UUID]bool) []*catalog.Backup {
	childrenByParent := make(map[uuid.UUID][]*catalog.Backup)
	for _, backup := range backups {
		if backup.ParentBackupID != nil {
			childrenByParent[*backup.ParentBackupID] = append(childrenByParent[*backup.ParentBackupID], backup)
		}
	}

	isRemoved := make(map[uuid.UUID]bool, len(removedIDs))
	var queue []uuid.UUID
	for _, backup := range backups {
		if removedIDs[backup.ID] {
			isRemoved[backup.ID] = true
			queue = append(queue, backup.ID)
		}
	}

	for len(queue) > 0 {
		parentID := queue[0]
		queue = queue[1:]

		for _, child := range childrenByParent[parentID] {
			if !isRemoved[child.ID] {
				isRemoved[child.ID] = true
				queue = append(queue, child.ID)
			}
		}
	}

	var incrementals, fulls []*catalog.Backup
	for _, backup := range backups {
		if !isRemoved[backup.ID] {
			continue
		}

		if backup.Kind == catalog.BackupKindFull {
			fulls = append(fulls, backup)
		} else {
			incrementals = append(incrementals, backup)
		}
	}

	return append(reverseTopoOrderIncrementals(incrementals), fulls...)
}
