package files_test

import (
	"bytes"
	"crypto/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/files"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestArchive(t *testing.T) {
	t.Parallel()

	t.Run("extracts the same tree with gnu tar and bsdtar after a backup of a directory", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		longName := strings.Repeat("x", 145)
		host.RunAsRoot(t, `set -e
			mkdir -p /srv/app/data/nested /srv/app/empty "/srv/app/`+longName+`/`+longName+`"
			printf 'config' > /srv/app/config.yml && chmod 640 /srv/app/config.yml
			printf 'run' > /srv/app/run.sh && chmod 755 /srv/app/run.sh
			printf 'member' > /srv/app/data/member.txt && chown member:app /srv/app/data/member.txt
			printf 'deep' > /srv/app/data/nested/deep.txt
			printf 'report' > /srv/app/отчёт.txt
			printf 'long' > "/srv/app/`+longName+`/`+longName+`/file.txt"
			ln -s data/member.txt /srv/app/link-to-file
			ln -s /srv/app/missing /srv/app/broken-link
			ln -s /etc/shadow /srv/app/secret
			chown -R owner:app /srv/app/config.yml /srv/app/run.sh /srv/app/data/nested
			chmod 2775 /srv/app/data`)
		fixModTimes(t, host, "/srv/app")

		archive := archiveOrFail(t, ownerSettings(host, []string{"/srv/app"}, nil))

		sourceTree := describeTree(t, host, "/srv/app")
		gnuDirectory := extractOnHost(t, host, archive, "gnu")
		bsdDirectory := extractOnHost(t, host, archive, "bsdtar")
		assert.Equal(t, sourceTree, describeTree(t, host, gnuDirectory+"/srv/app"))
		assert.Equal(t, sourceTree, describeTree(t, host, bsdDirectory+"/srv/app"))
		assert.Contains(t, sourceTree, "./отчёт.txt")
		assert.Contains(t, sourceTree, "/file.txt|f|")

		entries := readArchive(t, archive)
		require.Contains(t, entries, "srv/app/secret")
		assert.Equal(t, "/etc/shadow", entries["srv/app/secret"].header.Linkname)
		assert.Equal(t, "/srv/app/missing", entries["srv/app/broken-link"].header.Linkname)
		ownerShadowLine := strings.TrimSpace(host.RunAsRoot(t, "grep '^owner:' /etc/shadow"))
		for name, entry := range entries {
			assert.NotContains(t, string(entry.content), ownerShadowLine, "the entry %s holds /etc/shadow", name)
		}
	})

	t.Run("archives the target under the listed path when the listed path is a link", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, `set -e
			mkdir -p /mnt/disk/data /opt/app
			printf 'photo' > /mnt/disk/data/photo.jpg
			ln -s /mnt/disk/data /opt/app/data`)

		entries := readArchive(t, archiveOrFail(t, ownerSettings(host, []string{"/opt/app/data"}, nil)))

		require.Contains(t, entries, "opt/app/data/photo.jpg")
		assert.Equal(t, "photo", string(entries["opt/app/data/photo.jpg"].content))
		assert.False(t, hasEntryWithPrefix(entries, "mnt/"))
	})

	t.Run("archives a file and a directory when both are listed", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, `set -e
			mkdir -p /etc/nginx /srv/app/uploads/2026
			printf 'server {}' > /etc/nginx/nginx.conf
			printf 'a' > /srv/app/uploads/2026/a.png`)

		entries := readArchive(t, archiveOrFail(t,
			ownerSettings(host, []string{"/etc/nginx/nginx.conf", "/srv/app/uploads"}, nil)))

		assert.ElementsMatch(t, []string{
			"etc/nginx/nginx.conf", "srv/app/uploads/", "srv/app/uploads/2026/", "srv/app/uploads/2026/a.png",
		}, entryNames(entries))
	})

	t.Run("skips a socket and a fifo without waiting on them", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, "mkdir -p /srv/app && printf 'kept' > /srv/app/kept.txt && mkfifo /srv/app/pipe")
		host.MakeSocket(t, "/srv/app/app.sock", containers.SqliteHostOwner)

		entries := readArchive(t, archiveOrFail(t, ownerSettings(host, []string{"/srv/app"}, nil)))

		assert.ElementsMatch(t, []string{"srv/app/", "srv/app/kept.txt"}, entryNames(entries))
	})

	t.Run("holds nothing from system directories when the root is listed", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)

		entries := readArchive(t, archiveOrFail(t,
			ownerSettings(host, []string{"/"}, []string{"/var", "/usr", "/home", "/root", "/etc", "/tmp"})))

		require.NotEmpty(t, entries)
		for _, systemDirectory := range []string{"proc", "sys", "dev", "run"} {
			assert.False(t, hasEntryWithPrefix(entries, systemDirectory+"/"), "the archive holds /%s", systemDirectory)
		}
	})

	t.Run("leaves out entries when exclusion patterns match them", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, `set -e
			mkdir -p /srv/app/node_modules/x /srv/app/web/node_modules /srv/app/cache /srv/web/cache
			mkdir -p /srv/app/data/cache /srv/tmp /srv/app/a/b/tmp /var/log/app/app /srv/keep
			for f in /srv/app/node_modules/x/i.js /srv/app/web/node_modules/j.js /srv/app/error.log \
				/srv/app/cache/c /srv/web/cache/c /srv/app/data/cache/kept /srv/tmp/t /srv/app/a/b/tmp/t \
				/srv/app/a/b/kept /var/log/app/today.txt /var/log/app/app/inner /srv/keep/k; do
				printf 'x' > "$f"
			done`)

		srvEntries := readArchive(t, archiveOrFail(t, ownerSettings(host, []string{"/srv"},
			[]string{"node_modules", "*.log", "/srv/*/cache", "/srv/**/tmp"})))
		logEntries := readArchive(t, archiveOrFail(t, ownerSettings(host, []string{"/var/log/app"}, []string{"app"})))

		assert.ElementsMatch(t, []string{
			"srv/", "srv/app/", "srv/app/a/", "srv/app/a/b/", "srv/app/a/b/kept", "srv/app/data/",
			"srv/app/data/cache/", "srv/app/data/cache/kept", "srv/app/web/", "srv/keep/", "srv/keep/k", "srv/web/",
		}, entryNames(srvEntries))
		assert.ElementsMatch(t, []string{"var/log/app/", "var/log/app/today.txt"}, entryNames(logEntries))
	})

	t.Run("fails naming both files when two files are unreadable", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, `set -e
			mkdir -p /srv/app
			printf 'a' > /srv/app/a.key && printf 'b' > /srv/app/b.key && printf 'c' > /srv/app/c.txt
			chmod 600 /srv/app/a.key /srv/app/b.key`)

		_, err := archiveTo(t, ownerSettings(host, []string{"/srv/app"}, nil), &bytes.Buffer{})

		var unreadableErr *files.UnreadableEntriesError
		require.ErrorAs(t, err, &unreadableErr)
		assert.Equal(t, int64(2), unreadableErr.Count)
		assert.Equal(t, []string{"/srv/app/a.key", "/srv/app/b.key"}, unreadableErr.FirstPaths)
		assert.Contains(t, err.Error(), "2")
	})

	t.Run("fails naming 20 of them when 50 files are unreadable", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, `set -e
			mkdir -p /srv/app
			for i in $(seq 1 50); do printf 's' > /srv/app/secret-$i.key; chmod 600 /srv/app/secret-$i.key; done`)

		_, err := archiveTo(t, ownerSettings(host, []string{"/srv/app"}, nil), &bytes.Buffer{})

		var unreadableErr *files.UnreadableEntriesError
		require.ErrorAs(t, err, &unreadableErr)
		assert.Equal(t, int64(50), unreadableErr.Count)
		assert.Len(t, unreadableErr.FirstPaths, 20)
		assert.Contains(t, err.Error(), "50")
	})

	t.Run(
		"fails naming the listed directory and keeps walking the next listed paths when it became unreadable",
		func(t *testing.T) {
			t.Parallel()
			host := startFilesHost(t)
			host.RunAsRoot(t, `set -e
			mkdir -p /srv/secrets /srv/app /srv/keys
			printf 's' > /srv/secrets/s && printf 'a' > /srv/app/a && printf 'k' > /srv/keys/k.key
			chmod 700 /srv/secrets && chmod 600 /srv/keys/k.key`)

			_, err := archiveTo(
				t,
				ownerSettings(host, []string{"/srv/secrets", "/srv/app", "/srv/keys"}, nil),
				&bytes.Buffer{},
			)

			var unreadableErr *files.UnreadableEntriesError
			require.ErrorAs(t, err, &unreadableErr)
			assert.Equal(t, int64(2), unreadableErr.Count)
			assert.ElementsMatch(t, []string{"/srv/secrets", "/srv/keys/k.key"}, unreadableErr.FirstPaths)
		},
	)

	t.Run("completes without the file when it is deleted after its directory was listed", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.PutFile(t, randomBytes(t, 4<<20), "/srv/app/a.bin", containers.SqliteHostOwner, 0o644)
		host.PutFile(t, []byte("temporary"), "/srv/app/b.tmp", containers.SqliteHostOwner, 0o644)
		output := &thresholdWriter{threshold: 1 << 20, onThreshold: func() {
			host.RunAsRoot(t, "rm /srv/app/b.tmp")
		}}

		_, err := archiveTo(t, ownerSettings(host, []string{"/srv/app"}, nil), output)

		require.NoError(t, err)
		require.True(t, output.isFired)
		assert.ElementsMatch(
			t,
			[]string{"srv/app/", "srv/app/a.bin"},
			entryNames(readArchive(t, output.content.Bytes())),
		)
	})

	t.Run("completes without the directory when it is deleted after its parent was listed", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.PutFile(t, randomBytes(t, 4<<20), "/srv/app/a.bin", containers.SqliteHostOwner, 0o644)
		host.PutFile(t, []byte("temporary"), "/srv/app/b/c.txt", containers.SqliteHostOwner, 0o644)
		output := &thresholdWriter{threshold: 1 << 20, onThreshold: func() {
			host.RunAsRoot(t, "rm -r /srv/app/b")
		}}

		_, err := archiveTo(t, ownerSettings(host, []string{"/srv/app"}, nil), output)

		require.NoError(t, err)
		require.True(t, output.isFired)
		assert.ElementsMatch(
			t,
			[]string{"srv/app/", "srv/app/a.bin"},
			entryNames(readArchive(t, output.content.Bytes())),
		)
	})

	t.Run("archives the opened size when a file grows during the backup", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		originalContent := randomBytes(t, 8<<20)
		host.PutFile(t, originalContent, "/srv/app/app.log", containers.SqliteHostOwner, 0o644)
		output := &thresholdWriter{threshold: 1 << 20, onThreshold: func() {
			host.RunAsRoot(t, "head -c 1048576 /dev/urandom >> /srv/app/app.log")
		}}

		archivedBytes, err := archiveTo(t, ownerSettings(host, []string{"/srv/app"}, nil), output)

		require.NoError(t, err)
		require.True(t, output.isFired)
		assert.Equal(t, int64(len(originalContent)), archivedBytes)
		assert.True(t, bytes.Equal(originalContent, readArchive(t, output.content.Bytes())["srv/app/app.log"].content))
	})

	t.Run("fails naming the file when it is truncated during the backup", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.PutFile(t, randomBytes(t, 8<<20), "/srv/app/app.log", containers.SqliteHostOwner, 0o644)
		output := &thresholdWriter{threshold: 1 << 20, onThreshold: func() {
			host.RunAsRoot(t, "truncate -s 0 /srv/app/app.log")
		}}

		_, err := archiveTo(t, ownerSettings(host, []string{"/srv/app"}, nil), output)

		require.ErrorIs(t, err, files.ErrFileShrank)
		assert.Contains(t, err.Error(), "/srv/app/app.log")
	})

	t.Run("fails naming the path when a listed path is missing", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)

		_, err := archiveTo(t, ownerSettings(host, []string{"/srv/missing"}, nil), &bytes.Buffer{})

		require.ErrorIs(t, err, files.ErrListedPathMissing)
		assert.Contains(t, err.Error(), "/srv/missing")
	})

	t.Run("fails without waiting when a listed path is a fifo", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, "mkdir -p /srv/app && mkfifo /srv/app/pipe")

		_, err := archiveTo(t, ownerSettings(host, []string{"/srv/app/pipe"}, nil), &bytes.Buffer{})

		require.ErrorIs(t, err, files.ErrListedPathSpecial)
		assert.Contains(t, err.Error(), "/srv/app/pipe")
	})

	t.Run("archives the files when the account is restricted to sftp in a chroot", func(t *testing.T) {
		t.Parallel()
		sftpServer := containers.StartSftpContainer(t)
		require.NoError(t, sftpServer.Container.CopyToContainer(t.Context(), []byte("chrooted"),
			"/home/"+containers.SftpUsername+"/"+containers.SftpUploadDir+"/file.txt", 0o644))
		settings := files.Settings{
			SSH: hostSSH(sftpServer.Endpoint, containers.SftpUsername),
			Paths: []string{
				"/" + containers.SftpUploadDir,
			},
			ExclusionPatterns: nil,
		}
		settings.SSH.Password = containers.SftpPassword

		require.NoError(t, testConnection(t, settings))
		entries := readArchive(t, archiveOrFail(t, settings))

		require.Contains(t, entries, containers.SftpUploadDir+"/file.txt")
		assert.Equal(t, "chrooted", string(entries[containers.SftpUploadDir+"/file.txt"].content))
	})

	t.Run("keeps the bytes of a name when the name is not valid utf-8", func(t *testing.T) {
		t.Parallel()
		host := startFilesHost(t)
		host.RunAsRoot(t, `mkdir -p /srv/app && printf 'latin1' > "$(printf '/srv/app/caf\351.txt')"`)

		archive := archiveOrFail(t, ownerSettings(host, []string{"/srv/app"}, nil))

		assert.Contains(t, readArchive(t, archive), "srv/app/caf\xe9.txt")
		gnuDirectory := extractOnHost(t, host, archive, "gnu")
		host.RunAsRoot(t, "test -f \"$(printf '"+gnuDirectory+"/srv/app/caf\\351.txt')\"")
	})
}

func randomBytes(t *testing.T, size int) []byte {
	t.Helper()

	content := make([]byte, size)
	_, err := rand.Read(content)
	require.NoError(t, err)

	return content
}
