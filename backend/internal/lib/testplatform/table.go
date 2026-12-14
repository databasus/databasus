package testplatform

import (
	"fmt"
	"slices"
	"strings"
)

func (rules *Rules) GetTable() string {
	var table strings.Builder
	table.WriteString("| Platform test group | Linux x64 | Linux arm64 | Windows x64 |\n|---|---|---|---|\n")
	for _, entry := range rules.groups {
		fmt.Fprintf(&table, "| %s |", entry.Name)
		for _, platform := range platforms() {
			if slices.Contains(entry.Platforms, platform) {
				table.WriteString(" Yes |")
			} else {
				table.WriteString(" No |")
			}
		}
		table.WriteByte('\n')
	}
	return table.String()
}
