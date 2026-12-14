package testplatform

import (
	"go/build"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBackendGroups(t *testing.T) {
	t.Parallel()
	rules, err := New()
	require.NoError(t, err)
	root := filepath.Join("..", "..", "..")
	for _, platform := range platforms() {
		t.Run("assigns every applicable test to exactly one shard on "+platform, func(t *testing.T) {
			t.Parallel()
			target := build.Default
			target.GOOS, target.GOARCH, _ = strings.Cut(platform, "/")
			inventory, err := rules.GetInventory(root, target)
			require.NoError(t, err)
			weights, err := os.Open(filepath.Join(root, "test-shard-weights.txt"))
			require.NoError(t, err)
			defer func() { require.NoError(t, weights.Close()) }()
			groups, err := GetGroups(inventory, weights)
			require.NoError(t, err)
			assignments := map[Test]int{}
			for name, entries := range groups {
				if !strings.Contains(name, "-of-") && getPartitionForTest(name).shards > 1 {
					continue
				}
				for _, entry := range entries {
					if entry.Exclusion == "" {
						assignments[entry.Test]++
					}
				}
			}
			for _, entry := range inventory {
				if entry.Exclusion == "" {
					require.Equal(t, 1, assignments[entry.Test], "%+v", entry.Test)
				}
			}
		})
	}
}

func getPartitionForTest(name string) partition {
	for _, group := range partitions() {
		if group.name == name {
			return group
		}
	}
	panic("unknown partition")
}
