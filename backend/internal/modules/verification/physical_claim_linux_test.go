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

// seedSizedChain is a FULL of 4000 MB with 10000 MB of data and an INCREMENTAL of 500 MB on a source
// with 16 MB WAL segments, the sizes the budget scenarios of the spec name.
func (catalog physicalCatalog) seedSizedChain(t *testing.T) apptest.PhysicalIncrementalBackupSeed {
	t.Helper()
	// The first source cluster copies the segment size when the first FULL creates it.
	catalog.App.ExecuteSQL(
		t,
		"UPDATE databases_postgresql_physical SET wal_segment_size_bytes = ? WHERE database_id = ?",
		walSegmentBytes,
		catalog.Database.Id,
	)

	full := catalog.seedFull(t, catalog.at(0))
	incremental := catalog.seedIncremental(
		t,
		physicalIncrementalSpec{FullID: full.ID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
	)
	catalog.App.ExecuteSQL(
		t,
		"UPDATE backups_physical SET backup_size_mb = 4000, raw_size_mb = 10000 WHERE id = ?",
		full.ID,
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

func TestVerificationClaimBudgetOfPhysicalBackups(t *testing.T) {
	t.Parallel()

	t.Run("withholds a physical verification from an agent that cannot verify physical backups", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		catalog.seedFull(t, catalog.at(0))
		verification := catalog.startBackupVerification(t, catalog.seedFull(t, catalog.at(5)).ID)
		agent := newClaimingAgent(t, catalog.verificationTeam)

		status, body := agent.claimVerification(claimBody(100))

		require.Equal(t, http.StatusNoContent, status, string(body))
		withheldVerification := catalog.read(t, verification.Id)
		assert.Equal(t, apiclient.VerificationStatusPENDING, withheldVerification.Status)
		assert.Equal(t, verification.AttemptCount, withheldVerification.AttemptCount)
	})

	t.Run("assigns the latest moment with the budget of the formula when the agent can verify physical backups",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			catalog.seedSizedChain(t)
			catalog.seedCatalogOnlyWal(t)
			verificationID := catalog.insertAutomaticVerification(t)

			_, assignment := catalog.claimPhysical(t)

			assert.Equal(t, verificationID, assignment.VerificationID)
			assert.InDelta(t, 34434, assignment.MaxContainerDiskMb, 0)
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

	t.Run("budgets a manual verification of an incremental without WAL", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		incremental := catalog.seedSizedChain(t)
		catalog.seedCatalogOnlyWal(t)
		verification := catalog.startBackupVerification(t, incremental.ID)

		_, assignment := catalog.claimPhysical(t)

		assert.Equal(t, verification.Id, assignment.VerificationID)
		assert.InDelta(t, 31786, assignment.MaxContainerDiskMb, 0)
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
