package files

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/storages/internal/providers"
	"databasus-backend/internal/modules/storages/internal/providers/local"
)

type failingDestination struct {
	*os.File
	operation string
}

func (d failingDestination) Write(content []byte) (int, error) {
	if d.operation == "write" {
		n, err := d.File.Write(content[:1])
		if err != nil {
			return n, err
		}
		return n, syscall.ENOSPC
	}
	return d.File.Write(content)
}

func (d failingDestination) Sync() error {
	if d.operation == "sync" {
		return syscall.EIO
	}
	return d.File.Sync()
}

func (d failingDestination) Close() error {
	err := d.File.Close()
	if d.operation == "close" {
		return syscall.EIO
	}
	return err
}

func (f *testFiles) useLocal(t *testing.T, wrap func(*os.File) local.Destination) providers.LocalFolders {
	t.Helper()
	folders := providers.LocalFolders{DataFolder: t.TempDir(), TempFolder: t.TempDir()}
	f.locator.provider = local.New(
		local.Deps{Folders: folders, Repositories: local.Repositories{}, WrapDestination: wrap},
	)
	f.locator.settings = local.Settings{}
	return folders
}

func TestLocalWriteFailures(t *testing.T) {
	t.Parallel()
	t.Run("closes and removes the empty destination when registration loses a race", func(t *testing.T) {
		t.Parallel()
		files := newTestFiles(t)
		reference := StoredFileReference{StorageID: files.createStorage(t), FileName: "collision"}
		var opened *os.File
		folders := files.useLocal(t, func(file *os.File) local.Destination {
			opened = file
			files.requestDeletions(t, reference)
			return file
		})
		payload := strings.NewReader("payload")
		receipt, err := files.store.WriteFile(t.Context(), reference, payload)
		require.ErrorIs(t, err, ErrFileNameAlreadyRegistered)
		assert.Zero(t, receipt)
		assert.Equal(t, int(payload.Size()), payload.Len())
		require.NotNil(t, opened)
		_, err = opened.Stat()
		require.ErrorIs(t, err, os.ErrClosed)
		assert.NoFileExists(t, filepath.Join(folders.DataFolder, reference.FileName))
	})

	for _, operation := range []string{"write", "sync", "close"} {
		t.Run("removes the direct file after a "+operation+" failure", func(t *testing.T) {
			t.Parallel()
			files := newTestFiles(t)
			folders := files.useLocal(
				t,
				func(file *os.File) local.Destination { return failingDestination{File: file, operation: operation} },
			)
			reference := StoredFileReference{StorageID: files.createStorage(t), FileName: "artifact"}
			receipt, err := files.store.WriteFile(t.Context(), reference, strings.NewReader("payload"))
			if operation == "write" {
				require.ErrorIs(t, err, syscall.ENOSPC)
			} else {
				require.ErrorIs(t, err, syscall.EIO)
			}
			assert.Zero(t, receipt)
			require.True(t, files.isDue(t, reference))
			path := filepath.Join(folders.DataFolder, reference.FileName)
			content, err := os.ReadFile(path)
			require.NoError(t, err)
			if operation == "write" {
				assert.Equal(t, "p", string(content))
			} else {
				assert.Equal(t, "payload", string(content))
			}
			entries, err := os.ReadDir(folders.TempFolder)
			require.NoError(t, err)
			assert.Empty(t, entries)
			files.runPass(t)
			assert.NoFileExists(t, path)
			_, isPending := files.findPending(t, reference)
			assert.False(t, isPending)
		})
	}
}

func testLocalRegistration(t *testing.T) {
	t.Parallel()
	files := newTestFiles(t)
	var hasOpened bool
	folders := files.useLocal(t, func(file *os.File) local.Destination {
		hasOpened = true
		return file
	})
	reference := StoredFileReference{StorageID: files.createStorage(t), FileName: "collision"}
	files.requestDeletions(t, reference)
	claimed, err := files.job.claimDue(t.Context(), files.clock.Now())
	require.NoError(t, err)
	require.Len(t, claimed, 1)
	before, isPending := files.findPending(t, reference)
	require.True(t, isPending)

	payload := strings.NewReader("payload")
	receipt, err := files.store.WriteFile(t.Context(), reference, payload)
	require.ErrorIs(t, err, ErrFileNameAlreadyRegistered)
	assert.Zero(t, receipt)
	assert.False(t, hasOpened)
	assert.Equal(t, int(payload.Size()), payload.Len())
	assert.NoFileExists(t, filepath.Join(folders.DataFolder, reference.FileName))
	after, isPending := files.findPending(t, reference)
	require.True(t, isPending)
	assert.Equal(t, before, after)

	files.job.attemptDeletion(t.Context(), claimed[0])
	_, isPending = files.findPending(t, reference)
	require.False(t, isPending)
	receipt, err = files.store.WriteFile(t.Context(), reference, payload)
	require.NoError(t, err)
	assert.NotZero(t, receipt)
	content, err := os.ReadFile(filepath.Join(folders.DataFolder, reference.FileName))
	require.NoError(t, err)
	assert.Equal(t, "payload", string(content))
}

func testCanceledSave(t *testing.T, shouldRefuse bool) {
	t.Helper()
	files := newTestFiles(t)
	files.useLocal(t, nil)
	reference := StoredFileReference{StorageID: files.createStorage(t), FileName: "canceled"}
	if shouldRefuse {
		files.execute(
			t,
			`CREATE FUNCTION refuse_schedule() RETURNS trigger AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$ LANGUAGE plpgsql`,
		)
		files.execute(
			t,
			"CREATE TRIGGER refuse_schedule BEFORE UPDATE ON storages_pending_file_deletions FOR EACH ROW EXECUTE FUNCTION refuse_schedule()",
		)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	source, writer := io.Pipe()
	defer func() { _ = source.Close() }()
	finished := make(chan error, 1)
	go func() { _, err := files.store.WriteFile(ctx, reference, source); finished <- err }()
	_, err := writer.Write([]byte("bytes"))
	require.NoError(t, err)
	cancel()
	require.NoError(t, writer.Close())
	require.ErrorIs(t, <-finished, context.Canceled)
	pending, exists := files.findPending(t, reference)
	require.True(t, exists)
	if shouldRefuse {
		assert.Equal(t, files.clock.Now().Add(testTimings().CommitWindow), pending.NotBefore.UTC())
	} else {
		assert.True(t, files.isDue(t, reference))
	}
}
