package containers

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	k3sHostMarkerFile = "k3s-host-starved"
	// On a host that could not start k3s, deleting a CloudNativePG namespace is as slow as the
	// startup was, so cleanup gets a short limit instead of the full startup limit.
	k3sStarvedHostCleanupLimit = 2 * time.Minute
)

// k3sHostMarker is a file that records the first k3s start of a package run that exceeded its limit.
// It is a file rather than a value because fixture child processes share it.
type k3sHostMarker struct {
	directory string
}

// GetCleanupLimit bounds the removal of one CloudNativePG cluster from this k3s.
func (fixture *K3s) GetCleanupLimit() time.Duration {
	if fixture.hostMarker.isRecorded() {
		return k3sStarvedHostCleanupLimit
	}

	return cnpgStartupLimit
}

func (marker k3sHostMarker) isRecorded() bool {
	return marker.getRecordedFailure() != nil
}

func (marker k3sHostMarker) getRecordedFailure() error {
	if marker.directory == "" {
		return nil
	}

	content, err := os.ReadFile(filepath.Join(marker.directory, k3sHostMarkerFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("%w: read the record of an earlier k3s start: %w", ErrK3sHostStarved, err)
	}

	recordedAt, recordedErr, _ := strings.Cut(string(content), "\n")

	return fmt.Errorf(
		"%w: an earlier k3s start in this run timed out at %s: %s",
		ErrK3sHostStarved,
		recordedAt,
		recordedErr,
	)
}

// record writes through a temporary file and a rename, so a concurrent reader in another process
// sees either no marker or a complete one.
func (marker k3sHostMarker) record(startErr error) error {
	if marker.directory == "" {
		return nil
	}

	temporaryFile, err := os.CreateTemp(marker.directory, k3sHostMarkerFile+".*")
	if err != nil {
		return fmt.Errorf("record the k3s start failure: %w", err)
	}

	content := time.Now().UTC().Format(time.RFC3339) + "\n" + startErr.Error()
	_, writeErr := temporaryFile.WriteString(content)

	closeErr := temporaryFile.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return errors.Join(fmt.Errorf("record the k3s start failure: %w", err), os.Remove(temporaryFile.Name()))
	}

	if err := os.Rename(temporaryFile.Name(), filepath.Join(marker.directory, k3sHostMarkerFile)); err != nil {
		return errors.Join(fmt.Errorf("record the k3s start failure: %w", err), os.Remove(temporaryFile.Name()))
	}

	return nil
}
