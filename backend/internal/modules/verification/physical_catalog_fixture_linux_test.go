package verification_test

import (
	"archive/tar"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/lib/agentclient"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/modules/storages"
)

const walSegmentBytes = 16 * 1024 * 1024

// physicalCatalog is a physical database whose backups and WAL the test writes straight into the
// catalog and the storage, so a verification can restore them without a real server.
type physicalCatalog struct {
	verificationTeam
	base time.Time
}

func newPhysicalCatalog(t *testing.T) physicalCatalog {
	t.Helper()
	return newPhysicalCatalogForTeam(t, newPhysicalVerificationTeam(t))
}

func newPhysicalCatalogForTeam(t *testing.T, team verificationTeam) physicalCatalog {
	t.Helper()
	team.App.InsertPhysicalBackupConfigUsingStorage(
		t,
		apptest.StorageUse{DatabaseID: team.Database.Id, StorageID: team.StorageID},
	)

	// A whole microsecond, the precision PostgreSQL keeps, so a time read back equals the seeded one.
	return physicalCatalog{
		verificationTeam: team,
		base:             time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Microsecond),
	}
}

func (catalog physicalCatalog) at(minutes int) time.Time {
	return catalog.base.Add(time.Duration(minutes) * time.Minute)
}

func lsnAt(segments int) string {
	lsn := uint64(segments) * walSegmentBytes
	return fmt.Sprintf("%X/%X", lsn>>32, lsn&0xffffffff)
}

func (catalog physicalCatalog) publish(t *testing.T, name string, body []byte) {
	t.Helper()
	catalog.App.PublishStorageFile(
		t,
		storages.StoredFileReference{StorageID: catalog.StorageID, FileName: name},
		bytes.NewReader(body),
	)
}

func (catalog physicalCatalog) seedFull(t *testing.T, completedAt time.Time) apptest.PhysicalFullBackupSeed {
	t.Helper()
	return catalog.seedFullAt(t, physicalFullSpec{StartSegment: 0, CompletedAt: completedAt})
}

type physicalFullSpec struct {
	StartSegment int
	CompletedAt  time.Time
}

func (catalog physicalCatalog) seedFullAt(t *testing.T, spec physicalFullSpec) apptest.PhysicalFullBackupSeed {
	t.Helper()
	completedAt := spec.CompletedAt
	id := uuid.New()
	fileName := uuid.NewString() + ".zst"
	blob := zstdTar(t, map[string]string{"PG_VERSION": "17\n", "base/1/1259": "heap-bytes"})
	catalog.publish(t, fileName, blob)
	catalog.publish(t, fileName+".manifest", []byte(id.String()))

	return catalog.App.InsertPhysicalFullBackup(t, apptest.PhysicalFullBackupSeed{
		ID:               id,
		DatabaseID:       catalog.Database.Id,
		StorageID:        catalog.StorageID,
		TimelineID:       1,
		Status:           "COMPLETED",
		FileName:         &fileName,
		StartLSN:         new(lsnAt(spec.StartSegment)),
		StopLSN:          new(lsnAt(spec.StartSegment + 1)),
		BackupSizeMb:     new(float64(len(blob)) / (1024 * 1024)),
		ManifestFileName: new(fileName + ".manifest"),
		CreatedAt:        completedAt.Add(-time.Minute),
		CompletedAt:      &completedAt,
	})
}

type physicalIncrementalSpec struct {
	FullID      uuid.UUID
	ParentID    *uuid.UUID
	Segment     int
	CompletedAt time.Time
}

func (catalog physicalCatalog) seedIncremental(
	t *testing.T,
	spec physicalIncrementalSpec,
) apptest.PhysicalIncrementalBackupSeed {
	t.Helper()
	id := uuid.New()
	fileName := uuid.NewString() + ".zst"
	blob := zstdTar(t, map[string]string{"PG_VERSION": "17\n"})
	catalog.publish(t, fileName, blob)
	catalog.publish(t, fileName+".manifest", []byte(id.String()))

	return catalog.App.InsertPhysicalIncrementalBackup(t, apptest.PhysicalIncrementalBackupSeed{
		ID:                        id,
		DatabaseID:                catalog.Database.Id,
		StorageID:                 catalog.StorageID,
		RootFullBackupID:          spec.FullID,
		ParentIncrementalBackupID: spec.ParentID,
		TimelineID:                1,
		Status:                    "COMPLETED",
		FileName:                  &fileName,
		StartLSN:                  new(lsnAt(spec.Segment)),
		StopLSN:                   new(lsnAt(spec.Segment + 1)),
		BackupSizeMb:              new(float64(len(blob)) / (1024 * 1024)),
		ManifestFileName:          new(fileName + ".manifest"),
		CreatedAt:                 spec.CompletedAt.Add(-time.Minute),
		CompletedAt:               &spec.CompletedAt,
	})
}

type physicalWalSpec struct {
	Segment    int
	ReceivedAt time.Time
	// LastTransactionAt is the commit time of the segment's last transaction, nil for a segment
	// without one.
	LastTransactionAt *time.Time
}

func (catalog physicalCatalog) seedWal(t *testing.T, spec physicalWalSpec) apptest.PhysicalWalSegmentSeed {
	t.Helper()
	fileName := uuid.NewString() + ".zst"
	walFilename := fmt.Sprintf("0000000100000000%08X", spec.Segment)
	catalog.publish(t, fileName, []byte("stored WAL "+walFilename))

	return catalog.App.InsertPhysicalWalSegment(t, apptest.PhysicalWalSegmentSeed{
		DatabaseID:        catalog.Database.Id,
		StorageID:         catalog.StorageID,
		TimelineID:        1,
		FileName:          &fileName,
		WalFilename:       walFilename,
		StartLSN:          lsnAt(spec.Segment),
		EndLSN:            lsnAt(spec.Segment + 1),
		CompressedSizeMb:  16,
		ReceivedAt:        spec.ReceivedAt,
		LastTransactionAt: spec.LastTransactionAt,
	})
}

func (catalog physicalCatalog) startPhysical(
	t *testing.T,
	input apiclient.StartVerificationInput,
) apiclient.Verification {
	t.Helper()
	response, err := catalog.Owner.Client.StartVerificationWithResponse(t.Context(), input)
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, response.StatusCode(), string(response.Body))

	return *response.JSON202
}

func (catalog physicalCatalog) startBackupVerification(t *testing.T, backupID uuid.UUID) apiclient.Verification {
	t.Helper()
	return catalog.startPhysical(t, apiclient.StartVerificationInput{BackupId: &backupID, WalSegmentId: nil})
}

func (catalog physicalCatalog) startWalVerification(t *testing.T, walSegmentID uuid.UUID) apiclient.Verification {
	t.Helper()
	return catalog.startPhysical(t, apiclient.StartVerificationInput{BackupId: nil, WalSegmentId: &walSegmentID})
}

// insertAutomaticVerification is the pending scheduled verification of the latest restorable moment.
func (catalog physicalCatalog) insertAutomaticVerification(t *testing.T) uuid.UUID {
	t.Helper()
	catalog.enableSchedule(t, apiclient.VerificationScheduleTypeINTERVAL)
	catalog.runScheduler(t)

	for _, verification := range catalog.list(t) {
		if verification.Trigger == apiclient.VerificationTriggerSCHEDULED &&
			verification.Status == apiclient.VerificationStatusPENDING {
			return verification.Id
		}
	}

	require.FailNow(t, "the scheduler created no verification")
	return uuid.Nil
}

func newPhysicalClaimRequest(diskGb int) agentclient.ClaimRequest {
	return agentclient.ClaimRequest{
		CanVerifyPhysicalBackups: new(true),
		Capacity: agentclient.AgentCapacity{
			MaxCPU:            4,
			MaxRAMMb:          8192,
			MaxDiskGb:         diskGb,
			MaxConcurrentJobs: 2,
		},
	}
}

func (catalog physicalCatalog) claimPhysical(t *testing.T) (protocolAgent, agentclient.VerificationAssignment) {
	t.Helper()
	agent := newClaimingAgent(t, catalog.verificationTeam)

	status, body := agent.claimVerification(newPhysicalClaimRequest(100))
	require.Equal(t, http.StatusOK, status, string(body))

	var assignment agentclient.VerificationAssignment
	require.NoError(t, json.Unmarshal(body, &assignment))

	return agent, assignment
}

func (a protocolAgent) streamVerification(verificationID uuid.UUID) agentResponse {
	a.test.Helper()
	response, err := a.app.NewAgentClient(a.test, a.credentials).
		StreamVerificationBackup(a.test.Context(), a.credentials.Agent.ID, verificationID)
	require.NoError(a.test, err)
	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(response.Body)
	require.NoError(a.test, err)

	return agentResponse{Status: response.StatusCode, Body: body}
}

func readTarEntries(t *testing.T, body []byte) map[string]string {
	t.Helper()
	entries := map[string]string{}
	reader := tar.NewReader(bytes.NewReader(body))
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)

		content, err := io.ReadAll(reader)
		require.NoError(t, err)
		entries[header.Name] = string(content)
	}

	return entries
}

type restoreSetContent struct {
	FullID         uuid.UUID
	IncrementalIDs []uuid.UUID
	WalSegments    []int
}

func requireRestoreSet(t *testing.T, entries map[string]string, content restoreSetContent) {
	t.Helper()
	require.Equal(t, content.FullID.String(), entries["full/backup_manifest"])
	for index, incrementalID := range content.IncrementalIDs {
		require.Equal(t, incrementalID.String(), entries[fmt.Sprintf("incr-%d/backup_manifest", index+1)])
	}
	require.NotContains(t, entries, fmt.Sprintf("incr-%d/backup_manifest", len(content.IncrementalIDs)+1))

	walNames := []string{}
	for name := range entries {
		if len(name) > 4 && name[:4] == "wal/" {
			walNames = append(walNames, name)
		}
	}

	includedWalNames := []string{}
	for _, segment := range content.WalSegments {
		includedWalNames = append(includedWalNames, fmt.Sprintf("wal/0000000100000000%08X.zst", segment))
	}
	require.ElementsMatch(t, includedWalNames, walNames)
}

func zstdTar(t *testing.T, files map[string]string) []byte {
	t.Helper()

	var rawTar bytes.Buffer
	tarWriter := tar.NewWriter(&rawTar)
	for name, content := range files {
		require.NoError(t, tarWriter.WriteHeader(&tar.Header{
			Name: name, Mode: 0o600, Size: int64(len(content)), Typeflag: tar.TypeReg,
		}))
		_, err := tarWriter.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, tarWriter.Close())

	var compressed bytes.Buffer
	encoder, err := zstd.NewWriter(&compressed)
	require.NoError(t, err)
	_, err = encoder.Write(rawTar.Bytes())
	require.NoError(t, err)
	require.NoError(t, encoder.Close())

	return compressed.Bytes()
}

// deleteBackup deletes a backup as a member does, a FULL with its whole chain.
func (catalog physicalCatalog) deleteBackup(t *testing.T, backupID uuid.UUID) {
	t.Helper()
	status, body := catalog.App.CallPhysicalAPI(t, catalog.Owner, apptest.PhysicalDeleteRequest(backupID))
	require.Equal(t, http.StatusNoContent, status, "%s", body)
}
