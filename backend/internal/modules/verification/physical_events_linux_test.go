package verification_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
)

// retentionAge puts a chain past the age under which retention keeps every chain.
const retentionAge = 50 * time.Hour

// completeClaimedVerification runs the only pending verification to a successful report.
func (catalog physicalCatalog) completeClaimedVerification(t *testing.T, reachedLSN string) uuid.UUID {
	t.Helper()
	agent, verificationID := catalog.streamClaimedSet(t)
	completedVerification := catalog.requireReportAccepted(t, agent, verificationID, physicalSuccessReport(reachedLSN))
	require.Equal(t, apiclient.VerificationStatusCOMPLETED, completedVerification.Status)

	return verificationID
}

// seedNewerChains adds the chain retention keeps by count and the active chain, which it never
// counts, so the chain at the start of WAL is the one it deletes.
func (catalog physicalCatalog) seedNewerChains(t *testing.T, now time.Time) {
	t.Helper()
	catalog.seedFullAt(t, physicalFullSpec{StartSegment: 10, CompletedAt: now.Add(-retentionAge + time.Hour)})
	catalog.seedFullAt(t, physicalFullSpec{StartSegment: 20, CompletedAt: now.Add(-time.Hour)})
}

// runChainRetention keeps one chain besides the active one and runs the cleaner.
func (catalog physicalCatalog) runChainRetention(t *testing.T) {
	t.Helper()
	input := catalog.newStorageListInput(t, catalog.StorageID)
	settings, err := input.Settings.AsPhysicalBackupSettings()
	require.NoError(t, err)
	settings.Retention = apiclient.PhysicalRetention{
		Policy:      apiclient.PhysicalRetentionPolicyCHAINS,
		ChainsCount: 1,
		FullBackups: nil,
	}
	require.NoError(t, input.Settings.FromPhysicalBackupSettings(settings))

	saved, err := catalog.Owner.Client.UpdateBackupConfigWithResponse(t.Context(), catalog.Database.Id, input)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, saved.StatusCode(), "%s", saved.Body)

	catalog.App.RunJobPass(t, "backups_physical_cleaner")
}

func (catalog physicalCatalog) isBackupListed(t *testing.T, backupID uuid.UUID) bool {
	t.Helper()
	for _, backup := range catalog.listPhysicalBackups(t) {
		if backup.ID == backupID {
			return true
		}
	}

	return false
}

func (catalog physicalCatalog) countRows(t *testing.T, query string) int64 {
	t.Helper()
	var count int64
	catalog.App.QuerySQL(t, &count, query, catalog.Database.Id)

	return count
}

func TestVerificationDatabaseEventsOfPhysicalBackups(t *testing.T) {
	t.Parallel()

	t.Run("keeps a finished verification with its backup when retention deletes the full it restored",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			now := catalog.App.Clock.Now().UTC().Truncate(time.Microsecond)
			oldFull := catalog.seedFullAt(t, physicalFullSpec{StartSegment: 0, CompletedAt: now.Add(-retentionAge)})
			catalog.seedNewerChains(t, now)
			catalog.startBackupVerification(t, oldFull.ID)
			verificationID := catalog.completeClaimedVerification(t, lsnAt(1))

			catalog.runChainRetention(t)

			require.False(t, catalog.isBackupListed(t, oldFull.ID))
			keptVerification := catalog.read(t, verificationID)
			assert.Equal(t, apiclient.VerificationStatusCOMPLETED, keptVerification.Status)
			assert.Equal(t, &oldFull.ID, keptVerification.BackupId)
		})

	t.Run("keeps a manual verification with its backup when a member deletes that backup", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		catalog.startBackupVerification(t, full.ID)
		verificationID := catalog.completeClaimedVerification(t, lsnAt(1))

		catalog.deleteBackup(t, full.ID)

		keptVerification := catalog.read(t, verificationID)
		assert.Equal(t, apiclient.VerificationStatusCOMPLETED, keptVerification.Status)
		assert.Equal(t, &full.ID, keptVerification.BackupId)
	})

	t.Run("keeps a WAL range verification with its moment when retention deletes that WAL", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		now := catalog.App.Clock.Now().UTC().Truncate(time.Microsecond)
		catalog.seedFullAt(t, physicalFullSpec{StartSegment: 0, CompletedAt: now.Add(-retentionAge)})
		lastTransactionAt := now.Add(-retentionAge + time.Minute)
		oldSegment := catalog.seedWal(t, physicalWalSpec{
			Segment:           1,
			ReceivedAt:        lastTransactionAt.Add(time.Minute),
			LastTransactionAt: &lastTransactionAt,
		})
		catalog.seedNewerChains(t, now)
		catalog.startWalVerification(t, oldSegment.ID)
		verificationID := catalog.completeClaimedVerification(t, lsnAt(1))

		catalog.runChainRetention(t)

		var segmentCount int64
		catalog.App.QuerySQL(
			t,
			&segmentCount,
			"SELECT count(*) FROM backups_physical_wal_segments WHERE id = ?",
			oldSegment.ID,
		)
		require.Zero(t, segmentCount)
		keptVerification := catalog.read(t, verificationID)
		assert.Equal(t, apiclient.VerificationStatusCOMPLETED, keptVerification.Status)
		assert.Nil(t, keptVerification.BackupId)
		require.NotNil(t, keptVerification.Physical)
		require.NotNil(t, keptVerification.Physical.RestoredToAt)
		assert.True(t, lastTransactionAt.Add(-time.Microsecond).Equal(*keptVerification.Physical.RestoredToAt))
	})

	t.Run("deletes the verifications with their details when the database is deleted", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		catalog.startBackupVerification(t, full.ID)
		catalog.completeClaimedVerification(t, lsnAt(1))
		require.Equal(t, int64(1), catalog.countRows(t, `SELECT count(*) FROM verification_runs_physical
			WHERE run_id IN (SELECT id FROM verification_runs WHERE database_id = ?)`))

		deleted, err := catalog.Owner.Client.DeleteDatabaseWithResponse(t.Context(), catalog.Database.Id)
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, deleted.StatusCode(), string(deleted.Body))

		assert.Zero(t, catalog.countRows(t, "SELECT count(*) FROM verification_runs WHERE database_id = ?"))
		var detailCount int64
		catalog.App.QuerySQL(t, &detailCount, `SELECT count(*) FROM verification_runs_physical p
			LEFT JOIN verification_runs r ON r.id = p.run_id WHERE r.id IS NULL`)
		assert.Zero(t, detailCount)
	})
}
