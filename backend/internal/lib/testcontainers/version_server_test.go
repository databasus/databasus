package containers

import (
	"os"
	"os/exec"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVersionServer(t *testing.T) {
	t.Parallel()
	t.Run("reports startup failure in each requesting child", func(t *testing.T) {
		t.Parallel()
		if slices.Contains(os.Args, "--fail-start") {
			get := NewVersionServer(t, "mysql:8.0", func(t *testing.T, _ string) int {
				t.Helper()
				t.Fatal("startup refused")
				return 0
			})
			for _, name := range []string{"first", "second"} {
				t.Run(name, func(t *testing.T) { get(t) })
			}
			return
		}
		command := exec.CommandContext(
			t.Context(),
			os.Args[0],
			"-test.run=^TestVersionServer$/^reports_startup_failure",
			"--",
			"--fail-start",
		)
		output, err := command.CombinedOutput()
		require.Error(t, err)
		require.Contains(t, string(output), "startup refused")
		require.Contains(t, string(output), "shared mysql:8.0 server failed to start")
		require.NotContains(t, string(output), "called FailNow on a parent")
	})
	t.Run("starts once and cleans up after the last scenario when children share a version", func(t *testing.T) {
		t.Parallel()
		var starts, cleanups atomic.Int32
		t.Run("version", func(t *testing.T) {
			getServer := NewVersionServer(t, "mysql:8.0", func(t *testing.T, _ string) int32 {
				t.Helper()
				CleanupOwner(t).Cleanup(func() { cleanups.Add(1) })
				return starts.Add(1)
			})
			require.Zero(t, starts.Load())
			for _, name := range []string{"reads rows", "writes rows"} {
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					require.Equal(t, int32(1), getServer(t))
					require.Zero(t, cleanups.Load())
				})
			}
		})
		require.Equal(t, int32(1), starts.Load())
		require.Equal(t, int32(1), cleanups.Load())
	})
}
