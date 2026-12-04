package catalog

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/storages"
)

// DeleteDatabaseRows answers the copies of the deleted artifacts that an attempt was copying, so the
// caller cancels those attempts once the deletion commits.
func (r *Repository) DeleteDatabaseRows(ctx context.Context, databaseID uuid.UUID) ([]uuid.UUID, error) {
	var copyingIDs []uuid.UUID

	for _, copyTable := range []struct{ table, artifactTable, artifactColumn string }{
		{table: "backups_physical_copies", artifactTable: "backups_physical", artifactColumn: "backup_id"},
		{
			table:          "backups_physical_wal_segment_copies",
			artifactTable:  "backups_physical_wal_segments",
			artifactColumn: "wal_segment_id",
		},
		{
			table:          "backups_physical_wal_history_file_copies",
			artifactTable:  "backups_physical_wal_history_files",
			artifactColumn: "wal_history_file_id",
		},
	} {
		var tableCopyingIDs []uuid.UUID
		if err := database.Conn(ctx, r.db).
			Raw("WITH deleted AS (DELETE FROM "+copyTable.table+" USING "+copyTable.artifactTable+
				" WHERE "+copyTable.artifactTable+".id = "+copyTable.table+"."+copyTable.artifactColumn+
				" AND "+copyTable.artifactTable+".database_id = ? RETURNING "+copyTable.table+".id, "+
				copyTable.table+".status) SELECT id FROM deleted WHERE status = ?", databaseID, CopyStatusCopying).
			Scan(&tableCopyingIDs).Error; err != nil {
			return nil, fmt.Errorf("delete physical copies from %s: %w", copyTable.table, err)
		}

		copyingIDs = append(copyingIDs, tableCopyingIDs...)
	}

	for _, table := range []string{
		"backups_physical_wal_stream_samples",
		"backups_physical_wal_streamers",
		"backups_physical_wal_segments",
		"backups_physical_wal_history_files",
		"backups_physical",
		"backups_physical_source_clusters",
	} {
		if err := database.Conn(ctx, r.db).
			Exec("DELETE FROM "+table+" WHERE database_id = ?", databaseID).
			Error; err != nil {
			return nil, fmt.Errorf("delete physical records from %s: %w", table, err)
		}
	}

	return copyingIDs, nil
}

func (r *Repository) GetDatabaseFileReferences(
	ctx context.Context,
	databaseID uuid.UUID,
) ([]storages.StoredFileReference, error) {
	var backupCopies []BackupCopy
	if err := database.Conn(ctx, r.db).Raw("SELECT "+backupCopyColumns+` FROM backups_physical_copies
		JOIN backups_physical ON backups_physical.id = backups_physical_copies.backup_id
		WHERE backups_physical.database_id = ?`, databaseID).Scan(&backupCopies).Error; err != nil {
		return nil, fmt.Errorf("list copies of the physical backups of a database: %w", err)
	}

	var segmentCopies []WalSegmentCopy
	if err := database.Conn(ctx, r.db).Raw("SELECT "+walSegmentCopyColumns+` FROM backups_physical_wal_segment_copies
		JOIN backups_physical_wal_segments
			ON backups_physical_wal_segments.id = backups_physical_wal_segment_copies.wal_segment_id
		WHERE backups_physical_wal_segments.database_id = ?`, databaseID).Scan(&segmentCopies).Error; err != nil {
		return nil, fmt.Errorf("list copies of the wal segments of a database: %w", err)
	}

	var historyCopies []WalHistoryFileCopy
	if err := database.Conn(ctx, r.db).Raw("SELECT "+walHistoryFileCopyColumns+
		` FROM backups_physical_wal_history_file_copies
		JOIN backups_physical_wal_history_files
			ON backups_physical_wal_history_files.id = backups_physical_wal_history_file_copies.wal_history_file_id
		WHERE backups_physical_wal_history_files.database_id = ?`, databaseID).Scan(&historyCopies).Error; err != nil {
		return nil, fmt.Errorf("list copies of the history files of a database: %w", err)
	}

	references := GetStoredFilesOfCopies(backupCopies)
	references = append(references, GetStoredFilesOfCopies(segmentCopies)...)

	return append(references, GetStoredFilesOfCopies(historyCopies)...), nil
}

func (r *Repository) HasDatabaseHistory(ctx context.Context, databaseID uuid.UUID) (bool, error) {
	var hasHistory bool
	err := database.Conn(ctx, r.db).
		Raw(`SELECT EXISTS(SELECT 1 FROM backups_physical WHERE database_id=?) OR EXISTS(SELECT 1 FROM backups_physical_wal_segments WHERE database_id=?) OR EXISTS(SELECT 1 FROM backups_physical_wal_history_files WHERE database_id=?)`, databaseID, databaseID, databaseID).
		Scan(&hasHistory).
		Error
	if err != nil {
		return false, fmt.Errorf("check physical history: %w", err)
	}
	return hasHistory, nil
}
