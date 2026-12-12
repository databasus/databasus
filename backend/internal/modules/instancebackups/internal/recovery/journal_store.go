package recovery

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// JournalStore reads and replaces the journal file. A replacement is written to a temporary file,
// synced and renamed over the journal, then the directory is synced, so a crash leaves either the
// old or the new journal.
type JournalStore struct {
	directory Directory
	// Writers hold this across the full update. Readers see an atomic snapshot.
	mutex sync.Mutex
}

func NewJournalStore(directory Directory) *JournalStore {
	return &JournalStore{directory: directory}
}

func (s *JournalStore) GetDirectory() Directory {
	return s.directory
}

// Read returns an empty journal before the first recovery.
func (s *JournalStore) Read() (Journal, error) {
	content, err := os.ReadFile(s.directory.getJournalPath())
	if errors.Is(err, os.ErrNotExist) {
		return Journal{
			PublicationGeneration:   0,
			PublishedKeySha256:      "",
			ConsumedStartupArchives: []string{},
			Operation:               nil,
			LastCompleted:           nil,
			LastEnded:               nil,
		}, nil
	}

	if err != nil {
		return Journal{}, fmt.Errorf("read the recovery journal: %w", err)
	}

	var journal Journal
	if err := json.Unmarshal(content, &journal); err != nil {
		return Journal{}, fmt.Errorf("%w: %w", ErrJournalUnreadable, err)
	}

	if journal.ConsumedStartupArchives == nil {
		journal.ConsumedStartupArchives = []string{}
	}

	return journal, nil
}

func (s *JournalStore) Write(journal Journal) error {
	content, err := json.MarshalIndent(journal, "", "  ")
	if err != nil {
		return fmt.Errorf("encode the recovery journal: %w", err)
	}

	return writeFileDurably(s.directory.getJournalPath(), content)
}

// writeFileDurably replaces path with content so that a crash leaves either the old or the new
// file, never a partial one.
func writeFileDurably(path string, content []byte) error {
	temporaryPath := path + ".tmp"

	file, err := os.OpenFile(temporaryPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, privateFileMode)
	if err != nil {
		return fmt.Errorf("create %s: %w", filepath.Base(temporaryPath), err)
	}

	_, writeErr := file.Write(content)
	syncErr := file.Sync()
	closeErr := file.Close()

	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		_ = os.Remove(temporaryPath)

		return fmt.Errorf("write %s: %w", filepath.Base(temporaryPath), err)
	}

	if err := os.Rename(temporaryPath, path); err != nil {
		_ = os.Remove(temporaryPath)

		return fmt.Errorf("replace %s: %w", filepath.Base(path), err)
	}

	return syncDirectory(filepath.Dir(path))
}

func syncDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s to sync it: %w", path, err)
	}
	defer func() { _ = directory.Close() }()

	if err := directory.Sync(); err != nil {
		return fmt.Errorf("sync %s: %w", path, err)
	}

	return nil
}
