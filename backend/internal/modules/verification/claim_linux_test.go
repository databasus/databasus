package verification_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/agentclient"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testwait"
)

func TestVerificationClaimBudget(t *testing.T) {
	t.Parallel()

	t.Run("reserves disk once when claims overlap on the same agent", func(t *testing.T) {
		t.Parallel()
		team := newVerificationTeam(t)
		agent := newClaimingAgent(t, team)
		sizes := backupSizes{archiveMb: 1000, databaseMb: 12464, indexSizesMb: "{}"}
		first := team.startSizedVerification(t, sizes)
		second := team.startSizedVerificationOf(t, team.createSecondDatabase(t), sizes)

		// Hide one candidate from SKIP LOCKED until the first claim is about to write its reservation.
		hidden := team.App.BeginSQLTransaction(t)
		hidden.ExecuteSQL(t, "SELECT id FROM verification_runs WHERE id = ? FOR UPDATE", second.Id)
		writes := team.App.BeginSQLTransaction(t)
		writes.ExecuteSQL(t, "LOCK TABLE verification_runs IN SHARE MODE")

		firstResponse := startClaim(t, agent)
		waitForBlockedClaims(t, team, 1)
		hidden.Commit(t)
		secondResponse := startClaim(t, agent)
		waitForBlockedClaims(t, team, 2)
		writes.Commit(t)

		assignment := firstResponse()
		require.NotNil(t, assignment.JSON200, string(assignment.Body))
		require.Equal(t, first.Id, assignment.JSON200.VerificationID)
		assert.InDelta(t, 15000, assignment.JSON200.MaxContainerDiskMb, 0)
		withheld := secondResponse()
		require.Equal(t, http.StatusNoContent, withheld.StatusCode(), string(withheld.Body))
		assert.Empty(t, withheld.Body)
		pending := team.read(t, second.Id)
		assert.Equal(t, apiclient.VerificationStatusPENDING, pending.Status)
		assert.Equal(t, second.AttemptCount, pending.AttemptCount)
	})

	t.Run("checks freshness after waiting without blocking other agents", func(t *testing.T) {
		t.Parallel()
		team := newVerificationTeam(t)
		agent := newClaimingAgent(t, team)
		other := newClaimingAgent(t, team)
		team.startSizedVerification(t, backupSizes{archiveMb: 1000, databaseMb: 12464, indexSizesMb: "{}"})
		team.startSizedVerificationOf(
			t,
			team.createSecondDatabase(t),
			backupSizes{archiveMb: 1000, databaseMb: 12464, indexSizesMb: "{}"},
		)
		lock := team.App.BeginSQLTransaction(t)
		lock.ExecuteSQL(t, "SELECT id FROM verification_agents WHERE id=? FOR UPDATE", agent.credentials.Agent.ID)

		response := startClaim(t, agent)
		waitForBlockedClaims(t, team, 1)
		requireClaimAssignment(t, other, claimBody(24))
		team.App.Clock.Advance(beyondAssignmentEligibility)
		lock.Commit(t)

		assert.Equal(t, http.StatusNoContent, response().StatusCode())
	})

	t.Run("skips an oversized oldest candidate and deducts running jobs when choosing work", func(t *testing.T) {
		t.Parallel()

		team := newVerificationTeam(t)
		backup := team.backup(t)
		oversized := team.start(t, backup.Id)
		team.App.ExecuteSQL(t, "UPDATE verification_runs SET trigger='SCHEDULED' WHERE id=?", oversized.Id)
		team.App.ExecuteSQL(
			t,
			"UPDATE backups_logical SET backup_size_mb=9000,backup_raw_db_size_mb=1 WHERE id=?",
			backup.Id,
		)

		smaller := team.backup(t)
		team.App.WaitForBackupRuns(t)
		team.App.ExecuteSQL(
			t,
			"UPDATE backups_logical SET backup_size_mb=100,backup_raw_db_size_mb=100 WHERE id=?",
			smaller.Id,
		)
		candidate := team.start(t, smaller.Id)

		agent := team.App.CreateVerificationAgent(t, team.Admin)
		protocol := newProtocolAgent(t, team.App, agent)
		protocol.requireAcceptedHeartbeat(nil)
		status, body := protocol.claimVerification(claimBody(5))
		require.Equal(t, http.StatusOK, status, string(body))
		assert.Equal(t, apiclient.VerificationStatusRUNNING, team.read(t, candidate.Id).Status)
		assert.Equal(t, apiclient.VerificationStatusPENDING, team.read(t, oversized.Id).Status)

		team.App.ExecuteSQL(
			t,
			"UPDATE backups_logical SET backup_size_mb=4000,backup_raw_db_size_mb=1 WHERE id=?",
			backup.Id,
		)
		status, body = protocol.claimVerification(claimBody(6))
		assert.Equal(t, http.StatusNoContent, status, string(body))
		assert.Equal(t, apiclient.VerificationStatusPENDING, team.read(t, oversized.Id).Status)
	})
	t.Run("leaves a claimed job with its owner when another agent claims", func(t *testing.T) {
		t.Parallel()

		team := newVerificationTeam(t)
		backup := team.backup(t)
		verification := team.start(t, backup.Id)
		owner := team.App.CreateVerificationAgent(t, team.Admin)
		other := team.App.CreateVerificationAgent(t, team.Admin)

		assert.Equal(t, verification.Id, claim(t, team, owner))
		otherProtocol := newProtocolAgent(t, team.App, other)
		otherProtocol.requireAcceptedHeartbeat(nil)
		status, body := otherProtocol.claimVerification(claimBody(25))
		assert.Equal(t, http.StatusNoContent, status, string(body))
		assert.Equal(t, owner.Agent.ID, *team.read(t, verification.Id).AgentId)
	})
	t.Run("forwards the backup TimescaleDB version when assigning work", func(t *testing.T) {
		t.Parallel()

		team := newVerificationTeam(t)
		backup := team.backup(t)
		team.App.ExecuteSQL(t, "UPDATE backups_logical SET timescaledb_version='2.25.0' WHERE id=?", backup.Id)
		team.start(t, backup.Id)

		agent := team.App.CreateVerificationAgent(t, team.Admin)
		protocol := newProtocolAgent(t, team.App, agent)
		protocol.requireAcceptedHeartbeat(nil)
		status, body := protocol.claimVerification(claimBody(25))
		require.Equal(t, http.StatusOK, status, string(body))
		assert.Contains(t, string(body), `"timescaledbVersion":"2.25.0"`)
	})
}

func startClaim(t *testing.T, agent protocolAgent) func() *agentclient.ClaimVerificationResponse {
	t.Helper()
	client := agent.app.NewAgentClient(t, agent.credentials)
	done := make(chan struct{})
	var response *agentclient.ClaimVerificationResponse
	var err error

	go func() {
		defer close(done)
		response, err = client.ClaimVerificationWithResponse(t.Context(), agent.credentials.Agent.ID, claimBody(24))
	}()

	return func() *agentclient.ClaimVerificationResponse {
		t.Helper()
		<-done
		require.NoError(t, err)
		return response
	}
}

func waitForBlockedClaims(t *testing.T, team verificationTeam, count int) {
	t.Helper()
	testwait.Until(t, "claims reach the reservation barrier", func(context.Context) error {
		var waiting int
		team.App.QuerySQL(t, &waiting, `SELECT count(*) FROM pg_stat_activity WHERE datname=current_database()
			AND wait_event_type='Lock' AND query LIKE '%verification_%'`)
		if waiting < count {
			return fmt.Errorf("%d claims waiting for locks", waiting)
		}

		return nil
	})
}
