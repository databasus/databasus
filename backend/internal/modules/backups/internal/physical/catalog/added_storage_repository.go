package catalog

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/database"
)

type AddedStorage struct {
	DatabaseID      uuid.UUID
	StorageID       uuid.UUID
	ConfigStorageID uuid.UUID
}

type copyTable struct {
	table          string
	artifactTable  string
	artifactColumn string
	// storedArtifact limits the artifacts a planned copy is made of to the ones the catalog holds.
	storedArtifact string
	// fileNameColumns stay empty until an attempt writes the copy.
	fileNameColumns string
	emptyFileNames  string
}

func getCopyTables() []copyTable {
	return []copyTable{getBackupCopyTable(), getWalSegmentCopyTable(), getHistoryFileCopyTable()}
}

func getBackupCopyTable() copyTable {
	return copyTable{
		table:           "backups_physical_copies",
		artifactTable:   "backups_physical",
		artifactColumn:  "backup_id",
		storedArtifact:  "backups_physical.status = 'COMPLETED'",
		fileNameColumns: "file_name, manifest_file_name",
		emptyFileNames:  "'', ''",
	}
}

func getWalSegmentCopyTable() copyTable {
	return copyTable{
		table:           "backups_physical_wal_segment_copies",
		artifactTable:   "backups_physical_wal_segments",
		artifactColumn:  "wal_segment_id",
		storedArtifact:  "backups_physical_wal_segments.committed_at IS NOT NULL",
		fileNameColumns: "file_name",
		emptyFileNames:  "''",
	}
}

func getHistoryFileCopyTable() copyTable {
	return copyTable{
		table:           "backups_physical_wal_history_file_copies",
		artifactTable:   "backups_physical_wal_history_files",
		artifactColumn:  "wal_history_file_id",
		storedArtifact:  "TRUE",
		fileNameColumns: "file_name",
		emptyFileNames:  "''",
	}
}

// PlanCopiesInAddedStorage first moves the copies the storage already holds to its new selection, so
// the copy worker and the fence see them under a row of the list. Such copies exist only after a
// cleared list or for rows the migration moved. Then it plans a pending copy of every stored artifact
// that has no copy in the storage yet.
func (r *Repository) PlanCopiesInAddedStorage(ctx context.Context, added AddedStorage, now time.Time) error {
	for _, copies := range getCopyTables() {
		err := database.Conn(ctx, r.db).Exec("UPDATE "+copies.table+" SET config_storage_id = ? FROM "+
			copies.artifactTable+" WHERE "+copies.artifactTable+".id = "+copies.table+"."+copies.artifactColumn+
			" AND "+copies.artifactTable+".database_id = ? AND "+copies.table+".storage_id = ?",
			added.ConfigStorageID, added.DatabaseID, added.StorageID).Error
		if err != nil {
			return fmt.Errorf("move the copies in %s to the new selection: %w", copies.table, err)
		}

		err = database.Conn(ctx, r.db).Exec("INSERT INTO "+copies.table+" ("+copies.artifactColumn+
			", storage_id, config_storage_id, "+copies.fileNameColumns+", status, next_attempt_at, created_at) SELECT "+
			copies.artifactTable+".id, ?, ?, "+copies.emptyFileNames+", 'PENDING', ?, ? FROM "+copies.artifactTable+
			" WHERE "+copies.artifactTable+".database_id = ? AND "+copies.storedArtifact+
			" AND NOT EXISTS (SELECT 1 FROM "+copies.table+" WHERE "+copies.table+"."+copies.artifactColumn+
			" = "+copies.artifactTable+".id AND "+copies.table+".storage_id = ?)",
			added.StorageID, added.ConfigStorageID, now, now, added.DatabaseID, added.StorageID).Error
		if err != nil {
			return fmt.Errorf("plan the copies in %s for the added storage: %w", copies.table, err)
		}
	}

	return nil
}

// ListStorageIDsHoldingCopies counts a copy in any status. A save after the list was cleared removes
// the ones it does not list again.
func (r *Repository) ListStorageIDsHoldingCopies(ctx context.Context, databaseID uuid.UUID) ([]uuid.UUID, error) {
	var storageIDs []uuid.UUID

	selects := make([]string, 0, len(getCopyTables()))
	values := make([]any, 0, len(getCopyTables()))
	for _, copies := range getCopyTables() {
		selects = append(selects, "SELECT "+copies.table+".storage_id FROM "+copies.table+" JOIN "+
			copies.artifactTable+" ON "+copies.artifactTable+".id = "+copies.table+"."+copies.artifactColumn+
			" WHERE "+copies.artifactTable+".database_id = ?")
		values = append(values, databaseID)
	}

	query := strings.Join(selects, " UNION ")
	if err := database.Conn(ctx, r.db).Raw(query, values...).Scan(&storageIDs).Error; err != nil {
		return nil, fmt.Errorf("list the storages holding physical copies of the database: %w", err)
	}

	return storageIDs, nil
}
