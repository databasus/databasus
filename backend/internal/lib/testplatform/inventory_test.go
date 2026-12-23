package testplatform

import (
	"go/build"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInventory(t *testing.T) {
	t.Parallel()
	rules, err := New()
	require.NoError(t, err)
	for _, platform := range platforms() {
		t.Run("discovers applicable tests without running setup on "+platform, func(t *testing.T) {
			t.Parallel()
			target := build.Default
			target.GOOS, target.GOARCH, _ = strings.Cut(platform, "/")
			inventory, err := rules.GetInventory(filepath.Join("..", "..", ".."), target)
			require.NoError(t, err)
			exclusions := make(map[Test]string)
			for _, entry := range inventory {
				require.NotContains(t, exclusions, entry.Test)
				exclusions[entry.Test] = entry.Exclusion
			}
			for _, scenario := range []struct {
				directory   string
				name        string
				isSupported bool
			}{
				{"internal/modules/backups", "TestPhysicalStorageRemovalImpact", target.GOOS == "linux"},
				{"internal/modules/backups", "TestStorageRemovalImpact", true},
				{"internal/modules/databases", "TestPhysicalDatabaseWalSummarization", target.GOOS == "linux"},
				{"internal/modules/databases", "TestTestDatabase", true},
				{"internal/app/apptest", "TestRunJobPass", true},
				{"internal/app/apptest", "TestPhysicalJobPass", target.GOOS == "linux"},
				{"internal/modules/instancebackups/e2e", "TestRecoveryCycle", target.GOOS == "linux"},
				{"internal/agent/e2e", "TestAgentUpdate", target.GOOS == "linux"},
				{"internal/lib/privatefiles", "TestPrivateFileAccess", target.GOOS == "linux"},
				{"internal/lib/process", "TestWindowsJob", target.GOOS == "windows"},
				{"internal/lib/process", "TestStopSignal", target.GOOS == "linux"},
			} {
				key := Test{Package: "./" + scenario.directory, Name: scenario.name}
				reason, exists := exclusions[key]
				require.True(t, exists, "missing %+v", key)
				require.Equal(t, scenario.isSupported, reason == "", "%+v: %s", key, reason)
			}
		})
	}
}
