package verification_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	agentclient "databasus-backend/internal/lib/agentclient"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

// getIndexedBackupSizes returns the sizes of the backup-verification spec's examples: a 10000 MB
// file, a 20000 MB database and its five largest indexes.
func getIndexedBackupSizes() backupSizes {
	return backupSizes{archiveMb: 10000, databaseMb: 20000, indexSizesMb: "{3000,2000,1000,500,100}"}
}

type backupSizes struct {
	archiveMb  float64
	databaseMb float64
	// indexSizesMb is the SQL array literal of the recorded index sizes, empty for none recorded.
	indexSizesMb string
}

type claimedCapacity struct {
	maxCPU            int
	maxConcurrentJobs int
	maxDiskGb         int
}

func TestVerificationClaimRestorePlan(t *testing.T) {
	t.Parallel()
	// #967: a 5937 MiB estimate stopped the restore even after increasing capacity.
	for _, diskGb := range []int{10, 24} {
		t.Run(fmt.Sprintf("allocates the entire disk with one verification and %d GiB", diskGb), func(t *testing.T) {
			t.Parallel()

			team := newVerificationTeam(t)
			team.startSizedVerification(t, backupSizes{archiveMb: 1000, databaseMb: 3401, indexSizesMb: "{}"})
			assignment := requireAssignment(
				t,
				newClaimingAgent(t, team),
				claimedCapacity{maxCPU: 2, maxConcurrentJobs: 1, maxDiskGb: diskGb},
			)

			assert.InDelta(t, float64(diskGb*1024), assignment.MaxContainerDiskMb, 0)
		})
	}

	for _, scenario := range []struct {
		name   string
		diskGb int
		sizes  backupSizes
	}{
		{"keeps the verification pending without index sizes when 35120 MiB cannot fit", 34, backupSizes{archiveMb: 10000, databaseMb: 20000}},
		{"keeps the verification pending without a database size when 15120 MiB cannot fit", 14, backupSizes{archiveMb: 10000, indexSizesMb: "{3000,2000}"}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			team := newVerificationTeam(t)
			verification := team.startSizedVerification(t, scenario.sizes)
			agent := newClaimingAgent(t, team)

			status, body := agent.claimVerification(claimBody(scenario.diskGb))

			require.Equal(t, http.StatusNoContent, status, string(body))
			assert.Empty(t, body)
			pending := team.read(t, verification.Id)
			assert.Equal(t, apiclient.VerificationStatusPENDING, pending.Status)
			assert.Nil(t, pending.AgentId)
			assert.Equal(t, verification.AttemptCount, pending.AttemptCount)
		})
	}

	t.Run("retains a smaller reservation when the agent reports more disk", func(t *testing.T) {
		t.Parallel()
		team := newVerificationTeam(t)
		agent := newClaimingAgent(t, team)
		team.startSizedVerification(t, backupSizes{archiveMb: 1000, databaseMb: 3401, indexSizesMb: "{}"})
		first := requireClaimAssignment(t, agent, claimBody(10))
		require.InDelta(t, 5937, first.MaxContainerDiskMb, 0)
		waiting := team.startSizedVerificationOf(
			t,
			team.createSecondDatabase(t),
			backupSizes{archiveMb: 1000, databaseMb: 12464, indexSizesMb: "{}"},
		)

		second := requireClaimAssignment(t, agent, claimBody(24))

		assert.Equal(t, waiting.Id, second.VerificationID)
		assert.InDelta(t, 15000, second.MaxContainerDiskMb, 0)
	})

	t.Run("assigns the most parallel jobs and the disk budget that fit the agent", func(t *testing.T) {
		t.Parallel()

		team := newVerificationTeam(t)
		cases := []struct {
			name               string
			capacity           claimedCapacity
			sizes              backupSizes
			timescaledbVersion string
			parallelJobs       int
			budgetMb           float64
		}{
			{
				name:     "rounds down the share with three concurrent verifications",
				capacity: claimedCapacity{maxCPU: 1, maxConcurrentJobs: 3, maxDiskGb: 10},
				sizes: backupSizes{
					archiveMb:    100,
					databaseMb:   364,
					indexSizesMb: "{}",
				},
				parallelJobs: 1,
				budgetMb:     3413,
			},
			{
				name:     "uses one share with zero reported concurrency",
				capacity: claimedCapacity{maxCPU: 1, maxConcurrentJobs: 0, maxDiskGb: 10},
				sizes: backupSizes{
					archiveMb:    100,
					databaseMb:   364,
					indexSizesMb: "{}",
				},
				parallelJobs: 1,
				budgetMb:     10240,
			},
			{
				name:     "assigns the full estimate when larger than a share",
				capacity: claimedCapacity{maxCPU: 1, maxConcurrentJobs: 2, maxDiskGb: 10},
				sizes: backupSizes{
					archiveMb:    100,
					databaseMb:   5600,
					indexSizesMb: "{}",
				},
				parallelJobs: 1,
				budgetMb:     7236,
			},
			{
				name:     "accepts an exact fit with two concurrent verifications",
				capacity: claimedCapacity{maxCPU: 1, maxConcurrentJobs: 2, maxDiskGb: 10},
				sizes: backupSizes{
					archiveMb:    100,
					databaseMb:   8604,
					indexSizesMb: "{}",
				},
				parallelJobs: 1,
				budgetMb:     10240,
			},
			{
				name:         "every job of the per-job CPU budget when the disk holds them",
				capacity:     claimedCapacity{maxCPU: 4, maxConcurrentJobs: 1, maxDiskGb: 100},
				sizes:        getIndexedBackupSizes(),
				parallelJobs: 4,
				budgetMb:     102400,
			},
			{
				name:         "fewer jobs when the disk holds fewer index builds",
				capacity:     claimedCapacity{maxCPU: 4, maxConcurrentJobs: 1, maxDiskGb: 36},
				sizes:        getIndexedBackupSizes(),
				parallelJobs: 2,
				budgetMb:     36864,
			},
			{
				name:         "the per-job CPU budget of an agent with two concurrent jobs",
				capacity:     claimedCapacity{maxCPU: 8, maxConcurrentJobs: 2, maxDiskGb: 100},
				sizes:        getIndexedBackupSizes(),
				parallelJobs: 4,
				budgetMb:     51200,
			},
			{
				name:         "one job when there are fewer CPUs than concurrent jobs",
				capacity:     claimedCapacity{maxCPU: 1, maxConcurrentJobs: 2, maxDiskGb: 100},
				sizes:        getIndexedBackupSizes(),
				parallelJobs: 1,
				budgetMb:     51200,
			},
			{
				name:         "at most eight jobs, counting all five recorded indexes",
				capacity:     claimedCapacity{maxCPU: 16, maxConcurrentJobs: 1, maxDiskGb: 100},
				sizes:        getIndexedBackupSizes(),
				parallelJobs: 8,
				budgetMb:     102400,
			},
			{
				name:               "one job for a timescaledb backup",
				capacity:           claimedCapacity{maxCPU: 4, maxConcurrentJobs: 1, maxDiskGb: 100},
				sizes:              getIndexedBackupSizes(),
				timescaledbVersion: "2.17.0",
				parallelJobs:       1,
				budgetMb:           102400,
			},
			{
				name:         "one job and the clamped gap for a backup without recorded index sizes",
				capacity:     claimedCapacity{maxCPU: 4, maxConcurrentJobs: 1, maxDiskGb: 100},
				sizes:        backupSizes{archiveMb: 10000, databaseMb: 20000, indexSizesMb: ""},
				parallelJobs: 1,
				budgetMb:     102400,
			},
			{
				name:         "one job and the gap cap for a backup of an unknown database size",
				capacity:     claimedCapacity{maxCPU: 4, maxConcurrentJobs: 1, maxDiskGb: 100},
				sizes:        backupSizes{archiveMb: 10000, databaseMb: 0, indexSizesMb: "{3000,2000}"},
				parallelJobs: 1,
				budgetMb:     102400,
			},
			{
				name:         "every job for a backup with no indexes",
				capacity:     claimedCapacity{maxCPU: 4, maxConcurrentJobs: 1, maxDiskGb: 100},
				sizes:        backupSizes{archiveMb: 10000, databaseMb: 20000, indexSizesMb: "{}"},
				parallelJobs: 4,
				budgetMb:     102400,
			},
		}

		// The cases share one team and run in order: each cancels its verification before the next
		// claims, because a claim takes the oldest pending verification.
		for _, planCase := range cases {
			t.Run(planCase.name, func(t *testing.T) {
				verification := team.startSizedVerification(t, planCase.sizes)
				if planCase.timescaledbVersion != "" {
					team.App.ExecuteSQL(t, "UPDATE backups_logical SET timescaledb_version = ? WHERE id = ?",
						planCase.timescaledbVersion, *verification.BackupId)
				}

				assignment := requireAssignment(t, newClaimingAgent(t, team), planCase.capacity)

				assert.Equal(t, verification.Id, assignment.VerificationID)
				assert.Equal(t, planCase.parallelJobs, assignment.ParallelJobs)
				assert.InDelta(t, planCase.budgetMb, assignment.MaxContainerDiskMb, 0)
				team.cancel(t, verification.Id)
			})
		}
	})

	t.Run("leaves a verification pending when not even one job fits the disk", func(t *testing.T) {
		t.Parallel()

		team := newVerificationTeam(t)
		verification := team.startSizedVerification(t, getIndexedBackupSizes())
		attemptCount := team.read(t, verification.Id).AttemptCount

		status, body := newClaimingAgent(t, team).claimVerification(
			newClaimRequest(claimedCapacity{maxCPU: 4, maxConcurrentJobs: 1, maxDiskGb: 33}),
		)

		assert.Equal(t, http.StatusNoContent, status, string(body))
		pendingVerification := team.read(t, verification.Id)
		assert.Equal(t, apiclient.VerificationStatusPENDING, pendingVerification.Status)
		assert.Nil(t, pendingVerification.AgentId)
		assert.Equal(t, attemptCount, pendingVerification.AttemptCount)
	})

	t.Run("assigns the jobs the disk left by a running verification holds", func(t *testing.T) {
		t.Parallel()

		team := newVerificationTeam(t)
		agent := newClaimingAgent(t, team)
		team.runVerificationHoldingDisk(t, agent, 65000)
		waiting := team.startSizedVerification(t, getIndexedBackupSizes())

		assignment := requireAssignment(t, agent, claimedCapacity{maxCPU: 8, maxConcurrentJobs: 2, maxDiskGb: 100})

		assert.Equal(t, waiting.Id, assignment.VerificationID)
		assert.Equal(t, 2, assignment.ParallelJobs)
		assert.InDelta(t, 37400, assignment.MaxContainerDiskMb, 0)
	})

	t.Run("assigns a waiting verification after the running one completes", func(t *testing.T) {
		t.Parallel()

		team := newVerificationTeam(t)
		agent := newClaimingAgent(t, team)
		runningID := team.runVerificationHoldingDisk(t, agent, 70000)
		waiting := team.startSizedVerification(t, getIndexedBackupSizes())
		capacity := claimedCapacity{maxCPU: 8, maxConcurrentJobs: 2, maxDiskGb: 100}

		status, body := agent.claimVerification(newClaimRequest(capacity))
		require.Equal(t, http.StatusNoContent, status, string(body))
		assert.Equal(t, apiclient.VerificationStatusPENDING, team.read(t, waiting.Id).Status)

		status, body = agent.reportVerification(
			runningID,
			agentclient.VerificationReport{Status: agentclient.VerificationReportStatusCOMPLETED},
		)
		require.Equal(t, http.StatusNoContent, status, string(body))

		assignment := requireAssignment(t, agent, capacity)
		assert.Equal(t, waiting.Id, assignment.VerificationID)
		assert.Equal(t, 4, assignment.ParallelJobs)
	})

	t.Run("assigns a waiting verification after the running one is cancelled", func(t *testing.T) {
		t.Parallel()

		team := newVerificationTeam(t)
		agent := newClaimingAgent(t, team)
		runningID := team.runVerificationHoldingDisk(t, agent, 70000)
		waiting := team.startSizedVerification(t, getIndexedBackupSizes())
		capacity := claimedCapacity{maxCPU: 8, maxConcurrentJobs: 2, maxDiskGb: 100}

		status, body := agent.claimVerification(newClaimRequest(capacity))
		require.Equal(t, http.StatusNoContent, status, string(body))

		team.cancel(t, runningID)

		assignment := requireAssignment(t, agent, capacity)
		assert.Equal(t, waiting.Id, assignment.VerificationID)
		assert.Equal(t, 4, assignment.ParallelJobs)
		assert.InDelta(t, 51200, assignment.MaxContainerDiskMb, 0)
	})
}

// startSizedVerification backs up the team's database, gives the backup sizes the API cannot set and
// starts its verification.
func (team verificationTeam) startSizedVerification(t *testing.T, sizes backupSizes) apiclient.Verification {
	t.Helper()

	return team.startSizedVerificationOf(t, team.Database.Id, sizes)
}

func (team verificationTeam) startSizedVerificationOf(
	t *testing.T,
	databaseID uuid.UUID,
	sizes backupSizes,
) apiclient.Verification {
	t.Helper()

	backup := team.BackUp(t, databaseID, apiclient.BackupEncryptionNONE)
	team.App.WaitForBackupRuns(t)

	if sizes.indexSizesMb == "" {
		team.App.ExecuteSQL(t, `UPDATE backups_logical SET backup_size_mb = ?, backup_raw_db_size_mb = ?,
			backup_largest_index_sizes_mb = NULL WHERE id = ?`, sizes.archiveMb, sizes.databaseMb, backup.Id)
	} else {
		team.App.ExecuteSQL(t, `UPDATE backups_logical SET backup_size_mb = ?, backup_raw_db_size_mb = ?,
			backup_largest_index_sizes_mb = ?::double precision[] WHERE id = ?`,
			sizes.archiveMb, sizes.databaseMb, sizes.indexSizesMb, backup.Id)
	}

	return team.start(t, backup.Id)
}

func (team verificationTeam) runVerificationHoldingDisk(
	t *testing.T,
	agent protocolAgent,
	reservedDiskMb int64,
) uuid.UUID {
	t.Helper()

	running := team.startSizedVerificationOf(
		t,
		team.createSecondDatabase(t),
		backupSizes{archiveMb: 10000, databaseMb: float64(reservedDiskMb - 11536), indexSizesMb: "{}"},
	)
	assignment := requireAssignment(t, agent, claimedCapacity{maxCPU: 8, maxConcurrentJobs: 2, maxDiskGb: 100})
	require.Equal(t, running.Id, assignment.VerificationID)
	require.InDelta(t, float64(reservedDiskMb), assignment.MaxContainerDiskMb, 0)

	return running.Id
}

func (team verificationTeam) createSecondDatabase(t *testing.T) uuid.UUID {
	t.Helper()

	settings, err := team.Database.Settings.AsPostgresqlLogicalSettings()
	require.NoError(t, err)
	settings.Password = new(containers.PostgresPassword)

	return team.CreateDatabase(t, settings).Id
}

func (team verificationTeam) cancel(t *testing.T, verificationID uuid.UUID) {
	t.Helper()

	response, err := team.Owner.Client.CancelVerificationWithResponse(t.Context(), verificationID)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
}

func newClaimingAgent(t *testing.T, team verificationTeam) protocolAgent {
	t.Helper()

	agent := newProtocolAgent(t, team.App, team.App.CreateVerificationAgent(t, team.Admin))
	agent.requireAcceptedHeartbeat(nil)

	return agent
}

func newClaimRequest(capacity claimedCapacity) agentclient.ClaimRequest {
	return agentclient.ClaimRequest{Capacity: agentclient.AgentCapacity{
		MaxCPU:            capacity.maxCPU,
		MaxRAMMb:          8192,
		MaxDiskGb:         capacity.maxDiskGb,
		MaxConcurrentJobs: capacity.maxConcurrentJobs,
	}}
}

func requireAssignment(
	t *testing.T,
	agent protocolAgent,
	capacity claimedCapacity,
) agentclient.VerificationAssignment {
	t.Helper()

	return requireClaimAssignment(t, agent, newClaimRequest(capacity))
}

func requireClaimAssignment(
	t *testing.T,
	agent protocolAgent,
	request agentclient.ClaimRequest,
) agentclient.VerificationAssignment {
	t.Helper()

	status, body := agent.claimVerification(request)
	require.Equal(t, http.StatusOK, status, string(body))

	var assignment agentclient.VerificationAssignment
	require.NoError(t, json.Unmarshal(body, &assignment))

	return assignment
}
