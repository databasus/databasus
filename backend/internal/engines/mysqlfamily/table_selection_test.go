package mysqlfamily

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTableSelection(t *testing.T) {
	t.Parallel()

	t.Run("dumps the whole database and ignores the excluded tables without included tables", func(t *testing.T) {
		t.Parallel()
		selection := TableSelection{IncludeTables: nil, ExcludeTables: []string{"logs", " logs\naudit"}}

		assert.Empty(t, selection.GetDumpedTableNames())
		assert.Equal(t, []string{"logs", "audit"}, selection.GetIgnoredTableNames())
		assert.True(t, selection.IsTableDumped("orders"))
		assert.False(t, selection.IsTableDumped("audit"))
		assert.False(t, selection.IsEveryIncludedTableExcluded())
	})

	t.Run("dumps the included tables minus the excluded ones and ignores nothing with included tables",
		func(t *testing.T) {
			t.Parallel()
			selection := TableSelection{
				IncludeTables: []string{"orders, items", "orders"},
				ExcludeTables: []string{"items"},
			}

			assert.Equal(t, []string{"orders"}, selection.GetDumpedTableNames())
			assert.Empty(t, selection.GetIgnoredTableNames())
			assert.True(t, selection.IsTableDumped("orders"))
			assert.False(t, selection.IsTableDumped("items"))
			assert.False(t, selection.IsTableDumped("logs"))
			assert.False(t, selection.IsEveryIncludedTableExcluded())
		})

	t.Run("matches names exactly with included tables", func(t *testing.T) {
		t.Parallel()
		selection := TableSelection{IncludeTables: []string{"Orders"}, ExcludeTables: nil}

		assert.False(t, selection.IsTableDumped("orders"))
	})

	t.Run("reports a selection without tables when every included table is excluded", func(t *testing.T) {
		t.Parallel()
		selection := TableSelection{IncludeTables: []string{"orders"}, ExcludeTables: []string{"orders"}}

		assert.True(t, selection.IsEveryIncludedTableExcluded())
	})

	t.Run("builds table name conditions that pass the names as arguments", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name              string
			selection         TableSelection
			expectedCondition string
			expectedArgs      []any
		}{
			{
				name:              "keeps every table without lists",
				selection:         TableSelection{IncludeTables: nil, ExcludeTables: nil},
				expectedCondition: "TRUE",
				expectedArgs:      nil,
			},
			{
				name:              "leaves out the excluded tables without included tables",
				selection:         TableSelection{IncludeTables: nil, ExcludeTables: []string{"logs", "audit"}},
				expectedCondition: "table_name NOT IN (?, ?)",
				expectedArgs:      []any{"logs", "audit"},
			},
			{
				name: "keeps only the dumped tables with included tables",
				selection: TableSelection{
					IncludeTables: []string{"orders", "items"},
					ExcludeTables: []string{"items"},
				},
				expectedCondition: "table_name IN (?)",
				expectedArgs:      []any{"orders"},
			},
			{
				name:              "keeps no table when every included table is excluded",
				selection:         TableSelection{IncludeTables: []string{"orders"}, ExcludeTables: []string{"orders"}},
				expectedCondition: "FALSE",
				expectedArgs:      nil,
			},
		}

		for _, testCase := range testCases {
			t.Run(testCase.name, func(t *testing.T) {
				t.Parallel()

				condition, queryArgs := testCase.selection.GetTableNameCondition("table_name")

				assert.Equal(t, testCase.expectedCondition, condition)
				assert.Equal(t, testCase.expectedArgs, queryArgs)
			})
		}
	})
}
