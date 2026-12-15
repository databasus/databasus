package storages_test

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testfiles"
	"databasus-backend/internal/modules/storages"
)

func TestRequestFileDeletions(t *testing.T) {
	t.Parallel()
	t.Run("rolls back earlier requests when another stored file appears after inspection", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		storage := tm.createLocalStorage(t, "Local")
		store, transactor := tm.app.OpenLocalStorage(t)
		first := storages.StoredFileReference{StorageID: storage.Id, FileName: "backup"}
		late := storages.StoredFileReference{StorageID: storage.Id, FileName: "new-copy"}
		tm.app.PublishStorageFile(t, first, strings.NewReader("first"))
		checked, err := store.CheckFileDeletions(t.Context(), []storages.StoredFileReference{first})
		require.NoError(t, err)
		tm.app.PublishStorageFile(t, late, strings.NewReader("second"))

		err = transactor.Transaction(checked.WithContext(t.Context()), func(ctx context.Context) error {
			require.NoError(t, store.RequestFileDeletions(ctx, []storages.StoredFileReference{first}))
			return store.RequestFileDeletions(ctx, []storages.StoredFileReference{late})
		})

		require.ErrorIs(t, err, storages.ErrDeletionBlocked)
		require.Zero(t, countPendingDeletions(t, tm.app, storage.Id))
	})
}

func TestStorageFileCleanup(t *testing.T) {
	t.Parallel()

	t.Run("preserves existing names after collisions and repeated cleanup", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		storage := tm.createLocalStorage(t, "Local")
		names := []string{"regular", "empty", "link"}
		require.NoError(t, os.WriteFile(tm.app.GetLocalStorageFilePath("regular"), []byte("original"), 0o600))
		require.NoError(t, os.WriteFile(tm.app.GetLocalStorageFilePath("empty"), nil, 0o600))
		require.NoError(t, os.Symlink("regular", tm.app.GetLocalStorageFilePath("link")))
		for _, name := range names {
			ref := storages.StoredFileReference{StorageID: storage.Id, FileName: name, IsUnpublished: true}
			payload := strings.NewReader("replacement")
			require.ErrorIs(t, tm.app.WriteStorageFile(t.Context(), ref, payload), os.ErrExist)
			assert.Equal(t, int(payload.Size()), payload.Len())
			for range 2 {
				tm.app.RequestStorageFileDeletions(
					t,
					storages.FileDeletionRequest{References: []storages.StoredFileReference{ref}},
				)
			}
		}
		assert.Zero(t, countPendingDeletions(t, tm.app, storage.Id))
		tm.app.WriteUnpublishedFile(t, storage.Id, "registered")
		require.NoError(t, os.Truncate(tm.app.GetLocalStorageFilePath("registered"), 0))
		tm.app.RestartModules(t)
		tm.app.Clock.Advance(time.Minute)
		tm.app.RunJobPass(t, "storage_file_deletion")
		assert.False(t, tm.app.IsLocalStorageFilePresent(t, "registered"))
		for _, name := range names[:2] {
			content, err := os.ReadFile(tm.app.GetLocalStorageFilePath(name))
			require.NoError(t, err)
			if name == "regular" {
				assert.Equal(t, "original", string(content))
			} else {
				assert.Empty(t, content)
			}
		}
		link, err := os.Readlink(tm.app.GetLocalStorageFilePath("link"))
		require.NoError(t, err)
		assert.Equal(t, "regular", link)
	})
	t.Run("retries the partial target after deletion is refused", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		storage := tm.createLocalStorage(t, "Local")
		ref := storages.StoredFileReference{StorageID: storage.Id, FileName: "partial"}
		tm.app.PublishStorageFile(
			t,
			storages.StoredFileReference{StorageID: storage.Id, FileName: "stored"},
			strings.NewReader("committed"),
		)
		tm.app.WriteUnpublishedFile(t, storage.Id, "closed")
		require.NoError(t, os.WriteFile(tm.app.GetLocalStorageFilePath("neighbor"), nil, 0o600))
		temporary := filepath.Join(tm.app.GetTempFolder(), "partial")
		require.NoError(t, os.WriteFile(temporary, []byte("old"), 0o600))
		source := io.MultiReader(strings.NewReader("partial"), iotest.ErrReader(io.ErrUnexpectedEOF))
		require.ErrorIs(t, tm.app.WriteStorageFile(t.Context(), ref, source), io.ErrUnexpectedEOF)
		tm.app.RequestStorageFileDeletions(
			t,
			storages.FileDeletionRequest{
				References: []storages.StoredFileReference{{StorageID: storage.Id, FileName: "old"}},
			},
		)
		require.NoError(t, os.WriteFile(filepath.Join(tm.app.GetTempFolder(), "old"), nil, 0o600))
		restorePartial := testfiles.RefuseRemoval(t, tm.app.GetLocalStorageFilePath("partial"))
		restoreClosed := testfiles.RefuseRemoval(t, tm.app.GetLocalStorageFilePath("closed"))
		tm.app.RunJobPass(t, "storage_file_deletion")
		assert.True(t, tm.app.IsLocalStorageFilePresent(t, "partial"))
		assert.Equal(t, 2, countPendingDeletions(t, tm.app, storage.Id))
		restoreClosed()
		restorePartial()
		tm.app.RestartModules(t)
		tm.app.Clock.Advance(time.Minute)
		tm.app.RunJobPass(t, "storage_file_deletion")
		assert.Zero(t, countPendingDeletions(t, tm.app, storage.Id))
		assert.False(t, tm.app.IsLocalStorageFilePresent(t, "partial"))
		assert.False(t, tm.app.IsLocalStorageFilePresent(t, "closed"))
		assert.True(t, tm.app.IsLocalStorageFilePresent(t, "stored"))
		assert.True(t, tm.app.IsLocalStorageFilePresent(t, "neighbor"))
		assert.FileExists(t, temporary)
		assert.FileExists(t, filepath.Join(tm.app.GetTempFolder(), "old"))
	})
	t.Run("skips a live local writer until it exits", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t, apptest.WithStorageWriteBarriers())
		storage := tm.createLocalStorage(t, "Local")
		barrier := tm.app.HoldLocalWrites(t, apptest.AfterRegistration, "active")
		finished := make(chan error, 1)
		go func() {
			finished <- tm.app.WriteStorageFile(t.Context(), storages.StoredFileReference{StorageID: storage.Id, FileName: "active"}, strings.NewReader("payload"))
		}()
		barrier.Wait(t)
		tm.app.Clock.Advance(time.Minute)
		tm.app.RunJobPass(t, "storage_file_deletion")
		require.True(t, tm.app.IsLocalStorageFilePresent(t, "active"))
		barrier.Release()
		require.NoError(t, <-finished)
		tm.app.Clock.Advance(time.Minute)
		tm.app.RunJobPass(t, "storage_file_deletion")
		assert.False(t, tm.app.IsLocalStorageFilePresent(t, "active"))
	})
	t.Run("keeps retrying beyond five failures and a day after a restart", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)
		source := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)
		reference := storages.StoredFileReference{StorageID: source.StorageID, FileName: "outstanding.dump"}
		tm.app.PublishStorageFile(t, reference, strings.NewReader("remaining"))
		scope := &storages.CleanupScope{DatabaseID: uuid.New(), WorkspaceID: tm.workspace.Id}
		tm.app.RequestStorageFileDeletions(
			t,
			storages.FileDeletionRequest{
				References: []storages.StoredFileReference{reference, reference},
				Scope:      scope,
			},
		)
		source.MakeUnavailable(t, tm.owner)

		for range 7 {
			tm.app.RunJobPass(t, "storage_file_deletion")
			tm.app.Clock.Advance(25 * time.Hour)
		}

		tm.app.RestartModules(t)
		tm.app.RunJobPass(t, "storage_file_deletion")

		assert.Equal(t, 1, countPendingDeletions(t, tm.app, source.StorageID))
		var attempts int
		tm.app.QuerySQL(
			t,
			&attempts,
			"SELECT attempt_count FROM storages_pending_file_deletions WHERE storage_id=?",
			source.StorageID,
		)
		assert.Equal(t, 8, attempts)

		response, err := tm.owner.Client.DeleteWorkspaceWithResponse(t.Context(), tm.workspace.Id)
		require.NoError(t, err)
		requireProblem(
			t,
			response.StatusCode(),
			response.Body,
			http.StatusConflict,
			apiclient.ProblemCodeCleanupPending,
		)
		assert.Equal(t, 1, countPendingDeletions(t, tm.app, source.StorageID))

		removed, err := tm.owner.Client.DeleteStorageWithResponse(t.Context(), source.StorageID,
			&apiclient.DeleteStorageParams{ShouldAbandonCleanup: new(true)})
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, removed.StatusCode(), "%s", removed.Body)

		response, err = tm.owner.Client.DeleteWorkspaceWithResponse(t.Context(), tm.workspace.Id)
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, response.StatusCode(), "%s", response.Body)
	})

	t.Run(
		"retains original attribution and removes confirmed files when deletion requests are duplicated",
		func(t *testing.T) {
			t.Parallel()

			tm := newTeam(t)
			storage := tm.createLocalStorage(t, "Old storage")
			reference := storages.StoredFileReference{StorageID: storage.Id, FileName: "old.dump"}
			tm.app.PublishStorageFile(t, reference, strings.NewReader("old backup"))
			scope := &storages.CleanupScope{DatabaseID: uuid.New(), WorkspaceID: tm.workspace.Id}
			tm.app.RequestStorageFileDeletions(
				t,
				storages.FileDeletionRequest{References: []storages.StoredFileReference{reference}, Scope: scope},
			)
			tm.app.RequestStorageFileDeletions(
				t,
				storages.FileDeletionRequest{
					References: []storages.StoredFileReference{reference},
					Scope:      &storages.CleanupScope{DatabaseID: uuid.New(), WorkspaceID: uuid.New()},
				},
			)
			var scopeIDs []uuid.UUID
			tm.app.QuerySQL(
				t,
				&scopeIDs,
				"SELECT cleanup_workspace_id FROM storages_pending_file_deletions WHERE storage_id=?",
				storage.Id,
			)
			assert.Equal(t, []uuid.UUID{tm.workspace.Id}, scopeIDs)

			tm.app.RestartModules(t)
			tm.app.RunJobPass(t, "storage_file_deletion")

			assert.Zero(t, countPendingDeletions(t, tm.app, storage.Id))
			assert.False(t, tm.app.IsLocalStorageFilePresent(t, reference.FileName))
		},
	)
}
