package mysqlfamily

import (
	"slices"
	"strings"

	"databasus-backend/internal/lib/namelist"
)

// TableSelection is the set of tables a dump covers: the included tables, or every table of the
// database while none is included, minus the excluded tables. Names match exactly, as the dump
// tools match them.
type TableSelection struct {
	IncludeTables []string
	ExcludeTables []string
}

// The result is empty while no table is included, and the tool then dumps the whole database.
func (s TableSelection) GetDumpedTableNames() []string {
	excludedTableNames := namelist.NormalizeUniqueNames(s.ExcludeTables)
	var dumpedTableNames []string

	for _, includedTable := range namelist.NormalizeUniqueNames(s.IncludeTables) {
		if !slices.Contains(excludedTableNames, includedTable) {
			dumpedTableNames = append(dumpedTableNames, includedTable)
		}
	}

	return dumpedTableNames
}

// The tools dump a listed table even when it is also ignored, so the excluded tables are only
// passed while none is included; otherwise GetDumpedTableNames has already taken them out.
func (s TableSelection) GetIgnoredTableNames() []string {
	if s.isIncludingTables() {
		return nil
	}

	return namelist.NormalizeUniqueNames(s.ExcludeTables)
}

func (s TableSelection) IsTableDumped(tableName string) bool {
	if s.isIncludingTables() {
		return slices.Contains(s.GetDumpedTableNames(), tableName)
	}

	return !slices.Contains(namelist.NormalizeUniqueNames(s.ExcludeTables), tableName)
}

// IsEveryIncludedTableExcluded tells a selection that would leave no table: the dump tool, given
// no table names, would dump the whole database instead.
func (s TableSelection) IsEveryIncludedTableExcluded() bool {
	return s.isIncludingTables() && len(s.GetDumpedTableNames()) == 0
}

// The names travel as arguments, never inside the SQL.
func (s TableSelection) GetTableNameCondition(tableNameColumn string) (string, []any) {
	if s.isIncludingTables() {
		dumpedTableNames := s.GetDumpedTableNames()
		if len(dumpedTableNames) == 0 {
			return "FALSE", nil
		}

		return tableNameColumn + " IN (" + getPlaceholders(len(dumpedTableNames)) + ")", toQueryArgs(dumpedTableNames)
	}

	ignoredTableNames := s.GetIgnoredTableNames()
	if len(ignoredTableNames) == 0 {
		return "TRUE", nil
	}

	return tableNameColumn + " NOT IN (" + getPlaceholders(len(ignoredTableNames)) + ")", toQueryArgs(ignoredTableNames)
}

func (s TableSelection) isIncludingTables() bool {
	return len(namelist.NormalizeUniqueNames(s.IncludeTables)) > 0
}

func getPlaceholders(count int) string {
	return strings.TrimSuffix(strings.Repeat("?, ", count), ", ")
}

func toQueryArgs(tableNames []string) []any {
	queryArgs := make([]any, 0, len(tableNames))
	for _, tableName := range tableNames {
		queryArgs = append(queryArgs, tableName)
	}

	return queryArgs
}
