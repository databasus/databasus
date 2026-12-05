package files_test

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/klauspost/compress/gzip"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/files"
	"databasus-backend/internal/lib/sshclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

var errNotYet = errors.New("the condition does not hold yet")

// fixedModTime gives every prepared entry whole seconds, because SFTP version 3 carries modification
// times in whole seconds.
const fixedModTime = "@1700000000"

func startFilesHost(t *testing.T) containers.SqliteHost {
	t.Helper()

	return containers.StartSqliteHost(t, containers.SqliteHostSpec{
		Distribution:       containers.SqliteHostDebian,
		IsSqlite3Installed: false,
		ReportedPlatform:   "",
		IsOwnerHomeNoexec:  false,
	})
}

func hostSSH(endpoint containers.Endpoint, username string) sshclient.Settings {
	return sshclient.Settings{
		Host:                 endpoint.Host,
		Port:                 endpoint.Port,
		Username:             username,
		AuthType:             sshclient.AuthTypePassword,
		Password:             containers.SqliteHostPassword,
		PrivateKey:           "",
		PrivateKeyPassphrase: "",
	}
}

func ownerSettings(host containers.SqliteHost, paths, exclusionPatterns []string) files.Settings {
	return files.Settings{
		SSH:               hostSSH(host.Endpoint, containers.SqliteHostOwner),
		Paths:             paths,
		ExclusionPatterns: exclusionPatterns,
	}
}

func archiveTo(t *testing.T, settings files.Settings, output io.Writer) (int64, error) {
	t.Helper()

	return files.NewSource(settings).Archive(t.Context(), slog.New(slog.DiscardHandler), output)
}

func archiveOrFail(t *testing.T, settings files.Settings) []byte {
	t.Helper()

	var archive bytes.Buffer

	_, err := archiveTo(t, settings, &archive)
	require.NoError(t, err)

	return archive.Bytes()
}

func readArchive(t *testing.T, archive []byte) map[string]archivedEntry {
	t.Helper()

	gzipReader, err := gzip.NewReader(bytes.NewReader(archive))
	require.NoError(t, err)

	tarReader := tar.NewReader(gzipReader)
	entries := map[string]archivedEntry{}

	for {
		header, err := tarReader.Next()
		if errors.Is(err, io.EOF) {
			return entries
		}

		require.NoError(t, err)

		content, err := io.ReadAll(tarReader)
		require.NoError(t, err)

		entries[header.Name] = archivedEntry{header: header, content: content}
	}
}

type archivedEntry struct {
	header  *tar.Header
	content []byte
}

// extractOnHost copies the archive into the host and extracts it as root with GNU tar or bsdtar into
// a new directory, which it returns.
func extractOnHost(t *testing.T, host containers.SqliteHost, archive []byte, tool string) string {
	t.Helper()

	extractDirectory := "/extract-" + tool
	host.PutFile(t, archive, "/tmp/backup-"+tool+".tar.gz", "root", 0o600)

	extractCommand := "tar -xzf"
	if tool == "bsdtar" {
		extractCommand = "LC_ALL=C.UTF-8 bsdtar -xpzf"
	}

	host.RunAsRoot(t, "mkdir "+extractDirectory+" && "+extractCommand+" /tmp/backup-"+tool+".tar.gz -C "+
		extractDirectory)

	return extractDirectory
}

// describeTree lists every entry below directory with its type, mode, numeric owners, modification
// time and link target, and the checksum of every file, sorted.
func describeTree(t *testing.T, host containers.SqliteHost, directory string) string {
	t.Helper()

	quotedDirectory := containers.QuoteShellWord(directory)

	return host.RunAsRoot(t, "cd "+quotedDirectory+
		" && find . ! -type l -printf '%p|%y|%m|%U|%G|%T@\\n' | sort"+
		" && find . -type l -printf '%p|%l\\n' | sort"+
		" && find . -type f -exec md5sum {} + | sort")
}

func fixModTimes(t *testing.T, host containers.SqliteHost, directory string) {
	t.Helper()

	host.RunAsRoot(t, "find "+containers.QuoteShellWord(directory)+" -exec touch -h -d "+fixedModTime+" {} +")
}

// thresholdWriter collects the archive and runs onThreshold once, inside the Write that crosses the
// threshold, so a test changes a file while the engine is in the middle of reading it.
type thresholdWriter struct {
	mutex       sync.Mutex
	content     bytes.Buffer
	threshold   int
	onThreshold func()
	isFired     bool
}

func (w *thresholdWriter) Write(chunk []byte) (int, error) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	written, _ := w.content.Write(chunk)

	if !w.isFired && w.content.Len() >= w.threshold {
		w.isFired = true
		w.onThreshold()
	}

	return written, nil
}

func entryNames(entries map[string]archivedEntry) []string {
	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}

	return names
}

func hasEntryWithPrefix(entries map[string]archivedEntry, prefix string) bool {
	for name := range entries {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}

	return false
}
