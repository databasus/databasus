package physicalrestore

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeProcessTable is a directory laid out like /proc: one <pid>/stat file per process, in the
// kernel's "pid (comm) state ..." format, so the liveness script reads it as it reads /proc.
type fakeProcessTable struct {
	root string
}

func newFakeProcessTable(t *testing.T) fakeProcessTable {
	t.Helper()

	return fakeProcessTable{root: t.TempDir()}
}

func (p fakeProcessTable) addProcess(t *testing.T, pid, comm, state string) {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Join(p.root, pid), 0o755))
	stat := pid + " (" + comm + ") " + state + " 1 1 1 0 -1 4194560"
	require.NoError(t, os.WriteFile(filepath.Join(p.root, pid, "stat"), []byte(stat), 0o600))
}

func writePidFile(t *testing.T, dataDir, pid string) {
	t.Helper()

	pidFile := pid + "\n/var/lib/postgresql/databasus-restore/data\n1764000000\n5432\n"
	require.NoError(t, os.WriteFile(filepath.Join(dataDir, "postmaster.pid"), []byte(pidFile), 0o600))
}

// isServerAliveByScript runs the liveness script with the host's sh, the way the container runs it.
func isServerAliveByScript(t *testing.T, dataDir string, processes fakeProcessTable) bool {
	t.Helper()

	cmd := getServerLivenessCmd(dataDir, processes.root)
	err := exec.CommandContext(t.Context(), cmd[0], cmd[1:]...).Run()
	if err == nil {
		return true
	}

	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	require.Equal(t, 1, exitErr.ExitCode())

	return false
}

func TestServerLivenessScript(t *testing.T) {
	t.Parallel()

	t.Run("reports the server alive when the process of the pid file is running", func(t *testing.T) {
		t.Parallel()
		dataDir := t.TempDir()
		processes := newFakeProcessTable(t)
		processes.addProcess(t, "57", "postgres", "S")
		writePidFile(t, dataDir, "57")

		assert.True(t, isServerAliveByScript(t, dataDir, processes))
	})

	t.Run("reports the server exited when the process of the pid file is a zombie", func(t *testing.T) {
		t.Parallel()
		dataDir := t.TempDir()
		processes := newFakeProcessTable(t)
		processes.addProcess(t, "57", "postgres", "Z")
		writePidFile(t, dataDir, "57")

		assert.False(t, isServerAliveByScript(t, dataDir, processes))
	})

	t.Run("reports the server exited when the process of the pid file is gone", func(t *testing.T) {
		t.Parallel()
		dataDir := t.TempDir()
		processes := newFakeProcessTable(t)
		processes.addProcess(t, "12", "sleep", "S")
		writePidFile(t, dataDir, "57")

		assert.False(t, isServerAliveByScript(t, dataDir, processes))
	})

	t.Run("reports the server alive without a pid file when a postgres process is running", func(t *testing.T) {
		t.Parallel()
		dataDir := t.TempDir()
		processes := newFakeProcessTable(t)
		processes.addProcess(t, "1", "sleep", "S")
		processes.addProcess(t, "57", "postgres", "R")

		assert.True(t, isServerAliveByScript(t, dataDir, processes))
	})

	t.Run("reports the server exited without a pid file when every postgres process is a zombie", func(t *testing.T) {
		t.Parallel()
		dataDir := t.TempDir()
		processes := newFakeProcessTable(t)
		processes.addProcess(t, "1", "sleep", "S")
		processes.addProcess(t, "57", "postgres", "Z")
		processes.addProcess(t, "58", "post gres)", "S")

		assert.False(t, isServerAliveByScript(t, dataDir, processes))
	})
}
