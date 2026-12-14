package testplatform

import (
	"go/build"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func getRunnablePackages(t *testing.T, root string) map[string]bool {
	t.Helper()
	rules, err := New()
	require.NoError(t, err)
	packages := map[string]bool{}
	for _, platform := range platforms() {
		target := build.Default
		target.GOOS, target.GOARCH, _ = strings.Cut(platform, "/")
		inventory, err := rules.GetInventory(root, target)
		require.NoError(t, err)
		for _, entry := range inventory {
			if entry.Exclusion == "" && getPartition(strings.TrimPrefix(entry.Package, "./")).name != "upgrade" {
				packages["databasus-backend/"+strings.TrimPrefix(entry.Package, "./")] = true
			}
		}
	}
	return packages
}

func TestSlowPackages(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "..")
	packages := getRunnablePackages(t, root)
	list, err := os.ReadFile(filepath.Join(root, "test-slow-packages.txt"))
	require.NoError(t, err)
	for line := range strings.Lines(string(list)) {
		name := strings.TrimSpace(line)
		if name != "" && !strings.HasPrefix(name, "#") {
			require.True(t, packages[name], "missing or duplicate slow package %s", name)
			delete(packages, name)
		}
	}
	fixture := t.TempDir()
	for path, body := range map[string]string{"only/one_windows_test.go": "func TestWindows(){}", "empty/main_test.go": "func TestMain(){}", "e2e/upgrade/start_test.go": "func TestUpgrade(){}"} {
		file := filepath.Join(fixture, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o700))
		require.NoError(t, os.WriteFile(file, []byte("package sample\n"+body), 0o600))
	}
	require.Equal(t, map[string]bool{"databasus-backend/only": true}, getRunnablePackages(t, fixture))
}
