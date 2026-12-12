package restore

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"databasus-backend/internal/agent/psql"
)

const bootstrapRole = "postgres"

var tocEntryPattern = regexp.MustCompile(`^\d+; \d+ \d+ \S+ .+ \S+$`)

// pg_restore -l prints one entry per line as "<id>; <tableoid> <oid> <desc> <schema> <tag>
// <owner>". Descriptions ("TABLE DATA") and tags ("add(integer, integer)") may contain
// spaces, but the owner is always last, so the trailing field is the only reliable anchor.
// An ownerless entry prints an empty trailing field, leaving the line ending in a space —
// hence the deliberate check before any trimming, without which the object tag would be
// mistaken for a role name.
func parseTocOwnerRoleNames(tocListing string) []string {
	seen := map[string]struct{}{}

	var roleNames []string

	for line := range strings.SplitSeq(tocListing, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || strings.HasPrefix(line, ";") || strings.HasSuffix(line, " ") {
			continue
		}

		if !tocEntryPattern.MatchString(line) {
			continue
		}

		fields := strings.Fields(line)

		roleName := fields[len(fields)-1]
		if roleName == bootstrapRole || strings.HasPrefix(roleName, "pg_") {
			continue
		}

		if _, isDup := seen[roleName]; isDup {
			continue
		}

		seen[roleName] = struct{}{}
		roleNames = append(roleNames, roleName)
	}

	return roleNames
}

// COPY resolves regrole values such as TimescaleDB job owners even with --no-owner.
// The container image may already include some of these roles.
func createMissingOwnerRoles(ctx context.Context, client *psql.Client, roleNames []string) error {
	statements := make([]string, 0, len(roleNames))

	for _, roleName := range roleNames {
		statements = append(statements, fmt.Sprintf(
			"DO $$ BEGIN CREATE ROLE %s NOLOGIN; EXCEPTION WHEN duplicate_object THEN NULL; END $$",
			quoteIdentifier(roleName),
		))
	}

	return client.ExecStatements(ctx, statements, restoreStatementTimeout)
}

func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
