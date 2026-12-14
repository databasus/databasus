package backups_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testplatform"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/modules/storages"
)

func TestSavePhysicalBackupConfigStorages(t *testing.T) {
	testplatform.Require(t, "internal/modules/backups")
	t.Parallel()

	t.Run("saves a list of two storages with the first one as the primary storage", func(t *testing.T) {
		t.Parallel()
		physical := newPhysicalStorageList(t)
		secondStorageID := physical.tm.createLocalStorage(t)

		response := physical.save(t, physical.StorageID, secondStorageID)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Equal(t, []uuid.UUID{physical.StorageID, secondStorageID}, apptest.GetStorageIDs(*response.JSON200))
		assert.Equal(t, &physical.StorageID, apptest.GetPrimaryStorageID(
			*getBackupConfig(t, physical.tm.owner, physical.DatabaseID).JSON200,
		))
	})

	t.Run("returns 400 invalid_request and keeps the list when the list repeats a storage", func(t *testing.T) {
		t.Parallel()
		physical := newPhysicalStorageList(t)
		secondStorageID := physical.tm.createLocalStorage(t)

		response := physical.save(t, physical.StorageID, secondStorageID, physical.StorageID)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest)
		assert.Equal(t, []uuid.UUID{physical.StorageID}, apptest.GetStorageIDs(
			*getBackupConfig(t, physical.tm.owner, physical.DatabaseID).JSON200,
		))
	})

	t.Run("plans a pending copy of each stored artifact in an added storage", func(t *testing.T) {
		t.Parallel()
		physical := newPhysicalStorageList(t)
		chain := physical.seedStoredChain(t, 1)
		failedFullID := physical.seedFailedFull(t)
		addedStorageID := physical.tm.createLocalStorage(t)

		response := physical.save(t, physical.StorageID, addedStorageID)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		for table, artifactIDs := range chain.artifactIDsByTable() {
			for _, artifactID := range artifactIDs {
				assert.Equal(t, "PENDING", physical.getCopyStatus(t, table, artifactID, addedStorageID), table)
			}
		}
		assert.Empty(t, physical.getCopyStatus(t, "backups_physical_copies", failedFullID, addedStorageID))
	})

	t.Run("stores a copy of every artifact of both chains in a storage added to a database with two chains",
		func(t *testing.T) {
			t.Parallel()
			physical := newPhysicalStorageList(t)
			chains := []storedPhysicalChain{physical.seedStoredChain(t, 1), physical.seedStoredChain(t, 10)}
			addedStorageID := physical.tm.createLocalStorage(t)

			physical.requireSaved(t, physical.StorageID, addedStorageID)

			for _, chain := range chains {
				for table, artifactIDs := range chain.artifactIDsByTable() {
					for _, artifactID := range artifactIDs {
						assert.Equal(t, "PENDING", physical.getCopyStatus(t, table, artifactID, addedStorageID), table)
					}
				}
			}

			testwait.Until(t, "every copy in the added storage is stored", func(ctx context.Context) error {
				if err := physical.tm.app.RunJobPassWithContext(ctx, "backups_physical_copy_delivery"); err != nil {
					return err
				}

				storedCount := physical.countCopies(t, addedStorageID, "STORED")
				if expectedCount := chains[0].countArtifacts() + chains[1].countArtifacts(); storedCount != expectedCount {
					return fmt.Errorf("%d of %d copies are stored", storedCount, expectedCount)
				}

				return nil
			})
		},
	)

	t.Run("creates no copy when the same list is saved again", func(t *testing.T) {
		t.Parallel()
		physical := newPhysicalStorageList(t)
		secondStorageID := physical.tm.createLocalStorage(t)
		physical.requireSaved(t, physical.StorageID, secondStorageID)
		chain := physical.seedStoredChain(t, 1)
		for table, artifactIDs := range chain.artifactIDsByTable() {
			for _, artifactID := range artifactIDs {
				physical.insertStoredCopy(t, table, artifactID, secondStorageID)
			}
		}
		copyCount := physical.countAllCopies(t)

		physical.requireSaved(t, physical.StorageID, secondStorageID)

		assert.Equal(t, copyCount, physical.countAllCopies(t))
		assert.Equal(t, chain.countArtifacts(), physical.countCopies(t, secondStorageID, "STORED"))
	})
}

type physicalStorageList struct {
	tm         team
	DatabaseID uuid.UUID
	StorageID  uuid.UUID
}

// newPhysicalStorageList saves a physical config of a seeded database with one local storage.
func newPhysicalStorageList(t *testing.T) physicalStorageList {
	t.Helper()

	tm := newTeam(t)
	physical := physicalStorageList{
		tm:         tm,
		DatabaseID: tm.app.InsertPhysicalDatabase(t, tm.workspace.Id),
		StorageID:  tm.createLocalStorage(t),
	}
	physical.requireSaved(t, physical.StorageID)

	return physical
}

func (physical physicalStorageList) save(t *testing.T, storageIDs ...uuid.UUID) *apiclient.UpdateBackupConfigResponse {
	t.Helper()

	settings := newIncrementalBackupSettings()
	settings.WalLagThresholdBytes = 1 << 30
	input := newPhysicalBackupConfigInput(t, nil, settings)
	input.Storages = apptest.ToStorageInputs(storageIDs...)

	return updateBackupConfig(t, physical.tm.owner, physical.DatabaseID, input)
}

func (physical physicalStorageList) requireSaved(t *testing.T, storageIDs ...uuid.UUID) {
	t.Helper()

	response := physical.save(t, storageIDs...)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
}

type storedPhysicalChain struct {
	FullID        uuid.UUID
	IncrementalID uuid.UUID
	SegmentIDs    []uuid.UUID
	HistoryFileID uuid.UUID
}

func (chain storedPhysicalChain) artifactIDsByTable() map[string][]uuid.UUID {
	return map[string][]uuid.UUID{
		"backups_physical_copies":                  {chain.FullID, chain.IncrementalID},
		"backups_physical_wal_segment_copies":      chain.SegmentIDs,
		"backups_physical_wal_history_file_copies": {chain.HistoryFileID},
	}
}

func (chain storedPhysicalChain) countArtifacts() int {
	return 3 + len(chain.SegmentIDs)
}

// seedStoredChain stores a FULL, its INCR, two WAL segments and a history file of a new timeline in
// the list's storage, files included, from startSegment on.
func (physical physicalStorageList) seedStoredChain(t *testing.T, startSegment int) storedPhysicalChain {
	t.Helper()

	app := physical.tm.app
	timelineID := startSegment + 1
	full := app.InsertPhysicalFullBackup(t, apptest.PhysicalFullBackupSeed{
		DatabaseID: physical.DatabaseID, StorageID: physical.StorageID, TimelineID: timelineID,
		Status: "COMPLETED", FileName: new("full-" + uuid.NewString()),
		StartLSN: new(physicalSegmentLSN(startSegment)), StopLSN: new(physicalSegmentLSN(startSegment + 1)),
	})
	physical.publish(t, *full.FileName, *full.FileName+".manifest")

	incremental := app.InsertPhysicalIncrementalBackup(t, apptest.PhysicalIncrementalBackupSeed{
		DatabaseID: physical.DatabaseID, StorageID: physical.StorageID, RootFullBackupID: full.ID,
		TimelineID: timelineID, Status: "COMPLETED", FileName: new("incremental-" + uuid.NewString()),
		StartLSN: new(physicalSegmentLSN(startSegment + 2)), StopLSN: new(physicalSegmentLSN(startSegment + 3)),
	})
	physical.publish(t, *incremental.FileName, *incremental.FileName+".manifest")

	chain := storedPhysicalChain{FullID: full.ID, IncrementalID: incremental.ID}
	for segment := startSegment; segment < startSegment+2; segment++ {
		wal := app.InsertPhysicalWalSegment(t, apptest.PhysicalWalSegmentSeed{
			DatabaseID: physical.DatabaseID, StorageID: physical.StorageID, TimelineID: timelineID,
			FileName: new("wal-" + uuid.NewString()), WalFilename: fmt.Sprintf("%08X%016X", timelineID, segment),
			StartLSN: physicalSegmentLSN(segment), EndLSN: physicalSegmentLSN(segment + 1),
		})
		physical.publish(t, *wal.FileName)
		chain.SegmentIDs = append(chain.SegmentIDs, wal.ID)
	}

	history := app.InsertPhysicalWalHistoryFile(t, apptest.PhysicalWalHistoryFileSeed{
		DatabaseID: physical.DatabaseID, StorageID: physical.StorageID, TimelineID: timelineID,
		FileName: "history-" + uuid.NewString(), HistoryFilename: fmt.Sprintf("%08X.history", timelineID),
	})
	physical.publish(t, history.FileName)
	chain.HistoryFileID = history.ID

	return chain
}

func (physical physicalStorageList) seedFailedFull(t *testing.T) uuid.UUID {
	t.Helper()

	return physical.tm.app.InsertPhysicalFullBackup(t, apptest.PhysicalFullBackupSeed{
		DatabaseID: physical.DatabaseID, StorageID: physical.StorageID, TimelineID: 1, Status: "ERROR",
	}).ID
}

func physicalSegmentLSN(segment int) string {
	return fmt.Sprintf("%X/%X", segment>>8, (segment&0xFF)<<24)
}

func (physical physicalStorageList) publish(t *testing.T, fileNames ...string) {
	t.Helper()

	for _, fileName := range fileNames {
		physical.tm.app.PublishStorageFile(t,
			storages.StoredFileReference{StorageID: physical.StorageID, FileName: fileName},
			strings.NewReader("stored artifact "+fileName))
	}
}

func (physical physicalStorageList) insertStoredCopy(t *testing.T, table string, artifactID, storageID uuid.UUID) {
	t.Helper()

	seed := apptest.PhysicalArtifactCopySeed{
		ArtifactID: artifactID, DatabaseID: physical.DatabaseID, StorageID: storageID,
		FileName: "second-" + uuid.NewString(),
	}
	switch table {
	case "backups_physical_copies":
		physical.tm.app.InsertPhysicalBackupCopy(t, seed)
	case "backups_physical_wal_segment_copies":
		physical.tm.app.InsertPhysicalWalSegmentCopy(t, seed)
	default:
		physical.tm.app.InsertPhysicalWalHistoryFileCopy(t, seed)
	}
}

// getCopyStatus is empty when the artifact has no copy in the storage.
func (physical physicalStorageList) getCopyStatus(t *testing.T, table string, artifactID, storageID uuid.UUID) string {
	t.Helper()

	var statuses []string
	physical.tm.app.QuerySQL(t, &statuses, "SELECT status FROM "+table+" WHERE "+getCopyArtifactColumn(table)+
		" = ? AND storage_id = ?", artifactID, storageID)
	if len(statuses) == 0 {
		return ""
	}

	return statuses[0]
}

func (physical physicalStorageList) countCopies(t *testing.T, storageID uuid.UUID, status string) int {
	t.Helper()

	return countRows(t, physical.tm, `SELECT
		(SELECT count(*) FROM backups_physical_copies WHERE storage_id = @storageID AND status = @status) +
		(SELECT count(*) FROM backups_physical_wal_segment_copies WHERE storage_id = @storageID AND status = @status) +
		(SELECT count(*) FROM backups_physical_wal_history_file_copies
			WHERE storage_id = @storageID AND status = @status)`,
		map[string]any{"storageID": storageID, "status": status})
}

func (physical physicalStorageList) countAllCopies(t *testing.T) int {
	t.Helper()

	return countRows(t, physical.tm, `SELECT
		(SELECT count(*) FROM backups_physical_copies) +
		(SELECT count(*) FROM backups_physical_wal_segment_copies) +
		(SELECT count(*) FROM backups_physical_wal_history_file_copies)`)
}

func getCopyArtifactColumn(table string) string {
	switch table {
	case "backups_physical_wal_segment_copies":
		return "wal_segment_id"
	case "backups_physical_wal_history_file_copies":
		return "wal_history_file_id"
	default:
		return "backup_id"
	}
}

func (physical physicalStorageList) countArtifacts(t *testing.T) int {
	t.Helper()

	return countRows(t, physical.tm, `SELECT
		(SELECT count(*) FROM backups_physical WHERE database_id = @databaseID) +
		(SELECT count(*) FROM backups_physical_wal_segments WHERE database_id = @databaseID) +
		(SELECT count(*) FROM backups_physical_wal_history_files WHERE database_id = @databaseID)`,
		map[string]any{"databaseID": physical.DatabaseID})
}
