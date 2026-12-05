package files

import (
	"fmt"
	"io/fs"
	"slices"
	"sync"

	"databasus-backend/internal/lib/sftpsession"
)

const scanOpensInFlight = 32

type EntrySums struct {
	Files       int64
	Directories int64
	Bytes       int64
}

// ScanProgress is what a scan counted so far. Every counter only grows while the scan runs.
type ScanProgress struct {
	Included EntrySums
	// Total counts everything under the paths, the excluded entries included.
	Total EntrySums
	// ExcludedByPattern holds one entry per exclusion pattern, in the order of the settings.
	ExcludedByPattern []EntrySums
	UnreadableCount   int64
	// FirstUnreadablePaths holds at most unreadablePathsShownLimit unreadable paths. Opens run in
	// parallel, so these are the first opens to fail, which need not be the first in walk order.
	FirstUnreadablePaths []string
	SkippedSockets       int64
	SkippedFifos         int64
	SkippedDevices       int64
	CurrentDirectory     string
}

// scanVisitor counts what a backup would hold without reading content. It opens each included file
// and closes it at once, because only an open tells whether the SSH user may read it.
type scanVisitor struct {
	openProbe *sftpsession.OpenProbe
	mutex     sync.Mutex
	progress  ScanProgress
	// openErr is the first open that failed for a reason other than a vanished or denied file.
	openErr error
}

func newScanVisitor(session *sftpsession.Session, patternCount int) *scanVisitor {
	visitor := &scanVisitor{
		openProbe: nil,
		mutex:     sync.Mutex{},
		progress: ScanProgress{
			Included:             EntrySums{Files: 0, Directories: 0, Bytes: 0},
			Total:                EntrySums{Files: 0, Directories: 0, Bytes: 0},
			ExcludedByPattern:    make([]EntrySums, patternCount),
			UnreadableCount:      0,
			FirstUnreadablePaths: nil,
			SkippedSockets:       0,
			SkippedFifos:         0,
			SkippedDevices:       0,
			CurrentDirectory:     "",
		},
		openErr: nil,
	}

	visitor.openProbe = session.NewOpenProbe(scanOpensInFlight, visitor.recordOpenResult)

	return visitor
}

// GetProgress copies the counters, so a reader never sees them change under it.
func (v *scanVisitor) GetProgress() ScanProgress {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	progress := v.progress
	progress.ExcludedByPattern = slices.Clone(v.progress.ExcludedByPattern)
	progress.FirstUnreadablePaths = slices.Clone(v.progress.FirstUnreadablePaths)

	return progress
}

func (v *scanVisitor) enterDirectory(directoryPath string) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	v.progress.CurrentDirectory = directoryPath
}

func (v *scanVisitor) visitDirectory(entry walkEntry) error {
	// The archive writes no entry for the root, so the scan does not count it either.
	if entry.path == "/" {
		return nil
	}

	v.mutex.Lock()
	defer v.mutex.Unlock()

	v.progress.Included.Directories++
	v.progress.Total.Directories++

	return nil
}

func (v *scanVisitor) visitFile(entry walkEntry) error {
	v.mutex.Lock()
	v.progress.Included.Files++
	v.progress.Included.Bytes += entry.info.Size()
	v.progress.Total.Files++
	v.progress.Total.Bytes += entry.info.Size()
	v.mutex.Unlock()

	v.openProbe.Submit(entry.path)

	return nil
}

func (v *scanVisitor) visitSymlink(walkEntry) error {
	return nil
}

func (v *scanVisitor) visitSpecial(entry walkEntry) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	mode := entry.info.Mode()

	switch {
	case mode&fs.ModeSocket != 0:
		v.progress.SkippedSockets++
	case mode&fs.ModeNamedPipe != 0:
		v.progress.SkippedFifos++
	default:
		v.progress.SkippedDevices++
	}
}

func (v *scanVisitor) visitUnreadable(entryPath string) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	v.recordUnreadable(entryPath)
}

func (v *scanVisitor) visitExcluded(entry walkEntry, patternIndex int) {
	v.mutex.Lock()
	defer v.mutex.Unlock()

	sums := &v.progress.ExcludedByPattern[patternIndex]
	mode := entry.info.Mode()

	switch {
	case mode.IsDir():
		sums.Directories++
		v.progress.Total.Directories++
	case mode.IsRegular():
		sums.Files++
		sums.Bytes += entry.info.Size()
		v.progress.Total.Files++
		v.progress.Total.Bytes += entry.info.Size()
	}
}

func (v *scanVisitor) isDescendingExcluded() bool {
	return true
}

// recordOpenResult runs on the probe's goroutines. A file that opened or vanished counts as it was
// listed, and a denied one is unreadable.
func (v *scanVisitor) recordOpenResult(filePath string, err error) {
	if err == nil {
		return
	}

	v.mutex.Lock()
	defer v.mutex.Unlock()

	switch classifyEntryError(err) {
	case entryErrorVanished:
	case entryErrorDenied:
		v.recordUnreadable(filePath)
	case entryErrorOther:
		if v.openErr == nil {
			v.openErr = fmt.Errorf("open the file %s: %w", filePath, err)
		}
	}
}

func (v *scanVisitor) endWalkAndGetOpenError() error {
	v.openProbe.Wait()

	v.mutex.Lock()
	defer v.mutex.Unlock()

	v.progress.CurrentDirectory = ""

	return v.openErr
}

func (v *scanVisitor) recordUnreadable(entryPath string) {
	v.progress.UnreadableCount++

	if len(v.progress.FirstUnreadablePaths) < unreadablePathsShownLimit {
		v.progress.FirstUnreadablePaths = append(v.progress.FirstUnreadablePaths, entryPath)
	}
}
