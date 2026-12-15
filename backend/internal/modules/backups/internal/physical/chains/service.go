package chains

import (
	"context"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/storages"
)

const (
	// One DELETE transaction never removes more than this many WAL rows per
	// batch, so the anchor-FULL lock is not held across an unbounded delete.
	maxWalDeleteBatchRows = 50

	// unboundedWalBudgetMB is the budget a user-initiated delete passes so the
	// WAL byte cap never trips: the user expects the target gone now, not
	// drained over many cleaner ticks. Far above any real catalog's WAL volume.
	unboundedWalBudgetMB = 1e18
)

func (s *Service) DeleteFull(
	ctx context.Context,
	rootFullBackupID uuid.UUID,
	walByteBudgetMB float64,
) (DeletedSummary, error) {
	return s.applyRetention(ctx, rootFullBackupID, walByteBudgetMB, false)
}

func (s *Service) DeleteFullCompletely(ctx context.Context, full *catalog.Backup) (DeletedSummary, error) {
	return s.cascadeDelete(ctx, full, unboundedWalBudgetMB, false)
}

// DeleteChainDependentsKeepFull strips a chain's INCRs and WAL but leaves the
// FULL row (and its history) in place — the FULL_BACKUPS LAST_N policy keeps the
// base FULL while shedding everything downstream of it.
func (s *Service) DeleteChainDependentsKeepFull(
	ctx context.Context,
	rootFullBackupID uuid.UUID,
	walByteBudgetMB float64,
) (DeletedSummary, error) {
	return s.applyRetention(ctx, rootFullBackupID, walByteBudgetMB, true)
}

func (s *Service) applyRetention(
	ctx context.Context,
	id uuid.UUID,
	budget float64,
	keepFull bool,
) (DeletedSummary, error) {
	full, found, err := s.backupRepository.FindByID(ctx, id)
	if err != nil || !found {
		return DeletedSummary{}, err
	}
	checked, err := s.CheckBackupDeletion(ctx, full, keepFull)
	if err != nil {
		return DeletedSummary{}, err
	}
	return s.cascadeDelete(checked.WithContext(ctx), full, budget, keepFull)
}

func (s *Service) DeleteOrphanWalSegmentsInSpan(
	ctx context.Context,
	spec DeleteOrphanWalSegmentsSpec,
) (int, float64, error) {
	files, err := s.copies.WalSegments.FindStoredFilesInSpan(
		ctx,
		spec.SourceClusterID,
		catalog.TimelineSpan{TimelineID: spec.TimelineID, Span: spec.Span},
	)
	if err != nil {
		return 0, 0, err
	}
	checked, err := s.storages.CheckFileDeletions(ctx, files)
	if err != nil {
		return 0, 0, err
	}

	var deletedRows int
	var deletedMB float64

	txErr := s.transactor.Transaction(checked.WithContext(ctx), func(ctx context.Context) error {
		if err := s.backupRepository.AcquireBackupAndOrphanCleanupLock(ctx, spec.DatabaseID); err != nil {
			return err
		}

		hasRunningFull, err := s.backupRepository.HasRunningFullBackup(ctx, spec.DatabaseID)
		if err != nil {
			return err
		}
		if hasRunningFull {
			return nil
		}

		chainCatalog, err := s.loadChainCatalog(ctx, spec.SourceClusterID)
		if err != nil {
			return err
		}
		if !newWalOwnership(chainCatalog, uuid.Nil).isUnreferenced(spec.TimelineID, spec.Span) {
			return nil
		}

		rows, mb, _, err := s.deleteWalInSpansBudgeted(
			ctx,
			spec.SourceClusterID,
			[]catalog.TimelineSpan{{TimelineID: spec.TimelineID, Span: spec.Span}},
			spec.WalByteBudgetMB,
			true,
		)
		deletedRows = rows
		deletedMB = mb

		return err
	})
	if txErr != nil {
		return 0, 0, txErr
	}

	return deletedRows, deletedMB, nil
}

// DeleteIncrementalCascade removes one incremental and every incremental that
// descends from it (its children, their children, …), leaves first so the
// RESTRICT FK on parent_backup_id is never violated. The chain's
// FULL and WAL are deliberately left intact — an incremental delete only sheds
// the sub-tree rooted at the target. Idempotent: a missing incremental is a
// no-op (a peer already deleted it).
func (s *Service) DeleteIncrementalCascade(
	ctx context.Context,
	incrementalID uuid.UUID,
) (DeletedSummary, error) {
	summary := DeletedSummary{}

	txErr := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		target, isFound, err := s.backupRepository.FindByID(ctx, incrementalID)
		if err != nil {
			return err
		}
		if !isFound {
			return nil
		}

		if _, _, err := s.backupRepository.FindByIDForUpdate(ctx, *target.RootFullBackupID); err != nil {
			return err
		}

		chain, err := s.backupRepository.FindAllByRootFull(ctx, *target.RootFullBackupID)
		if err != nil {
			return err
		}

		subtree := collectIncrementalSubtree(chain, incrementalID)

		count, mb, err := s.deleteIncrementalSet(ctx, reverseTopoOrderIncrementals(subtree))
		summary.Incrementals = count
		summary.BytesDeletedMB = mb

		return err
	})
	if txErr != nil {
		return DeletedSummary{}, txErr
	}

	return summary, nil
}

func (s *Service) ListBackups(ctx context.Context, query catalog.BackupListQuery) ([]catalog.BackupListRow, error) {
	return s.repository.ListBackups(ctx, query)
}

func (s *Service) cascadeDelete(
	ctx context.Context,
	targetFull *catalog.Backup,
	walByteBudgetMB float64,
	keepFull bool,
) (DeletedSummary, error) {
	rootFullBackupID := targetFull.ID
	summary := DeletedSummary{RootFullBackupID: rootFullBackupID}

	txErr := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		if err := s.backupRepository.AcquireBackupAndOrphanCleanupLock(ctx,
			targetFull.DatabaseID,
		); err != nil {
			return err
		}

		isBudgeted := walByteBudgetMB != unboundedWalBudgetMB
		if isBudgeted {
			if err := s.configs.LockBackupConfigForPublication(ctx, targetFull.DatabaseID); err != nil {
				return err
			}
		}

		lockedFull, isFound, err := s.backupRepository.FindByIDForUpdate(ctx, rootFullBackupID)
		if err != nil {
			return err
		}
		if !isFound {
			return nil
		}

		var walPlan walRemovalPlan
		if isBudgeted {
			plan, err := s.getDeletionPlan(ctx, lockedFull, keepFull)
			if err != nil {
				return err
			}
			if err := storages.RequireCheckedDeletions(ctx, plan.files); err != nil {
				return err
			}
			walPlan = plan.wal
		} else {
			walPlan, err = s.getWalRemovalPlan(ctx, lockedFull, keepFull)
			if err != nil {
				return err
			}
		}

		if len(walPlan.spans) > 0 {
			walRows, walBytes, budgetHit, err := s.deleteWalInSpansBudgeted(
				ctx,
				lockedFull.SourceClusterID,
				walPlan.spans,
				walByteBudgetMB,
				false,
			)
			summary.WalSegments = walRows
			summary.BytesDeletedMB = walBytes
			if err != nil {
				return err
			}

			if budgetHit {
				// WAL budget exhausted before the chain emptied — commit the partial
				// deletion; the next tick re-queries the now-oldest rows.
				return nil
			}
		}

		incrementalCount, err := s.deleteIncrementals(ctx, rootFullBackupID)
		summary.Incrementals = incrementalCount
		if err != nil {
			return err
		}

		if keepFull {
			return nil
		}

		if !walPlan.hasRunningFull {
			historyCount, err := s.deleteOrphanedHistoryFiles(ctx, lockedFull)
			summary.HistoryFiles = historyCount
			if err != nil {
				return err
			}
		}

		if err := s.deleteBackupArtifactAndRow(ctx, lockedFull); err != nil {
			return err
		}

		summary.ChainFullyDeleted = true

		return nil
	})
	if txErr != nil {
		return DeletedSummary{RootFullBackupID: rootFullBackupID}, txErr
	}

	return summary, nil
}

type walRemovalPlan struct {
	spans          []catalog.TimelineSpan
	hasRunningFull bool
}

// getWalRemovalPlan returns the WAL a chain's removal may delete: the chain's ownership span along
// its line. A running FULL may anchor any archived WAL, so nothing is deleted while one runs.
// Removing the FULL itself keeps its WAL when an older completed FULL's line still replays it; a
// FULL_BACKUPS cleanup that keeps the FULL sheds the owned WAL regardless.
func (s *Service) getWalRemovalPlan(ctx context.Context, full *catalog.Backup, keepFull bool) (walRemovalPlan, error) {
	hasRunningFull, err := s.backupRepository.HasRunningFullBackup(ctx, full.DatabaseID)
	if err != nil {
		return walRemovalPlan{}, err
	}
	if hasRunningFull {
		return walRemovalPlan{hasRunningFull: true}, nil
	}

	if full.StartLSN == nil {
		return walRemovalPlan{}, nil
	}

	chainCatalog, err := s.loadChainCatalog(ctx, full.SourceClusterID)
	if err != nil {
		return walRemovalPlan{}, err
	}

	if !keepFull && hasPredecessorOnLine(chainCatalog, full) {
		return walRemovalPlan{}, nil
	}

	spans, err := getOwnedWalSpans(chainCatalog, full)
	if err != nil {
		return walRemovalPlan{}, err
	}

	return walRemovalPlan{spans: spans}, nil
}

// deleteWalInSpansBudgeted deletes the WAL fully inside each span in turn, sharing one budget.
func (s *Service) deleteWalInSpansBudgeted(
	ctx context.Context,
	sourceClusterID uuid.UUID,
	spans []catalog.TimelineSpan,
	walByteBudgetMB float64,
	lockRows bool,
) (deletedRows int, deletedMB float64, budgetHit bool, err error) {
	for _, span := range spans {
		spanRows, spanMB, isBudgetHit, spanErr := s.deleteWalInSpanBudgeted(
			ctx,
			sourceClusterID,
			span,
			walByteBudgetMB-deletedMB,
			lockRows,
		)
		deletedRows += spanRows
		deletedMB += spanMB
		if spanErr != nil || isBudgetHit {
			return deletedRows, deletedMB, isBudgetHit, spanErr
		}
	}

	return deletedRows, deletedMB, false, nil
}

// A segment straddling the next chain's start still carries bytes it needs.
// Orphan cleanup locks the rows because it has no full backup to lock.
func (s *Service) deleteWalInSpanBudgeted(
	ctx context.Context,
	sourceClusterID uuid.UUID,
	span catalog.TimelineSpan,
	walByteBudgetMB float64,
	lockRows bool,
) (deletedRows int, deletedMB float64, budgetHit bool, err error) {
	for {
		segments, findErr := s.walSegmentRepository.FindContained(
			ctx,
			catalog.ContainedWalQuery{
				SourceClusterID: sourceClusterID,
				TimelineID:      span.TimelineID,
				Span:            span.Span,
				Limit:           maxWalDeleteBatchRows,
				ShouldLock:      lockRows,
			},
		)
		if findErr != nil {
			return deletedRows, deletedMB, false, findErr
		}

		if len(segments) == 0 {
			return deletedRows, deletedMB, false, nil
		}

		for _, segment := range segments {
			if err = s.deleteWalSegment(ctx, segment); err != nil {
				return deletedRows, deletedMB, false, err
			}

			deletedRows++
			deletedMB += segment.CompressedSizeMb

			// Soft byte cap, checked per row: stop as soon as the budget is
			// reached so a sub-batch span cannot blow past it. Possibly-more
			// rows remain, so report budgetHit=true.
			if deletedMB >= walByteBudgetMB {
				return deletedRows, deletedMB, true, nil
			}
		}

		if len(segments) < maxWalDeleteBatchRows {
			return deletedRows, deletedMB, false, nil
		}
	}
}

func (s *Service) deleteIncrementals(
	ctx context.Context,
	rootFullBackupID uuid.UUID,
) (int, error) {
	incrementals, err := s.backupRepository.FindAllByRootFull(ctx, rootFullBackupID)
	if err != nil {
		return 0, err
	}

	deleted, _, err := s.deleteIncrementalSet(ctx, reverseTopoOrderIncrementals(incrementals))

	return deleted, err
}

// deleteIncrementalSet deletes the given incrementals in the order received
// (callers pass them leaves-first), each artifact before its row. Returns the
// number of rows removed and the MB freed.
func (s *Service) deleteIncrementalSet(
	ctx context.Context,
	ordered []*catalog.Backup,
) (int, float64, error) {
	deleted := 0
	var deletedMB float64

	for _, incremental := range ordered {
		if err := s.deleteBackupArtifactAndRow(ctx, incremental); err != nil {
			return deleted, deletedMB, err
		}

		deleted++

		if incremental.BackupSizeMb != nil {
			deletedMB += *incremental.BackupSizeMb
		}
	}

	return deleted, deletedMB, nil
}

// collectIncrementalSubtree returns the target incremental plus every descendant
// (children, their children, …) found within chain, walking the
// parent_backup_id links breadth-first. Returns nil when the target
// is not in the chain. Order is not significant — callers re-order leaves-first.
func collectIncrementalSubtree(
	chain []*catalog.Backup,
	targetID uuid.UUID,
) []*catalog.Backup {
	childrenByParent := make(map[uuid.UUID][]*catalog.Backup)
	byID := make(map[uuid.UUID]*catalog.Backup, len(chain))

	for _, incremental := range chain {
		byID[incremental.ID] = incremental

		if incremental.ParentBackupID != nil {
			parent := *incremental.ParentBackupID
			childrenByParent[parent] = append(childrenByParent[parent], incremental)
		}
	}

	target, ok := byID[targetID]
	if !ok {
		return nil
	}

	subtree := []*catalog.Backup{target}
	queue := []uuid.UUID{targetID}

	for len(queue) > 0 {
		parentID := queue[0]
		queue = queue[1:]

		for _, child := range childrenByParent[parentID] {
			subtree = append(subtree, child)
			queue = append(queue, child.ID)
		}
	}

	return subtree
}

// deleteOrphanedHistoryFiles drops the history of the FULL's timeline once no other completed FULL
// has that timeline on its line. WAL of the timeline that no remaining line holds goes with it:
// without its history such WAL would look like a promoted timeline whose history is still pending,
// which the orphan sweep never removes.
func (s *Service) deleteOrphanedHistoryFiles(
	ctx context.Context,
	full *catalog.Backup,
) (int, error) {
	historyFiles, err := s.getOrphanedHistory(ctx, full)
	if err != nil {
		return 0, err
	}

	if len(historyFiles) > 0 {
		if err := s.deleteUnreferencedTimelineWal(ctx, full); err != nil {
			return 0, err
		}
	}

	deleted := 0

	for _, historyFile := range historyFiles {
		if err := s.deleteHistoryFile(ctx, historyFile); err != nil {
			return deleted, err
		}

		deleted++
	}

	return deleted, nil
}

func (s *Service) getOrphanedHistory(ctx context.Context, full *catalog.Backup) ([]*catalog.WalHistoryFile, error) {
	chainCatalog, err := s.loadChainCatalog(ctx, full.SourceClusterID)
	if err != nil {
		return nil, err
	}

	ownership := newWalOwnership(chainCatalog, full.ID)
	if ownership.hasTimelineOnAnyLine(full.TimelineID) {
		return nil, nil
	}

	return s.walHistoryRepository.FindAllBySourceClusterTimeline(ctx, full.SourceClusterID, full.TimelineID)
}

func (s *Service) deleteUnreferencedTimelineWal(ctx context.Context, full *catalog.Backup) error {
	span := catalog.TimelineSpan{TimelineID: full.TimelineID, Span: catalog.LSNRange{End: catalog.LSNMax}}
	_, _, _, err := s.deleteWalInSpanBudgeted(ctx, full.SourceClusterID, span, unboundedWalBudgetMB, false)
	return err
}

func (s *Service) deleteWalSegment(ctx context.Context, segment *catalog.WalSegment) error {
	deletedCopies, err := s.copies.WalSegments.DeleteBySegmentID(ctx, segment.ID)
	if err != nil {
		return err
	}

	err = s.forgetDeletedCopies(
		ctx,
		catalog.GetStoredFilesOfCopies(deletedCopies),
		catalog.GetCopyingIDs(deletedCopies),
	)
	if err != nil {
		return err
	}

	return s.walSegmentRepository.DeleteByID(ctx, segment.ID)
}

func (s *Service) deleteHistoryFile(ctx context.Context, historyFile *catalog.WalHistoryFile) error {
	deletedCopies, err := s.copies.WalHistoryFiles.DeleteByHistoryFileID(ctx, historyFile.ID)
	if err != nil {
		return err
	}

	err = s.forgetDeletedCopies(
		ctx,
		catalog.GetStoredFilesOfCopies(deletedCopies),
		catalog.GetCopyingIDs(deletedCopies),
	)
	if err != nil {
		return err
	}

	return s.walHistoryRepository.DeleteByID(ctx, historyFile.ID)
}

func (s *Service) deleteBackupArtifactAndRow(ctx context.Context, backup *catalog.Backup) error {
	deletedCopies, err := s.copies.Backups.DeleteByBackupID(ctx, backup.ID)
	if err != nil {
		return err
	}

	err = s.forgetDeletedCopies(
		ctx,
		catalog.GetStoredFilesOfCopies(deletedCopies),
		catalog.GetCopyingIDs(deletedCopies),
	)
	if err != nil {
		return err
	}

	return s.backupRepository.DeleteByID(ctx, backup.ID)
}

// An outage during inspection preserves the catalog. An outage after inspection
// leaves these requests pending until the worker can reach storage again.
func (s *Service) requestFileDeletions(ctx context.Context, references []storages.StoredFileReference) error {
	if len(references) == 0 {
		return nil
	}

	if captured, isCapturing := ctx.Value(removedFilesKey{}).(*removedFiles); isCapturing {
		captured.references = append(captured.references, references...)
		return nil
	}
	return s.storages.RequestFileDeletions(ctx, references)
}

// reverseTopoOrderIncrementals orders incrementals leaves-first: an INCR is
// emitted before any INCR it names as parent, so deleting in this order respects
// the RESTRICT FK on parent_backup_id. Linear chains collapse to
// newest-first; the explicit walk also covers the rare branched case where two
// INCRs share one parent.
func reverseTopoOrderIncrementals(
	incrementals []*catalog.Backup,
) []*catalog.Backup {
	present := make(map[uuid.UUID]bool, len(incrementals))
	childCount := make(map[uuid.UUID]int, len(incrementals))

	for _, incremental := range incrementals {
		present[incremental.ID] = true
	}

	for _, incremental := range incrementals {
		if incremental.ParentBackupID != nil && present[*incremental.ParentBackupID] {
			childCount[*incremental.ParentBackupID]++
		}
	}

	ordered := make([]*catalog.Backup, 0, len(incrementals))
	remaining := incrementals

	for len(remaining) > 0 {
		var stillBlocked []*catalog.Backup
		progressed := false

		for _, incremental := range remaining {
			if childCount[incremental.ID] > 0 {
				stillBlocked = append(stillBlocked, incremental)

				continue
			}

			ordered = append(ordered, incremental)
			progressed = true

			if incremental.ParentBackupID != nil && present[*incremental.ParentBackupID] {
				childCount[*incremental.ParentBackupID]--
			}
		}

		if !progressed {
			// RESTRICT FKs make a cycle impossible; never loop forever anyway.
			ordered = append(ordered, stillBlocked...)

			break
		}

		remaining = stillBlocked
	}

	return ordered
}
