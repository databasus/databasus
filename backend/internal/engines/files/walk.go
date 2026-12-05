package files

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/pkg/sftp"
)

type walkEntry struct {
	// path is absolute and follows the listed path, even when the listed path is a link.
	path string
	info os.FileInfo
}

// walkVisitor receives the entries of a walk. The archive writes them, and the scan counts them, so
// both agree on what a backup holds.
type walkVisitor interface {
	enterDirectory(directoryPath string)
	visitDirectory(entry walkEntry) error
	visitFile(entry walkEntry) error
	visitSymlink(entry walkEntry) error
	// visitSpecial receives a socket, a FIFO or a device file, which is skipped and never opened.
	visitSpecial(entry walkEntry)
	visitUnreadable(entryPath string)
	// visitExcluded receives an entry an exclusion pattern left out. With isDescendingExcluded, it
	// also receives everything below an excluded directory, with the index of the pattern that
	// excluded the directory.
	visitExcluded(entry walkEntry, patternIndex int)
	isDescendingExcluded() bool
}

type entryErrorKind int

const (
	entryErrorVanished entryErrorKind = iota
	entryErrorDenied
	entryErrorOther
)

// walker goes through the listed paths in their order and through each directory sorted by name, so
// the same tree always gives the same archive. A listed path is followed when it is a link; below it,
// links are entries of their own, so the walk never loops.
type walker struct {
	client  *sftp.Client
	matcher exclusionMatcher
	visitor walkVisitor
}

func (w *walker) walk(listedPaths []string) error {
	for _, listedPath := range listedPaths {
		if err := w.walkListedPath(listedPath); err != nil {
			return err
		}
	}

	return nil
}

func (w *walker) walkListedPath(listedPath string) error {
	info, err := w.client.Stat(listedPath)
	if err != nil {
		switch classifyEntryError(err) {
		case entryErrorVanished:
			return fmt.Errorf("%w: %s", ErrListedPathMissing, listedPath)
		case entryErrorDenied:
			w.visitor.visitUnreadable(listedPath)

			return nil
		case entryErrorOther:
			return fmt.Errorf("check the listed path %s: %w", listedPath, err)
		}
	}

	entry := walkEntry{path: listedPath, info: info}

	switch {
	case info.IsDir():
		return w.walkDirectory(entry, -1)
	case info.Mode().IsRegular():
		return w.visitor.visitFile(entry)
	}

	return fmt.Errorf("%w: %s", ErrListedPathSpecial, listedPath)
}

// walkDirectory visits the directory and then what it holds. excludedBy is the index of the pattern
// that left the directory out, or -1 for a directory a backup includes.
func (w *walker) walkDirectory(directory walkEntry, excludedBy int) error {
	w.visitor.enterDirectory(directory.path)

	// The directory is visited only after the listing, so one that vanished since its parent was
	// listed leaves no entry behind.
	children, err := w.client.ReadDir(directory.path)
	if err != nil {
		switch classifyEntryError(err) {
		case entryErrorVanished:
			return nil
		case entryErrorDenied:
			if excludedBy < 0 {
				if err := w.visitor.visitDirectory(directory); err != nil {
					return err
				}

				w.visitor.visitUnreadable(directory.path)
			}

			return nil
		case entryErrorOther:
			return fmt.Errorf("list the directory %s: %w", directory.path, err)
		}
	}

	if excludedBy < 0 {
		if err := w.visitor.visitDirectory(directory); err != nil {
			return err
		}
	}

	slices.SortFunc(children, func(first, second os.FileInfo) int {
		return strings.Compare(first.Name(), second.Name())
	})

	for _, child := range children {
		if err := w.walkChild(directory.path, child, excludedBy); err != nil {
			return err
		}
	}

	return nil
}

func (w *walker) walkChild(directoryPath string, child os.FileInfo, excludedBy int) error {
	childEntry := walkEntry{path: path.Join(directoryPath, child.Name()), info: child}

	if isInSystemDirectory(childEntry.path) {
		return nil
	}

	childExcludedBy := excludedBy
	if childExcludedBy < 0 {
		if patternIndex, isExcluded := w.matcher.findMatch(childEntry.path); isExcluded {
			childExcludedBy = patternIndex
		}
	}

	if childExcludedBy >= 0 {
		w.visitor.visitExcluded(childEntry, childExcludedBy)

		if child.IsDir() && w.visitor.isDescendingExcluded() {
			return w.walkDirectory(childEntry, childExcludedBy)
		}

		return nil
	}

	mode := child.Mode()

	switch {
	case mode.IsDir():
		return w.walkDirectory(childEntry, -1)
	case mode.IsRegular():
		return w.visitor.visitFile(childEntry)
	case mode&fs.ModeSymlink != 0:
		return w.visitor.visitSymlink(childEntry)
	}

	w.visitor.visitSpecial(childEntry)

	return nil
}

// classifyEntryError sorts an error on one entry: an entry that vanished after it was listed is
// skipped, a denied one is reported, and anything else, a lost connection included, stops the walk.
func classifyEntryError(err error) entryErrorKind {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return entryErrorVanished
	case errors.Is(err, fs.ErrPermission):
		return entryErrorDenied
	}

	return entryErrorOther
}
