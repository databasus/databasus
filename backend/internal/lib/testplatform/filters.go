package testplatform

import (
	"fmt"
	"regexp"
	"strings"
)

// Go separates subtest expressions at unescaped slashes outside groups and character classes.
func splitFilter(pattern string) [][]string {
	var alternatives [][]string
	var parts []string
	start, groups, classes := 0, 0, 0
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '\\':
			i++
		case '[':
			classes++
		case ']':
			if classes > 0 {
				classes--
			}
		case '(':
			if classes == 0 {
				groups++
			}
		case ')':
			if classes == 0 {
				groups--
			}
		case '/', '|':
			if groups != 0 || classes != 0 {
				continue
			}
			parts = append(parts, pattern[start:i])
			start = i + 1
			if pattern[i] == '|' {
				alternatives = append(alternatives, parts)
				parts = nil
			}
		}
	}
	return append(alternatives, append(parts, pattern[start:]))
}

type Filter struct {
	Pattern string
	Names   []string
}

func (filter Filter) matches() (map[string]int, error) {
	pattern := filter.Pattern
	selected := map[string]int{}
	for _, parts := range splitFilter(pattern) {
		expressions := make([]*regexp.Regexp, len(parts))
		for depth, part := range parts {
			expression, err := regexp.Compile(strings.ReplaceAll(part, " ", "_"))
			if err != nil {
				return nil, fmt.Errorf("invalid Go filter %q: %w", pattern, err)
			}
			expressions[depth] = expression
		}
		for _, name := range filter.Names {
			segments := strings.Split(name, "/")
			if len(segments) > len(expressions) {
				continue
			}
			matchesPrefix := true
			for index, segment := range segments {
				if !expressions[index].MatchString(segment) {
					matchesPrefix = false
					break
				}
			}
			remaining := len(parts) - len(segments)
			if previous, found := selected[name]; matchesPrefix && (!found || remaining < previous) {
				selected[name] = remaining
			}
		}
	}
	return selected, nil
}

func CheckResults(filters map[int]Filter) (map[int]bool, error) {
	results := map[int]bool{}
	for id, filter := range filters {
		matches, err := filter.matches()
		if err != nil {
			return nil, err
		}
		for _, depth := range matches {
			if depth == 0 {
				results[id] = true
				break
			}
		}
	}
	return results, nil
}
