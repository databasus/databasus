package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDesktopClients(t *testing.T) {
	t.Parallel()

	for _, target := range []struct {
		name           string
		args           []string
		hasLegacyMySQL bool
		isWindows      bool
	}{
		{"lists Windows clients without arguments", nil, true, true},
		{"lists Windows clients with explicit arguments", []string{"windows", "amd64"}, true, true},
		{"lists all clients on Linux x64", []string{"linux", "amd64"}, true, false},
		{"excludes MySQL 5.7 on Linux arm64", []string{"linux", "arm64"}, false, false},
	} {
		t.Run(target.name, func(t *testing.T) {
			t.Parallel()

			folders, err := getCommands(target.args)
			require.NoError(t, err)
			require.NotEmpty(t, folders)

			_, hasLegacy := folders["mysql/mysql-5.7/bin"]
			assert.Equal(t, target.hasLegacyMySQL, hasLegacy)

			for _, commands := range folders {
				for _, command := range commands {
					assert.Equal(t, target.isWindows, strings.HasSuffix(command, ".exe"))
				}
			}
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
