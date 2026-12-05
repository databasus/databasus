package physical

import (
	"fmt"
	"regexp"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
)

var (
	versionPattern       = regexp.MustCompile(`PostgreSQL (\d+)`)
	serverVersionPattern = regexp.MustCompile(`^(\d+)`)
)

// readVersionMajor reads the major from the text of version(), and returns an empty version when it
// holds none.
func readVersionMajor(rawServerVersion string) pgshared.Version {
	matches := versionPattern.FindStringSubmatch(rawServerVersion)
	if len(matches) < 2 {
		return ""
	}

	return pgshared.Version(matches[1])
}

// readServerMajor reads the major from a server_version parameter such as "18.1" or
// "17.4 (Debian 17.4-1)", and returns an empty version when it holds none.
func readServerMajor(serverVersion string) pgshared.Version {
	matches := serverVersionPattern.FindStringSubmatch(serverVersion)
	if len(matches) < 2 {
		return ""
	}

	return pgshared.Version(matches[1])
}

func parseVersion(rawServerVersion string) (pgshared.Version, error) {
	matches := versionPattern.FindStringSubmatch(rawServerVersion)
	if len(matches) < 2 {
		return "", fmt.Errorf("%w from: %s", ErrUnreadableVersion, rawServerVersion)
	}

	major := matches[1]
	version, isSupported := pgshared.FindSupportedVersion(major)
	if !isSupported {
		return "", fmt.Errorf(
			"%w: found PostgreSQL %s, physical backups support %s",
			ErrUnsupportedVersion, major, pgshared.GetPhysicalBackupVersionRange(),
		)
	}

	if !version.CanBackUpPhysically() {
		return "", fmt.Errorf(
			"%w: found PostgreSQL %s; use a logical backup, which covers the same data",
			ErrVersionTooOldForPhysicalBackup, major,
		)
	}

	return version, nil
}
