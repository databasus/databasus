package recovery

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"

	"databasus-backend/internal/lib/privatefiles"
)

// The journal lives outside the internal database so it survives a switch.
type JournalStore struct {
	directory Directory
	// On Windows, an open journal reader can prevent atomic replacement.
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
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.readLocked()
}

func (s *JournalStore) Write(journal Journal) error {
	content, err := json.MarshalIndent(journal, "", "  ")
	if err != nil {
		return fmt.Errorf("encode the recovery journal: %w", err)
	}

	return privatefiles.Write(s.directory.getJournalPath(), content)
}

func (s *JournalStore) readLocked() (Journal, error) {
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
