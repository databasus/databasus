package apptest

import (
	"testing"
	"time"

	"github.com/google/uuid"

	apiclient "databasus-backend/internal/lib/apiclient"
)

// Tests write the row directly when the contract cannot produce the backup without a reachable
// database.
type LogicalBackupRow struct {
	ID         uuid.UUID
	DatabaseID uuid.UUID
	StorageID  uuid.UUID
	Status     string
	FileName   string
	CreatedAt  time.Time
}

func (a *App) InsertLogicalBackupRow(tb testing.TB, row LogicalBackupRow) {
	tb.Helper()

	createdAt := row.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}

	a.ExecuteSQL(tb, "INSERT INTO backups_logical (id, database_id, status, created_at) VALUES (?, ?, ?, ?)",
		row.ID, row.DatabaseID, row.Status, createdAt)

	switch row.Status {
	case "COMPLETED":
		a.ExecuteSQL(tb, `INSERT INTO backups_logical_copies
			(backup_id, storage_id, config_storage_id, file_name, status, stored_at)
			VALUES (?, ?, ?, ?, 'STORED', now())`, row.ID, row.StorageID, uuid.New(), row.FileName)
	case "IN_PROGRESS":
		a.ExecuteSQL(tb, `INSERT INTO backups_logical_copies
			(backup_id, storage_id, config_storage_id, file_name, status)
			VALUES (?, ?, ?, ?, 'PENDING')`, row.ID, row.StorageID, uuid.New(), row.FileName)
	}
}

type LogicalBackupCopyRow struct {
	BackupID  uuid.UUID
	StorageID uuid.UUID
	Status    apiclient.LogicalBackupCopyStatus
}

// The copy points to no list entry, as after the list is cleared.
func (a *App) InsertLogicalBackupCopy(tb testing.TB, row LogicalBackupCopyRow) {
	tb.Helper()

	switch row.Status {
	case apiclient.LogicalBackupCopyStatusSTORED:
		a.ExecuteSQL(tb, `INSERT INTO backups_logical_copies
			(backup_id, storage_id, config_storage_id, file_name, status, stored_at)
			VALUES (?, ?, ?, ?, 'STORED', now())`, row.BackupID, row.StorageID, uuid.New(), "copy-"+uuid.NewString())
	case apiclient.LogicalBackupCopyStatusFAILING:
		a.ExecuteSQL(tb, `INSERT INTO backups_logical_copies
			(backup_id, storage_id, config_storage_id, file_name, status, next_attempt_at, last_failed_at, last_error)
			VALUES (?, ?, ?, '', 'PENDING', now() + interval '1 day', now(), 'refused')`,
			row.BackupID, row.StorageID, uuid.New())
	case apiclient.LogicalBackupCopyStatusPENDING:
		a.ExecuteSQL(tb, `INSERT INTO backups_logical_copies
			(backup_id, storage_id, config_storage_id, file_name, status)
			VALUES (?, ?, ?, '', 'PENDING')`, row.BackupID, row.StorageID, uuid.New())
	}
}

func (a *App) CountLogicalBackupCopies(tb testing.TB, backupID, storageID uuid.UUID) int64 {
	tb.Helper()

	var copyCount int64
	a.QuerySQL(tb, &copyCount, "SELECT count(*) FROM backups_logical_copies WHERE backup_id = ? AND storage_id = ?",
		backupID, storageID)

	return copyCount
}
