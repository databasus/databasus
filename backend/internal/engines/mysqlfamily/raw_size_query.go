package mysqlfamily

func BuildRawSizeMbQuery(schemaName string, tableSelection TableSelection) (string, []any) {
	tableNameCondition, tableNameArgs := tableSelection.GetTableNameCondition("table_name")

	query := `
		SELECT COALESCE(SUM(data_length + index_length), 0) / (1024 * 1024)
		FROM information_schema.tables
		WHERE table_schema = ? AND ` + tableNameCondition

	return query, append([]any{schemaName}, tableNameArgs...)
}
