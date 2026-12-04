package physicalrestore

import (
	"context"
	"fmt"
	"strings"
)

const checksumVersionLabel = "Data page checksum version:"

// HasPageChecksums reads from the control file of the stopped cluster whether the source had page
// checksums on.
func (c *Cluster) HasPageChecksums(ctx context.Context) (bool, error) {
	result, err := c.exec.Exec(ctx, []string{"pg_controldata", "-D", c.dataDir}, nil, []string{"LC_ALL=C"})
	if err != nil {
		return false, fmt.Errorf("read the control file: %w", err)
	}

	if result.ExitCode != 0 {
		return false, fmt.Errorf(
			"read the control file: pg_controldata exited %d: %s", result.ExitCode, strings.TrimSpace(result.Stderr),
		)
	}

	for line := range strings.SplitSeq(result.Stdout, "\n") {
		version, hasLabel := strings.CutPrefix(line, checksumVersionLabel)
		if hasLabel {
			return strings.TrimSpace(version) != "0", nil
		}
	}

	return false, fmt.Errorf("read the control file: no %q line", checksumVersionLabel)
}

// CheckPageChecksums checks every page of the stopped cluster. A mismatch is a *CommandError with
// the output of pg_checksums.
func (c *Cluster) CheckPageChecksums(ctx context.Context) error {
	return c.runChecked(ctx, "check the page checksums", []string{"pg_checksums", "--check", "-D", c.dataDir})
}
