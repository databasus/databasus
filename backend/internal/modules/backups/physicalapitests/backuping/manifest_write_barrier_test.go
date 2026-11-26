package backuping_test

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/lib/testwait"
)

type manifestWriteBarrier struct {
	team        *backupTeam
	transaction *apptest.SQLTransaction
	blockingPID int
	releaseOnce sync.Once
}

// holdBackupManifest holds the manifest's write before it reaches the storage, the last write of a
// backup after its archive.
func holdBackupManifest(t *testing.T, team *backupTeam) *manifestWriteBarrier {
	t.Helper()

	return holdManifestStatement(t, team, "INSERT")
}

// holdBackupManifestConfirmation holds the publication of a backup whose files are all written, at
// the confirmation of its manifest's write.
func holdBackupManifestConfirmation(t *testing.T, team *backupTeam) *manifestWriteBarrier {
	t.Helper()

	return holdManifestStatement(t, team, "DELETE")
}

func holdManifestStatement(t *testing.T, team *backupTeam, statement string) *manifestWriteBarrier {
	t.Helper()
	team.App.ExecuteSQL(t, `CREATE FUNCTION hold_backup_manifest_write() RETURNS trigger AS $$ BEGIN
		IF TG_OP = 'INSERT' AND right(NEW.file_name, length('.manifest')) = '.manifest'
			AND NEW.not_before > NEW.created_at THEN
		PERFORM pg_advisory_xact_lock(1);
		END IF;
		IF TG_OP = 'DELETE' THEN
		IF right(OLD.file_name, length('.manifest')) = '.manifest' THEN PERFORM pg_advisory_xact_lock(1); END IF;
		RETURN OLD;
		END IF;
		RETURN NEW; END $$ LANGUAGE plpgsql`)
	team.App.ExecuteSQL(t, `CREATE TRIGGER hold_backup_manifest_write BEFORE `+statement+
		` ON storages_pending_file_deletions FOR EACH ROW EXECUTE FUNCTION hold_backup_manifest_write()`)

	transaction := team.App.BeginSQLTransaction(t)
	transaction.ExecuteSQL(t, "SELECT pg_advisory_xact_lock(1)")
	var blockingPID int
	transaction.QuerySQL(t, &blockingPID, "SELECT pg_backend_pid()")

	barrier := &manifestWriteBarrier{team: team, transaction: transaction, blockingPID: blockingPID}
	t.Cleanup(func() { barrier.Release(t) })

	return barrier
}

func (barrier *manifestWriteBarrier) Wait(t *testing.T) {
	t.Helper()
	testwait.Until(t, "the backup waits at its manifest", func(context.Context) error {
		if !barrier.isWriteHeld(t) {
			return fmt.Errorf("the backup has not reached the manifest barrier")
		}

		return nil
	})
}

func (barrier *manifestWriteBarrier) Release(t *testing.T) {
	t.Helper()
	barrier.releaseOnce.Do(func() { barrier.transaction.Rollback(t) })
}

func (barrier *manifestWriteBarrier) isWriteHeld(t *testing.T) bool {
	t.Helper()
	var isManifestHeld bool
	barrier.team.App.QuerySQL(t, &isManifestHeld, `SELECT EXISTS (
		SELECT 1 FROM pg_stat_activity
		WHERE datname = current_database() AND ? = ANY(pg_blocking_pids(pid))
	)`, barrier.blockingPID)

	return isManifestHeld
}
