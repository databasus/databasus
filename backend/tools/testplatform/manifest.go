package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/build"
	"os"
	"runtime"
	"slices"
	"strings"

	"databasus-backend/internal/lib/testplatform"
)

type manifest struct {
	Platform string                           `json:"platform"`
	Groups   testplatform.Groups              `json:"groups,omitempty"`
	Plans    map[string]testplatform.Plan     `json:"plans,omitempty"`
	Suites   map[string]testplatform.Decision `json:"suites"`
}

func writeManifest(rules *testplatform.Rules, isPlan bool) error {
	var input struct {
		Names     []string
		Required  []string
		Selectors []testplatform.Selector
		Slow      []string
	}
	if isPlan {
		if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
			return err
		}
	}
	fixed := map[string][]testplatform.Test{
		"upgrade": {{Package: "./e2e/upgrade", Name: "TestUpgrade"}},
		"agent-test": {
			{Package: "./cmd/verification-agent", Name: "TestVersion"},
			{Package: "./internal/agent/config", Name: "TestValidate"},
		},
		"agent-e2e-podman": {
			{Package: "./internal/agent/e2e", Name: "TestVerifyBackup"},
			{Package: "./internal/agent/e2e", Name: "TestRestoreContainer"},
		},
	}
	inventory, failures := rules.Discover(".", build.Default, func(pkg string) bool {
		if !isPlan {
			return true
		}
		for _, selector := range input.Selectors {
			if selector.Includes(pkg) {
				return true
			}
		}
		for _, group := range input.Names {
			if testplatform.IsInGroup(pkg, group) {
				return true
			}
			for _, check := range fixed[group] {
				if check.Package == pkg {
					return true
				}
			}
		}
		return false
	})
	if !slices.Contains(input.Names, "") && len(failures) > 0 {
		return errors.Join(failures...)
	}
	weights, err := os.ReadFile("test-shard-weights.txt")
	if err != nil {
		return fmt.Errorf("load shard weights: %w", err)
	}
	groups, err := testplatform.GetGroups(inventory, bytes.NewReader(weights))
	if err != nil {
		return err
	}
	platform := runtime.GOOS + "/" + runtime.GOARCH
	suites, err := rules.GetSuites(platform)
	if err != nil {
		return err
	}
	result := manifest{Platform: platform, Suites: suites, Groups: groups}
	if isPlan {
		result.Groups = nil
		result.Plans = make(map[string]testplatform.Plan)
		for _, group := range input.Names {
			for _, check := range input.Required {
				directory, name, ok := strings.Cut(check, ":")
				if !ok || name == "" {
					return fmt.Errorf("invalid required check %q", check)
				}
				decision, err := rules.GetDecision(platform, testplatform.Test{Package: directory, Name: name})
				if err != nil {
					return err
				}
				if decision.Exclusion != "" {
					return fmt.Errorf("required check %s excluded: %s", check, decision.Exclusion)
				}
				parent, _, _ := strings.Cut(name, "/")
				if !slices.ContainsFunc(groups[group], func(entry testplatform.Entry) bool {
					return entry.Package == directory && entry.Name == parent && entry.Exclusion == ""
				}) {
					return fmt.Errorf("missing or excluded required check: %s", check)
				}
			}
			if suite, ok := suites[group]; ok {
				if suite.Exclusion == "" {
					for _, check := range fixed[group] {
						if !slices.ContainsFunc(
							inventory,
							func(entry testplatform.Entry) bool { return entry.Test == check && entry.Exclusion == "" },
						) {
							return fmt.Errorf("missing or excluded required check: %s:%s", check.Package, check.Name)
						}
					}
				}
				continue
			}
			if group == "browser-ui-1-of-3" || group == "browser-ui-2-of-3" || group == "browser-ui-3-of-3" {
				continue
			}
			plan, err := testplatform.GetPlan(
				testplatform.Request{Group: group, Groups: groups, Selectors: input.Selectors, Slow: input.Slow},
			)
			if err != nil {
				return err
			}
			for _, failure := range failures {
				plan.Errors = append(plan.Errors, failure.Error())
			}
			result.Plans[group] = plan
		}
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}
