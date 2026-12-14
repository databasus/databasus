package catalog_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/lib/testwait"
)

func TestPhysicalBackupCopies(t *testing.T) {
	t.Parallel()

	for _, registered := range []bool{false, true} {
		name := "keeps an unregistered empty file after restart during delivery"
		if registered {
			name = "removes the abandoned copy after restarting and completing a retry"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t, apptest.WithStorageWriteBarriers())
			target := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
			catalog.saveStorageList(t, catalog.StorageID, target)
			full := catalog.seedStoredFull(
				t,
				storedFullSpec{StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("primary")},
			)
			old := catalog.App.SeedInterruptedCopy(t, apptest.InterruptedCopy{
				Job: copyDeliveryJobName, StorageID: target, IsRegistered: registered,
			})
			catalog.App.ExecuteSQL(
				t,
				"UPDATE backups_physical_copies SET status='COPYING',next_attempt_at=now()-interval '1 day',last_failed_at=NULL,last_error=NULL WHERE backup_id=? AND storage_id=?",
				full.Copies.ArtifactID,
				target,
			)

			catalog.App.RestartModules(t)
			assert.Equal(t, "PENDING", catalog.getCopyState(t, full.Copies, target).Status)
			require.FileExists(t, catalog.App.GetLocalStorageFilePath(old))
			fresh := catalog.deliverCopyUntil(t, full.Copies, target, "STORED")
			require.NotEqual(t, old, fresh.FileName)
			catalog.App.Clock.Advance(time.Minute)
			catalog.App.RunJobPass(t, storageFileDeletionJobName)
			assert.Equal(t, !registered, catalog.App.IsLocalStorageFilePresent(t, old))
			assert.Equal(t, catalog.readLocalFile(t, full.FileNames[0]), catalog.readLocalFile(t, fresh.FileName))
		})
	}
	t.Run("rejects a replaced selection before reading a local secondary copy", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t, apptest.WithStorageWriteBarriers())
		peer := *catalog
		peer.App = catalog.App.StartConcurrentInstance(t)
		peer.Owner.Client = peer.App.NewSessionClient(t, catalog.Owner.Token)
		target := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		catalog.saveStorageList(t, catalog.StorageID, target)
		full := catalog.seedStoredFull(
			t,
			storedFullSpec{StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("primary")},
		)
		pause := catalog.App.HoldLocalWrites(t, apptest.BeforeRegistration, "")
		catalog.App.RunJobPass(t, copyDeliveryJobName)
		name := pause.Wait(t)
		peer.saveStorageList(t, catalog.StorageID)
		peer.saveStorageList(t, catalog.StorageID, target)
		pause.Release()
		catalog.App.WaitForBackupRuns(t)
		assert.Empty(t, catalog.pendingFiles(t, target))
		assert.False(t, catalog.App.IsLocalStorageFilePresent(t, name))
		fresh := catalog.deliverCopyUntil(t, full.Copies, target, "STORED")
		assert.NotEqual(t, name, fresh.FileName)
	})
	t.Run("copies a full and its manifest into the second storage with the same bytes", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		full := catalog.seedStoredFull(t, storedFullSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive bytes of the full"),
			IsEncrypted: false, CreatedAt: time.Time{},
		})
		assert.Equal(t, "PENDING", catalog.getListedCopyStatus(t, full.Copies.ArtifactID, catalog.Second.StorageID))

		storedCopy := catalog.deliverCopyUntil(t, full.Copies, catalog.Second.StorageID, "STORED")

		assert.Equal(t, "STORED", catalog.getListedCopyStatus(t, full.Copies.ArtifactID, catalog.Second.StorageID))
		assert.NotEqual(t, full.FileNames[0], storedCopy.FileName)
		assert.Equal(t, storedCopy.FileName+".manifest", storedCopy.ManifestFileName)
		assert.Equal(t, catalog.readLocalFile(t, full.FileNames[0]),
			readBucketObject(t, catalog.Second, storedCopy.FileName))
		assert.Equal(t, catalog.readLocalFile(t, full.FileNames[1]),
			readBucketObject(t, catalog.Second, storedCopy.ManifestFileName))
	})

	t.Run("copies an encrypted full byte for byte with its encrypted stream header", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		full := catalog.seedStoredFull(t, storedFullSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("plain archive bytes of the full"),
			IsEncrypted: true, CreatedAt: time.Time{},
		})

		storedCopy := catalog.deliverCopyUntil(t, full.Copies, catalog.Second.StorageID, "STORED")

		copiedArchive := readBucketObject(t, catalog.Second, storedCopy.FileName)
		require.GreaterOrEqual(t, len(copiedArchive), crypto.EncryptedStreamStartLen)
		assert.True(t, crypto.IsEncryptedStreamStart(copiedArchive[:crypto.EncryptedStreamStartLen]))
		assert.Equal(t, catalog.readLocalFile(t, full.FileNames[0]), copiedArchive)
	})

	t.Run("starts the wal copies of a timeline in the order the segments were received", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		firstReceivedAt := time.Now().UTC().Add(-time.Hour)
		segmentsByWalFilename := map[string]storedArtifact{}
		for _, segmentNo := range []int{5, 2, 4, 1, 3, 6} {
			segmentsByWalFilename[fmtWalName(1, segmentNo)] = catalog.seedStoredWal(t, storedWalSpec{
				StorageIDs: []uuid.UUID{catalog.StorageID}, SegmentNo: segmentNo,
				ReceivedAt: firstReceivedAt.Add(time.Duration(segmentNo) * time.Minute),
			})
		}
		heldUploads := catalog.Second.HoldUploads(t, catalog.Owner, catalog.DatabaseID.String())

		catalog.App.RunJobPass(t, copyDeliveryJobName)
		heldNames := collectHeldUploads(t, heldUploads, 3)

		heldWalFilenames := make([]string, 0, len(heldNames))
		for _, heldName := range heldNames {
			heldWalFilenames = append(heldWalFilenames, getCopiedWalFilename(catalog.DatabaseID, heldName))
		}
		assert.ElementsMatch(t, []string{fmtWalName(1, 1), fmtWalName(1, 2), fmtWalName(1, 3)}, heldWalFilenames)

		heldUploads.Release()
		for _, segment := range segmentsByWalFilename {
			catalog.deliverCopyUntil(t, segment.Copies, catalog.Second.StorageID, "STORED")
		}
	})

	t.Run("catches up a third storage from the second while the first is unavailable", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		first := apptest.CreateStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
		second := apptest.CreateStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
		third := apptest.CreateStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
		catalog.saveStorageList(t, first.StorageID, second.StorageID, third.StorageID)
		full := catalog.seedStoredFull(t, storedFullSpec{
			StorageIDs: []uuid.UUID{first.StorageID, second.StorageID}, Content: []byte("archive in two storages"),
			IsEncrypted: false, CreatedAt: time.Time{},
		})
		first.MakeUnavailable(t, catalog.Owner)

		storedCopy := catalog.deliverCopyUntil(t, full.Copies, third.StorageID, "STORED")

		assert.Equal(t, readBucketObject(t, second, full.FileNames[0]), readBucketObject(t, third, storedCopy.FileName))
		assert.Equal(t, readBucketObject(t, second, full.FileNames[1]),
			readBucketObject(t, third, storedCopy.ManifestFileName))
	})

	t.Run("deletes the partial copy and reads the full from the second storage when the first fails mid-transfer",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			first := apptest.CreateStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
			second := apptest.CreateStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
			catalog.saveStorageList(t, first.StorageID, second.StorageID, catalog.StorageID)
			full := catalog.seedStoredFull(t, storedFullSpec{
				StorageIDs:  []uuid.UUID{first.StorageID, second.StorageID},
				Content:     bytes.Repeat([]byte("archive bytes of a full read twice "), 512),
				IsEncrypted: false, CreatedAt: time.Time{},
			})
			truncatingFirst := first.RouteThroughTruncatingS3(t, catalog.Owner)
			truncatingFirst.TruncateNextRead(1024)

			catalog.deliverCopyUntil(t, full.Copies, catalog.StorageID, "FAILING")

			require.True(t, truncatingFirst.HasCut())
			partialFileNames := catalog.listPendingDeletionFileNames(t, catalog.StorageID)
			require.Len(t, partialFileNames, 1)
			partial := catalog.readLocalFile(t, partialFileNames[0])
			source := readBucketObject(t, second, full.FileNames[0])
			require.NotEmpty(t, partial)
			require.Less(t, len(partial), len(source))
			assert.Equal(t, source[:len(partial)], partial)
			catalog.waitUntilPendingDeletionsProcessed(t, catalog.StorageID)
			assert.False(t, catalog.App.IsLocalStorageFilePresent(t, partialFileNames[0]))

			testwait.Until(t, "the copy is stored from the second storage", func(ctx context.Context) error {
				catalog.App.Clock.Advance(2 * time.Hour)
				if err := catalog.App.RunJobPassWithContext(ctx, copyDeliveryJobName); err != nil {
					return err
				}

				if state := catalog.getCopyState(t, full.Copies, catalog.StorageID); state.Status != "STORED" {
					return fmt.Errorf("%w: %s", errCopyNotInStatus, state.ReportedStatus)
				}

				return nil
			})
			storedCopy := catalog.getCopyState(t, full.Copies, catalog.StorageID)
			assert.Equal(
				t,
				readBucketObject(t, second, full.FileNames[0]),
				catalog.readLocalFile(t, storedCopy.FileName),
			)
			assert.Equal(t, readBucketObject(t, second, full.FileNames[1]),
				catalog.readLocalFile(t, storedCopy.ManifestFileName))
		})

	t.Run("keeps the copy failing through its retries and stores it once the storage returns", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		catalog.Second.MakeUnavailable(t, catalog.Owner)
		full := catalog.seedStoredFull(t, storedFullSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive of a failing copy"),
			IsEncrypted: false, CreatedAt: time.Time{},
		})

		catalog.deliverCopyUntil(t, full.Copies, catalog.Second.StorageID, "FAILING")
		heldRetry := catalog.Second.HoldNextUpload(t, catalog.Owner, catalog.DatabaseID.String())
		catalog.App.Clock.Advance(2 * time.Minute)
		catalog.App.RunJobPass(t, copyDeliveryJobName)
		<-heldRetry.Started
		retryingCopy := catalog.getCopyState(t, full.Copies, catalog.Second.StorageID)
		assert.Equal(t, "COPYING", retryingCopy.Status)
		assert.Equal(t, "FAILING", catalog.getListedCopyStatus(t, full.Copies.ArtifactID, catalog.Second.StorageID))
		heldRetry.Release()
		catalog.waitUntilNoCopyRuns(t, catalog.Second.StorageID)
		assert.Equal(t, "FAILING", catalog.getListedCopyStatus(t, full.Copies.ArtifactID, catalog.Second.StorageID))

		catalog.Second.MakeAvailable(t, catalog.Owner)
		testwait.Until(t, "the copy is stored after the storage returns", func(ctx context.Context) error {
			catalog.App.Clock.Advance(2 * time.Hour)
			if err := catalog.App.RunJobPassWithContext(ctx, copyDeliveryJobName); err != nil {
				return err
			}

			if state := catalog.getCopyState(t, full.Copies, catalog.Second.StorageID); state.Status != "STORED" {
				return fmt.Errorf("%w: %s", errCopyNotInStatus, state.ReportedStatus)
			}

			return nil
		})
		catalog.Second.RequireFile(t, catalog.getCopyState(t, full.Copies, catalog.Second.StorageID).FileName)
		assert.Equal(t, "STORED", catalog.getListedCopyStatus(t, full.Copies.ArtifactID, catalog.Second.StorageID))
	})

	t.Run("returns a running copy to pending after a restart and stores it later in a new file", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		full := catalog.seedStoredFull(t, storedFullSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive copied across a restart"),
			IsEncrypted: false, CreatedAt: time.Time{},
		})
		heldUpload := catalog.Second.HoldNextUpload(t, catalog.Owner, catalog.DatabaseID.String())
		catalog.App.RunJobPass(t, copyDeliveryJobName)
		unfinishedFileName := <-heldUpload.Started

		catalog.App.RestartModules(t)
		heldUpload.Release()
		<-heldUpload.Finished

		restartedCopy := catalog.getCopyState(t, full.Copies, catalog.Second.StorageID)
		assert.Equal(t, "PENDING", restartedCopy.Status)
		assert.Equal(t, "PENDING", catalog.getListedCopyStatus(t, full.Copies.ArtifactID, catalog.Second.StorageID))
		storedCopy := catalog.deliverCopyUntil(t, full.Copies, catalog.Second.StorageID, "STORED")
		assert.NotEqual(t, unfinishedFileName, storedCopy.FileName)
		testwait.Until(t, "the unfinished copy file is deleted", func(ctx context.Context) error {
			if err := catalog.App.RunJobPassWithContext(ctx, storageFileDeletionJobName); err != nil {
				return err
			}

			for _, objectName := range listBucketObjects(t, catalog.Second) {
				if objectName == unfinishedFileName {
					return fmt.Errorf("%w: %s", errFilesStillStored, objectName)
				}
			}

			return nil
		})
		catalog.Second.RequireFile(t, storedCopy.FileName)
	})

	t.Run("returns a copy a stopped run left copying to pending when the application starts", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		full := catalog.seedStoredFull(t, storedFullSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("archive left copying"),
			IsEncrypted: false, CreatedAt: time.Time{},
		})
		catalog.App.ExecuteSQL(t, `UPDATE backups_physical_copies SET status = 'COPYING', attempt_count = 1
			WHERE backup_id = ? AND storage_id = ?`, full.Copies.ArtifactID, catalog.Second.StorageID)

		catalog.App.RestartModules(t)

		assert.Equal(t, "PENDING", catalog.getCopyState(t, full.Copies, catalog.Second.StorageID).Status)
		catalog.deliverCopyUntil(t, full.Copies, catalog.Second.StorageID, "STORED")
	})

	t.Run("copies a wal segment committed right before a stop once the application starts again", func(t *testing.T) {
		t.Parallel()
		catalog := newCopyDeliveryCatalog(t)
		segment := catalog.seedStoredWal(t, storedWalSpec{
			StorageIDs: []uuid.UUID{catalog.StorageID}, SegmentNo: 1, ReceivedAt: time.Time{},
		})

		catalog.App.RestartModules(t)

		assert.Equal(t, "PENDING", catalog.getListedCopyStatus(t, segment.Copies.ArtifactID, catalog.Second.StorageID))
		storedCopy := catalog.deliverCopyUntil(t, segment.Copies, catalog.Second.StorageID, "STORED")
		assert.Equal(t, "STORED", catalog.getListedCopyStatus(t, segment.Copies.ArtifactID, catalog.Second.StorageID))
		assert.Equal(t, catalog.readLocalFile(t, segment.FileNames[0]),
			readBucketObject(t, catalog.Second, storedCopy.FileName))
	})
}

// getCopiedWalFilename reads the WAL file name from the object name of a segment copy:
// <database>-WAL-tl<timeline>-<wal file name>-<attempt>.zst.
func getCopiedWalFilename(databaseID uuid.UUID, objectName string) string {
	withoutPrefix := strings.TrimPrefix(objectName, databaseID.String()+"-WAL-")
	nameParts := strings.SplitN(withoutPrefix, "-", 3)

	return nameParts[1]
}
