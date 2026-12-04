package chains

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

// FindLastExtendableChainByDatabase answers the chain the next incremental backup extends: the newest
// chain of the current source cluster, unless one of its incrementals broke it. Right after a new
// source cluster is adopted it has no FULL, so the database has no extendable chain.
func (s *Service) FindLastExtendableChainByDatabase(ctx context.Context, databaseID uuid.UUID) (*ChainView, error) {
	currentSourceCluster, isFound, err := s.sourceClusters.FindCurrent(ctx, databaseID)
	if err != nil || !isFound {
		return nil, err
	}

	chainCatalog, err := s.loadChainCatalog(ctx, currentSourceCluster.ID)
	if err != nil {
		return nil, err
	}

	if len(chainCatalog.Fulls) == 0 {
		return nil, nil
	}

	newestView, err := s.buildChainView(ctx, chainCatalog, chainCatalog.Fulls[0])
	if err != nil {
		return nil, err
	}

	if !isExtendable(newestView) {
		return nil, nil
	}

	return newestView, nil
}

// HasContinuableChain answers whether the next incremental backup may extend a chain of the history
// generation.
func (s *Service) HasContinuableChain(
	ctx context.Context,
	databaseID uuid.UUID,
	historyGeneration int64,
) (bool, error) {
	chain, err := s.FindLastExtendableChainByDatabase(ctx, databaseID)
	if err != nil {
		return false, err
	}

	return chain != nil && chain.IsContinuableIn(historyGeneration), nil
}

// FindNonExtendableChainsByDatabase lists the chains of every source cluster of the database except
// the extendable one, newest source cluster first and newest chain first within each.
func (s *Service) FindNonExtendableChainsByDatabase(ctx context.Context, databaseID uuid.UUID) ([]*ChainView, error) {
	sourceClusters, err := s.sourceClusters.ListByDatabase(ctx, databaseID)
	if err != nil {
		return nil, err
	}

	views := make([]*ChainView, 0)

	for _, sourceCluster := range slices.Backward(sourceClusters) {
		sourceClusterViews, err := s.listSourceClusterChains(ctx, sourceCluster.ID)
		if err != nil {
			return nil, err
		}

		if sourceCluster.ClosedAt == nil && len(sourceClusterViews) > 0 && isExtendable(sourceClusterViews[0]) {
			sourceClusterViews = sourceClusterViews[1:]
		}

		views = append(views, sourceClusterViews...)
	}

	return views, nil
}

// listSourceClusterChains returns every chain of the source cluster, newest first.
func (s *Service) listSourceClusterChains(ctx context.Context, sourceClusterID uuid.UUID) ([]*ChainView, error) {
	chainCatalog, err := s.loadChainCatalog(ctx, sourceClusterID)
	if err != nil {
		return nil, err
	}

	views := make([]*ChainView, 0, len(chainCatalog.Fulls))

	for _, full := range chainCatalog.Fulls {
		view, err := s.buildChainView(ctx, chainCatalog, full)
		if err != nil {
			return nil, err
		}

		views = append(views, view)
	}

	return views, nil
}

func (s *Service) GetChainEndTimestamp(ctx context.Context, view *ChainView) (time.Time, error) {
	latest := time.Time{}
	if view.RootFull.CompletedAt != nil {
		latest = *view.RootFull.CompletedAt
	}

	for _, incrementalBackup := range view.Incrementals {
		if incrementalBackup.CompletedAt != nil && incrementalBackup.CompletedAt.After(latest) {
			latest = *incrementalBackup.CompletedAt
		}
	}

	latestWalReceivedAt, _, err := s.walSegmentRepository.GetLatestReceivedAtOnTimelineLine(
		ctx,
		view.RootFull.SourceClusterID,
		view.GetOwnedSpans(),
	)
	if err != nil {
		return time.Time{}, err
	}

	if latestWalReceivedAt != nil && latestWalReceivedAt.After(latest) {
		latest = *latestWalReceivedAt
	}

	return latest, nil
}

// FindWalOrphansByDatabase lists the WAL no chain of its own source cluster references.
func (s *Service) FindWalOrphansByDatabase(ctx context.Context, databaseID uuid.UUID) ([]WalOrphanRef, error) {
	sourceClusters, err := s.sourceClusters.ListByDatabase(ctx, databaseID)
	if err != nil {
		return nil, err
	}

	refs := make([]WalOrphanRef, 0)

	for _, sourceCluster := range sourceClusters {
		sourceClusterRefs, err := s.findSourceClusterWalOrphans(ctx, sourceCluster.ID)
		if err != nil {
			return nil, err
		}

		refs = append(refs, sourceClusterRefs...)
	}

	return refs, nil
}

func (s *Service) findSourceClusterWalOrphans(ctx context.Context, sourceClusterID uuid.UUID) ([]WalOrphanRef, error) {
	candidates, err := s.walSegmentRepository.FindOrphanCandidates(ctx, sourceClusterID)
	if err != nil {
		return nil, err
	}

	if len(candidates) == 0 {
		return nil, nil
	}

	chainCatalog, err := s.loadChainCatalog(ctx, sourceClusterID)
	if err != nil {
		return nil, err
	}

	ownership := newWalOwnership(chainCatalog, uuid.Nil)
	refs := make([]WalOrphanRef, 0, len(candidates))
	for _, candidate := range candidates {
		if ownership.isUnreferenced(
			candidate.TimelineID,
			catalog.LSNRange{Start: candidate.StartLSN, End: candidate.EndLSN},
		) {
			refs = append(refs, WalOrphanRef{WalSegment: candidate})
		}
	}

	return refs, nil
}

// chainCatalog holds what every chain view of a source cluster is built from, read once per lookup:
// the completed FULLs newest first and the timeline history rows that give their lines. A line never
// leaves its source cluster.
type chainCatalog struct {
	SourceClusterID uuid.UUID
	Fulls           []*catalog.Backup
	Histories       []*catalog.WalHistoryFile
}

func (s *Service) loadChainCatalog(ctx context.Context, sourceClusterID uuid.UUID) (chainCatalog, error) {
	fulls, err := s.backupRepository.FindCompletedFullNewestFirstBySourceCluster(ctx, sourceClusterID)
	if err != nil {
		return chainCatalog{}, err
	}

	histories, err := s.walHistoryRepository.FindAllBySourceCluster(ctx, sourceClusterID)
	if err != nil {
		return chainCatalog{}, err
	}

	return chainCatalog{SourceClusterID: sourceClusterID, Fulls: fulls, Histories: histories}, nil
}

// getChainSpan bounds a chain by the next completed FULL on its line, which may lie on a later
// timeline of the line. LSNs grow along a line, so the nearest such FULL is the one with the
// lowest start above the chain's own.
func getChainSpan(chainCatalog chainCatalog, full *catalog.Backup, line TimelineLine) (catalog.LSNRange, error) {
	if full.StartLSN == nil {
		return catalog.LSNRange{}, errors.New("chain_view: cannot compute span — root FULL has no start_lsn")
	}

	span := catalog.LSNRange{Start: *full.StartLSN, End: catalog.LSNMax}
	for _, successor := range chainCatalog.Fulls {
		if successor.ID == full.ID || successor.StartLSN == nil || *successor.StartLSN <= span.Start {
			continue
		}

		if line.getRangeIndexContaining(successor.TimelineID, *successor.StartLSN) >= 0 {
			span.End = min(span.End, *successor.StartLSN)
		}
	}

	return span, nil
}

// Any newer COMPLETED FULL closes a chain, so only the newest one can still be
// extended, and only until one of its INCRs breaks the chain. WAL gaps never
// change this: a lossy chain stays extendable.
func isExtendable(newestView *ChainView) bool {
	return !slices.ContainsFunc(
		newestView.Incrementals,
		func(incrementalBackup *catalog.Backup) bool {
			return incrementalBackup.Status == catalog.BackupStatusChainBroken
		},
	)
}

func (s *Service) buildChainView(ctx context.Context, chainCatalog chainCatalog, full *catalog.Backup,
) (*ChainView, error) {
	line := BuildTimelineLine(chainCatalog.Histories, full)

	span, err := getChainSpan(chainCatalog, full, line)
	if err != nil {
		return nil, err
	}

	incrementalBackups, err := s.backupRepository.FindAllByRootFull(ctx, full.ID)
	if err != nil {
		return nil, err
	}

	return &ChainView{
		RootFull:     full,
		Incrementals: incrementalBackups,
		Span:         span,
		Line:         line,
	}, nil
}
