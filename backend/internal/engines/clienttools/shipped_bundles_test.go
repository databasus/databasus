package clienttools_test

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/bundles"
	"databasus-backend/internal/engines/clienttools"
	"databasus-backend/internal/engines/mariadb"
	"databasus-backend/internal/engines/mongodb"
	"databasus-backend/internal/engines/mysql"
	pgshared "databasus-backend/internal/engines/postgresql/shared"
)

func TestShippedBundles(t *testing.T) {
	t.Parallel()

	// Only gaps of the host's architecture can appear here, because the test runs on that host.
	t.Run("pass the check for every engine", func(t *testing.T) {
		t.Parallel()
		workingDir, err := os.Getwd()
		require.NoError(t, err)
		bundleRoot, err := clienttools.FindBundleRoot(workingDir)
		require.NoError(t, err)
		checker := clienttools.NewChecker(slices.Concat(
			pgshared.GetClientToolBundles(bundleRoot, true),
			mysql.GetClientToolBundles(bundleRoot),
			mariadb.GetClientToolBundles(bundleRoot),
			mongodb.GetClientToolBundles(bundleRoot),
		))

		for _, result := range checker.Check(t.Context()) {
			assert.Emptyf(
				t,
				result.Errors,
				"%s %s (%s)",
				result.Bundle.Engine,
				result.Bundle.Version,
				result.Bundle.BinDir,
			)
		}
	})
}

func TestClientRequirements(t *testing.T) {
	t.Parallel()
	for _, platform := range []struct{ system, arch, dir, extension string }{{"linux", "amd64", "x64", ""}, {"linux", "arm64", "arm", ""}, {"windows", "amd64", "windows-x64", ".exe"}} {
		t.Run("lists the required commands before installation on "+platform.dir, func(t *testing.T) {
			t.Parallel()
			dir, err := clienttools.GetPlatformDirectory(platform.system, platform.arch)
			require.NoError(t, err)
			require.Equal(t, platform.dir, dir)
			root := filepath.Join(t.TempDir(), dir)
			for _, isDesktop := range []bool{false, true} {
				inventory := map[string][]string{}
				for _, bundle := range bundles.GetRequirements(root, isDesktop) {
					files := []string{}
					for _, name := range bundle.RequiredCommands {
						files = append(files, clienttools.GetFileName(platform.system, name))
					}
					inventory[bundle.Engine+"/"+bundle.Version] = files
					require.True(t, strings.HasPrefix(bundle.BinDir, root+string(filepath.Separator)))
				}
				check := func(key string, names ...string) {
					t.Helper()
					for i := range names {
						names[i] += platform.extension
					}
					require.ElementsMatch(t, names, inventory[key], key)
					delete(inventory, key)
				}
				for version := 12; version <= 19; version++ {
					commands := []string{"pg_dump", "psql", "pg_restore"}
					if version >= 17 && !isDesktop {
						commands = append(commands, "pg_basebackup", "pg_receivewal", "pg_combinebackup", "pg_waldump")
					}
					check("postgresql/"+strconv.Itoa(version), commands...)
				}
				for _, version := range []string{"5.7", "8.0", "8.4", "9", "26"} {
					if version == "5.7" && dir == "arm" {
						continue
					}
					check("mysql/"+version, "mysql", "mysqldump")
				}
				for _, version := range []string{"10.6", "12.3", "13.0"} {
					check("mariadb/"+version, "mariadb", "mariadb-dump")
				}
				check("mongodb/tools", "mongodump", "mongorestore")
				require.Empty(t, inventory)
				require.NoDirExists(t, root)
			}
		})
	}
	t.Run("rejects unsupported targets without falling back to x64", func(t *testing.T) {
		t.Parallel()
		for _, target := range []string{"linux/386", "windows/arm64", "darwin/arm64"} {
			system, architecture, _ := strings.Cut(target, "/")
			_, err := clienttools.GetPlatformDirectory(system, architecture)
			require.ErrorIs(t, err, clienttools.ErrUnsupportedPlatform)
			require.ErrorContains(t, err, target)
		}
	})
	t.Run("rejects the bundle without pg_restore", func(t *testing.T) {
		t.Parallel()
		dir, err := os.Getwd()
		require.NoError(t, err)
		root, err := clienttools.FindBundleRoot(dir)
		require.NoError(t, err)
		copyRoot := t.TempDir()
		require.NoError(t, os.CopyFS(copyRoot, os.DirFS(root)))
		require.NoError(t, os.Remove(filepath.Join(copyRoot, "postgresql", "postgresql-17", "bin", "pg_restore")))
		checker := clienttools.NewChecker(pgshared.GetClientToolBundles(copyRoot, true))
		require.ErrorContains(t, checker.GetHealthError(t.Context()), "pg_restore")
	})
}
