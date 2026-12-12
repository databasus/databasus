package apptest

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages"
)

// getTestFileTimings keep the windows short, so a test moves the manual clock a few seconds to make a
// file due. AttemptLease bounds a real provider call, so it stays long enough for a slow machine.
func getTestFileTimings() storages.FileTimings {
	return storages.FileTimings{
		CommitWindow:   2 * time.Second,
		AttemptLease:   10 * time.Second,
		RetryBaseDelay: 10 * time.Millisecond,
		RetryMaxDelay:  50 * time.Millisecond,
		WorkerTick:     10 * time.Millisecond,
		ClaimBatchSize: 10,
	}
}

// WriteUnpublishedFile writes a file to the storage through the file store and publishes nothing,
// so the file keeps its pending deletion, as the files of a backup that never committed do.
func (a *App) WriteUnpublishedFile(tb testing.TB, storageID uuid.UUID, fileName string) {
	tb.Helper()

	_, err := a.app.WriteStorageFile(
		tb.Context(),
		storages.StoredFileReference{StorageID: storageID, FileName: fileName},
		strings.NewReader("written by "+tb.Name()),
	)
	if err != nil {
		tb.Fatalf("write %s to storage %s: %v", fileName, storageID, err)
	}
}

// IsLocalStorageFilePresent tells whether a local storage without a sub-path still holds the file,
// which it keeps directly in the data folder of the application.
func (a *App) IsLocalStorageFilePresent(tb testing.TB, fileName string) bool {
	tb.Helper()

	return isFilePresent(tb, filepath.Join(a.dataFolder, fileName))
}

// ListLocalStorageFiles lists the files of the local storages whose paths relative to the data folder
// start with namePrefix, so a test compares the exact set of files a backup left in its storage.
func (a *App) ListLocalStorageFiles(tb testing.TB, namePrefix string) []string {
	tb.Helper()

	fileNames := []string{}

	err := filepath.WalkDir(a.dataFolder, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}

		fileName, err := filepath.Rel(a.dataFolder, filePath)
		if err != nil {
			return err
		}

		if strings.HasPrefix(fileName, namePrefix) {
			fileNames = append(fileNames, fileName)
		}

		return nil
	})
	if err != nil {
		tb.Fatalf("list the local storage files: %v", err)
	}

	slices.Sort(fileNames)

	return fileNames
}

func isFilePresent(tb testing.TB, filePath string) bool {
	tb.Helper()

	_, err := os.Stat(filePath)
	if errors.Is(err, fs.ErrNotExist) {
		return false
	}

	if err != nil {
		tb.Fatalf("check the local storage file %s: %v", filePath, err)
	}

	return true
}

func (a *App) GetLocalStorageFilePath(fileName string) string {
	return filepath.Join(a.dataFolder, fileName)
}
func (a *App) GetTempFolder() string { return a.tempFolder }

func (a *App) SeedConflictingDeletion(t *testing.T, storageID uuid.UUID, name string) func() {
	t.Helper()

	a.ExecuteSQL(t, `INSERT INTO storages_pending_file_deletions
 (storage_id,file_name,not_before,attempt_count,generation,last_error,cleanup_database_id,cleanup_workspace_id)
 VALUES(?,?,now()+interval '1 day',3,5,'previous failure',?,?)`, storageID, name, uuid.New(), uuid.New())
	readRow := func() string {
		var row string
		a.QuerySQL(
			t,
			&row,
			"SELECT to_jsonb(q)::text FROM storages_pending_file_deletions q WHERE storage_id=? AND file_name=?",
			storageID,
			name,
		)
		return row
	}
	before := readRow()
	if before == "" {
		t.Fatal("missing conflicting deletion")
	}

	return func() {
		t.Helper()
		if after := readRow(); after != before {
			t.Fatalf("conflicting deletion changed from %s to %s", before, after)
		}
	}
}

type InterruptedCopy struct {
	Job          string
	StorageID    uuid.UUID
	IsRegistered bool
}

// Graceful shutdown would let the writer finish cleanup.
func (a *App) SeedInterruptedCopy(t *testing.T, copySpec InterruptedCopy) string {
	t.Helper()
	barrier := a.HoldLocalWrites(t, BeforeCreation, "")
	a.RunJobPass(t, copySpec.Job)
	name := barrier.Wait(t)
	path := a.GetLocalStorageFilePath(name)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	barrier.Release()
	a.WaitForBackupRuns(t)

	if copySpec.IsRegistered {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		a.WriteUnpublishedFile(t, copySpec.StorageID, name)
	}
	return name
}
