package verification_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/lib/agentclient"
	apiclient "databasus-backend/internal/lib/apiclient"
)

type fullBackupSizes struct {
	storedMb     float64
	rawMb        float64
	segmentBytes int
}

func (catalog physicalCatalog) seedSizedFull(t *testing.T, sizes fullBackupSizes) uuid.UUID {
	t.Helper()

	// The first source cluster copies the segment size when the first FULL creates it.
	catalog.App.ExecuteSQL(
		t,
		"UPDATE databases_postgresql_physical SET wal_segment_size_bytes = ? WHERE database_id = ?",
		sizes.segmentBytes,
		catalog.Database.Id,
	)

	full := catalog.seedFull(t, catalog.at(0))
	catalog.App.ExecuteSQL(
		t,
		"UPDATE backups_physical SET backup_size_mb = ?, raw_size_mb = ? WHERE id = ?",
		sizes.storedMb,
		sizes.rawMb,
		full.ID,
	)

	return full.ID
}

func (catalog physicalCatalog) seedSizedChain(t *testing.T) apptest.PhysicalIncrementalBackupSeed {
	t.Helper()
	fullID := catalog.seedSizedFull(t, fullBackupSizes{storedMb: 4000, rawMb: 10000, segmentBytes: walSegmentBytes})
	incremental := catalog.seedIncremental(
		t,
		physicalIncrementalSpec{FullID: fullID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
	)
	catalog.App.ExecuteSQL(t, "UPDATE backups_physical SET backup_size_mb = 500 WHERE id = ?", incremental.ID)

	return incremental
}

// seedCatalogOnlyWal records 64 WAL segments of 300 MB in total after the sized chain. Claim reads
// only the catalog, so the segments have no stored files.
func (catalog physicalCatalog) seedCatalogOnlyWal(t *testing.T) {
	t.Helper()
	for segment := 2; segment < 66; segment++ {
		receivedAt := catalog.at(10 + segment)
		catalog.App.InsertPhysicalWalSegment(t, apptest.PhysicalWalSegmentSeed{
			DatabaseID:        catalog.Database.Id,
			StorageID:         catalog.StorageID,
			TimelineID:        1,
			FileName:          new(uuid.NewString() + ".zst"),
			WalFilename:       fmt.Sprintf("0000000100000000%08X", segment),
			StartLSN:          lsnAt(segment),
			EndLSN:            lsnAt(segment + 1),
			CompressedSizeMb:  300.0 / 64,
			ReceivedAt:        receivedAt,
			LastTransactionAt: new(receivedAt.Add(-time.Microsecond)),
		})
	}
}

func (catalog physicalCatalog) requireClaimWithheld(
	t *testing.T,
	agent protocolAgent,
	request agentclient.ClaimRequest,
	pending apiclient.VerificationDetails,
) {
	t.Helper()

	status, body := agent.claimVerification(request)

	require.Equal(t, http.StatusNoContent, status, string(body))

	current := catalog.read(t, pending.Id)
	assert.Equal(t, apiclient.VerificationStatusPENDING, current.Status)
	assert.Equal(t, pending.AttemptCount, current.AttemptCount)
}

func (catalog physicalCatalog) requireClaimFailsWithoutRetry(
	t *testing.T,
	verificationID uuid.UUID,
	expectedMessage string,
) {
	t.Helper()
	agent := newClaimingAgent(t, catalog.verificationTeam)

	status, body := agent.claimVerification(newPhysicalClaimRequest(100))

	require.Equal(t, http.StatusNoContent, status, string(body))
	failedVerification := catalog.read(t, verificationID)
	assert.Equal(t, apiclient.VerificationStatusFAILED, failedVerification.Status)
	assert.Equal(t, 1, failedVerification.AttemptCount)
	assert.Equal(t, &expectedMessage, failedVerification.FailMessage)
}

func (catalog physicalCatalog) startSizedFullVerification(t *testing.T) apiclient.Verification {
	t.Helper()
	fullID := catalog.seedSizedFull(t, fullBackupSizes{storedMb: 500.5, rawMb: 1684, segmentBytes: walSegmentBytes})
	return catalog.startBackupVerification(t, fullID)
}

func (catalog physicalCatalog) startFullWithWalRange(t *testing.T, bounds physicalWalBounds) apiclient.Verification {
	t.Helper()
	fullID := catalog.seedSizedFull(t, fullBackupSizes{storedMb: 4000, rawMb: 10000, segmentBytes: walSegmentBytes})
	catalog.App.ExecuteSQL(
		t,
		"UPDATE backups_physical SET start_lsn = ?, stop_lsn = ? WHERE id = ?",
		bounds.start,
		bounds.stop,
		fullID,
	)

	return catalog.startBackupVerification(t, fullID)
}

type physicalWalBounds struct {
	start string
	stop  string
}

func TestVerificationClaimBudgetOfPhysicalBackups(t *testing.T) {
	t.Parallel()

	// #968 starts one byte before a segment boundary and ends exactly on another.
	t.Run("counts both WAL copies when a full is verified alone", func(t *testing.T) {
		t.Parallel()
		catalog := newPhysicalCatalog(t)
		catalog.startFullWithWalRange(t, physicalWalBounds{start: "0/FFFFFF", stop: "1/0"})

		assignment := requireClaimAssignment(
			t,
			newClaimingAgent(t, catalog.verificationTeam),
			newPhysicalClaimRequest(64),
		)

		assert.InDelta(t, 4000, assignment.BackupSizeMb, 0)
		assert.InDelta(t, 37728, assignment.MaxContainerDiskMb, 0)
	})

	t.Run("keeps the verification pending when both WAL copies exceed free disk", func(t *testing.T) {
		t.Parallel()
		catalog := newPhysicalCatalog(t)
		verification := catalog.startFullWithWalRange(t, physicalWalBounds{start: "0/FFFFFF", stop: "1/0"})
		agent := newClaimingAgent(t, catalog.verificationTeam)

		status, body := agent.claimVerification(newPhysicalClaimRequest(32))

		require.Equal(t, http.StatusNoContent, status, string(body))
		pending := catalog.read(t, verification.Id)
		assert.Equal(t, apiclient.VerificationStatusPENDING, pending.Status)
		assert.Equal(t, verification.AttemptCount, pending.AttemptCount)
	})

	for shortfall, name := range []string{"assigns the staged restore when disk space exactly matches the estimate", "leaves the staged restore pending when disk space is one MiB short"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			team := newVerificationTeam(t)
			catalog := newPhysicalCatalogForTeam(t, addPhysicalDatabase(t, team.Team))
			agent := newClaimingAgent(t, team)
			sizes := backupSizes{archiveMb: 1000, databaseMb: float64(15290 + shortfall), indexSizesMb: "{}"}
			team.startSizedVerification(t, sizes)

			logical := requireClaimAssignment(t, agent, claimBody(24))

			require.InDelta(t, 17826+shortfall, logical.MaxContainerDiskMb, 0)

			catalog.seedSizedChain(t)
			catalog.seedCatalogOnlyWal(t)
			pending := catalog.read(t, catalog.insertAutomaticVerification(t))
			request := newPhysicalClaimRequest(40)

			if shortfall != 0 {
				request.CanUseStagedPhysicalRestore = new(true)

				catalog.requireClaimWithheld(t, agent, request, pending)

				return
			}

			catalog.requireClaimWithheld(t, agent, request, pending)

			request.CanUseStagedPhysicalRestore = new(false)

			catalog.requireClaimWithheld(t, agent, request, pending)

			request.CanUseStagedPhysicalRestore = new(true)

			physical := requireClaimAssignment(t, agent, request)

			assert.InDelta(t, 23134, physical.MaxContainerDiskMb, 0)
		})
	}

	t.Run("uses the entire remainder when the WAL range is empty", func(t *testing.T) {
		t.Parallel()
		team := newVerificationTeam(t)
		catalog := newPhysicalCatalogForTeam(t, addPhysicalDatabase(t, team.Team))
		agent := newClaimingAgent(t, team)
		team.startSizedVerification(t, backupSizes{archiveMb: 1000, databaseMb: 13000, indexSizesMb: "{}"})
		logical := requireClaimAssignment(t, agent, claimBody(24))
		require.InDelta(t, 15536, logical.MaxContainerDiskMb, 0)
		catalog.startFullWithWalRange(t, physicalWalBounds{start: lsnAt(1), stop: lsnAt(1)})

		physical := requireClaimAssignment(t, agent, newPhysicalClaimRequest(64))

		assert.InDelta(t, 50000, physical.MaxContainerDiskMb, 0)
	})

	t.Run("counts only the last range twice with unequal ranges and 32 MiB segments", func(t *testing.T) {
		t.Parallel()
		catalog := newPhysicalCatalog(t)
		fullID := catalog.seedSizedFull(t, fullBackupSizes{storedMb: 4000, rawMb: 10000, segmentBytes: 32 << 20})
		catalog.App.ExecuteSQL(t, "UPDATE backups_physical SET stop_lsn = ? WHERE id = ?", lsnAt(4), fullID)
		first := catalog.seedIncremental(
			t,
			physicalIncrementalSpec{FullID: fullID, Segment: 4, CompletedAt: catalog.at(10)},
		)
		last := catalog.seedIncremental(
			t,
			physicalIncrementalSpec{FullID: fullID, ParentID: &first.ID, Segment: 6, CompletedAt: catalog.at(20)},
		)
		catalog.App.ExecuteSQL(
			t,
			"UPDATE backups_physical SET backup_size_mb = 500, stop_lsn = ? WHERE id = ?",
			lsnAt(6),
			first.ID,
		)
		catalog.App.ExecuteSQL(
			t,
			"UPDATE backups_physical SET backup_size_mb = 500, stop_lsn = ? WHERE id = ?",
			lsnAt(12),
			last.ID,
		)
		catalog.startBackupVerification(t, last.ID)

		assignment := requireClaimAssignment(
			t,
			newClaimingAgent(t, catalog.verificationTeam),
			newPhysicalClaimRequest(40),
		)

		assert.InDelta(t, 34324, assignment.MaxContainerDiskMb, 0)
	})

	// #967: a 5937 MiB estimate stopped the restore even after increasing capacity.
	t.Run("assigns the full estimate when it exceeds the 5120 MiB share", func(t *testing.T) {
		t.Parallel()
		catalog := newPhysicalCatalog(t)
		catalog.startSizedFullVerification(t)
		agent := newClaimingAgent(t, catalog.verificationTeam)

		assignment := requireClaimAssignment(t, agent, newPhysicalClaimRequest(10))

		assert.InDelta(t, 5937, assignment.MaxContainerDiskMb, 0)
	})

	for _, diskGb := range []int{10, 24} {
		t.Run(fmt.Sprintf("allocates the entire disk with one verification and %d GiB", diskGb), func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			catalog.startSizedFullVerification(t)
			agent := newClaimingAgent(t, catalog.verificationTeam)
			request := newPhysicalClaimRequest(diskGb)
			request.Capacity.MaxConcurrentJobs = 1
			assignment := requireClaimAssignment(t, agent, request)

			assert.InDelta(t, float64(diskGb*1024), assignment.MaxContainerDiskMb, 0)
		})
	}

	for _, target := range []struct {
		name     string
		isLatest bool
		budgetMb float64
	}{
		{"counts both sources of WAL when restoring the latest moment", true, 34482},
		{"counts only embedded WAL when restoring a chosen incremental", false, 31834},
	} {
		t.Run(target.name, func(t *testing.T) {
			t.Parallel()
			catalog := newPhysicalCatalog(t)
			incremental := catalog.seedSizedChain(t)
			catalog.seedCatalogOnlyWal(t)
			if target.isLatest {
				catalog.insertAutomaticVerification(t)
			} else {
				catalog.startBackupVerification(t, incremental.ID)
			}

			assignment := requireClaimAssignment(
				t,
				newClaimingAgent(t, catalog.verificationTeam),
				newPhysicalClaimRequest(40),
			)

			assert.InDelta(t, target.budgetMb, assignment.MaxContainerDiskMb, 0)
		})
	}

	t.Run("uses the remaining disk after a logical assignment and releases it after failure", func(t *testing.T) {
		t.Parallel()
		team := newVerificationTeam(t)
		catalog := newPhysicalCatalogForTeam(t, addPhysicalDatabase(t, team.Team))
		agent := newClaimingAgent(t, team)
		team.startSizedVerification(t, backupSizes{archiveMb: 1000, databaseMb: 12464, indexSizesMb: "{}"})
		logical := requireClaimAssignment(t, agent, claimBody(24))
		require.InDelta(t, 15000, logical.MaxContainerDiskMb, 0)
		catalog.startSizedFullVerification(t)

		physical := requireClaimAssignment(t, agent, newPhysicalClaimRequest(24))
		require.InDelta(t, 9576, physical.MaxContainerDiskMb, 0)

		status, body := agent.reportVerification(
			logical.VerificationID,
			agentclient.VerificationReport{
				Status:            "FAILED",
				PgRestoreExitCode: new(1),
				FailMessage:       new("archive rejected"),
			},
		)
		require.Equal(t, http.StatusNoContent, status, string(body))
		team.startSizedVerification(t, backupSizes{archiveMb: 1000, databaseMb: 12464, indexSizesMb: "{}"})
		next := requireClaimAssignment(t, agent, claimBody(24))
		assert.InDelta(t, 15000, next.MaxContainerDiskMb, 0)
	})

	t.Run("allocates only the unreserved disk when the physical data size is unknown", func(t *testing.T) {
		t.Parallel()
		team := newVerificationTeam(t)
		catalog := newPhysicalCatalogForTeam(t, addPhysicalDatabase(t, team.Team))
		agent := newClaimingAgent(t, team)
		team.startSizedVerification(t, backupSizes{archiveMb: 1000, databaseMb: 12464, indexSizesMb: "{}"})
		logical := requireClaimAssignment(t, agent, claimBody(24))
		require.InDelta(t, 15000, logical.MaxContainerDiskMb, 0)
		full := catalog.startSizedFullVerification(t)
		require.NotNil(t, full.BackupId)
		team.App.ExecuteSQL(t, "UPDATE backups_physical SET raw_size_mb = NULL WHERE id = ?", *full.BackupId)

		status, body := agent.claimVerification(newPhysicalClaimRequest(14))
		require.Equal(t, http.StatusNoContent, status, string(body))
		assignment := requireClaimAssignment(t, agent, newPhysicalClaimRequest(24))

		assert.InDelta(t, 9576, assignment.MaxContainerDiskMb, 0)
	})

	t.Run("withholds a logical verification until a physical reservation is released by requeue", func(t *testing.T) {
		t.Parallel()
		team := newVerificationTeam(t)
		catalog := newPhysicalCatalogForTeam(t, addPhysicalDatabase(t, team.Team))
		agent := newClaimingAgent(t, team)
		catalog.startSizedFullVerification(t)
		physical := requireClaimAssignment(t, agent, newPhysicalClaimRequest(24))
		require.InDelta(t, 12288, physical.MaxContainerDiskMb, 0)
		waiting := team.startSizedVerification(t, backupSizes{archiveMb: 1000, databaseMb: 10464, indexSizesMb: "{}"})

		for _, diskGb := range []int{12, 10, 24} {
			status, body := agent.claimVerification(claimBody(diskGb))
			require.Equal(t, http.StatusNoContent, status, string(body))
		}
		pending := team.read(t, waiting.Id)
		require.Equal(t, apiclient.VerificationStatusPENDING, pending.Status)
		assert.Equal(t, waiting.AttemptCount, pending.AttemptCount)

		status, body := agent.reportVerification(
			physical.VerificationID,
			agentclient.VerificationReport{Status: "FAILED", FailMessage: new("container unavailable")},
		)
		require.Equal(t, http.StatusNoContent, status, string(body))
		require.Equal(t, apiclient.VerificationStatusPENDING, team.read(t, physical.VerificationID).Status)
		next := requireClaimAssignment(t, agent, claimBody(24))
		assert.Equal(t, waiting.Id, next.VerificationID)
		assert.InDelta(t, 13000, next.MaxContainerDiskMb, 0)
	})

	t.Run("withholds a physical verification from an agent that cannot verify physical backups", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		catalog.seedFull(t, catalog.at(0))
		verification := catalog.startBackupVerification(t, catalog.seedFull(t, catalog.at(5)).ID)
		agent := newClaimingAgent(t, catalog.verificationTeam)

		pending := catalog.read(t, verification.Id)

		for _, staged := range []*bool{nil, new(true)} {
			request := claimBody(100)
			request.CanUseStagedPhysicalRestore = staged

			catalog.requireClaimWithheld(t, agent, request, pending)
		}
	})

	t.Run("assigns the latest moment with a disk share when the agent can verify physical backups",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			catalog.seedSizedChain(t)
			catalog.seedCatalogOnlyWal(t)
			verificationID := catalog.insertAutomaticVerification(t)

			_, assignment := catalog.claimPhysical(t)

			assert.Equal(t, verificationID, assignment.VerificationID)
			assert.InDelta(t, 51200, assignment.MaxContainerDiskMb, 0)
			assert.InDelta(t, 4800, assignment.BackupSizeMb, 1e-9)
			assert.Equal(t, 1, assignment.ParallelJobs)
			assert.Nil(t, assignment.BackupID)
			assert.Nil(t, assignment.TargetTime)
			assert.Equal(t, "POSTGRES_PHYSICAL", assignment.Database.Type)
			assert.Nil(t, assignment.Database.PostgresqlLogical)
			assert.Equal(
				t,
				&agentclient.AssignedPostgresqlPhysical{Version: "17", Username: "postgres"},
				assignment.Database.PostgresqlPhysical,
			)
			assert.Equal(t, apiclient.VerificationStatusRUNNING, catalog.read(t, verificationID).Status)
		})

	t.Run("budgets a manual verification of an incremental without archived WAL", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		incremental := catalog.seedSizedChain(t)
		catalog.seedCatalogOnlyWal(t)
		verification := catalog.startBackupVerification(t, incremental.ID)

		_, assignment := catalog.claimPhysical(t)

		assert.Equal(t, verification.Id, assignment.VerificationID)
		assert.InDelta(t, 51200, assignment.MaxContainerDiskMb, 0)
		assert.InDelta(t, 4500, assignment.BackupSizeMb, 0)
		assert.Equal(t, &incremental.ID, assignment.BackupID)
	})

	t.Run("budgets the whole free disk when the data size of the full is unknown", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		incremental := catalog.seedSizedChain(t)
		catalog.App.ExecuteSQL(
			t,
			"UPDATE backups_physical SET raw_size_mb = NULL WHERE id = ?",
			incremental.RootFullBackupID,
		)
		catalog.insertAutomaticVerification(t)

		_, assignment := catalog.claimPhysical(t)

		assert.InDelta(t, 100*1024, assignment.MaxContainerDiskMb, 0)
	})

	t.Run("budgets the whole free disk when the compressed size of the full is unknown", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		incremental := catalog.seedSizedChain(t)
		catalog.App.ExecuteSQL(
			t,
			"UPDATE backups_physical SET backup_size_mb = NULL WHERE id = ?",
			incremental.RootFullBackupID,
		)
		catalog.insertAutomaticVerification(t)

		_, assignment := catalog.claimPhysical(t)

		assert.InDelta(t, 100*1024, assignment.MaxContainerDiskMb, 0)
	})

	t.Run("withholds the verification and keeps its attempts when the budget exceeds the free disk",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			catalog.seedSizedChain(t)
			catalog.seedCatalogOnlyWal(t)
			verificationID := catalog.insertAutomaticVerification(t)
			agent := newClaimingAgent(t, catalog.verificationTeam)

			status, body := agent.claimVerification(newPhysicalClaimRequest(29))

			require.Equal(t, http.StatusNoContent, status, string(body))
			withheldVerification := catalog.read(t, verificationID)
			assert.Equal(t, apiclient.VerificationStatusPENDING, withheldVerification.Status)
			assert.Equal(t, 1, withheldVerification.AttemptCount)
		})

	t.Run("fails without retry when the only full is deleted before claim", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		verificationID := catalog.insertAutomaticVerification(t)
		catalog.deleteBackup(t, full.ID)

		catalog.requireClaimFailsWithoutRetry(t, verificationID, "the database has no restorable backup")
	})

	t.Run("fails without retry when the chain of the chosen incremental is deleted before claim", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		incremental := catalog.seedIncremental(
			t,
			physicalIncrementalSpec{FullID: full.ID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
		)
		catalog.seedFull(t, catalog.at(20))
		verification := catalog.startBackupVerification(t, incremental.ID)
		catalog.deleteBackup(t, full.ID)

		catalog.requireClaimFailsWithoutRetry(t, verification.Id, "the chosen backup is no longer available")
	})

	t.Run("fails without retry when the full under the moment of a WAL range is deleted before claim",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			full := catalog.seedFull(t, catalog.at(0))
			segment := catalog.seedWal(
				t,
				physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
			)
			verification := catalog.startWalVerification(t, segment.ID)
			catalog.deleteBackup(t, full.ID)

			catalog.requireClaimFailsWithoutRetry(t, verification.Id, "the chosen WAL is no longer restorable")
		})

	t.Run("assigns the fixed moment of a WAL range as the target time", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		catalog.seedFull(t, catalog.at(0))
		segment := catalog.seedWal(
			t,
			physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
		)
		verification := catalog.startWalVerification(t, segment.ID)

		_, assignment := catalog.claimPhysical(t)

		assert.Equal(t, verification.Id, assignment.VerificationID)
		assert.Nil(t, assignment.BackupID)
		require.NotNil(t, assignment.TargetTime)
		assert.True(t, catalog.at(4).Add(-time.Microsecond).Equal(*assignment.TargetTime))
	})
}
