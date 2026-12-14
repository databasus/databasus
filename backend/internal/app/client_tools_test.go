package app

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/bundles"
	"databasus-backend/internal/engines/clienttools"
	"databasus-backend/internal/lib/toolstub"
)

func TestCheckClientTools(t *testing.T) {
	for _, isDesktop := range []bool{true, false} {
		if !isDesktop && runtime.GOOS == "windows" {
			t.Run("Docker refuses a Desktop-only installation", func(t *testing.T) {
				environment, err := LoadEnvironment(t.Context(), newIsolatedLoadSpec(t, false))
				require.NoError(t, err)
				t.Cleanup(func() { _ = environment.Logging.Shutdown(context.WithoutCancel(t.Context())) })
				environment.Config.DesktopProfile = ""
				require.ErrorIs(t, environment.CheckClientTools(t.Context()), ErrFatalClientTools)
			})
			continue
		}
		t.Run(
			"reports each missing command after successful startup for desktop="+strconv.FormatBool(isDesktop),
			func(t *testing.T) {
				t.Setenv("ENV_MODE", "development")
				environment, err := LoadEnvironment(t.Context(), newIsolatedLoadSpec(t, false))
				require.NoError(t, err)
				t.Cleanup(func() { _ = environment.Logging.Shutdown(context.WithoutCancel(t.Context())) })
				root := filepath.Join(t.TempDir(), filepath.Base(environment.ClientToolsDir))
				require.NoError(t, os.CopyFS(root, os.DirFS(environment.ClientToolsDir)))
				environment.ClientToolsDir = root
				if isDesktop {
					environment.Config.DesktopProfile = t.TempDir()
				}
				environment.Config.ShowDbInstallationVerificationLogs = false
				require.NoError(t, environment.CheckClientTools(t.Context()))
				for _, bundle := range bundles.GetRequirements(root, isDesktop) {
					for _, command := range bundle.RequiredCommands {
						path := clienttools.GetExecutablePath(bundle.BinDir, command)
						require.NoError(t, os.Rename(path, path+".absent"))
						require.ErrorIs(t, environment.CheckClientTools(t.Context()), ErrFatalClientTools)
						require.NoError(t, os.Rename(path+".absent", path))
					}
				}
				if isDesktop {
					return
				}
				arm := filepath.Join(filepath.Dir(root), "arm")
				if arm != root {
					require.NoError(t, os.Rename(root, arm))
				}
				require.NoError(t, os.RemoveAll(filepath.Join(arm, "mysql", "mysql-5.7")))
				checker := clienttools.NewChecker(bundles.GetRequirements(arm, false))
				require.NoError(t, checker.GetHealthError(t.Context()))
				require.NoError(t, os.Remove(filepath.Join(arm, "mysql", "mysql-8.0", "bin", "mysql")))
				require.ErrorContains(t, checker.GetHealthError(t.Context()), "mysql")
			},
		)
	}
	t.Run("refuses startup when a mysql client is broken", func(t *testing.T) {
		environment := newClientToolsEnvironment(t, newBrokenBundle(t, "mysql"))

		assert.ErrorIs(t, environment.CheckClientTools(t.Context()), ErrFatalClientTools)
	})

	t.Run("refuses when a postgresql client is broken", func(t *testing.T) {
		environment := newClientToolsEnvironment(t, newBrokenBundle(t, "postgresql"))

		assert.ErrorIs(t, environment.CheckClientTools(t.Context()), ErrFatalClientTools)
	})
}

func newClientToolsEnvironment(t *testing.T, bundle clienttools.Bundle) *Environment {
	t.Helper()

	t.Setenv("ENV_MODE", "development")

	environment, err := LoadEnvironment(t.Context(), newIsolatedLoadSpec(t, false))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, environment.Logging.Shutdown(context.WithoutCancel(t.Context()))) })

	environment.clientToolsDirErr = nil
	environment.clientToolsChecker = clienttools.NewChecker([]clienttools.Bundle{bundle})

	return environment
}

func newBrokenBundle(t *testing.T, engine string) clienttools.Bundle {
	t.Helper()

	binDir := t.TempDir()
	toolstub.Write(t, filepath.Join(binDir, "tool"), toolstub.Spec{IsReadingStdin: false, ExitCode: 1})

	return clienttools.Bundle{
		Engine:           engine,
		Version:          "1",
		BinDir:           binDir,
		RequiredCommands: []string{"tool"},
		ReleaseLine:      "1",
		ParseVersion:     nil,
	}
}
