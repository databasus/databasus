package restore

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExcludeRowSecurity(t *testing.T) {
	t.Parallel()
	const otherEntries = "1; 1259 42 TABLE public audit POLICY history postgres\n" +
		"2; 0 42 TABLE DATA public ROW SECURITY postgres\n" +
		"3; 0 0 COMMENT public POLICY visible ON accounts \n" +
		"4; 0 0 POLICY_LOG public audit app\n"
	const policy = "5; 3256 43 POLICY public accounts visible postgres\n"
	const activation = "6; 0 42 ROW SECURITY public accounts \n"
	for _, scenario := range []struct {
		name          string
		entries       string
		hasExclusions bool
	}{
		{"keeps all entries when only names mention row security", "", false},
		{"removes policies without activation", policy, true},
		{"removes activation without policies", activation, true},
		{"removes both kinds with ownerless entries", policy + activation, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			filtered, hasExclusions := excludeRowSecurity(tocListing + scenario.entries + otherEntries)
			assert.Equal(t, tocListing+otherEntries, filtered)
			assert.Equal(t, scenario.hasExclusions, hasExclusions)
		})
	}
}
