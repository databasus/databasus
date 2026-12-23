package testplatform

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPlatformSelection(t *testing.T) {
	t.Parallel()
	rules, err := New()
	require.NoError(t, err)
	tests := []Test{
		{Package: "./internal/new", Name: "TestNew"},
		{Package: "./internal/app/apptest", Name: "TestNew"},
		{Package: "./internal/app/apptest", Name: "TestWalStreamTimings"},
		{Package: "./internal/modules/backups/e2e/postgresqlphysical/pg17", Name: "TestBackup"},
		{Suite: "frontend"},
		{Suite: "lifecycle-interruption-checks"},
		{Suite: "upgrade"},
		{Suite: "desktop"},
		{Suite: "desktop-e2e-debian-12"},
		{Suite: "desktop-e2e-arch"},
		{Suite: "desktop-session-gnome"},
	}
	t.Run("keeps new tests when a neighboring server test is excluded", func(t *testing.T) {
		t.Parallel()
		for _, platform := range platforms() {
			for index, test := range tests {
				decision, err := rules.GetDecision(platform, test)
				require.NoError(t, err)

				isExcluded := platform == "windows/amd64" && (index == 2 || index == 3 || index == 6 || index == 8)

				if test.Suite == "desktop-e2e-arch" || test.Suite == "desktop-session-gnome" {
					isExcluded = platform != "linux/amd64"
				}

				require.Equal(t, isExcluded, decision.Exclusion != "", "%s %+v", platform, test)
			}
		}
	})
	t.Run("rejects unknown platforms and suites before running tests", func(t *testing.T) {
		t.Parallel()
		_, err := rules.GetDecision("unknown", tests[0])
		require.ErrorContains(t, err, "unsupported")
		_, err = rules.GetDecision("linux/amd64", Test{Suite: "unknown"})
		require.ErrorContains(t, err, "unknown test suite")
	})
	t.Run("rejects conflicting assignments when loading the groups", func(t *testing.T) {
		t.Parallel()
		_, err := parse(
			[]byte(
				`[{"name":"one","platforms":["linux/amd64"],"targets":["."]},{"name":"two","platforms":["linux/amd64"],"targets":["."]}]`,
			),
		)
		require.ErrorContains(t, err, "conflicting")
	})
	t.Run("returns the same decisions when processing a batch", func(t *testing.T) {
		t.Parallel()
		command := exec.CommandContext(t.Context(), "go", "run", "./tools/testplatform", "-inventory")
		command.Dir = filepath.Join("..", "..", "..")
		output, err := command.Output()
		require.NoError(t, err)
		var inventory struct {
			Groups Groups
			Suites map[string]Decision
		}
		require.NoError(t, json.Unmarshal(output, &inventory))
		for _, test := range []Test{tests[1], tests[2], tests[4], tests[6]} {
			decision, err := rules.GetDecision(runtime.GOOS+"/"+runtime.GOARCH, test)
			require.NoError(t, err)
			if test.Suite != "" {
				require.Equal(t, decision, inventory.Suites[test.Suite])
				continue
			}
			require.Contains(t, inventory.Groups["other"], Entry{Test: test, Decision: decision})
		}
	})
}
