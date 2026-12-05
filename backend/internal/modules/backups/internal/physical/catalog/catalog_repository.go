package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/database"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

// Receive times can differ from LSN order under concurrent uploads. Display boundaries use time order,
// but each WAL range must remain contiguous in LSN order. Gap markers use the complete catalog so
// filters cannot invent gaps. A WAL range and its gap marker stay inside one source cluster, because
// WAL positions do not continue across clusters. Only the rows of the page fold their copies, and a WAL
// range folds the copies of its segments in each storage of the list.
func backupListPageQuery(filterClause, pageClause string) string {
	return `
		WITH committed_wal AS (
			SELECT id, source_cluster_id, timeline_id, start_lsn, end_lsn, wal_filename,
			       compressed_size_mb, received_at,
			       COALESCE(
			           LAG(end_lsn) OVER (
			               PARTITION BY source_cluster_id, timeline_id ORDER BY start_lsn
			           ) <> start_lsn,
			           FALSE
			       ) AS is_gap_start
			FROM backups_physical_wal_segments
			WHERE database_id = @databaseID AND committed_at IS NOT NULL
		),
		merged AS (
			SELECT id, kind AS type, status, source_cluster_id, timeline_id, start_lsn, stop_lsn,
                   root_full_backup_id,
                   NULLIF(parent_backup_id, root_full_backup_id) AS parent_incremental_backup_id,
                   NULL::text AS wal_filename,
                   COALESCE(backup_size_mb, 0) AS size_mb,
                   fail_message, created_at, completed_at,
                   FALSE AS is_gap_start
            FROM backups_physical
            WHERE database_id = @databaseID
            UNION ALL
			SELECT id, 'WAL', 'COMPLETED', source_cluster_id, timeline_id, start_lsn, end_lsn,
			       NULL::uuid, NULL::uuid, wal_filename,
			       compressed_size_mb,
			       NULL::text, received_at, NULL::timestamptz,
			       is_gap_start
			FROM committed_wal
		),
		filtered AS (
			SELECT * FROM merged` + filterClause + `
		),
		ordered AS (
			SELECT *,
			       LAG(type) OVER time_order AS previous_type,
			       LAG(timeline_id) OVER time_order AS previous_timeline_id,
			       LAG(source_cluster_id) OVER time_order AS previous_source_cluster_id
			FROM filtered
			WINDOW time_order AS (ORDER BY created_at, id)
		),
		grouped AS (
			SELECT *,
			       SUM(
			           CASE
			               WHEN type <> 'WAL'
			                    OR previous_type IS DISTINCT FROM 'WAL'
			                    OR previous_timeline_id <> timeline_id
			                    OR previous_source_cluster_id <> source_cluster_id
			               THEN 1 ELSE 0
			           END
			       ) OVER (ORDER BY created_at, id ROWS UNBOUNDED PRECEDING) AS group_id
			FROM ordered
		),
		wal_ordered AS (
			SELECT *, LAG(stop_lsn) OVER (PARTITION BY group_id ORDER BY start_lsn) AS previous_stop_lsn
			FROM grouped
			WHERE type = 'WAL'
		),
		wal_ranges AS (
			SELECT *, SUM(CASE WHEN previous_stop_lsn IS DISTINCT FROM start_lsn THEN 1 ELSE 0 END)
			       OVER (PARTITION BY group_id ORDER BY start_lsn ROWS UNBOUNDED PRECEDING) AS wal_range_id
			FROM wal_ordered
		),
		items AS (
			SELECT id, type, status, timeline_id,
			       COALESCE(start_lsn::text, '') AS start_lsn,
			       COALESCE(stop_lsn::text, '') AS stop_lsn,
			       root_full_backup_id, parent_incremental_backup_id,
			       NULL::text AS from_wal_filename,
			       NULL::text AS to_wal_filename,
			       NULL::int AS wal_segments_count,
			       NULL::uuid AS last_wal_segment_id,
			       FALSE AS has_gap_before,
			       size_mb, fail_message, created_at, completed_at,
			       created_at AS sort_time,
			       NULL::bigint AS group_id, NULL::bigint AS wal_range_id
			FROM grouped
			WHERE type <> 'WAL'
			UNION ALL
			SELECT (ARRAY_AGG(id ORDER BY start_lsn))[1], 'WAL', 'COMPLETED', MIN(timeline_id),
			       MIN(start_lsn)::text, MAX(stop_lsn)::text,
			       NULL::uuid, NULL::uuid,
			       (ARRAY_AGG(wal_filename ORDER BY start_lsn))[1],
			       (ARRAY_AGG(wal_filename ORDER BY start_lsn DESC))[1],
			       COUNT(*)::int,
			       (ARRAY_AGG(id ORDER BY start_lsn DESC))[1],
			       (ARRAY_AGG(is_gap_start ORDER BY start_lsn))[1],
			       SUM(size_mb), NULL::text, MIN(created_at), MAX(created_at),
			       MAX(created_at),
			       group_id, wal_range_id
			FROM wal_ranges
			GROUP BY group_id, wal_range_id
		),
		page AS (
			SELECT * FROM items` + pageClause + `
			ORDER BY sort_time DESC, id DESC
			LIMIT @limit
		),
		backup_copies AS (
			SELECT page.id AS row_id, copies.storage_id, listed.position, copies.created_at, copies.id AS copy_id,
			       ` + reportedCopyStatus + ` AS status
			FROM page
			JOIN backups_physical_copies AS copies ON copies.backup_id = page.id
			LEFT JOIN backups_config_storages AS listed
			       ON listed.database_id = @databaseID AND listed.storage_id = copies.storage_id
			WHERE page.type <> 'WAL' AND page.status = 'COMPLETED'
		),
		range_copies AS (
			SELECT page.id AS row_id, copies.storage_id, listed.position,
			       CASE
			           WHEN BOOL_OR(copies.status <> 'STORED' AND copies.last_failed_at IS NOT NULL) THEN 'FAILING'
			           WHEN BOOL_OR(copies.status <> 'STORED') THEN 'PENDING'
			           ELSE 'STORED'
			       END AS status
			FROM page
			JOIN wal_ranges ON wal_ranges.group_id = page.group_id AND wal_ranges.wal_range_id = page.wal_range_id
			JOIN backups_physical_wal_segment_copies AS copies ON copies.wal_segment_id = wal_ranges.id
			JOIN backups_config_storages AS listed
			     ON listed.database_id = @databaseID AND listed.storage_id = copies.storage_id
			WHERE page.type = 'WAL'
			GROUP BY page.id, copies.storage_id, listed.position
		),
		row_copies AS (
			SELECT row_id, JSON_AGG(
			           JSON_BUILD_OBJECT('storage_id', storage_id, 'status', status)
			           ORDER BY position NULLS LAST, created_at, copy_id
			       ) AS copies
			FROM backup_copies
			GROUP BY row_id
			UNION ALL
			SELECT row_id, JSON_AGG(JSON_BUILD_OBJECT('storage_id', storage_id, 'status', status) ORDER BY position)
			FROM range_copies
			GROUP BY row_id
		)
		SELECT page.id, type, page.status, timeline_id, start_lsn, stop_lsn,
		       root_full_backup_id, parent_incremental_backup_id,
		       from_wal_filename, to_wal_filename, wal_segments_count, last_wal_segment_id, has_gap_before,
		       size_mb, fail_message, page.created_at, completed_at, sort_time,
		       COALESCE(row_copies.copies, '[]'::json)::text AS copies
		FROM page
		LEFT JOIN row_copies ON row_copies.row_id = page.id
		ORDER BY sort_time DESC, page.id DESC`
}

// A copy that is not stored is FAILING once an attempt failed and PENDING before, a running attempt
// included.
const reportedCopyStatus = `CASE
	WHEN copies.status = 'STORED' THEN 'STORED'
	WHEN copies.last_failed_at IS NOT NULL THEN 'FAILING'
	ELSE 'PENDING'
END`

// ListBackups returns up to limit list items for the database newest-first,
// optionally narrowed by filter and starting after the given position. It
// groups and pages in SQL so a database with many WAL segments never loads its
// whole catalog into the process. ID breaks sort-time ties for a stable page
// boundary.
type BackupListQuery struct {
	DatabaseID uuid.UUID
	Filter     BackupListFilter
	After      *BackupListPosition
	Limit      int
}

func (r *Repository) ListBackups(ctx context.Context, querySpec BackupListQuery) ([]BackupListRow, error) {
	args := map[string]any{"databaseID": querySpec.DatabaseID, "limit": querySpec.Limit}
	filterClause := querySpec.Filter.buildClause(args)

	pageClause := ""
	if querySpec.After != nil {
		pageClause = `
			WHERE (sort_time, id) < (@afterSortTime, @afterID)`
		args["afterSortTime"] = querySpec.After.SortTime
		args["afterID"] = querySpec.After.ID
	}

	var rows []BackupListRow

	err := database.Conn(ctx, r.db).Raw(backupListPageQuery(filterClause, pageClause), args).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list the physical backups: %w", err)
	}

	for index := range rows {
		if err := json.Unmarshal([]byte(rows[index].CopiesJSON), &rows[index].Copies); err != nil {
			return nil, fmt.Errorf("decode the copies of a physical backup list row: %w", err)
		}
	}

	return rows, nil
}

// GetDatabasesWithUnresolvedMismatch answers for the given databases. A mismatch stays unresolved until a
// full backup completes after it.
func (r *Repository) GetDatabasesWithUnresolvedMismatch(
	ctx context.Context,
	databaseIDs []uuid.UUID,
) (map[uuid.UUID]bool, error) {
	unresolvedDatabases := make(map[uuid.UUID]bool)
	if len(databaseIDs) == 0 {
		return unresolvedDatabases, nil
	}

	var rows []struct{ DatabaseID uuid.UUID }

	err := database.Conn(ctx, r.db).Raw(`
		SELECT database_id
		FROM backups_physical
		WHERE database_id = ANY(?::uuid[])
		GROUP BY database_id
		HAVING COUNT(*) FILTER (WHERE error_reason = @mismatch) > 0
			AND (
				COUNT(*) FILTER (WHERE status = @completed AND kind = 'FULL') = 0
				OR MAX(completed_at) FILTER (WHERE status = @completed AND kind = 'FULL')
					<= MAX(COALESCE(completed_at, created_at)) FILTER (WHERE error_reason = @mismatch)
			)`,
		pq.Array(databaseIDs),
		sql.Named("mismatch", BackupErrorSystemIdentifierMismatch),
		sql.Named("completed", BackupStatusCompleted),
	).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		unresolvedDatabases[row.DatabaseID] = true
	}

	return unresolvedDatabases, nil
}
