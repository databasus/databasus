package verification_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/agentclient"
	apiclient "databasus-backend/internal/lib/apiclient"
)

// streamClaimedSet claims the only pending verification and receives its set, which records what
// the restore must reach.
func (catalog physicalCatalog) streamClaimedSet(t *testing.T) (protocolAgent, uuid.UUID) {
	t.Helper()
	agent, assignment := catalog.claimPhysical(t)
	stream := agent.streamVerification(assignment.VerificationID)
	require.Equal(t, http.StatusOK, stream.Status, string(stream.Body))

	return agent, assignment.VerificationID
}

func (catalog physicalCatalog) requireReportAccepted(
	t *testing.T,
	agent protocolAgent,
	verificationID uuid.UUID,
	report agentclient.VerificationReport,
) apiclient.VerificationDetails {
	t.Helper()
	status, body := agent.reportVerification(verificationID, report)
	require.Equal(t, http.StatusNoContent, status, string(body))

	return catalog.read(t, verificationID)
}

func TestVerificationAgentReportValidationOfPhysicalBackups(t *testing.T) {
	t.Parallel()

	t.Run("fails the verification naming both positions when replay stopped before the expected end",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			catalog.seedFull(t, catalog.at(0))
			catalog.seedWal(
				t,
				physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
			)
			catalog.seedWal(
				t,
				physicalWalSpec{Segment: 2, ReceivedAt: catalog.at(9), LastTransactionAt: new(catalog.at(8))},
			)
			catalog.insertAutomaticVerification(t)
			agent, verificationID := catalog.streamClaimedSet(t)

			failedVerification := catalog.requireReportAccepted(
				t,
				agent,
				verificationID,
				physicalSuccessReport("0/1800000"),
			)

			assert.Equal(t, apiclient.VerificationStatusFAILED, failedVerification.Status)
			require.NotNil(t, failedVerification.FailMessage)
			assert.Contains(t, *failedVerification.FailMessage, "0/1800000")
			assert.Contains(t, *failedVerification.FailMessage, lsnAt(2))
			assert.Equal(t, 1, failedVerification.AttemptCount)
		})

	t.Run("completes the verification with its details when replay reached the expected end", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		catalog.seedFull(t, catalog.at(0))
		catalog.seedWal(
			t,
			physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
		)
		catalog.seedWal(
			t,
			physicalWalSpec{Segment: 2, ReceivedAt: catalog.at(9), LastTransactionAt: new(catalog.at(8))},
		)
		catalog.insertAutomaticVerification(t)
		agent, verificationID := catalog.streamClaimedSet(t)

		completedVerification := catalog.requireReportAccepted(
			t,
			agent,
			verificationID,
			physicalSuccessReport("0/2000060"),
		)

		assert.Equal(t, apiclient.VerificationStatusCOMPLETED, completedVerification.Status)
		require.NotNil(t, completedVerification.Physical)
		assert.Equal(t, new(1), completedVerification.Physical.DatabaseCount)
		assert.Equal(
			t,
			new(apiclient.VerificationChecksumsStatusVERIFIED),
			completedVerification.Physical.ChecksumsStatus,
		)
		require.NotNil(t, completedVerification.Physical.RestoredToAt)
		assert.True(t, catalog.at(8).Add(-time.Microsecond).Equal(*completedVerification.Physical.RestoredToAt))
	})

	t.Run("expects the stop of the chosen backup and shows its completion for a set without WAL", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		catalog.seedWal(
			t,
			physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
		)
		catalog.startBackupVerification(t, full.ID)
		agent, verificationID := catalog.streamClaimedSet(t)

		completedVerification := catalog.requireReportAccepted(
			t,
			agent,
			verificationID,
			physicalSuccessReport(lsnAt(1)),
		)

		assert.Equal(t, apiclient.VerificationStatusCOMPLETED, completedVerification.Status)
		assert.Equal(t, &full.ID, completedVerification.BackupId)
		require.NotNil(t, completedVerification.Physical)
		require.NotNil(t, completedVerification.Physical.RestoredToAt)
		assert.True(t, catalog.at(0).Equal(*completedVerification.Physical.RestoredToAt))
		listed := catalog.list(t)
		require.Len(t, listed, 1)
		assert.Equal(t, &full.ID, listed[0].BackupId)
		require.NotNil(t, listed[0].Physical)
		assert.True(t, catalog.at(0).Equal(*listed[0].Physical.RestoredToAt))
	})

	t.Run("completes a WAL range verification that reached the segment of the first later transaction",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			catalog.seedFull(t, catalog.at(0))
			chosenSegment := catalog.seedWal(
				t,
				physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
			)
			catalog.seedWal(
				t,
				physicalWalSpec{Segment: 2, ReceivedAt: catalog.at(9), LastTransactionAt: new(catalog.at(8))},
			)
			pendingVerification := catalog.startWalVerification(t, chosenSegment.ID)
			restoredToAt := catalog.at(4).Add(-time.Microsecond)
			listedPending := catalog.list(t)
			require.Len(t, listedPending, 1)
			assert.Nil(t, listedPending[0].BackupId)
			require.NotNil(t, listedPending[0].Physical)
			assert.True(t, restoredToAt.Equal(*listedPending[0].Physical.RestoredToAt))
			agent, verificationID := catalog.streamClaimedSet(t)
			require.Equal(t, pendingVerification.Id, verificationID)

			completedVerification := catalog.requireReportAccepted(
				t,
				agent,
				verificationID,
				physicalSuccessReport(lsnAt(1)),
			)

			assert.Equal(t, apiclient.VerificationStatusCOMPLETED, completedVerification.Status)
			assert.Nil(t, completedVerification.BackupId)
			require.NotNil(t, completedVerification.Physical)
			assert.True(t, restoredToAt.Equal(*completedVerification.Physical.RestoredToAt))
		})

	t.Run("completes a verification of a source without checksums and says they were not checked", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		catalog.startBackupVerification(t, full.ID)
		agent, verificationID := catalog.streamClaimedSet(t)
		report := physicalSuccessReport(lsnAt(1))
		report.Physical.ChecksumsStatus = agentclient.PhysicalVerificationReportChecksumsStatusDISABLEDONSOURCE

		completedVerification := catalog.requireReportAccepted(t, agent, verificationID, report)

		assert.Equal(t, apiclient.VerificationStatusCOMPLETED, completedVerification.Status)
		require.NotNil(t, completedVerification.Physical)
		assert.Equal(
			t,
			new(apiclient.VerificationChecksumsStatusDISABLEDONSOURCE),
			completedVerification.Physical.ChecksumsStatus,
		)
	})

	t.Run("fails the attempt on the agent side when a success report has no physical summary", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		catalog.startBackupVerification(t, full.ID)
		agent, verificationID := catalog.streamClaimedSet(t)

		requeuedVerification := catalog.requireReportAccepted(
			t,
			agent,
			verificationID,
			agentclient.VerificationReport{Status: agentclient.VerificationReportStatusCOMPLETED},
		)

		assert.Equal(t, apiclient.VerificationStatusPENDING, requeuedVerification.Status)
		assert.Equal(t, 2, requeuedVerification.AttemptCount)
	})
}

func TestVerificationNotificationsOfPhysicalBackups(t *testing.T) {
	t.Parallel()

	t.Run("names the WAL range and the moment in the failure notification", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		messages := catalog.recordNotifications(t)
		catalog.seedFull(t, catalog.at(0))
		chosenSegment := catalog.seedWal(
			t,
			physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
		)
		catalog.seedWal(
			t,
			physicalWalSpec{Segment: 2, ReceivedAt: catalog.at(9), LastTransactionAt: new(catalog.at(8))},
		)
		catalog.startWalVerification(t, chosenSegment.ID)
		agent, verificationID := catalog.streamClaimedSet(t)

		catalog.requireReportAccepted(t, agent, verificationID, physicalSuccessReport("0/0"))

		select {
		case message := <-messages:
			assert.Contains(t, message, "restore set: WAL range")
			assert.Contains(t, message, "restored to: "+catalog.at(4).Add(-time.Microsecond).Format(time.RFC3339Nano))
			assert.Contains(t, message, "WAL replay stopped")
		case <-time.After(30 * time.Second):
			require.FailNow(t, "no notification arrived")
		}
	})
}

// recordNotifications links the notifier in the catalog: the inserted database has no password, so
// saving it through the API is refused.
func (catalog physicalCatalog) recordNotifications(t *testing.T) <-chan string {
	t.Helper()
	messages, notifierID := createRecordingNotifier(t, catalog.verificationTeam)
	catalog.App.ExecuteSQL(
		t,
		"INSERT INTO databases_notifiers (database_id, notifier_id) VALUES (?, ?)",
		catalog.Database.Id,
		notifierID,
	)

	return messages
}
