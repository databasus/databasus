package sqlite

import "strings"

// Architecture is one the SQLite reader is built for.
type Architecture string

const (
	ArchitectureAmd64 Architecture = "amd64"
	ArchitectureArm64 Architecture = "arm64"
)

// parsePlatform reads the output of uname -sm. Only Linux on amd64 or arm64 runs the reader; the
// two spellings of each architecture are those of Linux and of the BSDs and macOS.
func parsePlatform(unameOutput string) (Architecture, bool) {
	fields := strings.Fields(unameOutput)
	if len(fields) != 2 || fields[0] != "Linux" {
		return "", false
	}

	switch fields[1] {
	case "x86_64", "amd64":
		return ArchitectureAmd64, true
	case "aarch64", "arm64":
		return ArchitectureArm64, true
	}

	return "", false
}
