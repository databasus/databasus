package files

import (
	"path"
	"slices"
	"strings"
)

// exclusionMatcher decides which exclusion pattern leaves an entry out. A pattern without / matches
// one name, a pattern that starts with / matches the whole absolute path segment by segment, and **
// stands for any number of segments. Validation has already refused [ and \, so path.Match never
// fails on a pattern.
type exclusionMatcher struct {
	patterns []compiledPattern
}

type compiledPattern struct {
	namePattern string
	// segments is nil for a name pattern.
	segments []string
}

func newExclusionMatcher(patterns []string) exclusionMatcher {
	compiledPatterns := make([]compiledPattern, 0, len(patterns))

	for _, pattern := range patterns {
		if strings.HasPrefix(pattern, "/") {
			compiledPatterns = append(compiledPatterns, compiledPattern{
				namePattern: "",
				segments:    splitSegments(pattern),
			})

			continue
		}

		compiledPatterns = append(compiledPatterns, compiledPattern{namePattern: pattern, segments: nil})
	}

	return exclusionMatcher{patterns: compiledPatterns}
}

// findMatch returns the index of the first pattern that matches the entry. The walk never asks about
// a listed path, so a pattern cannot leave one out.
func (m exclusionMatcher) findMatch(absolutePath string) (int, bool) {
	name := path.Base(absolutePath)

	var pathSegments []string

	for index, pattern := range m.patterns {
		if pattern.segments == nil {
			if isMatched, _ := path.Match(pattern.namePattern, name); isMatched {
				return index, true
			}

			continue
		}

		if pathSegments == nil {
			pathSegments = splitSegments(absolutePath)
		}

		if isSegmentsMatched(pattern.segments, pathSegments) {
			return index, true
		}
	}

	return -1, false
}

func splitSegments(absolutePath string) []string {
	return strings.Split(strings.TrimPrefix(absolutePath, "/"), "/")
}

// isSegmentsMatched compares segment by segment. A table over both positions keeps a pattern with
// many ** segments linear in its length times the depth of the path instead of exponential.
func isSegmentsMatched(patternSegments, pathSegments []string) bool {
	// isMatchedFrom[j] tells whether the pattern from the current segment on matches the path from
	// segment j on.
	isMatchedFrom := make([]bool, len(pathSegments)+1)
	isMatchedFrom[len(pathSegments)] = true

	for _, patternSegment := range slices.Backward(patternSegments) {
		isNextMatchedFrom := isMatchedFrom
		isMatchedFrom = make([]bool, len(pathSegments)+1)

		for pathIndex := len(pathSegments); pathIndex >= 0; pathIndex-- {
			if patternSegment == anySegmentsWildcard {
				isMatchedFrom[pathIndex] = isNextMatchedFrom[pathIndex] ||
					(pathIndex < len(pathSegments) && isMatchedFrom[pathIndex+1])

				continue
			}

			if pathIndex == len(pathSegments) {
				continue
			}

			isSegmentMatched, _ := path.Match(patternSegment, pathSegments[pathIndex])
			isMatchedFrom[pathIndex] = isSegmentMatched && isNextMatchedFrom[pathIndex+1]
		}
	}

	return isMatchedFrom[0]
}
