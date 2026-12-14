package catalog_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/modules/storages"
)

const (
	copyDeliveryJobName        = "backups_physical_copy_delivery"
	storageFileDeletionJobName = "storage_file_deletion"
)

var (
	errCopyNotInStatus  = errors.New("the copy has not reached the status")
	errCopiesStillRun   = errors.New("copies are still running")
	errFilesStillStored = errors.New("files are still stored")
)

// copyDeliveryCatalog lists the local storage first and a MinIO bucket second, so a test can make the
// second storage fail or hold its uploads.
type copyDeliveryCatalog struct {
	*catalogFixture
	Second apptest.StorageNamespace
}

func newCopyDeliveryCatalog(t *testing.T) *copyDeliveryCatalog {
	t.Helper()

	catalog := newCatalog(t)
	second := apptest.CreateStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
	catalog.saveStorageList(t, catalog.StorageID, second.StorageID)

	return &copyDeliveryCatalog{catalogFixture: catalog, Second: second}
}

// storedArtifact is a seeded artifact whose files lie in the storages it is stored in, with a
// pending copy in every other storage of the list, as a publication leaves it.
type storedArtifact struct {
	Copies    artifactCopies
	FileNames []string
}

type storedFullSpec struct {
	StorageIDs  []uuid.UUID
	Content     []byte
	IsEncrypted bool
	CreatedAt   time.Time
}

func (catalog *catalogFixture) seedStoredFull(t *testing.T, spec storedFullSpec) storedArtifact {
	t.Helper()

	backupID := uuid.New()
	fileName := "full-" + backupID.String()
	manifestFileName := fileName + ".manifest"
	content := spec.Content
	encryption := "NONE"
	if spec.IsEncrypted {
		content = catalog.App.EncryptStoredFile(t, backupID, spec.Content)
		encryption = "ENCRYPTED"
	}
	createdAt := spec.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}

	for _, storageID := range spec.StorageIDs {
		catalog.publishContent(t, storages.StoredFileReference{StorageID: storageID, FileName: fileName}, content)
		catalog.publishContent(t, storages.StoredFileReference{StorageID: storageID, FileName: manifestFileName},
			[]byte("manifest of "+backupID.String()))
	}

	catalog.App.InsertPhysicalFullBackup(t, apptest.PhysicalFullBackupSeed{
		ID: backupID, DatabaseID: catalog.DatabaseID, StorageID: spec.StorageIDs[0], Status: "COMPLETED",
		FileName: &fileName, ManifestFileName: &manifestFileName, Encryption: encryption,
		StartLSN: new("0/0"), StopLSN: new(catalogLSN(1).String()), CreatedAt: createdAt,
	})
	for _, storageID := range spec.StorageIDs[1:] {
		catalog.App.InsertPhysicalBackupCopy(t, apptest.PhysicalArtifactCopySeed{
			ArtifactID: backupID, DatabaseID: catalog.DatabaseID, StorageID: storageID, FileName: fileName,
		})
	}

	artifact := storedArtifact{Copies: backupCopiesOf(backupID), FileNames: []string{fileName, manifestFileName}}
	catalog.planPendingCopies(t, artifact.Copies)

	return artifact
}

type storedWalSpec struct {
	StorageIDs []uuid.UUID
	SegmentNo  int
	ReceivedAt time.Time
}

func (catalog *catalogFixture) seedStoredWal(t *testing.T, spec storedWalSpec) storedArtifact {
	t.Helper()

	segment := newWalSeed(walSeedSpec{
		DatabaseID: catalog.DatabaseID, StorageID: spec.StorageIDs[0], TimelineID: 1,
		WalFilename: fmtWalName(1, spec.SegmentNo),
		StartLSN:    catalogLSN(spec.SegmentNo), EndLSN: catalogLSN(spec.SegmentNo + 1),
	})
	if !spec.ReceivedAt.IsZero() {
		segment.ReceivedAt = spec.ReceivedAt
	}

	for _, storageID := range spec.StorageIDs {
		catalog.publishContent(t, storages.StoredFileReference{StorageID: storageID, FileName: *segment.FileName},
			[]byte("wal segment "+segment.WalFilename))
	}

	catalog.insertWal(t, segment)
	for _, storageID := range spec.StorageIDs[1:] {
		catalog.App.InsertPhysicalWalSegmentCopy(t, apptest.PhysicalArtifactCopySeed{
			ArtifactID: segment.ID, DatabaseID: catalog.DatabaseID, StorageID: storageID, FileName: *segment.FileName,
		})
	}

	artifact := storedArtifact{
		Copies:    walCopiesOf(segment.ID),
		FileNames: []string{*segment.FileName},
	}
	catalog.planPendingCopies(t, artifact.Copies)

	return artifact
}

type storedHistorySpec struct {
	StorageID  uuid.UUID
	TimelineID int
	CreatedAt  time.Time
}

func (catalog *catalogFixture) seedStoredHistory(t *testing.T, spec storedHistorySpec) storedArtifact {
	t.Helper()

	fileName := "history-" + uuid.NewString()
	catalog.publishContent(t, storages.StoredFileReference{StorageID: spec.StorageID, FileName: fileName},
		[]byte("history of the timeline"))
	history := catalog.App.InsertPhysicalWalHistoryFile(t, apptest.PhysicalWalHistoryFileSeed{
		DatabaseID: catalog.DatabaseID, StorageID: spec.StorageID, TimelineID: spec.TimelineID,
		FileName: fileName, HistoryFilename: fmtHistoryName(spec.TimelineID), CreatedAt: spec.CreatedAt,
	})

	artifact := storedArtifact{
		Copies:    historyCopiesOf(history.ID),
		FileNames: []string{fileName},
	}
	catalog.planPendingCopies(t, artifact.Copies)

	return artifact
}

func (catalog *catalogFixture) publishContent(t *testing.T, reference storages.StoredFileReference, content []byte) {
	t.Helper()

	catalog.App.PublishStorageFile(t, reference, bytes.NewReader(content))
}

// planPendingCopies gives the artifact a pending copy, due now, in every storage of the list that
// holds no copy of it, as the publishing transaction plans them.
func (catalog *catalogFixture) planPendingCopies(t *testing.T, copies artifactCopies) {
	t.Helper()

	nameColumns, nameValues := "file_name", "''"
	if copies.Table == "backups_physical_copies" {
		nameColumns, nameValues = "file_name, manifest_file_name", "'', ''"
	}

	catalog.App.ExecuteSQL(
		t,
		`INSERT INTO `+copies.Table+` (`+copies.ArtifactColumn+`, storage_id, config_storage_id, `+
			nameColumns+`, status, next_attempt_at, created_at)
		SELECT ?, listed.storage_id, listed.id, `+nameValues+`, 'PENDING', ?, ?
		FROM backups_config_storages AS listed
		WHERE listed.database_id = ? AND NOT EXISTS (SELECT 1 FROM `+copies.Table+`
			WHERE `+copies.ArtifactColumn+` = ? AND storage_id = listed.storage_id)`,
		copies.ArtifactID,
		catalog.App.Clock.Now(),
		catalog.App.Clock.Now(),
		catalog.DatabaseID,
		copies.ArtifactID,
	)
}

type copyState struct {
	ReportedStatus   string
	Status           string
	AttemptCount     int
	FileName         string
	ManifestFileName string
	LastError        string
	NextAttemptAt    time.Time
}

// getCopyState reads the copy in the storage. ReportedStatus is the status the API reports: a copy
// whose last finished attempt failed is FAILING until it is stored, a running one is PENDING.
func (catalog *catalogFixture) getCopyState(t *testing.T, copies artifactCopies, storageID uuid.UUID) copyState {
	t.Helper()

	manifestColumn := "''"
	if copies.Table == "backups_physical_copies" {
		manifestColumn = "manifest_file_name"
	}

	var states []copyState
	catalog.App.QuerySQL(t, &states, `SELECT
			CASE WHEN status = 'STORED' THEN 'STORED' WHEN last_failed_at IS NOT NULL THEN 'FAILING'
				ELSE 'PENDING' END AS reported_status,
			status, attempt_count, file_name, `+manifestColumn+` AS manifest_file_name,
			COALESCE(last_error, '') AS last_error, next_attempt_at
		FROM `+copies.Table+` WHERE `+copies.ArtifactColumn+` = ? AND storage_id = ?`,
		copies.ArtifactID, storageID)
	if len(states) == 0 {
		return copyState{}
	}

	return states[0]
}

func (catalog *catalogFixture) deliverCopyUntil(
	t *testing.T,
	copies artifactCopies,
	storageID uuid.UUID,
	reportedStatus string,
) copyState {
	t.Helper()

	var state copyState
	testwait.Until(t, "the copy becomes "+reportedStatus, func(ctx context.Context) error {
		if err := catalog.App.RunJobPassWithContext(ctx, copyDeliveryJobName); err != nil {
			return err
		}

		state = catalog.getCopyState(t, copies, storageID)
		if state.ReportedStatus != reportedStatus || state.Status == "COPYING" {
			return fmt.Errorf("%w: %s (%s)", errCopyNotInStatus, state.ReportedStatus, state.Status)
		}

		return nil
	})

	return state
}

func (catalog *catalogFixture) countCopying(t *testing.T, table string, storageID uuid.UUID) int {
	t.Helper()

	var count int
	catalog.App.QuerySQL(t, &count, "SELECT count(*) FROM "+table+" WHERE storage_id = ? AND status = 'COPYING'",
		storageID)

	return count
}

func (catalog *catalogFixture) waitUntilNoCopyRuns(t *testing.T, storageID uuid.UUID) {
	t.Helper()

	testwait.Until(t, "the copies into the storage end their attempts", func(context.Context) error {
		for _, table := range []string{
			"backups_physical_copies", "backups_physical_wal_segment_copies", "backups_physical_wal_history_file_copies",
		} {
			if count := catalog.countCopying(t, table, storageID); count > 0 {
				return fmt.Errorf("%w: %d in %s", errCopiesStillRun, count, table)
			}
		}

		return nil
	})
}

func (catalog *catalogFixture) readLocalFile(t *testing.T, fileName string) []byte {
	t.Helper()

	content, err := os.ReadFile(catalog.App.GetLocalStorageFilePath(fileName))
	require.NoError(t, err)

	return content
}

func (catalog *catalogFixture) waitUntilBucketHoldsNone(t *testing.T, bucket apptest.StorageNamespace) {
	t.Helper()

	testwait.Until(t, "the deletion queue empties the storage", func(ctx context.Context) error {
		if err := catalog.App.RunJobPassWithContext(ctx, storageFileDeletionJobName); err != nil {
			return err
		}

		if objectNames := listBucketObjects(t, bucket); len(objectNames) > 0 {
			return fmt.Errorf("%w: %v", errFilesStillStored, objectNames)
		}

		return nil
	})
}

func (catalog *catalogFixture) listPendingDeletionFileNames(t *testing.T, storageID uuid.UUID) []string {
	t.Helper()

	var fileNames []string
	catalog.App.QuerySQL(t, &fileNames,
		"SELECT file_name FROM storages_pending_file_deletions WHERE storage_id = ? ORDER BY file_name", storageID)

	return fileNames
}

func (catalog *catalogFixture) waitUntilPendingDeletionsProcessed(t *testing.T, storageID uuid.UUID) {
	t.Helper()

	testwait.Until(t, "the storage's pending file deletions are processed", func(ctx context.Context) error {
		if err := catalog.App.RunJobPassWithContext(ctx, storageFileDeletionJobName); err != nil {
			return err
		}

		if fileNames := catalog.listPendingDeletionFileNames(t, storageID); len(fileNames) > 0 {
			return fmt.Errorf("%w: %v", errFilesStillStored, fileNames)
		}

		return nil
	})
}

func (catalog *catalogFixture) readApplicationLogs(t *testing.T) string {
	t.Helper()

	logPaths, err := filepath.Glob(
		filepath.Join(filepath.Dir(catalog.App.GetLocalStorageFilePath("")), "databasus*.log"),
	)
	require.NoError(t, err)

	var logs strings.Builder
	for _, logPath := range logPaths {
		logContent, err := os.ReadFile(logPath)
		require.NoError(t, err)
		logs.Write(logContent)
	}

	return logs.String()
}

func readBucketObject(t *testing.T, bucket apptest.StorageNamespace, fileName string) []byte {
	t.Helper()

	object, err := bucket.Client.GetObject(t.Context(), bucket.Bucket, fileName, minio.GetObjectOptions{})
	require.NoError(t, err)
	defer func() {
		_ = object.Close()
	}()

	content, err := io.ReadAll(object)
	require.NoError(t, err)

	return content
}

func listBucketObjects(t *testing.T, bucket apptest.StorageNamespace) []string {
	t.Helper()

	var objectNames []string
	for object := range bucket.Client.ListObjects(t.Context(), bucket.Bucket, minio.ListObjectsOptions{Recursive: true}) {
		require.NoError(t, object.Err)
		objectNames = append(objectNames, object.Key)
	}

	return objectNames
}

// collectHeldUploads drains the names of the uploads the storage holds until it has the count.
func collectHeldUploads(t *testing.T, held apptest.HeldStorageUploads, count int) []string {
	t.Helper()

	var heldNames []string
	testwait.Until(t, "the storage holds the copy uploads", func(context.Context) error {
		for isDraining := true; isDraining; {
			select {
			case objectName := <-held.Started:
				if !slices.Contains(heldNames, objectName) {
					heldNames = append(heldNames, objectName)
				}
			default:
				isDraining = false
			}
		}

		if len(heldNames) < count {
			return fmt.Errorf("%d uploads held, need %d", len(heldNames), count)
		}

		return nil
	})

	return heldNames
}
