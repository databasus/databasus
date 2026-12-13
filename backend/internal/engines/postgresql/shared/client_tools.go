package shared

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"databasus-backend/internal/engines/clienttools"
)

type Executable string

const (
	ExecutablePgDump          Executable = "pg_dump"
	ExecutablePgRestore       Executable = "pg_restore"
	ExecutablePsql            Executable = "psql"
	ExecutablePgBasebackup    Executable = "pg_basebackup"
	ExecutablePgReceivewal    Executable = "pg_receivewal"
	ExecutablePgCombinebackup Executable = "pg_combinebackup"
	ExecutablePgWaldump       Executable = "pg_waldump"
)

// Every PostgreSQL client answers --version with "<tool> (PostgreSQL) 17.10".
var clientVersionPattern = regexp.MustCompile(`\(PostgreSQL\)\s+(\d[\d.]*)`)

// ClientTools finds the PostgreSQL clients under the bundle root.
type ClientTools struct {
	Root string
}

func (c ClientTools) GetExecutable(version Version, executable Executable) string {
	return clienttools.GetExecutablePath(c.getBinDir(version), string(executable))
}

func (c ClientTools) getBinDir(version Version) string {
	return filepath.Join(c.Root, "postgresql", fmt.Sprintf("postgresql-%s", version), "bin")
}

func GetClientToolBundles(root string, includePhysical bool) []clienttools.Bundle {
	clientTools := ClientTools{Root: root}
	supportedVersions := getSupportedVersions()
	bundles := make([]clienttools.Bundle, 0, len(supportedVersions))

	for _, version := range supportedVersions {
		bundles = append(bundles, clienttools.Bundle{
			Engine:           "postgresql",
			Version:          string(version),
			BinDir:           clientTools.getBinDir(version),
			RequiredCommands: getRequiredCommands(version, includePhysical),
			ReleaseLine:      string(version),
			ParseVersion:     parseClientVersion,
		})
	}

	return bundles
}

func getRequiredCommands(version Version, includePhysical bool) []string {
	requiredCommands := []string{string(ExecutablePgDump), string(ExecutablePsql), string(ExecutablePgRestore)}

	if includePhysical && version.CanBackUpPhysically() {
		requiredCommands = append(
			requiredCommands,
			string(ExecutablePgBasebackup),
			string(ExecutablePgReceivewal),
			string(ExecutablePgCombinebackup),
			string(ExecutablePgWaldump),
		)
	}

	return requiredCommands
}

func parseClientVersion(output string) (string, error) {
	match := clientVersionPattern.FindStringSubmatch(output)
	if match == nil {
		return "", fmt.Errorf("%w: %q", ErrUnreadableClientVersion, strings.TrimSpace(output))
	}

	return match[1], nil
}
