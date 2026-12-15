package testplatform

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type partition struct {
	name      string
	directory string
	shards    int
}

func partitions() []partition {
	return []partition{
		{"patroni", "internal/modules/backups/e2e/postgresqlphysical/patroni", 6},
		{"cnpg", "internal/modules/backups/e2e/postgresqlphysical/cnpg", 5},
		{"physical", "internal/modules/backups/e2e/postgresqlphysical", 3},
		{"logical", "internal/modules/backups/e2e", 1},
		{"physical-api", "internal/modules/backups/physicalapitests", 4},
		{"agent-e2e", "internal/agent/e2e", 1},
		{"storage-providers", "internal/modules/storages/internal/providers", 1},
		{"upgrade", "e2e/upgrade", 1},
		{"other", ".", 3},
	}
}

func getPartition(directory string) partition {
	for _, group := range partitions() {
		if directory == group.directory ||
			(group.name != "storage-providers" && strings.HasPrefix(directory, group.directory+"/")) ||
			group.name == "other" {
			return group
		}
	}
	panic("missing default backend group")
}

func GetBaseGroup(name string) string {
	if prefix, _, ok := strings.Cut(name, "-of-"); ok {
		if index := strings.LastIndex(prefix, "-"); index > 0 {
			return prefix[:index]
		}
	}
	return name
}

func IsInGroup(pkg, group string) bool {
	return getPartition(strings.TrimPrefix(pkg, "./")).name == GetBaseGroup(group)
}

type Groups map[string][]Entry

func GetGroups(inventory []Entry, weights io.Reader) (Groups, error) {
	seconds := make(map[string]int)
	scanner := bufio.NewScanner(weights)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		if len(fields) != 2 {
			return nil, fmt.Errorf("invalid shard weight %q", scanner.Text())
		}
		weight, err := strconv.Atoi(fields[0])
		if err != nil || weight < 0 {
			return nil, fmt.Errorf("invalid shard weight %q", fields[0])
		}
		seconds[fields[1]] = weight
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read shard weights: %w", err)
	}
	groups := make(Groups)
	for _, group := range partitions() {
		groups[group.name] = []Entry{}
	}
	for _, entry := range inventory {
		group := getPartition(strings.TrimPrefix(entry.Package, "./"))
		groups[group.name] = append(groups[group.name], entry)
	}
	for _, group := range partitions() {
		if group.shards == 1 {
			continue
		}
		shards := balance(groups[group.name], seconds, group.shards)
		for index, entries := range shards {
			groups[fmt.Sprintf("%s-%d-of-%d", group.name, index+1, group.shards)] = entries
		}
	}
	return groups, nil
}

func balance(entries []Entry, seconds map[string]int, count int) [][]Entry {
	byName := make(map[string][]Entry)
	for _, entry := range entries {
		if entry.Exclusion == "" {
			byName[entry.Name] = append(byName[entry.Name], entry)
		}
	}
	weight := func(name string) int {
		if duration, ok := seconds[name]; ok {
			return duration
		}
		return 1
	}
	names := slices.SortedFunc(maps.Keys(byName), func(left, right string) int {
		return cmp.Or(cmp.Compare(weight(right), weight(left)), cmp.Compare(left, right))
	})
	shards := make([][]Entry, count)
	loads := make([]int, count)
	for _, name := range names {
		lightest := slices.Index(loads, slices.Min(loads))
		shards[lightest] = append(shards[lightest], byName[name]...)
		loads[lightest] += weight(name)
	}
	return shards
}
