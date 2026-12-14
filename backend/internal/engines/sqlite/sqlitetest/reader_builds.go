// Package sqlitetest builds the SQLite reader for tests that run it on a test server.
package sqlitetest

import (
	"debug/elf"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	sqliteengine "databasus-backend/internal/engines/sqlite"
	containers "databasus-backend/internal/lib/testcontainers"
)

func BuildReaderBuilds(t *testing.T, host containers.SqliteHost) sqliteengine.ReaderBuilds {
	t.Helper()

	// The refusal fixture replaces uname in /usr/local/bin to simulate an unsupported SSH target.
	machine := strings.TrimSpace(host.RunAsRoot(t, "/bin/uname -m"))
	var architecture sqliteengine.Architecture
	var elfMachine elf.Machine
	switch machine {
	case "x86_64":
		architecture, elfMachine = sqliteengine.ArchitectureAmd64, elf.EM_X86_64
	case "aarch64":
		architecture, elfMachine = sqliteengine.ArchitectureArm64, elf.EM_AARCH64
	default:
		t.Fatalf("unsupported SQLite host architecture %q", machine)
	}

	buildDir := t.TempDir()
	buildPath := filepath.Join(buildDir, sqliteengine.GetReaderBuildFileName(architecture))

	build := exec.CommandContext(t.Context(), "go", "build", "-trimpath", "-ldflags=-s -w",
		"-o", buildPath, "databasus-backend/cmd/sqlite-reader")
	build.Env = append(build.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+string(architecture))
	output, err := build.CombinedOutput()
	require.NoError(t, err, "%s", output)

	reader, err := elf.Open(buildPath)
	require.NoError(t, err)
	require.NoError(t, reader.Close())
	require.Equal(t, elfMachine, reader.Machine)

	return sqliteengine.ReaderBuilds{Dir: buildDir}
}
