package files

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

const (
	MaxPaths                  = 50
	MaxExclusionPatterns      = 100
	maxPathBytes              = 4096
	maxExclusionPatternBytes  = 1024
	anySegmentsWildcard       = "**"
	reservedPatternCharacters = `[\`
)

// ValidateLists checks the paths and exclusion patterns before anything connects. The error is an
// *InvalidSettingError that names the offending value.
func ValidateLists(paths, exclusionPatterns []string) error {
	if err := validatePaths(paths); err != nil {
		return err
	}

	return validateExclusionPatterns(exclusionPatterns)
}

func validatePaths(paths []string) error {
	switch {
	case len(paths) == 0:
		return &InvalidSettingError{Field: SettingFieldPaths, Detail: "must list at least one path"}
	case len(paths) > MaxPaths:
		return &InvalidSettingError{
			Field:  SettingFieldPaths,
			Detail: fmt.Sprintf("must list at most %d paths", MaxPaths),
		}
	}

	for index, listedPath := range paths {
		if detail := findPathProblem(listedPath); detail != "" {
			return &InvalidSettingError{Field: SettingFieldPaths, Detail: fmt.Sprintf("%q %s", listedPath, detail)}
		}

		for _, otherPath := range paths[:index] {
			if detail := findOverlap(listedPath, otherPath); detail != "" {
				return &InvalidSettingError{Field: SettingFieldPaths, Detail: fmt.Sprintf("%q %s", listedPath, detail)}
			}
		}
	}

	return nil
}

func findPathProblem(listedPath string) string {
	switch {
	case !strings.HasPrefix(listedPath, "/"):
		return "must be an absolute path that starts with /"
	case len(listedPath) > maxPathBytes:
		return fmt.Sprintf("must be at most %d bytes long", maxPathBytes)
	case strings.IndexFunc(listedPath, unicode.IsControl) >= 0:
		return "must not contain control characters"
	case listedPath == "/":
		return ""
	case strings.HasSuffix(listedPath, "/"):
		return "must not end with /"
	}

	for segment := range strings.SplitSeq(listedPath[1:], "/") {
		switch segment {
		case "":
			return "must not contain an empty segment"
		case ".", "..":
			return "must not contain . or .. segments"
		}
	}

	if isInSystemDirectory(listedPath) {
		return "must not be in /proc, /sys, /dev or /run"
	}

	return ""
}

func findOverlap(listedPath, otherPath string) string {
	switch {
	case listedPath == otherPath:
		return "is listed twice"
	case isInside(listedPath, otherPath):
		return fmt.Sprintf("lies inside %q", otherPath)
	case isInside(otherPath, listedPath):
		return fmt.Sprintf("holds %q, which is also listed", otherPath)
	}

	return ""
}

func isInside(innerPath, outerPath string) bool {
	if outerPath == "/" {
		return innerPath != "/"
	}

	return strings.HasPrefix(innerPath, outerPath+"/")
}

// isInSystemDirectory tells a path in /proc, /sys, /dev or /run. They hold no files to back up: the
// kernel and the runtime make their content up, and reading some of it blocks or never ends.
func isInSystemDirectory(absolutePath string) bool {
	topDirectory, _, _ := strings.Cut(strings.TrimPrefix(absolutePath, "/"), "/")

	switch topDirectory {
	case "proc", "sys", "dev", "run":
		return true
	}

	return false
}

func validateExclusionPatterns(patterns []string) error {
	if len(patterns) > MaxExclusionPatterns {
		return &InvalidSettingError{
			Field:  SettingFieldExclusionPatterns,
			Detail: fmt.Sprintf("must list at most %d patterns", MaxExclusionPatterns),
		}
	}

	for index, pattern := range patterns {
		detail := findPatternProblem(pattern)
		if detail == "" && slices.Contains(patterns[:index], pattern) {
			detail = "is listed twice"
		}

		if detail != "" {
			return &InvalidSettingError{
				Field:  SettingFieldExclusionPatterns,
				Detail: fmt.Sprintf("%q %s", pattern, detail),
			}
		}
	}

	return nil
}

func findPatternProblem(pattern string) string {
	switch {
	case pattern == "":
		return "must not be empty"
	case len(pattern) > maxExclusionPatternBytes:
		return fmt.Sprintf("must be at most %d bytes long", maxExclusionPatternBytes)
	case strings.IndexFunc(pattern, unicode.IsControl) >= 0:
		return "must not contain control characters"
	case strings.ContainsAny(pattern, reservedPatternCharacters):
		return `must not contain [ or \`
	case !strings.HasPrefix(pattern, "/") && strings.Contains(pattern, "/"):
		return "must either start with / to match a whole path or contain no / to match a name"
	}

	if !strings.Contains(pattern, anySegmentsWildcard) {
		return ""
	}

	if !strings.HasPrefix(pattern, "/") {
		return "may use ** only in a pattern that starts with /"
	}

	for segment := range strings.SplitSeq(pattern[1:], "/") {
		if segment != anySegmentsWildcard && strings.Contains(segment, anySegmentsWildcard) {
			return "may use ** only as a whole segment between slashes"
		}
	}

	return ""
}
