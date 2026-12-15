package catalog

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"databasus-backend/internal/engines/postgresql/physical/walmath"
	"databasus-backend/internal/lib/database"
)

type WalSegmentRepository struct{ db *gorm.DB }

func NewWalSegmentRepository(db *gorm.DB) *WalSegmentRepository { return &WalSegmentRepository{db: db} }

func (r *WalSegmentRepository) Insert(ctx context.Context, segment *WalSegment, now time.Time) error {
	if segment.DatabaseID == uuid.Nil || segment.SourceClusterID == uuid.Nil {
		return errors.New("database and source cluster IDs are required")
	}

	if segment.ID == uuid.Nil {
		segment.ID = uuid.New()
	}

	if segment.ReceivedAt.IsZero() {
		segment.ReceivedAt = now
	}
	if segment.ClaimedAt.IsZero() {
		segment.ClaimedAt = now
	}

	return database.Conn(ctx, r.db).Create(segment).Error
}

func (r *WalSegmentRepository) FindByID(ctx context.Context, id uuid.UUID) (*WalSegment, bool, error) {
	var segment WalSegment

	if err := database.Conn(ctx, r.db).Where("id = ?", id).First(&segment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}

		return nil, false, err
	}

	return &segment, true, nil
}

// FindByTimelineLine returns the segments overlapping each span, span by span in the given order
// and by start_lsn within a span. Overlap (end_lsn > start) - not start_lsn >= start - is
// deliberate: a FULL's start_lsn is usually mid-segment, so the segment that physically holds the
// bytes from the chain's start onward has a file-boundary start_lsn below it. Excluding it would
// drop the very segment that bridges the FULL's stop_lsn into the next segment, manufacturing a
// false WAL gap at the start of every restore replay window. On a timeline the line enters at a
// fork point, the same rule selects the segment holding the fork point's LSN. A committed segment
// is returned only with a stored copy in the scope. An uploading one is kept, so its live claim never
// reads as a gap.
func (r *WalSegmentRepository) FindByTimelineLine(ctx context.Context, sourceClusterID uuid.UUID,
	spans []TimelineSpan,
	scope CopyScope,
) ([]*WalSegment, error) {
	var segments []*WalSegment

	for _, span := range spans {
		var spanSegments []*WalSegment

		storedCondition, storedArgs := scope.getStoredCondition("backups_physical_wal_segments",
			"backups_physical_wal_segment_copies", "wal_segment_id")
		storedSegments := database.Conn(ctx, r.db).
			Where("(backups_physical_wal_segments.committed_at IS NULL OR "+storedCondition+")", storedArgs...)
		if err := whereInChainSpan(storedSegments, sourceClusterID, span).
			Order("start_lsn ASC").
			Find(&spanSegments).Error; err != nil {
			return nil, err
		}

		segments = append(segments, spanSegments...)
	}

	return segments, nil
}

// GetLatestReceivedAtOnTimelineLine returns nil when no segment overlaps any span.
func (r *WalSegmentRepository) GetLatestReceivedAtOnTimelineLine(ctx context.Context, sourceClusterID uuid.UUID,
	spans []TimelineSpan,
) (*time.Time, bool, error) {
	var latestReceivedAt *time.Time

	for _, span := range spans {
		var spanReceivedAt sql.NullTime

		if err := whereInChainSpan(database.Conn(ctx, r.db), sourceClusterID, span).
			Model(&WalSegment{}).
			Select("MAX(received_at)").
			Row().
			Scan(&spanReceivedAt); err != nil {
			return nil, false, err
		}

		if spanReceivedAt.Valid && (latestReceivedAt == nil || spanReceivedAt.Time.After(*latestReceivedAt)) {
			latestReceivedAt = &spanReceivedAt.Time
		}
	}

	return latestReceivedAt, latestReceivedAt != nil, nil
}

// whereInChainSpan selects the segments overlapping [startLSN, endLSN). The
// end_lsn filter alone leaves the start_lsn index bounded only from above, so
// every lookup would read the timeline's WAL from its first segment. Segments of
// one timeline never overlap, so any segment ending after startLSN starts at or
// after the segment holding startLSN, and that segment's start_lsn is a lower
// index bound that keeps the boundary segment in.
func whereInChainSpan(db *gorm.DB, sourceClusterID uuid.UUID, span TimelineSpan) *gorm.DB {
	timelineID, startLSN, endLSN := span.TimelineID, span.Span.Start, span.Span.End

	return db.Where(`
		source_cluster_id = ? AND timeline_id = ?
		AND start_lsn >= COALESCE(
			(SELECT boundary.start_lsn
			 FROM backups_physical_wal_segments boundary
			 WHERE boundary.source_cluster_id = ? AND boundary.timeline_id = ? AND boundary.start_lsn <= ?::pg_lsn
			 ORDER BY boundary.start_lsn DESC
			 LIMIT 1),
			'0/0'::pg_lsn)
		AND start_lsn < ?::pg_lsn
		AND end_lsn > ?::pg_lsn`,
		sourceClusterID, timelineID,
		sourceClusterID, timelineID, startLSN.String(),
		endLSN.String(),
		startLSN.String(),
	)
}

// FindOrphanCandidates returns the committed segments the orphan sweep checks against the timeline
// lines of the completed FULLs: those no completed FULL on their own timeline anchors, and those that start
// at or after a recorded fork point of their timeline, which the former primary may have written
// after the promotion. Every other segment is anchored by a FULL whose line holds it.
//
// The anchor comparison uses the segment's end_lsn because a FULL's start_lsn is a real recovery
// position a short way inside the segment that holds it, while a segment's own bounds are derived
// from its filename and are file-aligned. Comparing against start_lsn would classify that boundary
// segment as an orphan and delete the WAL the FULL itself starts and stops in.
func (r *WalSegmentRepository) FindOrphanCandidates(ctx context.Context, sourceClusterID uuid.UUID,
) ([]*WalSegment, error) {
	var candidates []*WalSegment

	if err := database.Conn(ctx, r.db).
		Raw(`
			SELECT *
			FROM backups_physical_wal_segments w
			WHERE w.source_cluster_id = ?
			  AND w.committed_at IS NOT NULL
			  AND (
			    NOT EXISTS (
			      SELECT 1
			      FROM backups_physical f
			      WHERE f.kind = 'FULL' AND f.source_cluster_id = w.source_cluster_id
			        AND f.timeline_id = w.timeline_id
			        AND f.start_lsn IS NOT NULL
			        AND f.start_lsn < w.end_lsn
			        AND f.status = ?
			    )
			    OR EXISTS (
			      SELECT 1
			      FROM backups_physical_wal_history_files h
			      WHERE h.source_cluster_id = w.source_cluster_id
			        AND h.parent_timeline_id = w.timeline_id
			        AND h.fork_lsn <= w.start_lsn
			        AND NOT h.is_conflicting
			    )
			  )
			ORDER BY w.start_lsn ASC
		`, sourceClusterID, BackupStatusCompleted).
		Scan(&candidates).Error; err != nil {
		return nil, err
	}

	return candidates, nil
}

func (r *WalSegmentRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	return database.Conn(ctx, r.db).Delete(&WalSegment{}, "id = ?", id).Error
}

// A claim without committed_at may still have written its object: the object is written before the
// commit records it. The bytes such a claim may have left are owned by their own pending deletion, so
// this only removes the aged-out claim row.
func (r *WalSegmentRepository) DeleteAbandonedClaims(ctx context.Context, databaseID uuid.UUID,
	olderThan time.Time,
) (int64, error) {
	result := database.Conn(ctx, r.db).
		Where("database_id = ? AND committed_at IS NULL AND claimed_at < ?", databaseID, olderThan).
		Delete(&WalSegment{})

	return result.RowsAffected, result.Error
}

// ClaimInsert inserts an upload-claim row (committed_at still NULL) for a freshly
// rotated WAL segment, deduplicated on (source_cluster_id, timeline_id, start_lsn) via
// ON CONFLICT DO NOTHING. inserted=true means this caller won the claim and must
// proceed to upload; inserted=false means another uploader already holds (or
// completed) the slot — the caller probes FindByChainKey to decide what to do.
func (r *WalSegmentRepository) ClaimInsert(
	ctx context.Context,
	segment *WalSegment,
	now time.Time,
) (inserted bool, err error) {
	if segment.DatabaseID == uuid.Nil || segment.SourceClusterID == uuid.Nil {
		return false, errors.New("database and source cluster IDs are required")
	}

	if segment.ID == uuid.Nil {
		segment.ID = uuid.New()
	}

	if segment.ReceivedAt.IsZero() {
		segment.ReceivedAt = now
	}
	if segment.ClaimedAt.IsZero() {
		segment.ClaimedAt = now
	}

	result := database.Conn(ctx, r.db).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "source_cluster_id"}, {Name: "timeline_id"}, {Name: "start_lsn"}},
			DoNothing: true,
		}).
		Create(segment)
	if result.Error != nil {
		return false, result.Error
	}

	return result.RowsAffected == 1, nil
}

// FindByChainKey returns the row for a specific (source_cluster_id, timeline_id,
// start_lsn) — the uploader's conflict probe after ClaimInsert lost the race,
// to distinguish a durably-completed segment (committed_at NOT NULL) from an
// active WAL upload (committed_at NULL). Returns nil when absent.
func (r *WalSegmentRepository) FindByChainKey(ctx context.Context, sourceClusterID uuid.UUID,
	timelineID int,
	startLSN walmath.LSN,
) (*WalSegment, bool, error) {
	var segment WalSegment

	err := database.Conn(ctx, r.db).
		Where("source_cluster_id = ? AND timeline_id = ? AND start_lsn = ?::pg_lsn",
			sourceClusterID, timelineID, startLSN.String()).
		First(&segment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}

		return nil, false, err
	}

	return &segment, true, nil
}

type WalSegmentUpload struct {
	SegmentID        uuid.UUID
	CommittedAt      time.Time
	CompressedSizeMb float64
	EncryptionSalt   *string
	EncryptionIV     *string
}

// The committed_at IS NULL guard makes this a no-op when a DeleteFull cascade removed
// the claim mid-upload. An updated=false result therefore means nothing published
// the object, and the caller hands it back through the file store.
func (r *WalSegmentRepository) MarkCommitted(ctx context.Context,
	upload WalSegmentUpload,
) (updated bool, err error) {
	result := database.Conn(ctx, r.db).
		Model(&WalSegment{}).
		Where("id = ? AND committed_at IS NULL", upload.SegmentID).
		Updates(map[string]any{
			"committed_at":       upload.CommittedAt,
			"compressed_size_mb": upload.CompressedSizeMb,
			"encryption_salt":    upload.EncryptionSalt,
			"encryption_iv":      upload.EncryptionIV,
		})
	if result.Error != nil {
		return false, result.Error
	}

	return result.RowsAffected == 1, nil
}

// DeleteClaim removes an upload-claim row, guarded by committed_at IS NULL so it can
// never delete a durably-committed segment. Idempotent. Used on SaveFile failure
// to release the claim so the next uploader tick can re-claim the same segment.
func (r *WalSegmentRepository) DeleteClaim(ctx context.Context, id uuid.UUID) error {
	return database.Conn(ctx, r.db).
		Where("id = ? AND committed_at IS NULL", id).
		Delete(&WalSegment{}).Error
}

// FindLatestCommittedBefore returns the highest end_lsn among committed
// (committed_at NOT NULL) segments on (source_cluster_id, timeline_id) whose start_lsn is
// strictly before startLSN — the predecessor the post-upload gap probe compares
// against. Returns nil when there is no committed predecessor (the just-uploaded
// segment is the first on its timeline). Active WAL uploads are excluded because
// their end_lsn is predicted, not durable.
func (r *WalSegmentRepository) FindLatestCommittedBefore(ctx context.Context, sourceClusterID uuid.UUID,
	timelineID int,
	startLSN walmath.LSN,
) (*walmath.LSN, bool, error) {
	var segment WalSegment

	err := database.Conn(ctx, r.db).
		Where("source_cluster_id = ? AND timeline_id = ? AND start_lsn < ?::pg_lsn AND committed_at IS NOT NULL",
			sourceClusterID, timelineID, startLSN.String()).
		Order("start_lsn DESC").
		First(&segment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}

		return nil, false, err
	}

	endLSN := segment.EndLSN

	return &endLSN, true, nil
}

// The newest segment that is durable in storage — the database's actual recovery
// point. Active WAL uploads are excluded: a claim row means an upload was started,
// not that the WAL can be restored from.
func (r *WalSegmentRepository) FindLatestCommittedSegment(ctx context.Context, databaseID uuid.UUID,
) (*WalSegment, bool, error) {
	var segment WalSegment

	err := database.Conn(ctx, r.db).
		Where("database_id = ? AND committed_at IS NOT NULL", databaseID).
		Order("timeline_id DESC, start_lsn DESC").
		First(&segment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}

		return nil, false, err
	}

	return &segment, true, nil
}

type ContainedWalQuery struct {
	SourceClusterID uuid.UUID
	TimelineID      int
	Span            LSNRange
	Limit           int
	ShouldLock      bool
}

func containedWal(db *gorm.DB, clusterID uuid.UUID, span TimelineSpan) *gorm.DB {
	return db.Model(&WalSegment{}).
		Where("source_cluster_id = ? AND timeline_id = ? AND start_lsn >= ?::pg_lsn AND end_lsn <= ?::pg_lsn", clusterID, span.TimelineID, span.Span.Start.String(), span.Span.End.String())
}

func (r *WalSegmentRepository) FindContained(ctx context.Context, query ContainedWalQuery) ([]*WalSegment, error) {
	var segments []*WalSegment
	statement := containedWal(
		database.Conn(ctx, r.db),
		query.SourceClusterID,
		TimelineSpan{TimelineID: query.TimelineID, Span: query.Span},
	).
		Order("start_lsn ASC").
		Limit(query.Limit)
	if query.ShouldLock {
		statement = statement.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := statement.Find(&segments).Error
	return segments, err
}
