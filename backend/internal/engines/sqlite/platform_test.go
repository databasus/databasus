package sqlite

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParsePlatform(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name                 string
		unameOutput          string
		expectedArchitecture Architecture
		isSupported          bool
	}{
		{"selects amd64 for x86_64", "Linux x86_64\n", ArchitectureAmd64, true},
		{"selects amd64 for amd64", "Linux amd64\n", ArchitectureAmd64, true},
		{"selects arm64 for aarch64", "Linux aarch64\n", ArchitectureArm64, true},
		{"selects arm64 for arm64", "Linux arm64\n", ArchitectureArm64, true},
		{"refuses a system other than Linux", "FreeBSD amd64\n", "", false},
		{"refuses macOS", "Darwin arm64\n", "", false},
		{"refuses a 32-bit architecture", "Linux armv7l\n", "", false},
		{"refuses output that is not a platform", "Linux\n", "", false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			architecture, isSupported := parsePlatform(testCase.unameOutput)

			assert.Equal(t, testCase.isSupported, isSupported)
			assert.Equal(t, testCase.expectedArchitecture, architecture)
		})
	}
}
