package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/bundles"
)

func TestDesktopClients(t *testing.T) {
	t.Parallel()
	for _, target := range []struct {
		name      string
		args      []string
		count     int
		isWindows bool
	}{
		{"lists Windows clients without arguments", nil, 42, true},
		{"lists Windows clients with explicit arguments", []string{"windows", "amd64"}, 42, true},
		{"lists all clients on Linux x64", []string{"linux", "amd64"}, 42, false},
		{"excludes MySQL 5.7 on Linux arm64", []string{"linux", "arm64"}, 40, false},
	} {
		t.Run(target.name, func(t *testing.T) {
			t.Parallel()
			folders, err := getCommands(target.args)
			require.NoError(t, err)
			root := "x64"
			suffix := ""
			if target.isWindows {
				root = "windows-x64"
				suffix = ".exe"
			} else if target.count == 40 {
				root = "arm"
			}

			requirements := make(map[string][]string)
			for _, bundle := range bundles.GetRequirements(root, true) {
				directory := strings.TrimPrefix(filepath.ToSlash(bundle.BinDir), root+"/")
				for _, command := range bundle.RequiredCommands {
					requirements[directory] = append(requirements[directory], command+suffix)
				}
			}
			assert.Equal(t, requirements, folders)

			_, hasLegacy := folders["mysql/mysql-5.7/bin"]
			assert.Equal(t, target.count == 42, hasLegacy)
			count := 0
			for _, commands := range folders {
				for _, command := range commands {
					assert.Equal(t, target.isWindows, strings.HasSuffix(command, ".exe"))
					count++
				}
			}
			assert.Equal(t, target.count, count)
		})
	}
	t.Run("rejects incomplete or unsupported platforms", func(t *testing.T) {
		t.Parallel()
		for _, args := range [][]string{{"windows"}, {"windows", "arm64"}, {"darwin", "amd64"}, {"linux", "386"}} {
			_, err := getCommands(args)
			require.Error(t, err)
		}
	})
}
