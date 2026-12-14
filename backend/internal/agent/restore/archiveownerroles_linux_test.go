package restore

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Verbatim `pg_restore -l` output shapes: header comments, a multi-word desc, a tag holding
// a space, an ownerless entry (trailing space after the tag), reserved and bootstrap roles.
const tocListing = ";\n" +
	"; Archive created at 2026-01-01 00:00:00 UTC\n" +
	";     dbname: postgres\n" +
	";\n" +
	"4; 3079 16388 EXTENSION - timescaledb \n" +
	"215; 1255 16400 FUNCTION public add(integer, integer) ts_app\n" +
	"251; 1259 16404 TABLE public sensor_data ts_app\n" +
	"3057; 0 16404 TABLE DATA public sensor_data ts_app\n" +
	"260; 1259 16410 TABLE public audit_log reporting\n" +
	"2615; 2200 2200 SCHEMA - public postgres\n" +
	"270; 1259 16420 TABLE public masked pg_monitor\n"

func TestParseTocOwnerRoleNames(t *testing.T) {
	t.Run("returns unique non reserved names when the archive lists owner roles", func(t *testing.T) {
		roleNames := parseTocOwnerRoleNames(tocListing)

		assert.Equal(t, []string{"ts_app", "reporting"}, roleNames)
	})
	t.Run("returns nothing when the archive listing is empty", func(t *testing.T) {
		assert.Empty(t, parseTocOwnerRoleNames(""))
	})
	t.Run("skips the tag when an archive entry has no owner", func(t *testing.T) {
		roleNames := parseTocOwnerRoleNames("4; 3079 16388 EXTENSION - timescaledb \n")

		assert.Empty(t, roleNames, "an ownerless entry must not turn its tag into a role name")
	})
}
