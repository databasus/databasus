package chains

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/storages"
)

func (s *Service) CheckBackupDeletion(
	ctx context.Context,
	backup *catalog.Backup,
	keepFull bool,
) (storages.CheckedDeletions, error) {
	plan, err := s.getDeletionPlan(ctx, backup, keepFull)
	if err != nil {
		return nil, err
	}
	return s.storages.CheckFileDeletions(ctx, plan.files)
}

type deletionPlan struct {
	wal   walRemovalPlan
	files []storages.StoredFileReference
}

func (s *Service) getDeletionPlan(ctx context.Context, backup *catalog.Backup, keepFull bool) (deletionPlan, error) {
	root := backup.ID
	if backup.Kind == catalog.BackupKindIncremental {
		root = *backup.RootFullBackupID
	}

	chain, err := s.backupRepository.FindAllByRootFull(ctx, root)
	if err != nil {
		return deletionPlan{}, err
	}
	if backup.Kind == catalog.BackupKindIncremental {
		chain = collectIncrementalSubtree(chain, backup.ID)
	} else if !keepFull {
		chain = append(chain, backup)
	}

	var ids []uuid.UUID
	for _, member := range chain {
		ids = append(ids, member.ID)
	}
	copies, err := s.copies.Backups.FindStoredByBackupIDs(ctx, ids)
	if err != nil {
		return deletionPlan{}, err
	}

	plan := deletionPlan{files: getCopyFiles(copies)}
	if backup.Kind == catalog.BackupKindIncremental {
		return plan, nil
	}

	plan.wal, err = s.getWalRemovalPlan(ctx, backup, keepFull)
	if err != nil || plan.wal.hasRunningFull {
		return plan, err
	}

	spans := plan.wal.spans
	if !keepFull {
		history, err := s.getOrphanedHistory(ctx, backup)
		if err != nil {
			return deletionPlan{}, err
		}
		if len(history) > 0 {
			var ids []uuid.UUID
			for _, file := range history {
				ids = append(ids, file.ID)
			}
			copies, err := s.copies.WalHistoryFiles.FindStoredByHistoryFileIDs(ctx, ids)
			if err != nil {
				return deletionPlan{}, err
			}
			plan.files = append(plan.files, getCopyFiles(copies)...)
			spans = append(
				spans,
				catalog.TimelineSpan{TimelineID: backup.TimelineID, Span: catalog.LSNRange{End: catalog.LSNMax}},
			)
		}
	}

	for _, span := range spans {
		wal, err := s.copies.WalSegments.FindStoredFilesInSpan(ctx, backup.SourceClusterID, span)
		if err != nil {
			return deletionPlan{}, err
		}
		plan.files = append(plan.files, wal...)
	}
	return plan, nil
}

func getCopyFiles[T catalog.StoredCopy](copies map[uuid.UUID][]T) []storages.StoredFileReference {
	var files []storages.StoredFileReference
	for _, group := range copies {
		files = append(files, catalog.GetStoredFilesOfCopies(group)...)
	}
	return files
}
