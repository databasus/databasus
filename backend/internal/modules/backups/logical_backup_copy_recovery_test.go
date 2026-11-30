package backups_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/modules/backups"
)

//nolint:tparallel // The subtests share one source server.
func TestLogicalBackupCopyAfterInstanceRecovery(t *testing.T) {
	t.Parallel()
	server := startRestoreServer(t, "postgres:17")

	t.Run("returns a copy that was running in the snapshot to pending and copies it again", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		// The snapshot was taken while the copy into the bucket was being written.
		tm.app.ExecuteSQL(t, `UPDATE backups_logical_copies SET status = 'COPYING', attempt_count = attempt_count + 1
			WHERE backup_id = ? AND storage_id = ?`, completedBackup.Id, database.bucket.StorageID)
		runningBackupID := uuid.New()
		tm.app.InsertLogicalBackupRow(t, apptest.LogicalBackupRow{
			ID:         runningBackupID,
			DatabaseID: database.databaseID,
			StorageID:  database.primaryStorageID,
			Status:     "IN_PROGRESS",
			FileName:   "running-" + runningBackupID.String(),
		})

		tm.app.RunOnDatabase(t, func(ctx context.Context, db *gorm.DB) error {
			return backups.NormalizeRecoveredState(ctx, db, time.Now().UTC())
		})

		assert.Equal(t, map[uuid.UUID]apiclient.LogicalBackupCopyStatus{
			database.primaryStorageID: apiclient.LogicalBackupCopyStatusSTORED,
			database.bucket.StorageID: apiclient.LogicalBackupCopyStatusPENDING,
		}, getCopyStatuses(t, tm.owner, completedBackup.Id))
		assert.Zero(t, countCopyRows(t, tm, runningBackupID))
		var runningBackupStatus string
		tm.app.QuerySQL(t, &runningBackupStatus, "SELECT status FROM backups_logical WHERE id = ?", runningBackupID)
		assert.Equal(t, "FAILED", runningBackupStatus)

		deliverCopyUntil(t, tm, completedBackup.Id, database.bucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
		storedFileName := getStoredCopyFileName(t, tm, completedBackup.Id, database.bucket.StorageID)
		require.NotEmpty(t, storedFileName)
		database.bucket.RequireFile(t, storedFileName)
	})
}
