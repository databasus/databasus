package verification_test

import (
	"archive/tar"
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/lib/agentclient"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func (catalog physicalCatalog) requireStreamGone(
	t *testing.T,
	agent protocolAgent,
	verificationID uuid.UUID,
	expectedMessage string,
) {
	t.Helper()
	stream := agent.streamVerification(verificationID)

	requireAgentProblem(
		t,
		stream,
		agentclient.Problem{Status: http.StatusGone, Code: agentclient.ProblemCodeVerificationGone},
	)
	failedVerification := catalog.read(t, verificationID)
	assert.Equal(t, apiclient.VerificationStatusFAILED, failedVerification.Status)
	assert.Equal(t, 1, failedVerification.AttemptCount)
	assert.Equal(t, &expectedMessage, failedVerification.FailMessage)
}

func (catalog physicalCatalog) requireRestoredToAt(t *testing.T, verificationID uuid.UUID, expected time.Time) {
	t.Helper()
	physical := catalog.read(t, verificationID).Physical
	require.NotNil(t, physical)
	require.NotNil(t, physical.RestoredToAt)
	assert.True(
		t,
		expected.Equal(*physical.RestoredToAt),
		"restored to %s, expected %s",
		physical.RestoredToAt,
		expected,
	)
}

func requireStreamedSet(t *testing.T, stream agentResponse, content restoreSetContent) {
	t.Helper()
	require.Equal(t, http.StatusOK, stream.Status, string(stream.Body))
	requireRestoreSet(t, readTarEntries(t, stream.Body), content)
}

func TestVerificationBackupStreamOfPhysicalBackups(t *testing.T) {
	t.Parallel()

	t.Run("streams the full, the incremental and the WAL after it for the latest moment", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		incremental := catalog.seedIncremental(
			t,
			physicalIncrementalSpec{FullID: full.ID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
		)
		catalog.seedWal(
			t,
			physicalWalSpec{Segment: 2, ReceivedAt: catalog.at(12), LastTransactionAt: new(catalog.at(11))},
		)
		catalog.seedWal(
			t,
			physicalWalSpec{Segment: 3, ReceivedAt: catalog.at(14), LastTransactionAt: new(catalog.at(13))},
		)
		catalog.insertAutomaticVerification(t)
		agent, assignment := catalog.claimPhysical(t)

		stream := agent.streamVerification(assignment.VerificationID)

		requireStreamedSet(t, stream, restoreSetContent{
			FullID:         full.ID,
			IncrementalIDs: []uuid.UUID{incremental.ID},
			WalSegments:    []int{2, 3},
		})
		catalog.requireRestoredToAt(t, assignment.VerificationID, catalog.at(13).Add(-time.Microsecond))
	})

	t.Run("streams an incremental completed after the automatic verification was created", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		catalog.insertAutomaticVerification(t)
		agent, assignment := catalog.claimPhysical(t)
		incremental := catalog.seedIncremental(
			t,
			physicalIncrementalSpec{FullID: full.ID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
		)

		stream := agent.streamVerification(assignment.VerificationID)

		requireStreamedSet(t, stream, restoreSetContent{
			FullID:         full.ID,
			IncrementalIDs: []uuid.UUID{incremental.ID},
			WalSegments:    nil,
		})
	})

	t.Run("streams the chosen incremental without later backups and WAL", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		first := catalog.seedIncremental(
			t,
			physicalIncrementalSpec{FullID: full.ID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
		)
		catalog.seedIncremental(
			t,
			physicalIncrementalSpec{FullID: full.ID, ParentID: &first.ID, Segment: 2, CompletedAt: catalog.at(20)},
		)
		catalog.seedWal(
			t,
			physicalWalSpec{Segment: 3, ReceivedAt: catalog.at(22), LastTransactionAt: new(catalog.at(21))},
		)
		catalog.startBackupVerification(t, first.ID)
		agent, assignment := catalog.claimPhysical(t)

		stream := agent.streamVerification(assignment.VerificationID)

		requireStreamedSet(t, stream, restoreSetContent{
			FullID:         full.ID,
			IncrementalIDs: []uuid.UUID{first.ID},
			WalSegments:    nil,
		})
		catalog.requireRestoredToAt(t, assignment.VerificationID, catalog.at(10))
	})

	t.Run("keeps an incremental completed after a manual verification of the full out of its set", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		catalog.startBackupVerification(t, full.ID)
		catalog.seedIncremental(
			t,
			physicalIncrementalSpec{FullID: full.ID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
		)
		agent, assignment := catalog.claimPhysical(t)

		stream := agent.streamVerification(assignment.VerificationID)

		requireStreamedSet(t, stream, restoreSetContent{FullID: full.ID, IncrementalIDs: nil, WalSegments: nil})
		catalog.requireRestoredToAt(t, assignment.VerificationID, catalog.at(0))
	})

	t.Run("streams the chain and the WAL after it and keeps the moment fixed at the start", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		incremental := catalog.seedIncremental(
			t,
			physicalIncrementalSpec{FullID: full.ID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
		)
		chosenSegment := catalog.seedWal(
			t,
			physicalWalSpec{Segment: 2, ReceivedAt: catalog.at(13), LastTransactionAt: new(catalog.at(12))},
		)
		catalog.startWalVerification(t, chosenSegment.ID)
		catalog.seedWal(
			t,
			physicalWalSpec{Segment: 3, ReceivedAt: catalog.at(16), LastTransactionAt: new(catalog.at(15))},
		)
		agent, assignment := catalog.claimPhysical(t)

		stream := agent.streamVerification(assignment.VerificationID)

		requireStreamedSet(t, stream, restoreSetContent{
			FullID:         full.ID,
			IncrementalIDs: []uuid.UUID{incremental.ID},
			WalSegments:    []int{2, 3},
		})
		catalog.requireRestoredToAt(t, assignment.VerificationID, catalog.at(12).Add(-time.Microsecond))
	})

	t.Run("streams the first incremental without the second for a WAL range between them", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		first := catalog.seedIncremental(
			t,
			physicalIncrementalSpec{FullID: full.ID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
		)
		chosenSegment := catalog.seedWal(
			t,
			physicalWalSpec{Segment: 2, ReceivedAt: catalog.at(13), LastTransactionAt: new(catalog.at(12))},
		)
		catalog.seedIncremental(
			t,
			physicalIncrementalSpec{FullID: full.ID, ParentID: &first.ID, Segment: 3, CompletedAt: catalog.at(20)},
		)
		catalog.startWalVerification(t, chosenSegment.ID)
		agent, assignment := catalog.claimPhysical(t)

		stream := agent.streamVerification(assignment.VerificationID)

		requireStreamedSet(t, stream, restoreSetContent{
			FullID:         full.ID,
			IncrementalIDs: []uuid.UUID{first.ID},
			WalSegments:    []int{2},
		})
		catalog.requireRestoredToAt(t, assignment.VerificationID, catalog.at(12).Add(-time.Microsecond))
	})

	t.Run("streams the chain without WAL for a range without transactions and none after it", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		quietSegment := catalog.seedWal(
			t,
			physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: nil},
		)
		catalog.startWalVerification(t, quietSegment.ID)
		agent, assignment := catalog.claimPhysical(t)

		stream := agent.streamVerification(assignment.VerificationID)

		requireStreamedSet(t, stream, restoreSetContent{FullID: full.ID, IncrementalIDs: nil, WalSegments: nil})
		catalog.requireRestoredToAt(t, assignment.VerificationID, catalog.at(0))
	})

	t.Run("streams the WAL for a range without transactions followed by WAL with transactions", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		quietSegment := catalog.seedWal(
			t,
			physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: nil},
		)
		catalog.seedWal(
			t,
			physicalWalSpec{Segment: 2, ReceivedAt: catalog.at(9), LastTransactionAt: new(catalog.at(8))},
		)
		catalog.startWalVerification(t, quietSegment.ID)
		agent, assignment := catalog.claimPhysical(t)

		stream := agent.streamVerification(assignment.VerificationID)

		require.Equal(t, http.StatusOK, stream.Status, string(stream.Body))
		entries := readTarEntries(t, stream.Body)
		assert.Equal(t, full.ID.String(), entries["full/backup_manifest"])
		assert.Contains(t, entries, "wal/000000010000000000000001.zst")
		catalog.requireRestoredToAt(t, assignment.VerificationID, catalog.at(0))
	})

	t.Run("fails without retry when the WAL before the moment loses its copies after claim", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		catalog.seedFull(t, catalog.at(0))
		lostSegment := catalog.seedWal(
			t,
			physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
		)
		chosenSegment := catalog.seedWal(
			t,
			physicalWalSpec{Segment: 2, ReceivedAt: catalog.at(9), LastTransactionAt: new(catalog.at(8))},
		)
		catalog.startWalVerification(t, chosenSegment.ID)
		agent, assignment := catalog.claimPhysical(t)
		catalog.App.ExecuteSQL(
			t,
			"DELETE FROM backups_physical_wal_segment_copies WHERE wal_segment_id = ?",
			lostSegment.ID,
		)

		catalog.requireStreamGone(t, agent, assignment.VerificationID, "the chosen WAL is no longer restorable")
	})

	t.Run("fails without retry when the chosen full is deleted after claim", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		catalog.startBackupVerification(t, full.ID)
		agent, assignment := catalog.claimPhysical(t)
		catalog.deleteBackup(t, full.ID)

		catalog.requireStreamGone(t, agent, assignment.VerificationID, "the chosen backup is no longer available")
	})

	t.Run(
		"fails without retry when the full under the chosen incremental is deleted after claim while a newer chain stays",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			full := catalog.seedFull(t, catalog.at(0))
			incremental := catalog.seedIncremental(
				t,
				physicalIncrementalSpec{FullID: full.ID, ParentID: nil, Segment: 1, CompletedAt: catalog.at(10)},
			)
			catalog.seedFullAt(t, physicalFullSpec{StartSegment: 10, CompletedAt: catalog.at(20)})
			catalog.startBackupVerification(t, incremental.ID)
			agent, assignment := catalog.claimPhysical(t)
			catalog.deleteBackup(t, full.ID)

			catalog.requireStreamGone(t, agent, assignment.VerificationID, "the chosen backup is no longer available")
		},
	)

	t.Run(
		"fails without retry when the full under the moment of a WAL range is deleted after claim while a newer chain stays",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			olderFull := catalog.seedFull(t, catalog.at(0))
			chosenSegment := catalog.seedWal(
				t,
				physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
			)
			catalog.seedFullAt(t, physicalFullSpec{StartSegment: 10, CompletedAt: catalog.at(20)})
			catalog.startWalVerification(t, chosenSegment.ID)
			agent, assignment := catalog.claimPhysical(t)
			catalog.deleteBackup(t, olderFull.ID)

			catalog.requireStreamGone(t, agent, assignment.VerificationID, "the chosen WAL is no longer restorable")
		},
	)

	t.Run("fails without retry when the only full is deleted after claim", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		catalog.insertAutomaticVerification(t)
		agent, assignment := catalog.claimPhysical(t)
		catalog.deleteBackup(t, full.ID)

		catalog.requireStreamGone(t, agent, assignment.VerificationID, "the database has no restorable backup")
	})

	t.Run("refuses a config without the storage of the set while it streams and finishes the stream",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			secondStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.Workspace.Id)
			bothStorages := catalog.newStorageListInput(t, catalog.StorageID, secondStorageID)
			saved, err := catalog.Owner.Client.UpdateBackupConfigWithResponse(
				t.Context(),
				catalog.Database.Id,
				bothStorages,
			)
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, saved.StatusCode(), "%s", saved.Body)
			full := catalog.seedLargeFull(t)
			catalog.startBackupVerification(t, full.ID)
			agent, assignment := catalog.claimPhysical(t)

			response, err := agent.app.NewAgentClient(t, agent.credentials).
				StreamVerificationBackup(t.Context(), agent.credentials.Agent.ID, assignment.VerificationID)
			require.NoError(t, err)
			defer func() { _ = response.Body.Close() }()
			require.Equal(t, http.StatusOK, response.StatusCode)

			refused, err := catalog.Owner.Client.UpdateBackupConfigWithResponse(
				t.Context(),
				catalog.Database.Id,
				catalog.newStorageListInput(t, secondStorageID),
			)
			require.NoError(t, err)
			require.Equal(t, http.StatusConflict, refused.StatusCode(), "%s", refused.Body)
			require.NotNil(t, refused.ApplicationproblemJSON409)
			assert.Equal(t, apiclient.ProblemCodeInUse, refused.ApplicationproblemJSON409.Code)

			body, err := io.ReadAll(response.Body)
			require.NoError(t, err)
			requireRestoreSet(t, readTarEntries(t, body), restoreSetContent{FullID: full.ID})
			assert.Len(t, apptest.GetBackupConfig(t, catalog.Owner, catalog.Database.Id).Storages, 2)
		})

	t.Run("fails the attempt on the agent side when an artifact of the set is lost and streams a fresh set next",
		func(t *testing.T) {
			t.Parallel()

			catalog := newPhysicalCatalog(t)
			full := catalog.seedFull(t, catalog.at(0))
			lostSegment := catalog.seedWal(
				t,
				physicalWalSpec{Segment: 1, ReceivedAt: catalog.at(5), LastTransactionAt: new(catalog.at(4))},
			)
			require.NoError(t, os.Remove(catalog.App.GetLocalStorageFilePath(*lostSegment.FileName)))
			verificationID := catalog.insertAutomaticVerification(t)
			agent, assignment := catalog.claimPhysical(t)

			require.False(t, agent.isStreamComplete(assignment.VerificationID))
			status, body := agent.reportVerification(assignment.VerificationID, agentclient.VerificationReport{
				Status:      agentclient.VerificationReportStatusFAILED,
				FailMessage: new("the restore set stream broke"),
			})
			require.Equal(t, http.StatusNoContent, status, string(body))
			requeued := catalog.read(t, verificationID)
			assert.Equal(t, apiclient.VerificationStatusPENDING, requeued.Status)
			assert.Equal(t, 2, requeued.AttemptCount)

			catalog.App.ExecuteSQL(
				t,
				"DELETE FROM backups_physical_wal_segment_copies WHERE wal_segment_id = ?",
				lostSegment.ID,
			)
			status, body = agent.claimVerification(newPhysicalClaimRequest(100))
			require.Equal(t, http.StatusOK, status, string(body))
			stream := agent.streamVerification(verificationID)

			requireStreamedSet(t, stream, restoreSetContent{FullID: full.ID, IncrementalIDs: nil, WalSegments: nil})
		})

	t.Run("accepts the success report after retention deletes the full the agent already received", func(t *testing.T) {
		t.Parallel()

		catalog := newPhysicalCatalog(t)
		full := catalog.seedFull(t, catalog.at(0))
		catalog.insertAutomaticVerification(t)
		agent, assignment := catalog.claimPhysical(t)
		requireStreamedSet(
			t,
			agent.streamVerification(assignment.VerificationID),
			restoreSetContent{FullID: full.ID, IncrementalIDs: nil, WalSegments: nil},
		)
		catalog.deleteBackup(t, full.ID)

		status, body := agent.reportVerification(assignment.VerificationID, physicalSuccessReport(lsnAt(1)))

		require.Equal(t, http.StatusNoContent, status, string(body))
		assert.Equal(t, apiclient.VerificationStatusCOMPLETED, catalog.read(t, assignment.VerificationID).Status)
	})
}

// seedLargeFull is a FULL whose stream outlasts the test's requests, because the test reads it only
// at the end.
func (catalog physicalCatalog) seedLargeFull(t *testing.T) apptest.PhysicalFullBackupSeed {
	t.Helper()
	largeHeap := make([]byte, 32*1024*1024)
	_, err := rand.Read(largeHeap)
	require.NoError(t, err)

	id := uuid.New()
	fileName := uuid.NewString() + ".zst"
	completedAt := catalog.at(0)
	blob := zstdTar(t, map[string]string{"PG_VERSION": "17\n", "base/1/1259": string(largeHeap)})
	catalog.publish(t, fileName, blob)
	catalog.publish(t, fileName+".manifest", []byte(id.String()))

	return catalog.App.InsertPhysicalFullBackup(t, apptest.PhysicalFullBackupSeed{
		ID:               id,
		DatabaseID:       catalog.Database.Id,
		StorageID:        catalog.StorageID,
		TimelineID:       1,
		Status:           "COMPLETED",
		FileName:         &fileName,
		StartLSN:         new(lsnAt(0)),
		StopLSN:          new(lsnAt(1)),
		BackupSizeMb:     new(float64(len(blob)) / (1024 * 1024)),
		ManifestFileName: new(fileName + ".manifest"),
		CreatedAt:        completedAt.Add(-time.Minute),
		CompletedAt:      &completedAt,
	})
}

func (catalog physicalCatalog) newStorageListInput(t *testing.T, storageIDs ...uuid.UUID) apiclient.BackupConfigInput {
	t.Helper()
	config := apptest.GetBackupConfig(t, catalog.Owner, catalog.Database.Id)
	settings, err := config.Settings.AsPhysicalBackupSettings()
	require.NoError(t, err)
	settings.FullBackupSchedule = apiclient.Schedule{Type: apiclient.ScheduleTypeDAILY, TimeOfDay: new("04:00")}
	settings.IncrementalBackupSchedule = &apiclient.Schedule{Type: apiclient.ScheduleTypeHOURLY}

	var backupSettings apiclient.BackupSettings
	require.NoError(t, backupSettings.FromPhysicalBackupSettings(settings))

	return apiclient.BackupConfigInput{
		IsBackupsEnabled: true,
		Storages:         apptest.ToStorageInputs(storageIDs...),
		Encryption:       apiclient.BackupEncryptionNONE,
		Settings:         backupSettings,
	}
}

func physicalSuccessReport(reachedLSN string) agentclient.VerificationReport {
	return agentclient.VerificationReport{
		Status: agentclient.VerificationReportStatusCOMPLETED,
		Physical: &agentclient.PhysicalVerificationReport{
			ReachedLsn:      reachedLSN,
			DatabaseCount:   1,
			ChecksumsStatus: agentclient.PhysicalVerificationReportChecksumsStatusVERIFIED,
		},
	}
}

// isStreamComplete reports whether the stream answered 200 and delivered a whole archive. A cut
// connection is an incomplete stream.
func (a protocolAgent) isStreamComplete(verificationID uuid.UUID) bool {
	a.test.Helper()
	response, err := a.app.NewAgentClient(a.test, a.credentials).
		StreamVerificationBackup(a.test.Context(), a.credentials.Agent.ID, verificationID)
	if err != nil {
		return false
	}
	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK {
		return false
	}

	reader := tar.NewReader(bytes.NewReader(body))
	for {
		_, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return true
		}

		if err != nil {
			return false
		}
	}
}
