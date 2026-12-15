package restoring_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/modules/storages"
)

func TestPhysicalRestoreFromSecondaryCopy(t *testing.T) {
	t.Parallel()

	t.Run("builds the restore set from the second storage when the primary storage is unavailable",
		func(t *testing.T) {
			t.Parallel()
			catalog := newCatalog(t)
			primary := apptest.CreateStorageNamespace(t, catalog.Owner, catalog.WorkspaceID)
			catalog.saveStorageList(t, primary.StorageID, catalog.StorageID)
			timeline := newRestoreTimeline()
			full := catalog.seedRestoreFull(
				t,
				restoreFullSpec{StartLSN: lsnAt(0), StopLSN: lsnAt(1), CompletedAt: timeline.at(0)},
			)
			catalog.copyBackupTo(t, full.ID, *full.FileName, primary.StorageID)
			for _, segment := range []int{1, 2} {
				wal := catalog.seedRestoreWal(t, restoreWalSpec{Segment: segment, ReceivedAt: timeline.at(segment)})
				catalog.copyWalTo(t, wal, primary.StorageID)
			}
			primary.MakeUnavailable(t, catalog.Owner)

			entries := catalog.downloadRestore(t, restoreRequest{})

			assertRestoreArtifacts(t, entries, full.ID, nil, 1, 2)
		})

	t.Run("ends the stream with an error that names the segment when no copy of it opens", func(t *testing.T) {
		t.Parallel()
		logSink := &errorLogRecords{}
		catalog := newCatalogWithOptions(t, apptest.WithLogSink(logSink))
		secondStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		catalog.saveStorageList(t, catalog.StorageID, secondStorageID)
		timeline := newRestoreTimeline()
		catalog.seedRestoreFull(t, restoreFullSpec{StartLSN: lsnAt(0), StopLSN: lsnAt(1), CompletedAt: timeline.at(0)})
		unreadableSegment := newWalSeed(walSeedSpec{
			DatabaseID: catalog.DatabaseID, StorageID: catalog.StorageID, TimelineID: 1,
			WalFilename: walFilename(1, 1), StartLSN: lsnAt(1), EndLSN: lsnAt(2),
		})
		unreadableSegment.ReceivedAt = timeline.at(1)
		catalog.insertWal(t, unreadableSegment)
		catalog.App.InsertPhysicalWalSegmentCopy(t, apptest.PhysicalArtifactCopySeed{
			ArtifactID: unreadableSegment.ID, DatabaseID: catalog.DatabaseID, StorageID: secondStorageID,
			FileName: "missing-" + uuid.NewString(),
		})

		_, err := catalog.openRestoreStream(t, restoreRequest{})

		require.Error(t, err)
		testwait.Until(t, "the log names the unreadable segment", func(context.Context) error {
			if !logSink.hasErrorNaming(unreadableSegment.WalFilename) {
				return errors.New("no error record names the segment")
			}
			return nil
		})
	})

	t.Run("reads the stored copies after the storage list is cleared", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		catalog.saveStorageList(t, catalog.StorageID)
		timeline := newRestoreTimeline()
		full := catalog.seedRestoreFull(
			t,
			restoreFullSpec{StartLSN: lsnAt(0), StopLSN: lsnAt(1), CompletedAt: timeline.at(0)},
		)
		for _, segment := range []int{1, 2} {
			catalog.seedRestoreWal(t, restoreWalSpec{Segment: segment, ReceivedAt: timeline.at(segment)})
		}
		catalog.saveStorageList(t)

		entries := catalog.downloadRestore(t, restoreRequest{})

		assertRestoreArtifacts(t, entries, full.ID, nil, 1, 2)
	})

	t.Run("reads a copy outside the storage list only after the listed copies", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		listedStorageID := catalog.App.CreateLocalStorage(t, catalog.Owner, catalog.WorkspaceID)
		catalog.saveStorageList(t, listedStorageID)
		timeline := newRestoreTimeline()
		full := catalog.seedRestoreFull(
			t,
			restoreFullSpec{StartLSN: lsnAt(0), StopLSN: lsnAt(1), CompletedAt: timeline.at(0)},
		)
		listedFileName := "copy-" + uuid.NewString()
		catalog.copyStoredFile(t, *full.FileName,
			storages.StoredFileReference{StorageID: listedStorageID, FileName: listedFileName})
		catalog.App.PublishStorageFile(t,
			storages.StoredFileReference{StorageID: listedStorageID, FileName: listedFileName + ".manifest"},
			strings.NewReader("listed copy manifest"))
		catalog.App.InsertPhysicalBackupCopy(t, apptest.PhysicalArtifactCopySeed{
			ArtifactID: full.ID, DatabaseID: catalog.DatabaseID, StorageID: listedStorageID, FileName: listedFileName,
		})

		listedEntries := catalog.downloadRestore(t, restoreRequest{BackupID: &full.ID})
		require.NoError(t, os.Remove(catalog.App.GetLocalStorageFilePath(listedFileName+".manifest")))
		unlistedEntries := catalog.downloadRestore(t, restoreRequest{BackupID: &full.ID})

		assert.Equal(t, "listed copy manifest", listedEntries["full/backup_manifest"])
		assert.Equal(t, full.ID.String(), unlistedEntries["full/backup_manifest"])
	})
}

type errorLogRecords struct {
	mutex   sync.Mutex
	records []string
}

func (s *errorLogRecords) Enabled(_ context.Context, level slog.Level) bool {
	return level >= slog.LevelError
}

func (s *errorLogRecords) Handle(_ context.Context, record slog.Record) error {
	var message strings.Builder

	message.WriteString(record.Message)
	record.Attrs(func(attribute slog.Attr) bool {
		message.WriteString(" " + attribute.String())

		return true
	})

	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.records = append(s.records, message.String())

	return nil
}

func (s *errorLogRecords) WithAttrs([]slog.Attr) slog.Handler { return s }

func (s *errorLogRecords) WithGroup(string) slog.Handler { return s }

func (s *errorLogRecords) hasErrorNaming(text string) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return slices.ContainsFunc(s.records, func(record string) bool {
		return strings.Contains(record, text)
	})
}
