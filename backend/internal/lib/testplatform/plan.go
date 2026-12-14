package testplatform

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type Selector struct {
	Index   int
	Path    string
	Pattern string
}

type Request struct {
	Groups    Groups
	Group     string
	Selectors []Selector
	Slow      []string
}

type Batch struct {
	Skip        string   `json:"skip"`
	Name        string   `json:"name"`
	Packages    []string `json:"packages"`
	Pattern     string   `json:"pattern"`
	Slow        bool     `json:"is_slow"`
	Selector    int      `json:"selector"`
	Description string   `json:"description"`
}

type Plan struct {
	Runs       []Batch  `json:"backend"`
	Exclusions []string `json:"exclusions"`
	Errors     []string `json:"errors"`
}

func GetPlan(request Request) (Plan, error) {
	plan := Plan{Runs: []Batch{}, Exclusions: []string{}, Errors: []string{}}
	slow := slowQueue{}
	if request.Group != "" {
		entries, batch, err := plan.selectGroup(request)
		if err != nil || len(entries) == 0 {
			return plan, err
		}
		base := GetBaseGroup(request.Group)
		names := map[string]bool{}
		for _, entry := range entries {
			names[entry.Name] = true
		}
		excluded := map[string][]string{}
		for _, entry := range request.Groups[base] {
			if entry.Exclusion != "" && names[entry.Name] {
				excluded[entry.Package] = append(excluded[entry.Package], entry.Name)
			}
		}
		plan.enqueueSubsets(batch, entries, excluded, request.Slow, slow)
	} else {
		var tests []Entry
		for _, group := range slices.Sorted(maps.Keys(request.Groups)) {
			if group != "upgrade" && !strings.Contains(group, "-of-") {
				tests = append(tests, request.Groups[group]...)
			}
		}
		for _, selector := range request.Selectors {
			batch := Batch{Name: "backend", Pattern: selector.Pattern, Selector: selector.Index}
			selected := tests
			if selector.Index != 0 {
				batch.Name = fmt.Sprintf("backend-selector-%d", selector.Index)
				batch.Description = "selector backend " + selector.Path
				if selector.Pattern != "" {
					batch.Description += " -run " + selector.Pattern
				}
				matching, err := selector.selectTests(tests)
				if err != nil {
					plan.Errors = append(plan.Errors, err.Error())
					continue
				}
				selected = matching
			}
			eligible := plan.applicable(selected)
			excluded := map[string][]string{}
			for _, entry := range selected {
				if entry.Exclusion != "" {
					excluded[entry.Package] = append(excluded[entry.Package], entry.Name)
				}
			}
			plan.enqueueSubsets(batch, eligible, excluded, request.Slow, slow)
		}
	}
	if len(slow) > 0 {
		plan.Runs = append(slow.ordered(request.Slow), plan.Runs...)
	}
	return plan, nil
}

func (plan *Plan) enqueueSubsets(
	batch Batch,
	eligible []Entry,
	excluded map[string][]string,
	order []string,
	slow slowQueue,
) {
	bySkip := map[string][]Entry{}
	for _, entry := range eligible {
		skip := ""
		if names := excluded[entry.Package]; len(names) > 0 {
			skip = "^(" + strings.Join(names, "|") + ")$"
		}
		bySkip[skip] = append(bySkip[skip], entry)
	}
	for index, skip := range slices.Sorted(maps.Keys(bySkip)) {
		part := batch
		part.Skip = skip
		if index > 0 {
			part.Name += fmt.Sprintf("-subset-%d", index)
		}
		plan.enqueue(part, bySkip[skip], order, slow)
	}
}

func (plan *Plan) selectGroup(request Request) ([]Entry, Batch, error) {
	name := request.Group
	batch := Batch{Name: name}
	entries, ok := request.Groups[name]
	if !ok {
		return nil, batch, fmt.Errorf("unknown test group %s", name)
	}
	base := GetBaseGroup(name)
	eligible := plan.applicable(request.Groups[base])
	if len(eligible) == 0 && len(plan.Exclusions) > 0 {
		return nil, batch, nil
	}
	if base == name {
		entries = eligible
	}
	if len(entries) == 0 {
		return nil, batch, fmt.Errorf("test group %s has no tests", name)
	}
	names := map[string]bool{}
	for _, test := range entries {
		directory := strings.TrimPrefix(strings.TrimPrefix(test.Package, "./"), "databasus-backend/")
		if name == "storage-providers" && directory != "internal/modules/storages/internal/providers" {
			return nil, batch, fmt.Errorf("storage-providers must select its isolated package")
		}
		names[test.Name] = true
	}
	batch.Pattern = "^(" + strings.Join(slices.Sorted(maps.Keys(names)), "|") + ")$"
	return entries, batch, nil
}

type slowQueue map[string][]Batch

func (plan *Plan) enqueue(batch Batch, selected []Entry, order []string, slow slowQueue) {
	packages := map[string]bool{}
	for _, test := range selected {
		packages[test.Package] = true
	}
	var ordered []string
	for _, pkg := range order {
		if packages[pkg] {
			ordered = append(ordered, pkg)
			delete(packages, pkg)
		}
	}
	split := batch.Name == "backend" || len(ordered) > 0 && len(packages) > 0
	if len(ordered) > 0 {
		heavy := batch
		heavy.Slow = true
		if split {
			heavy.Name += "-slow"
		}
		for _, pkg := range ordered {
			slow[pkg] = append(slow[pkg], heavy)
		}
	}
	if len(packages) > 0 {
		if split {
			batch.Name += "-other"
		}
		batch.Packages = slices.Sorted(maps.Keys(packages))
		plan.Runs = append(plan.Runs, batch)
	}
}

func (slow slowQueue) ordered(order []string) []Batch {
	var batches []Batch
	seen := map[int]int{}
	for _, pkg := range order {
		for _, batch := range slow[pkg] {
			n := len(batches)
			if n > 0 && batches[n-1].Selector == batch.Selector && batches[n-1].Skip == batch.Skip {
				batches[n-1].Packages = append(batches[n-1].Packages, pkg)
				continue
			}
			seen[batch.Selector]++
			if seen[batch.Selector] > 1 {
				batch.Name += fmt.Sprintf("-part-%d", seen[batch.Selector])
			}
			batch.Packages = []string{pkg}
			batches = append(batches, batch)
		}
	}
	return batches
}

func (plan *Plan) applicable(tests []Entry) []Entry {
	var selected []Entry
	for _, test := range tests {
		if test.Exclusion != "" {
			plan.Exclusions = append(plan.Exclusions, test.Package+" "+test.Name+": "+test.Exclusion)
		} else {
			selected = append(selected, test)
		}
	}
	return selected
}

func (selector Selector) Includes(pkg string) bool {
	if selector.Index == 0 {
		return true
	}
	base, recursive := strings.CutSuffix(selector.Path, "/...")
	return pkg == base || recursive && strings.HasPrefix(pkg, base+"/")
}

func (selector Selector) selectTests(tests []Entry) ([]Entry, error) {
	var selected []Entry
	filter := Filter{Pattern: selector.Pattern}
	for _, test := range tests {
		if selector.Includes(test.Package) {
			selected = append(selected, test)
			filter.Names = append(filter.Names, test.Name)
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("selector backend %s matched no package", selector.Path)
	}
	if selector.Pattern == "" {
		return selected, nil
	}
	matches, err := filter.matches()
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("%s %s matched no test", selector.Path, selector.Pattern)
	}
	var nested, eligible bool
	var result []Entry
	for _, test := range selected {
		if depth, ok := matches[test.Name]; ok {
			nested = nested || depth > 0
			eligible = eligible || test.Exclusion == ""
			result = append(result, test)
		}
	}
	if nested && !eligible {
		return nil, fmt.Errorf("cannot confirm nested filter %s", selector.Pattern)
	}
	return result, nil
}
