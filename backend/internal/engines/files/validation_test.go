package files

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateLists(t *testing.T) {
	t.Parallel()

	refusedCases := []struct {
		name          string
		paths         []string
		patterns      []string
		expectedField SettingField
		expectedValue string
	}{
		{"refuses paths when none are listed", nil, nil, SettingFieldPaths, "at least one path"},
		{"refuses paths when 51 are listed", numberedPaths(51), nil, SettingFieldPaths, "at most 50"},
		{
			"refuses patterns when 101 are listed",
			[]string{"/srv"},
			numberedNames(101),
			SettingFieldExclusionPatterns,
			"at most 100",
		},
		{"refuses a path when it is relative", []string{"srv/app"}, nil, SettingFieldPaths, `"srv/app"`},
		{"refuses a path when it has a dot segment", []string{"/srv/./app"}, nil, SettingFieldPaths, `"/srv/./app"`},
		{
			"refuses a path when it has a parent segment",
			[]string{"/srv/app/../etc"},
			nil,
			SettingFieldPaths,
			`"/srv/app/../etc"`,
		},
		{"refuses a path when it has an empty segment", []string{"/srv//app"}, nil, SettingFieldPaths, `"/srv//app"`},
		{"refuses a path when it ends with a slash", []string{"/srv/app/"}, nil, SettingFieldPaths, `"/srv/app/"`},
		{
			"refuses a path when it has a control character",
			[]string{"/srv/a\nb"},
			nil,
			SettingFieldPaths,
			"control characters",
		},
		{
			"refuses a path when it is longer than 4096 bytes",
			[]string{"/" + strings.Repeat("a", 4096)},
			nil,
			SettingFieldPaths,
			"4096 bytes",
		},
		{
			"refuses a path when it is listed twice",
			[]string{"/srv/app", "/srv/app"},
			nil,
			SettingFieldPaths,
			"listed twice",
		},
		{
			"refuses a path when it lies inside another",
			[]string{"/srv/app", "/srv/app/uploads"},
			nil,
			SettingFieldPaths,
			`"/srv/app/uploads"`,
		},
		{
			"refuses a path when it holds a later one",
			[]string{"/srv/app/uploads", "/srv/app"},
			nil,
			SettingFieldPaths,
			`"/srv/app"`,
		},
		{"refuses a path when the root is listed with it", []string{"/", "/srv"}, nil, SettingFieldPaths, `"/srv"`},
		{"refuses a path when it is in /proc", []string{"/proc/1"}, nil, SettingFieldPaths, `"/proc/1"`},
		{"refuses a path when it is /sys", []string{"/sys"}, nil, SettingFieldPaths, `"/sys"`},
		{"refuses a path when it is in /dev", []string{"/dev/null"}, nil, SettingFieldPaths, `"/dev/null"`},
		{
			"refuses a path when it is in /run",
			[]string{"/run/docker.sock"},
			nil,
			SettingFieldPaths,
			`"/run/docker.sock"`,
		},
		{"refuses a pattern when it is empty", []string{"/srv"}, []string{""}, SettingFieldExclusionPatterns, "empty"},
		{
			"refuses a pattern when it has a bracket",
			[]string{"/srv"},
			[]string{"[ab].log"},
			SettingFieldExclusionPatterns,
			`"[ab].log"`,
		},
		{
			"refuses a pattern when it has a backslash",
			[]string{"/srv"},
			[]string{`a\*`},
			SettingFieldExclusionPatterns,
			`a\\*`,
		},
		{
			"refuses a pattern when it is relative with a slash",
			[]string{"/srv"},
			[]string{"app/cache"},
			SettingFieldExclusionPatterns,
			`"app/cache"`,
		},
		{
			"refuses a pattern when a double star is part of a segment",
			[]string{"/srv"},
			[]string{"/srv/**cache"},
			SettingFieldExclusionPatterns,
			`"/srv/**cache"`,
		},
		{
			"refuses a pattern when a double star is in a name pattern",
			[]string{"/srv"},
			[]string{"**"},
			SettingFieldExclusionPatterns,
			`"**"`,
		},
		{
			"refuses a pattern when it is longer than 1024 bytes",
			[]string{"/srv"},
			[]string{strings.Repeat("a", 1025)},
			SettingFieldExclusionPatterns,
			"1024 bytes",
		},
		{
			"refuses a pattern when it is listed twice",
			[]string{"/srv"},
			[]string{"*.log", "*.log"},
			SettingFieldExclusionPatterns,
			"listed twice",
		},
	}

	for _, refusedCase := range refusedCases {
		t.Run(refusedCase.name, func(t *testing.T) {
			t.Parallel()

			err := ValidateLists(refusedCase.paths, refusedCase.patterns)

			var invalidSettingErr *InvalidSettingError
			require.ErrorAs(t, err, &invalidSettingErr)
			assert.Equal(t, refusedCase.expectedField, invalidSettingErr.Field)
			assert.Contains(t, invalidSettingErr.Detail, refusedCase.expectedValue)
		})
	}

	t.Run("accepts paths and patterns when they follow the rules", func(t *testing.T) {
		t.Parallel()

		err := ValidateLists(
			[]string{"/etc/nginx/nginx.conf", "/srv/my app/'data'", "/srv/application", "/srv/app"},
			[]string{"node_modules", "*.log", "/srv/*/cache", "/srv/**/tmp", "?.tmp"},
		)

		require.NoError(t, err)
	})

	t.Run("accepts the root when it is the only path", func(t *testing.T) {
		t.Parallel()

		require.NoError(t, ValidateLists([]string{"/"}, []string{"/var", "/usr", "/home"}))
	})

	t.Run("accepts 50 paths and 100 patterns when the lists are full", func(t *testing.T) {
		t.Parallel()

		require.NoError(t, ValidateLists(numberedPaths(50), numberedNames(100)))
	})
}

func TestExclusionMatcher(t *testing.T) {
	t.Parallel()

	matchCases := []struct {
		name                 string
		patterns             []string
		entryPath            string
		expectedPatternIndex int
	}{
		{"matches a name at any depth with a name pattern", []string{"node_modules"}, "/srv/app/a/b/node_modules", 0},
		{"matches a name with a star", []string{"*.log"}, "/srv/app/error.log", 0},
		{"matches one character with a question mark", []string{"?.tmp"}, "/srv/a.tmp", 0},
		{"skips a longer name with a question mark", []string{"?.tmp"}, "/srv/ab.tmp", -1},
		{"skips a name with another case", []string{"*.log"}, "/srv/app/ERROR.LOG", -1},
		{"matches one segment with a star in a whole-path pattern", []string{"/srv/*/cache"}, "/srv/web/cache", 0},
		{
			"skips a deeper path with a star in a whole-path pattern",
			[]string{"/srv/*/cache"},
			"/srv/app/data/cache",
			-1,
		},
		{"matches zero segments with a double star", []string{"/srv/**/tmp"}, "/srv/tmp", 0},
		{"matches many segments with a double star", []string{"/srv/**/tmp"}, "/srv/app/a/b/tmp", 0},
		{"matches everything below with a trailing double star", []string{"/srv/app/**"}, "/srv/app/x/y", 0},
		{"skips a prefix of the pattern with a whole-path pattern", []string{"/srv/app/cache"}, "/srv/app", -1},
		{"reports the first pattern when two match", []string{"cache", "/srv/app/cache"}, "/srv/app/cache", 0},
		{
			"reports the later pattern when the first does not match",
			[]string{"*.log", "/srv/app/cache"},
			"/srv/app/cache",
			1,
		},
		{"matches nothing without patterns", nil, "/srv/app", -1},
	}

	for _, matchCase := range matchCases {
		t.Run(matchCase.name, func(t *testing.T) {
			t.Parallel()

			patternIndex, isExcluded := newExclusionMatcher(matchCase.patterns).findMatch(matchCase.entryPath)

			assert.Equal(t, matchCase.expectedPatternIndex >= 0, isExcluded)
			assert.Equal(t, matchCase.expectedPatternIndex, patternIndex)
		})
	}

	t.Run("answers at once with many double stars against a deep path", func(t *testing.T) {
		t.Parallel()

		pattern := strings.Repeat("/**", 300) + "/x"
		deepPath := strings.Repeat("/a", 200) + "/y"

		_, isExcluded := newExclusionMatcher([]string{pattern}).findMatch(deepPath)

		assert.False(t, isExcluded)
	})
}

func numberedPaths(count int) []string {
	paths := make([]string, 0, count)
	for index := range count {
		paths = append(paths, fmt.Sprintf("/srv/app%d", index))
	}

	return paths
}

func numberedNames(count int) []string {
	names := make([]string, 0, count)
	for index := range count {
		names = append(names, fmt.Sprintf("name%d", index))
	}

	return names
}
