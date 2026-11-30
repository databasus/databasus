package postgresql

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

var errCopyNotStored = errors.New("the copy of the backup is not stored yet")

func TestRestoreFromStorageCopy(t *testing.T) {
	t.Parallel()

	t.Run("restores the rows from the second storage when the primary storage is unavailable", func(t *testing.T) {
		t.Parallel()

		server := connectToPostgresql(t, containers.StartPostgres(t, "postgres:17"), postgresqlPlainConnection)
		tableName := server.createFilledTable(t)
		tm := enginetest.NewTeam(t)
		database := tm.CreateDatabase(t, server.newSettings())
		primaryBucket := apptest.CreateStorageNamespace(t, tm.Owner, tm.Workspace.Id)
		tm.EnableBackupsIntoStorages(t, database.Id, []uuid.UUID{primaryBucket.StorageID, tm.StorageID},
			apiclient.BackupEncryptionENCRYPTED)
		completedBackup := tm.WaitForBackupOutcome(t, tm.StartBackup(t, database.Id).Id)
		require.Equal(t, apiclient.LogicalBackupStatusCOMPLETED, completedBackup.Status)
		waitUntilCopyStored(t, tm, completedBackup.Id, tm.StorageID)
		primaryBucket.MakeUnavailable(t, tm.Owner)
		restoredDatabaseName, restoredDB := server.createRestoreDatabase(t, "restored")

		tm.Restore(t, completedBackup.Id, toPostgresqlRestoreTarget(t, server.newTarget(restoredDatabaseName)))

		verifyPostgresqlRows(t, server.admin, restoredDB, tableName)
	})
}

func waitUntilCopyStored(t *testing.T, tm enginetest.Team, backupID, storageID uuid.UUID) {
	t.Helper()

	testwait.Until(t, "the copy of the backup is stored", func(ctx context.Context) error {
		if err := tm.App.RunJobPassWithContext(ctx, "backups_logical_copy_delivery"); err != nil {
			return err
		}

		response, err := tm.Owner.Client.GetLogicalBackupWithResponse(ctx, backupID)
		if err != nil {
			return err
		}

		if response.JSON200 == nil {
			return fmt.Errorf("get the logical backup answered %d: %s", response.StatusCode(), response.Body)
		}

		for _, backupCopy := range response.JSON200.Copies {
			if backupCopy.StorageId == storageID && backupCopy.Status == apiclient.LogicalBackupCopyStatusSTORED {
				return nil
			}
		}

		return errCopyNotStored
	})
}
