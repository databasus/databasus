package physicaltest

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/require"
)

// The damage helpers rewrite what the team's local storage holds, so the restore stream serves the
// damaged bytes as the backup itself and only a check of the restore notices. Backups of these
// tests are not encrypted, a backup is a zstd tar of its data directory, and a WAL segment is the
// zstd of the segment.

const manifestChecksumKey = `"Manifest-Checksum": "`

type storedBackupCopy struct {
	FileName         string
	ManifestFileName string
}

// tarEntryRewrite changes one tar entry; it returns false for every entry it leaves as it is.
type tarEntryRewrite func(path string, content []byte) ([]byte, bool)

func (team Team) getStoredBackupCopies(t *testing.T, backupID uuid.UUID) []storedBackupCopy {
	t.Helper()

	var copies []storedBackupCopy
	team.App.QuerySQL(
		t,
		&copies,
		`SELECT file_name, manifest_file_name FROM backups_physical_copies WHERE backup_id = ? AND status = 'STORED'`,
		backupID,
	)
	require.NotEmpty(t, copies, "backup %s has no stored copy", backupID)

	return copies
}

// rewriteStoredBackup rewrites the entries of every stored copy of the backup and records the new
// compressed size, which the restore stream needs to frame the blob. It returns the paths of the
// rewritten entries with their new contents.
func (team Team) rewriteStoredBackup(t *testing.T, backupID uuid.UUID, rewrite tarEntryRewrite) map[string][]byte {
	t.Helper()

	var rewrittenEntries map[string][]byte
	var compressedSize int
	for _, storedCopy := range team.getStoredBackupCopies(t, backupID) {
		filePath := team.App.GetLocalStorageFilePath(storedCopy.FileName)
		archive := readZstdFile(t, filePath)

		var rewrittenArchive []byte
		rewrittenArchive, rewrittenEntries = rewriteTarEntries(t, archive, rewrite)
		compressedSize = writeZstdFile(t, filePath, rewrittenArchive)
	}

	require.NotEmpty(t, rewrittenEntries, "no entry of backup %s was rewritten", backupID)
	team.App.ExecuteSQL(
		t,
		`UPDATE backups_physical SET backup_size_mb = ? WHERE id = ?`,
		float64(compressedSize)/(1024*1024),
		backupID,
	)

	return rewrittenEntries
}

// rewriteStoredManifest records the new size and checksum of each rewritten file in the backup's
// manifest, so pg_verifybackup accepts the damage and a later check has to find it.
func (team Team) rewriteStoredManifest(t *testing.T, backupID uuid.UUID, rewrittenEntries map[string][]byte) {
	t.Helper()

	for _, storedCopy := range team.getStoredBackupCopies(t, backupID) {
		manifestPath := team.App.GetLocalStorageFilePath(storedCopy.ManifestFileName)
		manifest, err := os.ReadFile(manifestPath)
		require.NoError(t, err)
		requireManifestChecksum(t, manifest)

		for path, content := range rewrittenEntries {
			manifest = setManifestFile(t, manifest, path, content)
		}

		manifest = resealManifest(t, manifest)
		require.NoError(t, os.WriteFile(manifestPath, manifest, 0o600))
	}
}

// rewriteStoredWalSegment rewrites the decompressed contents of every stored copy of a WAL segment.
func (team Team) rewriteStoredWalSegment(t *testing.T, segmentID uuid.UUID, rewrite func([]byte) []byte) {
	t.Helper()

	var fileNames []string
	team.App.QuerySQL(
		t,
		&fileNames,
		`SELECT file_name FROM backups_physical_wal_segment_copies WHERE wal_segment_id = ? AND status = 'STORED'`,
		segmentID,
	)
	require.NotEmpty(t, fileNames, "WAL segment %s has no stored copy", segmentID)

	for _, fileName := range fileNames {
		filePath := team.App.GetLocalStorageFilePath(fileName)
		writeZstdFile(t, filePath, rewrite(readZstdFile(t, filePath)))
	}
}

func readZstdFile(t *testing.T, filePath string) []byte {
	t.Helper()

	compressed, err := os.ReadFile(filePath)
	require.NoError(t, err)

	decoder, err := zstd.NewReader(bytes.NewReader(compressed))
	require.NoError(t, err)
	defer decoder.Close()

	content, err := io.ReadAll(decoder)
	require.NoError(t, err)

	return content
}

func writeZstdFile(t *testing.T, filePath string, content []byte) int {
	t.Helper()

	encoder, err := zstd.NewWriter(nil)
	require.NoError(t, err)
	compressed := encoder.EncodeAll(content, nil)
	require.NoError(t, encoder.Close())
	require.NoError(t, os.WriteFile(filePath, compressed, 0o600))

	return len(compressed)
}

func rewriteTarEntries(t *testing.T, archive []byte, rewrite tarEntryRewrite) ([]byte, map[string][]byte) {
	t.Helper()

	reader := tar.NewReader(bytes.NewReader(archive))
	var output bytes.Buffer
	writer := tar.NewWriter(&output)
	rewrittenEntries := map[string][]byte{}

	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)

		content, err := io.ReadAll(reader)
		require.NoError(t, err)

		path := strings.TrimPrefix(header.Name, "./")
		if header.Typeflag == tar.TypeReg {
			if rewritten, isRewritten := rewrite(path, content); isRewritten {
				content = rewritten
				header.Size = int64(len(content))
				rewrittenEntries[path] = content
			}
		}

		require.NoError(t, writer.WriteHeader(header))
		_, err = writer.Write(content)
		require.NoError(t, err)
	}

	require.NoError(t, writer.Close())

	return output.Bytes(), rewrittenEntries
}

// setManifestFile rewrites the size and the checksum on the manifest line of the file.
func setManifestFile(t *testing.T, manifest []byte, path string, content []byte) []byte {
	t.Helper()

	lines := strings.Split(string(manifest), "\n")
	pathKey := `"Path": "` + path + `"`
	for index, line := range lines {
		if !strings.Contains(line, pathKey) {
			continue
		}

		line = regexp.MustCompile(`"Size": \d+`).ReplaceAllString(line, fmt.Sprintf(`"Size": %d`, len(content)))
		line = regexp.MustCompile(`"Checksum": "[0-9a-f]+"`).
			ReplaceAllString(line, `"Checksum": "`+getManifestChecksum(t, line, content)+`"`)
		lines[index] = line

		return []byte(strings.Join(lines, "\n"))
	}

	require.FailNow(t, "the manifest lists no "+path)

	return nil
}

// getManifestChecksum computes the checksum the manifest line names. pg_basebackup prints a CRC32C
// as the bytes of the value in little-endian order.
func getManifestChecksum(t *testing.T, line string, content []byte) string {
	t.Helper()

	switch {
	case strings.Contains(line, `"Checksum-Algorithm": "CRC32C"`):
		checksum := make([]byte, 4)
		binary.LittleEndian.PutUint32(checksum, crc32.Checksum(content, crc32.MakeTable(crc32.Castagnoli)))

		return hex.EncodeToString(checksum)
	case strings.Contains(line, `"Checksum-Algorithm": "SHA256"`):
		digest := sha256.Sum256(content)

		return hex.EncodeToString(digest[:])
	default:
		require.FailNow(t, "the manifest line uses an unknown checksum: "+line)

		return ""
	}
}

// The manifest ends with the SHA-256 of everything before its checksum line.
func requireManifestChecksum(t *testing.T, manifest []byte) {
	t.Helper()

	require.Equal(
		t,
		string(manifest),
		string(resealManifest(t, manifest)),
		"the manifest checksum is computed otherwise",
	)
}

func resealManifest(t *testing.T, manifest []byte) []byte {
	t.Helper()

	checksumAt := bytes.Index(manifest, []byte(manifestChecksumKey))
	require.Positive(t, checksumAt, "the manifest has no checksum")
	checksumEnd := checksumAt + len(manifestChecksumKey) + sha256.Size*2
	digest := sha256.Sum256(manifest[:checksumAt])

	resealed := bytes.Clone(manifest)
	copy(resealed[checksumAt+len(manifestChecksumKey):checksumEnd], hex.EncodeToString(digest[:]))

	return resealed
}
