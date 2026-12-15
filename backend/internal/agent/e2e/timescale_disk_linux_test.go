package e2e_test

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/moby/moby/client"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

// pg_restore refreshes the materialized view after copying readings. The first
// lock lets the test inspect the staged archive and committed rows. The last
// keeps the refresh running until the disk watcher cancels it.
const diskGrowthStatements = `CREATE EXTENSION IF NOT EXISTS timescaledb;
CREATE TABLE readings (id int, payload text);
INSERT INTO readings SELECT n, repeat('x',1500) FROM generate_series(1,10000) n;
CREATE FUNCTION hold_refresh(n bigint) RETURNS bigint LANGUAGE plpgsql VOLATILE AS $$
BEGIN
 IF n = 1 OR n = 120000 THEN
   PERFORM pg_advisory_xact_lock(n);
 END IF;
 RETURN n;
END $$;
CREATE MATERIALIZED VIEW expanded AS
 SELECT hold_refresh(row_number() OVER ()) AS id, payload
 FROM readings CROSS JOIN generate_series(1,12);`

func TestTimescaleDiskBudget(t *testing.T) {
	t.Parallel()
	t.Run("cancels the HA restore when cluster growth crosses the budget", func(t *testing.T) {
		t.Parallel()
		const budgetMB = 192
		const mb = 1024 * 1024
		team := enginetest.NewTeam(t, apptest.WithAgentBinariesDir(currentBinaryDirectory))
		endpoint := containers.StartTimescaleDB(t, standardSource)
		database := team.CreateDatabase(t, seedSourceWithStatements(t, endpoint, diskGrowthStatements))
		backup := team.BackUp(t, database.Id, apiclient.BackupEncryptionENCRYPTED)
		verificationID := team.App.EnqueueVerification(t, team.Owner, backup.Id)
		held, target := startTimescaleRestore(t, heldRestore{team: team, verificationID: verificationID}, budgetMB)
		engine := held.engine
		assertSameImageName(t, haTarget, target.Image)

		locks, err := engine.ExecCreate(
			t.Context(),
			target.ID,
			client.ExecCreateOptions{Cmd: []string{"psql", "-X", "-d", "postgres"}, AttachStdin: true},
		)
		require.NoError(t, err)
		session, err := engine.ExecAttach(t.Context(), locks.ID, client.ExecAttachOptions{})
		require.NoError(t, err)
		defer session.Close()
		_, err = io.WriteString(session.Conn, "SELECT pg_advisory_lock(1), pg_advisory_lock(120000);\n")
		require.NoError(t, err)
		query := func(sql string) string {
			t.Helper()
			return strings.TrimSpace(runInContainer(t, engine, target.ID, "psql", "-XAt", "-d", "postgres", "-c", sql))
		}
		waitForLocks := func(sql string, count int) {
			t.Helper()
			testwait.Until(t, "restore lock state", func(context.Context) error {
				if query(sql) != strconv.Itoa(count) {
					return fmt.Errorf("waiting for %d matching locks", count)
				}
				return nil
			})
		}
		waitForLocks("SELECT count(*) FROM pg_locks WHERE locktype='advisory' AND granted", 2)

		usage := func(root string) int64 {
			t.Helper()
			sizes := strings.Fields(runInContainer(t, engine, target.ID, "du", "-sb", root))
			size, err := strconv.ParseInt(sizes[0], 10, 64)
			require.NoError(t, err)
			return size
		}
		initial := usage("/home/postgres/pgdata")
		held.gate.releaseStream()
		waitForLocks(`SELECT count(*) FROM pg_locks JOIN pg_stat_activity USING(pid)
 WHERE locktype='advisory' AND objid=1 AND NOT granted AND state='active'
 AND query LIKE 'REFRESH MATERIALIZED VIEW%'`, 1)
		require.Equal(t, "10000", query("SELECT count(*) FROM readings"))
		require.Positive(t, usage("/tmp/"+verificationID.String()+".dump"))
		staged := usage("/tmp")
		require.Less(t, initial+staged, int64((budgetMB-16)*mb))
		require.Less(t, usage("/home/postgres/pgdata")+staged, int64(budgetMB*mb))

		_, err = io.WriteString(session.Conn, "SELECT pg_advisory_unlock(1);\n")
		require.NoError(t, err)
		verification := waitForVerification(t, team.App, team.Owner, verificationID)
		require.Equal(t, "FAILED", verification.Status)
		require.NotNil(t, verification.FailMessage)
		require.Contains(t, *verification.FailMessage, "disk budget of 192 MB with 1 parallel job")
		requireNoLeftovers(t, engine, held.agentID)
	})
}
