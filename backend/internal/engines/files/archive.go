package files

import (
	"archive/tar"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/klauspost/compress/gzip"
	"github.com/pkg/sftp"
)

// pkg/sftp splits a read longer than its 32 KiB packet into concurrent requests, so a larger copy
// buffer keeps a large file from costing one round trip per 32 KiB.
const fileCopyBufferBytes = 1 << 20

// archiveVisitor writes each included entry into a PAX tar stream. It collects the paths it cannot
// read and lets the walk go on, so one attempt names every unreadable entry.
type archiveVisitor struct {
	client          *sftp.Client
	tarWriter       *tar.Writer
	archivedBytes   int64
	unreadableCount int64
	unreadablePaths []string
	copyBuffer      []byte
}

// writeArchive walks the paths and writes a tar.gz archive of what a backup includes to output. It
// returns the sum of the sizes of the archived files.
func writeArchive(client *sftp.Client, settings Settings, output io.Writer) (int64, error) {
	gzipWriter, err := gzip.NewWriterLevel(output, gzip.BestSpeed)
	if err != nil {
		return 0, fmt.Errorf("create the gzip writer: %w", err)
	}

	visitor := &archiveVisitor{
		client:          client,
		tarWriter:       tar.NewWriter(gzipWriter),
		archivedBytes:   0,
		unreadableCount: 0,
		unreadablePaths: nil,
		copyBuffer:      make([]byte, fileCopyBufferBytes),
	}

	archiveWalker := walker{
		client:  client,
		matcher: newExclusionMatcher(settings.ExclusionPatterns),
		visitor: visitor,
	}

	if err := archiveWalker.walk(settings.Paths); err != nil {
		return 0, err
	}

	if visitor.unreadableCount > 0 {
		return 0, &UnreadableEntriesError{Count: visitor.unreadableCount, FirstPaths: visitor.unreadablePaths}
	}

	if err := visitor.tarWriter.Close(); err != nil {
		return 0, fmt.Errorf("finish the tar archive: %w", err)
	}

	if err := gzipWriter.Close(); err != nil {
		return 0, fmt.Errorf("finish the gzip stream: %w", err)
	}

	return visitor.archivedBytes, nil
}

func (v *archiveVisitor) enterDirectory(string) {}

func (v *archiveVisitor) visitDirectory(entry walkEntry) error {
	// The root has no name inside the archive; its content starts at the top.
	if entry.path == "/" {
		return nil
	}

	header := newHeader(entry)
	header.Typeflag = tar.TypeDir
	header.Name += "/"

	return v.writeHeader(header)
}

func (v *archiveVisitor) visitFile(entry walkEntry) error {
	file, err := v.client.Open(entry.path)
	if err != nil {
		return v.recordEntryError(entry.path, err, "open the file")
	}
	defer func() { _ = file.Close() }()

	// The size of the open handle is the size the file is archived with: a file that grows
	// contributes its first bytes, and one that shrinks fails below.
	openedInfo, err := file.Stat()
	if err != nil {
		return v.recordEntryError(entry.path, err, "read the size of the file")
	}

	header := newHeader(walkEntry{path: entry.path, info: openedInfo})
	header.Typeflag = tar.TypeReg
	header.Size = openedInfo.Size()

	if err := v.writeHeader(header); err != nil {
		return err
	}

	copiedBytes, err := io.CopyBuffer(v.tarWriter, io.LimitReader(file, header.Size), v.copyBuffer)
	v.archivedBytes += copiedBytes

	switch {
	case err != nil:
		return fmt.Errorf("read the file %s: %w", entry.path, err)
	case copiedBytes < header.Size:
		return fmt.Errorf("%w: %s", ErrFileShrank, entry.path)
	}

	return nil
}

func (v *archiveVisitor) visitSymlink(entry walkEntry) error {
	target, err := v.client.ReadLink(entry.path)
	if err != nil {
		return v.recordEntryError(entry.path, err, "read the link")
	}

	header := newHeader(entry)
	header.Typeflag = tar.TypeSymlink
	header.Linkname = target

	return v.writeHeader(header)
}

func (v *archiveVisitor) visitSpecial(walkEntry) {}

func (v *archiveVisitor) visitUnreadable(entryPath string) {
	v.unreadableCount++

	if len(v.unreadablePaths) < unreadablePathsShownLimit {
		v.unreadablePaths = append(v.unreadablePaths, entryPath)
	}
}

func (v *archiveVisitor) visitExcluded(walkEntry, int) {}

func (v *archiveVisitor) isDescendingExcluded() bool {
	return false
}

func (v *archiveVisitor) recordEntryError(entryPath string, err error, action string) error {
	switch classifyEntryError(err) {
	case entryErrorVanished:
		return nil
	case entryErrorDenied:
		v.visitUnreadable(entryPath)

		return nil
	case entryErrorOther:
	}

	return fmt.Errorf("%s %s: %w", action, entryPath, err)
}

func (v *archiveVisitor) writeHeader(header *tar.Header) error {
	if err := v.tarWriter.WriteHeader(header); err != nil {
		return fmt.Errorf("write the archive entry of /%s: %w", header.Name, err)
	}

	return nil
}

// newHeader names the entry by its absolute path without the leading /. SFTP version 3 carries
// numeric owners only, so user and group names stay empty and tar run as root restores the numbers.
func newHeader(entry walkEntry) *tar.Header {
	var ownerID, groupID int

	if attributes, hasAttributes := entry.info.Sys().(*sftp.FileStat); hasAttributes {
		ownerID = int(attributes.UID)
		groupID = int(attributes.GID)
	}

	return &tar.Header{
		Name:    strings.TrimPrefix(entry.path, "/"),
		Mode:    getTarMode(entry.info.Mode()),
		Uid:     ownerID,
		Gid:     groupID,
		ModTime: entry.info.ModTime(),
		Format:  tar.FormatPAX,
	}
}

func getTarMode(mode os.FileMode) int64 {
	tarMode := int64(mode.Perm())

	if mode&fs.ModeSetuid != 0 {
		tarMode |= 0o4000
	}

	if mode&fs.ModeSetgid != 0 {
		tarMode |= 0o2000
	}

	if mode&fs.ModeSticky != 0 {
		tarMode |= 0o1000
	}

	return tarMode
}
