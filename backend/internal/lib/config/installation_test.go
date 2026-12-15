package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInstallationType(t *testing.T) {
	for _, architecture := range []string{"amd64", "arm64"} {
		label := map[string]string{"amd64": "x64", "arm64": "arm64"}[architecture]
		pacmanMethod := map[string]string{"amd64": "pacman", "arm64": "dev"}[architecture]
		for _, testCase := range []struct {
			isDesktop                bool
			platform, marker, method string
		}{
			{false, "linux", "helm", "helm"},
			{false, "linux", "deb", "docker"},
			{false, "linux", "marker-only.invalid", "docker"},
			{true, "windows", "windows", "windows"},
			{true, "windows", "helm", "dev"},
			{true, "linux", "windows", "dev"},
			{true, "linux", "deb", "deb"},
			{true, "linux", "rpm", "rpm"},
			{true, "linux", "pacman", pacmanMethod},
		} {
			mode := "server"
			if testCase.isDesktop {
				mode = "desktop"
			}
			target := installation{
				isDesktop:    testCase.isDesktop,
				platform:     testCase.platform,
				architecture: architecture,
				method:       testCase.marker,
			}
			require.Equal(t, mode+"-"+label+"-"+testCase.method, target.getType())
		}
	}

	architecture := map[string]string{"amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	t.Setenv("ENV_MODE", "development")
	for _, isDesktop := range []bool{false, true} {
		marker := "helm"
		if isDesktop {
			marker = "deb"
			if runtime.GOOS == "windows" {
				marker = "windows"
			}
		}
		spec := newIsolatedSpec(t, methodVariable+"="+marker+"\n")
		fallback := "server-" + architecture + "-docker"
		if isDesktop {
			spec.DesktopProfile = spec.RootDirectory
			settings := []byte(`{"postgresPort":5438,"backendPort":4105,"postgresPassword":"test"}`)
			require.NoError(t, os.WriteFile(filepath.Join(spec.RootDirectory, "desktop.json"), settings, 0o600))
			fallback = "desktop-" + architecture + "-dev"
		}
		spec.IsDatabaseRequired = isDesktop
		unsetVariable(t, methodVariable)
		for _, isEmpty := range []bool{false, true} {
			if isEmpty {
				t.Setenv(methodVariable, "")
			}
			loaded, _, err := Load(spec)
			require.NoError(t, err)
			require.Equal(t, fallback, loaded.InstallationType)
		}
		if isDesktop {
			t.Setenv(methodVariable, marker)
			loaded, _, err := Load(spec)
			require.NoError(t, err)
			require.Equal(t, "desktop-"+architecture+"-"+marker, loaded.InstallationType)
		}
	}
	t.Setenv(methodVariable, "helm")
	loaded, _, err := Load(newIsolatedSpec(t, methodVariable+"=docker\n"))
	require.NoError(t, err)
	require.Equal(t, "server-"+architecture+"-helm", loaded.InstallationType)
}
