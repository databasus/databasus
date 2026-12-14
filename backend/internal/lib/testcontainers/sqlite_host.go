package containers

import (
	"io"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/wait"
)

// The accounts of the SQLite host images. testdata/sqlite_host/README.md describes their roles.
const (
	SqliteHostOwner       = "owner"
	SqliteHostGroupMember = "member"
	SqliteHostOutsider    = "outsider"
	SqliteHostPassword    = "testpassword"
	// SqliteHostGroup is the group of the owner and the group member.
	SqliteHostGroup = "app"
)

const sqliteHostPort = "22/tcp"

type SqliteHostDistribution string

const (
	// SqliteHostDebian has glibc, GNU coreutils and findutils.
	SqliteHostDebian SqliteHostDistribution = "debian"
	// SqliteHostAlpine has musl and the busybox tools.
	SqliteHostAlpine SqliteHostDistribution = "alpine"
)

type SqliteHostSpec struct {
	Distribution SqliteHostDistribution
	// IsSqlite3Installed adds sqlite3 for a process that writes to the database during a backup.
	// Only the Debian image takes it.
	IsSqlite3Installed bool
	// ReportedPlatform replaces what uname -sm prints, such as "FreeBSD amd64". Only the Debian
	// image takes it.
	ReportedPlatform string
	// IsOwnerHomeNoexec mounts the owner's home without the right to run files from it. Its public
	// keys are hidden then, so the owner signs in with the password.
	IsOwnerHomeNoexec bool
}

// SqliteHost is a server that holds SQLite databases and is reached over SSH, without sqlite3
// unless the spec asks for it.
type SqliteHost struct {
	Endpoint  Endpoint
	Container testcontainers.Container
}

func StartSqliteHost(t *testing.T, spec SqliteHostSpec) SqliteHost {
	t.Helper()

	request := sqliteHostRequest(t, spec)
	handle := startContainer(t, request, sqliteHostPort)

	return SqliteHost{Endpoint: handle.Endpoint, Container: handle.Container}
}

// StartSqliteHostWithoutSftp starts the plain Debian host with sshd that refuses the sftp subsystem,
// as a server configured without it does.
func StartSqliteHostWithoutSftp(t *testing.T) SqliteHost {
	t.Helper()

	request := sqliteHostRequest(t, SqliteHostSpec{
		Distribution:       SqliteHostDebian,
		IsSqlite3Installed: false,
		ReportedPlatform:   "",
		IsOwnerHomeNoexec:  false,
	})
	request.Cmd = []string{
		"sh", "-c", "sed -i '/^Subsystem/d' /etc/ssh/sshd_config && exec /usr/sbin/sshd -D -e",
	}

	handle := startContainer(t, request, sqliteHostPort)

	return SqliteHost{Endpoint: handle.Endpoint, Container: handle.Container}
}

func sqliteHostRequest(t *testing.T, spec SqliteHostSpec) testcontainers.ContainerRequest {
	t.Helper()

	isDebianVariant := spec.IsSqlite3Installed || spec.ReportedPlatform != ""
	require.False(t, isDebianVariant && spec.Distribution != SqliteHostDebian,
		"sqlite3 and another platform exist only in the Debian image")

	isSqlite3Installed := strconv.FormatBool(spec.IsSqlite3Installed)
	reportedPlatform := spec.ReportedPlatform

	tag := string(spec.Distribution)
	if spec.IsSqlite3Installed {
		tag += "-sqlite3"
	}

	if reportedPlatform != "" {
		tag += "-" + strings.ToLower(strings.ReplaceAll(reportedPlatform, " ", "-"))
	}

	request := testcontainers.ContainerRequest{
		Context:    filepath.Dir(getFixtureDirectory(t, "sqlite_host")),
		Dockerfile: "sqlite_host/Dockerfile." + string(spec.Distribution),
		Repo:       "databasus-test-sqlite-host",
		Tag:        tag,
		KeepImage:  true,
		BuildArgs: map[string]*string{
			"IS_SQLITE3_INSTALLED": &isSqlite3Installed,
			"REPORTED_PLATFORM":    &reportedPlatform,
		},
		ExposedPorts: []string{sqliteHostPort},
		WaitingFor: wait.ForAll(
			wait.ForListeningPort(sqliteHostPort).WithStartupTimeout(120*time.Second),
			forGreeting(sqliteHostPort, 120*time.Second, "SSH-2.0-"),
		),
	}

	if spec.IsOwnerHomeNoexec {
		request.HostConfigModifier = func(hostConfig *container.HostConfig) {
			hostConfig.Tmpfs = map[string]string{
				"/home/" + SqliteHostOwner: "rw,noexec,nosuid,size=64m,uid=1001,gid=1001,mode=0755",
			}
		}
	}

	return request
}

// RunAsRoot runs a shell command as root and returns its output; a failure fails the test.
func (h SqliteHost) RunAsRoot(t *testing.T, command string) string {
	t.Helper()

	output, exitCode := h.RunAs(t, "root", command)
	require.Zero(t, exitCode, "the command %q failed: %s", command, output)

	return output
}

// The output combines stdout and stderr.
func (h SqliteHost) RunAs(t *testing.T, user, command string) (string, int) {
	t.Helper()

	exitCode, outputReader, err := h.Container.Exec(
		t.Context(),
		[]string{"sh", "-c", command},
		tcexec.Multiplexed(),
		tcexec.WithUser(user),
	)
	require.NoError(t, err)

	output, err := io.ReadAll(outputReader)
	require.NoError(t, err)

	return string(output), exitCode
}

// PutFile writes content to path, owned by owner and the group app, with mode.
func (h SqliteHost) PutFile(t *testing.T, content []byte, remotePath, owner string, mode int64) {
	t.Helper()

	h.RunAsRoot(t, "mkdir -p "+QuoteShellWord(path.Dir(remotePath)))
	require.NoError(t, h.Container.CopyToContainer(t.Context(), content, remotePath, mode))
	h.RunAsRoot(t, "chown "+owner+":"+SqliteHostGroup+" "+QuoteShellWord(remotePath)+
		" && chmod "+strconv.FormatInt(mode, 8)+" "+QuoteShellWord(remotePath))
}

// MakeSocket leaves a Unix socket at path, owned by owner, with no process listening on it. Only the
// Debian image has perl.
func (h SqliteHost) MakeSocket(t *testing.T, remotePath, owner string) {
	t.Helper()

	h.RunAsRoot(t, "mkdir -p "+QuoteShellWord(path.Dir(remotePath))+
		" && perl -MIO::Socket::UNIX -e 'IO::Socket::UNIX->new(Type => SOCK_STREAM(), Local => $ARGV[0],"+
		" Listen => 1) or die $!' "+QuoteShellWord(remotePath)+
		" && chown "+owner+":"+SqliteHostGroup+" "+QuoteShellWord(remotePath))
}

// GetFile reads a file of the server as root.
func (h SqliteHost) GetFile(t *testing.T, path string) []byte {
	t.Helper()

	fileReader, err := h.Container.CopyFileFromContainer(t.Context(), path)
	require.NoError(t, err)
	defer func() { _ = fileReader.Close() }()

	content, err := io.ReadAll(fileReader)
	require.NoError(t, err)

	return content
}

// ListHomeEntries names what the user's home holds, hidden entries included.
func (h SqliteHost) ListHomeEntries(t *testing.T, user string) []string {
	t.Helper()

	return strings.Fields(h.RunAsRoot(t, "ls -A /home/"+user))
}

// GetReaderProcesses lists the command lines of the SQLite readers running on the server: programs
// started as r from a .databasus- directory. It reads /proc/*/cmdline, which every account may read,
// because a container's root cannot resolve /proc/*/exe of another account's process.
func (h SqliteHost) GetReaderProcesses(t *testing.T) []string {
	t.Helper()

	output := h.RunAsRoot(t, `for p in /proc/[0-9]*; do tr '\0' ' ' < "$p/cmdline"; echo; done 2>/dev/null`+
		` | grep '/\.databasus-[A-Za-z0-9]\{6\}/r' || true`)

	return strings.Fields(output)
}

// QuoteShellWord quotes value for a test's own shell command, such as one that prepares a file whose
// name holds quotes and spaces.
func QuoteShellWord(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}
