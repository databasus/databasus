package recovery

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/privatefiles"
)

// The journal and staged inputs must survive cleanup of the temporary folder at startup.
type Directory struct {
	root string
}

func NewDirectory(root string) Directory {
	return Directory{root: root}
}

// Ensure creates the directory and narrows its mode, in case an operator created it wider.
func (d Directory) Ensure() error {
	return privatefiles.EnsureDirectory(d.root)
}

func (d Directory) getJournalPath() string {
	return filepath.Join(d.root, "journal.json")
}

func (d Directory) getOperationPath(operationID uuid.UUID) string {
	return filepath.Join(d.root, "operations", operationID.String())
}

func (d Directory) getStagedArchivePath(operationID uuid.UUID) string {
	return filepath.Join(d.getOperationPath(operationID), "archive.dbbackup")
}

func (d Directory) getStagedKeyPath(operationID uuid.UUID) string {
	return filepath.Join(d.getOperationPath(operationID), "master.key")
}

func (d Directory) createOperationDirectory(operationID uuid.UUID) error {
	path := d.getOperationPath(operationID)
	if err := privatefiles.EnsureDirectory(filepath.Dir(path)); err != nil {
		return err
	}

	return privatefiles.EnsureDirectory(path)
}

func (d Directory) removeOperationDirectory(operationID uuid.UUID) error {
	if err := os.RemoveAll(d.getOperationPath(operationID)); err != nil {
		return fmt.Errorf("remove the recovery operation directory: %w", err)
	}

	return nil
}
