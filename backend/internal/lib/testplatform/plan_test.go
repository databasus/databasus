package testplatform

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBackendPlan(t *testing.T) {
	t.Parallel()
	groups := Groups{"other": {
		{Package: "./long", Name: "TestSum"},
		{Package: "./short", Name: "TestSum"},
		{Package: "./shared", Name: "TestSum"},
		{Package: "./shared", Name: "TestPhysical", Exclusion: "Linux only"},
	}}
	t.Run("preserves overlapping selectors in measured order", func(t *testing.T) {
		t.Parallel()
		plan, err := GetPlan(Request{Groups: groups, Slow: []string{"./long", "./short"}, Selectors: []Selector{
			{Index: 1, Path: "./short", Pattern: "^TestSum$"},
			{Index: 2, Path: "./...", Pattern: "^TestSum$/^adds$"},
			{Index: 3, Path: "./shared", Pattern: "^TestPhysical$"},
		}})
		require.NoError(t, err)
		require.Equal(t, []string{"./shared TestPhysical: Linux only"}, plan.Exclusions)
		require.Len(t, plan.Runs, 4)
		for index, name := range []string{"./long", "./short", "./short", "./shared"} {
			require.Equal(t, []string{name}, plan.Runs[index].Packages)
			require.Equal(t, []int{2, 1, 2, 2}[index], plan.Runs[index].Selector)
			require.Equal(t, index < 3, plan.Runs[index].Slow)
		}
	})
	t.Run("keeps the depth of each alternative with the same parent", func(t *testing.T) {
		t.Parallel()
		pattern := "^TestSum$/^adds$|^TestSum$/^other$/^child$"
		results, err := CheckResults(map[int]Filter{
			1: {Pattern: pattern, Names: []string{"TestSum", "TestSum/adds"}},
			2: {Pattern: pattern, Names: []string{"TestSum", "TestSum/other"}},
			3: {Pattern: "/^postgres:17$", Names: []string{"TestSource", "TestSource/PostgreSQL_17"}},
		})
		require.NoError(t, err)
		require.True(t, results[1])
		require.False(t, results[2])
		require.False(t, results[3])
	})
}
