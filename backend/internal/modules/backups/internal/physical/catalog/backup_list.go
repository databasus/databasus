package catalog

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// BackupListRow is one row of the merged, paginated backup list: a FULL,
// an incremental, or a WAL range that collapses consecutive committed segments.
// Type-only columns are NULL for the other types (scanned into the pointer
// fields); LSNs arrive as text. A WAL range takes the ID of its lowest-LSN
// segment, so its identity survives growth at the newest end. SortTime is the
// row's position in the newest-first list: created_at for a backup, the newest
// receive time for a WAL range. Copies come in the order of the config's current list, then the
// others.
type BackupListRow struct {
	ID                        uuid.UUID    `gorm:"column:id"`
	Type                      string       `gorm:"column:type"`
	Status                    string       `gorm:"column:status"`
	TimelineID                int          `gorm:"column:timeline_id"`
	StartLSN                  string       `gorm:"column:start_lsn"`
	StopLSN                   string       `gorm:"column:stop_lsn"`
	RootFullBackupID          *uuid.UUID   `gorm:"column:root_full_backup_id"`
	ParentIncrementalBackupID *uuid.UUID   `gorm:"column:parent_incremental_backup_id"`
	FromWalFilename           *string      `gorm:"column:from_wal_filename"`
	ToWalFilename             *string      `gorm:"column:to_wal_filename"`
	WalSegmentsCount          *int         `gorm:"column:wal_segments_count"`
	LastWalSegmentID          *uuid.UUID   `gorm:"column:last_wal_segment_id"`
	HasGapBefore              bool         `gorm:"column:has_gap_before"`
	SizeMb                    float64      `gorm:"column:size_mb"`
	FailMessage               *string      `gorm:"column:fail_message"`
	CreatedAt                 time.Time    `gorm:"column:created_at"`
	CompletedAt               *time.Time   `gorm:"column:completed_at"`
	SortTime                  time.Time    `gorm:"column:sort_time"`
	CopiesJSON                string       `gorm:"column:copies"`
	Copies                    []ListedCopy `gorm:"-"`
}

// ListedCopy is the copy of a completed backup in one storage, or a WAL range folded over the copies of
// its segments in one storage of the list.
type ListedCopy struct {
	StorageID uuid.UUID          `json:"storage_id"`
	Status    ReportedCopyStatus `json:"status"`
}

// BackupListPosition is the keyset position ListBackups pages after: the sort
// time and ID of the last row the caller already holds.
type BackupListPosition struct {
	SortTime time.Time
	ID       uuid.UUID
}

// BackupListFilter narrows ListBackups. An empty slice (or nil BeforeDate) is
// "no filter on that dimension". Types and Statuses match the synthetic columns
// the UNION projects ('WAL'/'COMPLETED' for WAL segments) and match any of their
// values; BeforeDate filters on created_at; ID selects one row. The filter selects
// segments before they are grouped into WAL ranges.
type BackupListFilter struct {
	ID         *uuid.UUID
	Types      []string
	Statuses   []string
	BeforeDate *time.Time
}

// buildClause renders the filter as an outer WHERE applied to the merged
// subquery, with its values as named arguments. Returns an empty string when
// nothing is set. All values are bound, never interpolated - GORM expands a
// slice arg bound to `IN @name` into the right number of placeholders.
func (f BackupListFilter) buildClause(args map[string]any) string {
	var conditions []string

	if f.ID != nil {
		conditions = append(conditions, "id = @filterID")
		args["filterID"] = *f.ID
	}

	if len(f.Types) > 0 {
		conditions = append(conditions, "type IN @filterTypes")
		args["filterTypes"] = f.Types
	}

	if len(f.Statuses) > 0 {
		conditions = append(conditions, "status IN @filterStatuses")
		args["filterStatuses"] = f.Statuses
	}

	if f.BeforeDate != nil {
		conditions = append(conditions, "created_at < @filterBeforeDate")
		args["filterBeforeDate"] = *f.BeforeDate
	}

	if len(conditions) == 0 {
		return ""
	}

	return " WHERE " + strings.Join(conditions, " AND ")
}
