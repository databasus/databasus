package catalog_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/modules/storages"
)

func (catalog *catalogFixture) requireIncrementalDownload(t *testing.T, id uuid.UUID) string {
	t.Helper()
	var token apiclient.PhysicalRestoreToken
	catalog.call(
		t,
		catalogCall{
			Request:      apptest.PhysicalBackupTokenRequest(id),
			SessionToken: catalog.Owner.Token,
			StatusCode:   http.StatusCreated,
			Destination:  &token,
		},
	)
	download := catalog.call(
		t,
		catalogCall{Request: apptest.PhysicalDownloadRequest(token.Token), StatusCode: http.StatusOK},
	)
	require.Contains(t, string(download.Body), "full/base.tar")
	require.Contains(t, string(download.Body), "incr-1/base.tar")

	return string(download.Body)
}

func TestCascadePhysicalBackup(t *testing.T) {
	t.Parallel()

	t.Run("keeps the chain when the second file reaches the shared deadline", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		namespace := apptest.CreateLockedStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
		check := apptest.HoldFinalDeletionResponseUntilCancellation(t, catalog.Owner, namespace)
		catalog.saveStorageList(t, namespace.StorageID)
		full := catalog.seedStoredFull(
			t,
			storedFullSpec{StorageIDs: []uuid.UUID{namespace.StorageID}, Content: []byte("stored artifact")},
		)
		id := full.Copies.ArtifactID
		start := time.Now()
		response, err := catalog.Owner.Client.DeletePhysicalBackupWithResponse(t.Context(), id)
		require.NoError(t, err)
		require.Equal(t, 409, response.StatusCode(), string(response.Body))
		require.Equal(t, apiclient.ProblemCodeBackupDeletionBlocked, response.ApplicationproblemJSON409.Code)
		require.Empty(t, catalog.listPendingDeletionFileNames(t, namespace.StorageID))
		check.ReleaseAfterCancellation(t)
		require.Less(t, time.Since(start), 25*time.Second)
		catalog.App.RunJobPass(t, "storage_file_deletion")
		for _, name := range full.FileNames {
			namespace.RequireFile(t, name)
		}
		catalog.assertFullPresent(t, id)
		require.Empty(t, catalog.listPendingDeletionFileNames(t, namespace.StorageID))
		catalog.deleteFull(t, id)
		check.RequireRetry(t)
	})

	t.Run("preserves the subtree when a descendant of the selected incremental is held", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		namespace := apptest.CreateLockedStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
		catalog.StorageID = namespace.StorageID
		catalog.saveStorageList(t, namespace.StorageID)
		full := catalog.seedStoredFull(
			t,
			storedFullSpec{StorageIDs: []uuid.UUID{namespace.StorageID}, Content: []byte("stored artifact")},
		)
		id := full.Copies.ArtifactID
		parent := catalog.seedCascadeIncremental(t, id, 2)
		child := newIncrementalSeed(incrementalSeedSpec{
			DatabaseID:                catalog.DatabaseID,
			StorageID:                 namespace.StorageID,
			RootFullBackupID:          id,
			ParentIncrementalBackupID: &parent.ID,
			TimelineID:                1,
			StartLSN:                  catalogLSN(3),
			StopLSN:                   catalogLSN(4),
		})
		child.ManifestFileName = new(*child.FileName + ".manifest")
		child = catalog.insertIncremental(t, child)
		names := []string{*parent.FileName, *parent.ManifestFileName, *child.FileName, *child.ManifestFileName}
		catalog.publishNames(t, names...)
		catalog.App.ExecuteSQL(
			t,
			"UPDATE backups_physical SET backup_size_mb=? WHERE id IN (?,?,?)",
			float64(len("stored artifact"))/(1024*1024),
			id,
			parent.ID,
			child.ID,
		)
		wal := catalog.seedStoredWal(t, storedWalSpec{StorageIDs: []uuid.UUID{catalog.StorageID}, SegmentNo: 4})
		namespace.SetLegalHold(t, *child.FileName, minio.LegalHoldEnabled)

		response, err := catalog.Owner.Client.DeletePhysicalBackupWithResponse(t.Context(), parent.ID)
		require.NoError(t, err)
		require.Equal(t, 409, response.StatusCode(), string(response.Body))
		require.Equal(t, apiclient.ProblemCodeBackupDeletionBlocked, response.ApplicationproblemJSON409.Code)
		catalog.assertIncrementalPresent(t, parent.ID)
		catalog.assertIncrementalPresent(t, child.ID)
		require.Empty(t, catalog.listPendingDeletionFileNames(t, namespace.StorageID))
		require.Contains(t, catalog.requireIncrementalDownload(t, child.ID), "incr-2/base.tar")

		namespace.SetLegalHold(t, *child.FileName, minio.LegalHoldDisabled)
		removed, err := catalog.Owner.Client.DeletePhysicalBackupWithResponse(t.Context(), parent.ID)
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, removed.StatusCode(), string(removed.Body))
		catalog.assertIncrementalGone(t, parent.ID)
		catalog.assertIncrementalGone(t, child.ID)
		catalog.assertFullPresent(t, id)
		catalog.assertWalPresent(t, wal.Copies.ArtifactID)
		require.ElementsMatch(t, names, catalog.listPendingDeletionFileNames(t, namespace.StorageID))
	})

	t.Run("preserves the full and WAL when a manifest is held", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		namespace := apptest.CreateLockedStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
		catalog.saveStorageList(t, catalog.StorageID, namespace.StorageID)
		full := catalog.seedStoredFull(
			t,
			storedFullSpec{
				StorageIDs: []uuid.UUID{namespace.StorageID, catalog.StorageID},
				Content:    []byte("stored artifact"),
			},
		)
		id := full.Copies.ArtifactID
		incremental := catalog.seedCascadeIncremental(t, id, 2)
		catalog.publishNames(t, *incremental.FileName, *incremental.ManifestFileName)
		catalog.App.ExecuteSQL(
			t,
			"UPDATE backups_physical SET backup_size_mb=? WHERE id IN (?,?)",
			float64(len("stored artifact"))/(1024*1024),
			id,
			incremental.ID,
		)
		wal := catalog.seedStoredWal(t, storedWalSpec{StorageIDs: []uuid.UUID{catalog.StorageID}, SegmentNo: 3})
		namespace.SetLegalHold(t, full.FileNames[1], minio.LegalHoldEnabled)
		denied, err := catalog.Owner.Client.DeletePhysicalBackupWithResponse(t.Context(), id)
		require.NoError(t, err)
		require.Equal(t, 409, denied.StatusCode(), string(denied.Body))
		require.Equal(t, "backup_deletion_blocked", string(denied.ApplicationproblemJSON409.Code))
		catalog.assertFullPresent(t, id)
		require.Empty(t, catalog.listPendingDeletionFileNames(t, namespace.StorageID))
		require.Empty(t, catalog.listPendingDeletionFileNames(t, catalog.StorageID))
		catalog.assertWalPresent(t, wal.Copies.ArtifactID)
		catalog.requireIncrementalDownload(t, incremental.ID)

		namespace.SetLegalHold(t, full.FileNames[1], minio.LegalHoldDisabled)
		removed, err := catalog.Owner.Client.DeletePhysicalBackupWithResponse(t.Context(), id)
		require.NoError(t, err)
		require.Equal(t, 204, removed.StatusCode(), string(removed.Body))
		catalog.assertFullGone(t, id)
		require.ElementsMatch(t, full.FileNames, catalog.listPendingDeletionFileNames(t, namespace.StorageID))
		catalog.assertIncrementalGone(t, incremental.ID)
		catalog.assertWalGone(t, wal.Copies.ArtifactID)
		names := []string{*incremental.FileName, *incremental.ManifestFileName}
		require.ElementsMatch(
			t,
			slices.Concat(names, wal.FileNames, full.FileNames),
			catalog.listPendingDeletionFileNames(t, catalog.StorageID),
		)
	})

	for _, scenario := range []struct {
		name       string
		shouldStop bool
	}{
		{"rejects late publication when a peer deletes the parent before registration", false},
		{"reclaims the registered file at its deadline when the caller stops after a cascade", true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t, apptest.WithStorageWriteBarriers())
			peer := *catalog
			peer.App = catalog.App.StartConcurrentInstance(t)
			target := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
			catalog.saveStorageList(t, catalog.StorageID, target)
			full := catalog.seedStoredFull(
				t,
				storedFullSpec{StorageIDs: []uuid.UUID{catalog.StorageID}, Content: []byte("primary")},
			)
			pause := catalog.App.HoldLocalWrites(t, apptest.BeforeRegistration, "")
			catalog.App.RunJobPass(t, copyDeliveryJobName)
			name := pause.Wait(t)
			peer.deleteFull(t, full.Copies.ArtifactID)
			catalog.assertFullGone(t, full.Copies.ArtifactID)
			require.Empty(t, catalog.pendingFiles(t, target))
			after := catalog.App.HoldLocalWrites(t, apptest.AfterRegistration, name)
			pause.Release()
			after.Wait(t)
			var deadline time.Time
			catalog.App.QuerySQL(
				t,
				&deadline,
				"SELECT not_before FROM storages_pending_file_deletions WHERE storage_id=? AND file_name=? AND cleanup_workspace_id IS NULL AND cleanup_database_id IS NULL",
				target,
				name,
			)
			require.True(t, deadline.After(catalog.App.Clock.Now()))
			if scenario.shouldStop {
				catalog.App.ExecuteSQL(
					t,
					`CREATE FUNCTION refuse_schedule() RETURNS trigger AS $$ BEGIN RAISE EXCEPTION 'scheduling unavailable'; END $$ LANGUAGE plpgsql`,
				)
				catalog.App.ExecuteSQL(
					t,
					"CREATE TRIGGER refuse_schedule BEFORE UPDATE ON storages_pending_file_deletions FOR EACH ROW EXECUTE FUNCTION refuse_schedule()",
				)
				catalog.App.StopModules()
			}
			after.Release()
			catalog.App.WaitForBackupRuns(t)
			if scenario.shouldStop {
				catalog.App.ExecuteSQL(t, "DROP TRIGGER refuse_schedule ON storages_pending_file_deletions")
			}
			catalog.assertFullGone(t, full.Copies.ArtifactID)
			require.True(t, catalog.App.IsLocalStorageFilePresent(t, name))
			catalog.App.Clock.Set(deadline)
			peer.App.RunJobPass(t, storageFileDeletionJobName)
			assert.False(t, catalog.App.IsLocalStorageFilePresent(t, name))
			assert.Empty(t, catalog.pendingFiles(t, target))
		})
	}
	t.Run("deletes all chain rows and stored objects while another timeline survives", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{})
		first := catalog.seedCascadeIncremental(t, full.ID, 1)
		second := catalog.seedCascadeIncremental(t, full.ID, 2)
		history := catalog.seedHistory(t, 1)
		successor := catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 10, TimelineID: 2})

		names := []string{
			*full.FileName,
			*full.ManifestFileName,
			history.FileName,
		}
		for _, incremental := range []*apptest.PhysicalIncrementalBackupSeed{first, second} {
			names = append(
				names,
				*incremental.FileName,
				*incremental.ManifestFileName,
			)
		}
		segments := []*apptest.PhysicalWalSegmentSeed{}
		for index := 1; index <= 3; index++ {
			wal := catalog.seedCascadeWal(t, cascadeWalSpec{Segment: index})
			segments = append(segments, wal)
			names = append(names, *wal.FileName)
		}

		catalog.publishNames(t, names...)
		catalog.deleteFull(t, full.ID)

		catalog.assertFullGone(t, full.ID)
		catalog.assertIncrementalGone(t, first.ID)
		catalog.assertIncrementalGone(t, second.ID)
		for _, wal := range segments {
			catalog.assertWalGone(t, wal.ID)
		}
		catalog.assertHistoryPresent(t, history.ID, false)
		catalog.assertFilesDeleted(t, names...)
		catalog.assertFullPresent(t, successor.ID)
	})
	t.Run("keeps the next full boundary segment when deleting its predecessor", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{})
		catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 4, Offset: 0x28})
		owned := catalog.seedCascadeWal(t, cascadeWalSpec{Segment: 1})
		boundary := catalog.seedCascadeWal(t, cascadeWalSpec{Segment: 4})
		catalog.publishNames(t, *owned.FileName, *boundary.FileName)

		catalog.deleteFull(t, full.ID)

		catalog.assertWalGone(t, owned.ID)
		catalog.assertWalPresent(t, boundary.ID)
		assert.True(t, catalog.App.IsLocalStorageFilePresent(t, *boundary.FileName))
	})
	t.Run("keeps shared WAL restorable when an older full survives", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		locked := apptest.CreateLockedStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
		catalog.saveStorageList(t, catalog.StorageID, locked.StorageID)
		predecessor := catalog.seedCascadeFull(t, cascadeFullSpec{Age: time.Hour})
		catalog.publishNames(t, *predecessor.FileName, *predecessor.ManifestFileName)
		catalog.App.ExecuteSQL(
			t,
			"UPDATE backups_physical SET backup_size_mb=? WHERE id=?",
			float64(len("stored artifact"))/(1024*1024),
			predecessor.ID,
		)
		successor := catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 2, Age: 55 * time.Minute})

		segments := []*apptest.PhysicalWalSegmentSeed{}
		for index := 1; index <= 3; index++ {
			wal := catalog.seedCascadeWal(
				t,
				cascadeWalSpec{Segment: index, Age: time.Hour - time.Duration(4+(index-1)*3)*time.Minute},
			)
			catalog.publishNames(t, *wal.FileName)
			segments = append(segments, wal)
		}

		shared := catalog.seedStoredWal(t, storedWalSpec{StorageIDs: []uuid.UUID{locked.StorageID}, SegmentNo: 4})
		locked.SetLegalHold(t, shared.FileNames[0], minio.LegalHoldEnabled)
		catalog.deleteFull(t, successor.ID)
		catalog.assertWalPresent(t, shared.Copies.ArtifactID)
		require.Empty(t, catalog.listPendingDeletionFileNames(t, locked.StorageID))
		for _, wal := range segments {
			catalog.assertWalPresent(t, wal.ID)
			assert.True(t, catalog.App.IsLocalStorageFilePresent(t, *wal.FileName))
		}
		catalog.assertFullPresent(t, predecessor.ID)

		var token struct {
			Token string `json:"token"`
		}
		catalog.call(
			t,
			catalogCall{
				Request:      apptest.PhysicalPitrTokenRequest(catalog.DatabaseID, nil),
				SessionToken: catalog.Owner.Token,
				StatusCode:   http.StatusCreated,
				Destination:  &token,
			},
		)
		require.NotEmpty(t, token.Token)
		download := catalog.call(
			t,
			catalogCall{Request: apptest.PhysicalDownloadRequest(token.Token), StatusCode: http.StatusOK},
		)
		require.Contains(t, string(download.Body), "full/base.tar")
		require.Contains(t, string(download.Body), "wal/"+fmtWalName(1, 4)+".zst")
		require.Contains(t, string(download.Body), "wal segment "+fmtWalName(1, 4))
		locked.SetLegalHold(t, shared.FileNames[0], minio.LegalHoldDisabled)
	})
	t.Run("keeps WAL and history when another full is running", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{})
		wal := catalog.seedCascadeWal(t, cascadeWalSpec{Segment: 1})
		history := catalog.seedHistory(t, 1)
		catalog.insertFull(
			t,
			newInProgressFull(
				inProgressFullSpec{DatabaseID: catalog.DatabaseID, StorageID: catalog.StorageID, TimelineID: 1},
			),
		)

		catalog.deleteFull(t, full.ID)
		catalog.assertWalPresent(t, wal.ID)
		catalog.assertHistoryPresent(t, history.ID, true)
	})
	t.Run("removes an incremental with no stored file when deleting its full", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{})
		incremental := catalog.insertIncremental(
			t,
			&apptest.PhysicalIncrementalBackupSeed{
				DatabaseID:       catalog.DatabaseID,
				StorageID:        catalog.StorageID,
				RootFullBackupID: full.ID,
				TimelineID:       1,
				Status:           "CHAIN_BROKEN",
				ErrorReason:      new("SUMMARIZER_OFF"),
			},
		)

		catalog.deleteFull(t, full.ID)

		catalog.assertFullGone(t, full.ID)
		catalog.assertIncrementalGone(t, incremental.ID)
	})
	t.Run("deletes only part of the WAL within the cleaner budget and keeps its full", func(t *testing.T) {
		t.Parallel()

		cleaner := newCleanerCatalog(t)
		catalog := cleaner.catalogFixture
		configureRetentionSchedule(&cleaner.Config)
		cleaner.Config.Retention.ChainsCount = 1
		locked := apptest.CreateLockedStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
		checks := locked.ObserveInspections(t, catalog.Owner)
		cleaner.listedStorageIDs = []uuid.UUID{catalog.StorageID, locked.StorageID}
		catalog.saveStorageList(t, cleaner.listedStorageIDs...)

		full := cleaner.seedChainFull(t, chainFullSpec{TimelineID: 2, AgeHours: 20})
		cleaner.seedChainFull(t, chainFullSpec{StartSegment: 100, AgeHours: 10})
		active := cleaner.seedChainFull(t, chainFullSpec{StartSegment: 200, AgeHours: 0})
		catalog.App.ExecuteSQL(t, "UPDATE backups_physical SET backup_size_mb=1 WHERE id=?", active.ID)

		old := full.CreatedAt.Add(time.Hour)
		history := catalog.seedStoredHistory(
			t,
			storedHistorySpec{StorageID: locked.StorageID, TimelineID: 2, CreatedAt: full.CreatedAt},
		)
		incremental := newIncrementalSeed(incrementalSeedSpec{
			DatabaseID: catalog.DatabaseID, StorageID: locked.StorageID, RootFullBackupID: full.ID, TimelineID: 2,
			StartLSN: catalogLSN(3), StopLSN: catalogLSN(4),
		})
		incremental.ManifestFileName = new(*incremental.FileName + ".manifest")
		incremental.CreatedAt = old
		catalog.insertIncremental(t, incremental)
		segments := []*apptest.PhysicalWalSegmentSeed{}
		for index := 1; index <= 6; index++ {
			wal := newWalSeed(walSeedSpec{
				DatabaseID: catalog.DatabaseID, StorageID: catalog.StorageID, TimelineID: 2,
				WalFilename: fmtWalName(2, index), StartLSN: catalogLSN(index), EndLSN: catalogLSN(index + 1),
			})
			if index == 6 {
				wal.StorageID = locked.StorageID
			}
			wal.CompressedSizeMb = 80
			wal.ReceivedAt = old
			segments = append(segments, catalog.insertWal(t, wal))
		}
		files := []string{*segments[5].FileName, *incremental.FileName, *incremental.ManifestFileName}
		for _, name := range files {
			catalog.publishContent(
				t,
				storages.StoredFileReference{StorageID: locked.StorageID, FileName: name},
				[]byte("artifact"),
			)
		}

		for _, name := range append(files, history.FileNames...) {
			locked.SetLegalHold(t, name, minio.LegalHoldEnabled)
			cleaner.clean(t, apiclient.PhysicalRetentionPolicyCHAINS)
			catalog.assertFullPresent(t, full.ID)
			catalog.assertIncrementalPresent(t, incremental.ID)
			catalog.assertHistoryPresent(t, history.Copies.ArtifactID, true)
			require.Empty(t, catalog.listPendingDeletionFileNames(t, catalog.StorageID), name)
			require.Empty(t, catalog.listPendingDeletionFileNames(t, locked.StorageID), name)
			for _, wal := range segments {
				catalog.assertWalPresent(t, wal.ID)
			}
			locked.SetLegalHold(t, name, minio.LegalHoldDisabled)
		}
		late := segments[4]
		catalog.publishNames(t, *late.FileName)
		copies := walCopiesOf(late.ID)
		catalog.planPendingCopies(t, copies)
		var secondary copyState
		err := checks.DuringCheck(t, func() error {
			return catalog.App.RunJobPassWithContext(t.Context(), "backups_physical_cleaner")
		}, func() {
			secondary = catalog.deliverCopyUntil(t, copies, locked.StorageID, "STORED")
			locked.SetLegalHold(t, secondary.FileName, minio.LegalHoldEnabled)
		})
		require.NoError(t, err)
		for _, wal := range segments {
			catalog.assertWalPresent(t, wal.ID)
		}
		require.Empty(t, catalog.listPendingDeletionFileNames(t, catalog.StorageID))
		require.Empty(t, catalog.listPendingDeletionFileNames(t, locked.StorageID))
		locked.SetLegalHold(t, secondary.FileName, minio.LegalHoldDisabled)

		cleaner.clean(t, apiclient.PhysicalRetentionPolicyCHAINS)
		catalog.assertFullPresent(t, full.ID)
		for index, wal := range segments {
			require.Equal(t, index >= 4, cleaner.walExists(t, wal.ID))
		}
		cleaner.clean(t, apiclient.PhysicalRetentionPolicyCHAINS)
		catalog.assertFullGone(t, full.ID)
		catalog.assertIncrementalGone(t, incremental.ID)
		catalog.assertHistoryPresent(t, history.Copies.ArtifactID, false)
		for _, wal := range segments {
			catalog.assertWalGone(t, wal.ID)
		}
	})
	t.Run("sheds dependent rows while keeping a retained full", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		locked := apptest.CreateLockedStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
		destinations := []uuid.UUID{catalog.StorageID, locked.StorageID}
		catalog.saveStorageList(t, destinations...)
		full := catalog.seedStoredFull(
			t,
			storedFullSpec{
				StorageIDs: destinations,
				Content:    []byte("full"),
				CreatedAt:  time.Now().UTC().Add(-80 * time.Hour),
			},
		)
		locked.SetLegalHold(t, full.FileNames[0], minio.LegalHoldEnabled)
		catalog.seedCascadeFull(t, cascadeFullSpec{Segment: 10, Age: 60 * time.Hour})
		incremental := catalog.seedCascadeIncremental(t, full.Copies.ArtifactID, 1)
		wal := catalog.seedCascadeWal(t, cascadeWalSpec{Segment: 1, Age: 70 * time.Hour})
		catalog.App.ExecuteSQL(
			t,
			"UPDATE backups_physical SET created_at=?,completed_at=? WHERE id=?",
			time.Now().UTC().Add(-75*time.Hour),
			time.Now().UTC().Add(-74*time.Hour),
			incremental.ID,
		)

		catalog.keepFullPass(t, destinations)

		catalog.assertFullPresent(t, full.Copies.ArtifactID)
		catalog.assertIncrementalGone(t, incremental.ID)
		catalog.assertWalGone(t, wal.ID)
	})
	t.Run("hands every physical artifact to file cleanup after database deletion", func(t *testing.T) {
		t.Parallel()

		catalog := newCatalog(t)
		full := catalog.seedCascadeFull(t, cascadeFullSpec{})
		history := catalog.seedHistory(t, 1)
		names := []string{*full.FileName, *full.ManifestFileName, history.FileName}
		catalog.publishNames(t, names...)

		response, err := catalog.Owner.Client.DeleteDatabaseWithResponse(t.Context(), catalog.DatabaseID)
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, response.StatusCode(), "%s", response.Body)
		catalog.assertFilesDeleted(t, names...)
	})
}
