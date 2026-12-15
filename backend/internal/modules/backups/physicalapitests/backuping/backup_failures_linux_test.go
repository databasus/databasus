package backuping_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

func TestPhysicalBackupFailures(t *testing.T) {
	t.Parallel()
	t.Run("preserves an earlier deletion when the manifest cannot register", func(t *testing.T) {
		t.Parallel()
		team := newBackupTeam(t, backupTeamSpec{})
		barrier := team.App.HoldLocalWrites(t, apptest.BeforeRegistration, ".manifest")
		earlier := team.startBackup(t, "full")
		name := barrier.Wait(t)
		checkUnchanged := team.App.SeedConflictingDeletion(t, team.StorageID, name)

		barrier.Release()
		backup := team.waitForNewTerminalBackup(t, earlier)
		assert.NotEqual(t, "COMPLETED", backup.Status)
		checkUnchanged()
		assert.False(t, team.App.IsLocalStorageFilePresent(t, name))
		team.App.RunJobPass(t, "storage_file_deletion")
		assert.False(t, team.App.IsLocalStorageFilePresent(t, strings.TrimSuffix(name, ".manifest")))
		checkUnchanged()
	})

	t.Run("leaves only an empty manifest when registration and unlink both fail", func(t *testing.T) {
		t.Parallel()
		team := newBackupTeam(t, backupTeamSpec{})
		barrier := team.App.HoldLocalWrites(t, apptest.BeforeRegistration, ".manifest")
		team.trigger(t, "full")
		team.App.RunJobPass(t, "backups_physical_scheduler")
		manifest := barrier.Wait(t)
		archive := strings.TrimSuffix(manifest, ".manifest")
		require.True(t, team.App.IsLocalStorageFilePresent(t, archive))
		team.App.RefuseStorageFileDeletions(t)
		require.NoError(t, os.Chmod(team.App.GetDataFolder(), 0o500))
		t.Cleanup(func() { _ = os.Chmod(team.App.GetDataFolder(), 0o700) })
		barrier.Release()
		team.App.WaitForBackupRuns(t)
		team.App.AcceptStorageFileDeletions(t)
		require.NoError(t, os.Chmod(team.App.GetDataFolder(), 0o700))
		backups := team.listBackups(t)
		require.Len(t, backups, 1)
		assert.NotEqual(t, "COMPLETED", backups[0].Status)
		team.App.RunJobPass(t, "storage_file_deletion")
		assert.False(t, team.App.IsLocalStorageFilePresent(t, archive))
		info, err := os.Stat(team.App.GetLocalStorageFilePath(manifest))
		require.NoError(t, err)
		assert.Zero(t, info.Size())
	})

	t.Run(
		"records the tool exit and server rejection when physical replication is denied by pg_hba",
		func(t *testing.T) {
			t.Parallel()

			team := newBackupTeam(t, backupTeamSpec{IsPhysicalReplicationDenied: true})
			backup := team.runBackup(t, "full")

			require.Equal(t, "ERROR", backup.Status)
			require.NotNil(t, backup.FailMessage)
			assert.Contains(t, *backup.FailMessage, "exit status 1")
			assert.Contains(t, *backup.FailMessage, "FATAL")
			assert.NotContains(t, *backup.FailMessage, "assets/tools")
			assert.NotContains(t, *backup.FailMessage, "max_slot_wal_keep_size")

			team.assertNoRunningBackup(t)
			team.assertTerminalDetails(t, backup, "PG_BASEBACKUP_FAILED")
		},
	)
	t.Run("records a failed full when the source becomes unreachable", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})

		team.App.ExecuteSQL(
			t,
			"UPDATE databases_postgresql_physical SET host='127.0.0.1',port=1 WHERE database_id=?",
			team.Database.Id,
		)

		backup := team.runBackup(t, "full")
		require.Equal(t, "ERROR", backup.Status)
		require.NotNil(t, backup.FailMessage)
		assert.NotEmpty(t, *backup.FailMessage)
		assert.NotContains(t, *backup.FailMessage, "max_slot_wal_keep_size")
		team.assertNoRunningBackup(t)
		team.assertTerminalDetails(t, backup, "")
	})
	t.Run("names max_slot_wal_keep_size when the source removed WAL the running full needed", func(t *testing.T) {
		t.Parallel()

		sourceEndpoint := containers.StartPhysicalPostgres(t, "postgres:17", containers.WithWalKeepSize(0))
		team := newBackupTeam(t, backupTeamSpec{SourceEndpoint: &sourceEndpoint})
		source := team.openSource(t)

		var slotName string
		team.App.QuerySQL(
			t,
			&slotName,
			"SELECT backup_slot_name FROM databases_postgresql_physical WHERE database_id=?",
			team.Database.Id,
		)

		bucket := apptest.CreateStorageNamespace(t, team.Owner, team.Database.WorkspaceId)
		team.StorageID = bucket.StorageID
		apptest.SaveBackupConfigWithStorage(t, team.Owner,
			apptest.StorageUse{DatabaseID: team.Database.Id, StorageID: team.StorageID})
		team.seedIncompressibleData(t, 160)
		heldUploads := bucket.HoldUploads(t, team.Owner, team.Database.Id.String()+"-")

		earlierBackupIDs := team.startBackup(t, "full")
		waitForHeldUpload(t, heldUploads)

		for _, statement := range []string{
			"ALTER SYSTEM SET max_slot_wal_keep_size='1MB'",
			"ALTER SYSTEM SET max_wal_size='32MB'",
			"SELECT pg_reload_conf()",
			"CREATE TABLE lost_slot_payload(payload text)",
		} {
			_, err := source.Exec(t.Context(), statement)
			require.NoError(t, err)
		}

		// The slot can be lost before PostgreSQL recycles the WAL that pg_basebackup fetches at the end.
		var requiredSegment string
		require.NoError(t, source.QueryRow(t.Context(),
			"SELECT pg_walfile_name(pg_current_wal_insert_lsn()) FROM pg_stat_progress_basebackup",
		).Scan(&requiredSegment))

		testwait.Until(t, "the source loses the slot and recycles the required WAL", func(ctx context.Context) error {
			for _, statement := range []string{
				"INSERT INTO lost_slot_payload SELECT repeat('x',1024) FROM generate_series(1,16000)",
				"SELECT pg_switch_wal()",
				"CHECKPOINT",
			} {
				if _, err := source.Exec(ctx, statement); err != nil {
					return err
				}
			}

			var walStatus string
			var hasSegment bool
			if err := source.QueryRow(ctx, `SELECT COALESCE(wal_status,''),
				EXISTS (SELECT 1 FROM pg_ls_waldir() WHERE name=$2)
				FROM pg_replication_slots WHERE slot_name=$1`, slotName, requiredSegment).
				Scan(&walStatus, &hasSegment); err != nil {
				return err
			}

			if walStatus != "lost" {
				return fmt.Errorf("the backup slot is %q", walStatus)
			}

			if hasSegment {
				return fmt.Errorf("required segment %s is still retained", requiredSegment)
			}

			return nil
		})

		heldUploads.Release()
		full := team.waitForNewTerminalBackup(t, earlierBackupIDs)

		require.Equal(t, "ERROR", full.Status)
		assert.Contains(t, getFailMessage(full), "max_slot_wal_keep_size")
		assert.Contains(t, getFailMessage(full), "one full backup")
		assert.Contains(t, getFailMessage(full), "exit status")
		team.assertNoRunningBackup(t)
	})
	t.Run(
		"records a failed incremental when the source becomes unreachable",
		func(t *testing.T) {
			t.Parallel()

			team := newBackupTeam(t, backupTeamSpec{})
			full := team.runBackup(t, "full")
			require.Equal(t, "COMPLETED", full.Status)

			team.App.ExecuteSQL(
				t,
				"UPDATE databases_postgresql_physical SET host='127.0.0.1',port=1 WHERE database_id=?",
				team.Database.Id,
			)

			backup := team.runBackup(t, "incremental")
			require.Equal(t, "ERROR", backup.Status)
			team.assertNoRunningBackup(t)
			team.assertTerminalDetails(t, backup, "")
		},
	)
	t.Run("breaks the incremental chain without an artifact when summarization was disabled", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)

		source := team.openSource(t)
		_, err := source.Exec(t.Context(), "ALTER SYSTEM SET summarize_wal=off")
		require.NoError(t, err)
		_, err = source.Exec(t.Context(), "SELECT pg_reload_conf()")
		require.NoError(t, err)

		backup := team.runBackup(t, "incremental")
		require.Equal(t, "CHAIN_BROKEN", backup.Status)
		team.assertTerminalDetails(t, backup, "SUMMARIZER_OFF")
		team.assertNoRunningBackup(t)

		var namedCopies int
		team.App.QuerySQL(t, &namedCopies,
			"SELECT count(*) FROM backups_physical_copies WHERE backup_id=? AND file_name<>''", backup.ID)
		assert.Zero(t, namedCopies)
	})
	t.Run("breaks the full chain when the saved system identifier belongs to another cluster", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})

		team.App.ExecuteSQL(
			t,
			"UPDATE databases_postgresql_physical SET system_identifier='1' WHERE database_id=?",
			team.Database.Id,
		)

		backup := team.runBackup(t, "full")
		require.Equal(t, "CHAIN_BROKEN", backup.Status)
		team.assertTerminalDetails(t, backup, "SYSTEM_IDENTIFIER_MISMATCH")
		team.assertNoRunningBackup(t)
	})
	t.Run("records a failed full when the backup has no copy to write", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		team.App.ExecuteSQL(t, `CREATE FUNCTION skip_backup_copy() RETURNS trigger AS $$
			BEGIN RETURN NULL; END $$ LANGUAGE plpgsql`)
		team.App.ExecuteSQL(t, `CREATE TRIGGER skip_backup_copy BEFORE INSERT ON backups_physical_copies
			FOR EACH ROW EXECUTE FUNCTION skip_backup_copy()`)

		backup := team.runBackup(t, "full")

		require.Equal(t, "ERROR", backup.Status)
		require.NotNil(t, backup.FailMessage)
		assert.Equal(t, "the backup has no copy to write", *backup.FailMessage)
		team.assertTerminalDetails(t, backup, "STORAGE_UPLOAD_FAILED")
		team.assertNoRunningBackup(t)
	})
	t.Run("breaks an incremental before running the tool when its parent manifest is missing", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)

		team.App.ExecuteSQL(t, "UPDATE backups_physical_copies SET manifest_file_name='' WHERE backup_id=?", full.ID)
		backup := team.runBackup(t, "incremental")
		require.Equal(t, "CHAIN_BROKEN", backup.Status)
		team.assertTerminalDetails(t, backup, "PARENT_MANIFEST_MISSING")
		team.assertNoRunningBackup(t)
	})
	t.Run("breaks the incremental chain when its stored parent manifest is corrupted", func(t *testing.T) {
		t.Parallel()

		team := newBackupTeam(t, backupTeamSpec{})
		full := team.runBackup(t, "full")
		require.Equal(t, "COMPLETED", full.Status)

		var manifest string
		team.App.QuerySQL(t, &manifest,
			"SELECT manifest_file_name FROM backups_physical_copies WHERE backup_id=? AND status='STORED'", full.ID)
		require.NotEmpty(t, manifest)
		require.NoError(
			t,
			os.WriteFile(team.App.GetLocalStorageFilePath(manifest), []byte("corrupted manifest"), 0o600),
		)

		incremental := team.runBackup(t, "incremental")
		require.Equal(t, "CHAIN_BROKEN", incremental.Status)
		team.assertTerminalDetails(t, incremental, "MANIFEST_CORRUPTED")
		team.assertNoRunningBackup(t)
	})
}

func (team *backupTeam) assertTerminalDetails(t *testing.T, backup backupRow, reason string) {
	t.Helper()
	table := "backups_physical"
	var details []struct {
		ErrorReason *string
		CompletedAt *time.Time
	}
	team.App.QuerySQL(t, &details, "SELECT error_reason,completed_at FROM "+table+" WHERE id=?", backup.ID)
	require.Len(t, details, 1)
	require.NotNil(t, details[0].CompletedAt)
	if reason != "" {
		require.NotNil(t, details[0].ErrorReason)
		assert.Equal(t, reason, *details[0].ErrorReason)
	}
}
