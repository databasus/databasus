// Package sqlitetest builds the SQLite reader for tests that run it on a test server.
package sqlitetest

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	sqliteengine "databasus-backend/internal/engines/sqlite"
)

// BuildReaderBuilds builds the reader the way the image does, for the architecture of the test
// machine, which the test servers share.
func BuildReaderBuilds(t *testing.T) sqliteengine.ReaderBuilds {
	t.Helper()

	buildDir := t.TempDir()
	buildPath := filepath.Join(buildDir, sqliteengine.GetReaderBuildFileName(sqliteengine.Architecture(runtime.GOARCH)))

	build := exec.CommandContext(t.Context(), "go", "build", "-trimpath", "-ldflags=-s -w",
		"-o", buildPath, "databasus-backend/cmd/sqlite-reader")
	build.Env = append(build.Environ(), "CGO_ENABLED=0")
	output, err := build.CombinedOutput()
	require.NoError(t, err, "%s", output)

	return sqliteengine.ReaderBuilds{Dir: buildDir}
}
