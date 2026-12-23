package testplatform

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strings"
)

//go:embed groups.json
var definitions []byte

type group struct {
	Name      string   `json:"name"`
	Platforms []string `json:"platforms"`
	Targets   []string `json:"targets"`
	Suites    []string `json:"suites"`

	Manifests map[string]string `json:"manifests"`
	Manager   string            `json:"manager"`
	Image     string            `json:"image"`
}

type Rules struct {
	groups      []group
	assignments map[string]int
}

type Test struct {
	Package string `json:"package"`
	Name    string `json:"name"`
	Suite   string `json:"suite"`
}

type Decision struct {
	Group     string `json:"group"`
	Exclusion string `json:"exclusion,omitempty"`
}

func New() (*Rules, error) {
	return parse(definitions)
}

func platforms() []string {
	return []string{"linux/amd64", "linux/arm64", "windows/amd64"}
}

func parse(source []byte) (*Rules, error) {
	rules := &Rules{assignments: make(map[string]int)}
	decoder := json.NewDecoder(bytes.NewReader(source))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&rules.groups); err != nil {
		return nil, fmt.Errorf("read platform test groups: %w", err)
	}
	names := make(map[string]bool)
	for index, entry := range rules.groups {
		if entry.Name == "" || names[entry.Name] || len(entry.Platforms) == 0 {
			return nil, fmt.Errorf("invalid or duplicate platform test group %q", entry.Name)
		}
		names[entry.Name] = true
		for position, platform := range entry.Platforms {
			if !slices.Contains(platforms(), platform) || slices.Contains(entry.Platforms[:position], platform) {
				return nil, fmt.Errorf("invalid or duplicate platform %q in %s", platform, entry.Name)
			}
		}
		targets := slices.Clone(entry.Targets)
		for _, suite := range entry.Suites {
			if strings.HasPrefix(suite, "desktop-e2e-") && (entry.Manager == "" || entry.Image == "") {
				return nil, fmt.Errorf("missing package manager or images for %s", suite)
			}

			targets = append(targets, "@"+suite)
		}
		for _, target := range targets {
			if _, exists := rules.assignments[target]; exists || target == "" || target == "@" {
				return nil, fmt.Errorf("invalid or conflicting platform assignment %q", target)
			}
			rules.assignments[target] = index
		}
	}
	if _, exists := rules.assignments["."]; !exists {
		return nil, fmt.Errorf("missing default platform test group")
	}
	return rules, nil
}

func (rules *Rules) GetDecision(platform string, test Test) (Decision, error) {
	if !slices.Contains(platforms(), platform) {
		return Decision{}, fmt.Errorf("unsupported test platform %q", platform)
	}
	key := "@" + test.Suite
	if test.Suite == "" {
		key = rules.getTarget(test)
	}
	index, exists := rules.assignments[key]
	if !exists {
		return Decision{}, fmt.Errorf("unknown test suite %q", test.Suite)
	}
	entry := rules.groups[index]
	decision := Decision{Group: entry.Name}
	if !slices.Contains(entry.Platforms, platform) {
		decision.Exclusion = entry.Name + " is unavailable on " + platform
	}
	return decision, nil
}

func (rules *Rules) GetSuites(platform string) (map[string]Decision, error) {
	suites := make(map[string]Decision)
	for _, entry := range rules.groups {
		for _, name := range entry.Suites {
			decision, err := rules.GetDecision(platform, Test{Suite: name})
			if err != nil {
				return nil, err
			}
			suites[name] = decision
		}
	}
	return suites, nil
}

func (rules *Rules) getTarget(test Test) string {
	directory := strings.TrimPrefix(strings.TrimPrefix(test.Package, "./"), "databasus-backend/")
	for name := test.Name; name != "."; name = path.Dir(name) {
		key := directory + ":" + name
		if _, exists := rules.assignments[key]; exists {
			return key
		}
		if name == "/" {
			break
		}
	}
	for directory != "." && directory != "/" {
		if _, exists := rules.assignments[directory]; exists {
			return directory
		}
		directory = path.Dir(directory)
	}
	return "."
}
