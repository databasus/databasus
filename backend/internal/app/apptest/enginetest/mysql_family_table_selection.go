package enginetest

import (
	"testing"

	"github.com/jmoiron/sqlx"
)

// The tables of a table selection scenario. The backup includes the orders, the items and the
// payments and excludes the payments again; the logs are not included at all.
const (
	SelectionOrdersTable   = "selection_orders"
	SelectionItemsTable    = "selection_items"
	SelectionPaymentsTable = "selection_payments"
	SelectionLogsTable     = "selection_logs"
	selectionTargetTable   = "selection_customers"
)

func (s MysqlFamilyServer) CreateTableSelectionObjects(t *testing.T) {
	t.Helper()

	for _, tableName := range []string{
		SelectionOrdersTable, SelectionItemsTable, SelectionPaymentsTable, SelectionLogsTable,
	} {
		s.Execute(t, "DROP TABLE IF EXISTS "+tableName)
		s.Execute(t, "CREATE TABLE "+tableName+" (id INT PRIMARY KEY)")
		s.Execute(t, "INSERT INTO "+tableName+" VALUES (1)")
		s.CleanUp(t, "DROP TABLE IF EXISTS "+tableName)
	}

	s.Execute(t, "CREATE TRIGGER selection_items_trigger BEFORE INSERT ON "+SelectionItemsTable+
		" FOR EACH ROW SET NEW.id = NEW.id")
	s.Execute(t, "CREATE TRIGGER selection_logs_trigger BEFORE INSERT ON "+SelectionLogsTable+
		" FOR EACH ROW SET NEW.id = NEW.id")
	s.Execute(t, "DROP PROCEDURE IF EXISTS selection_count_orders")
	s.Execute(t, "CREATE PROCEDURE selection_count_orders() SELECT COUNT(*) FROM "+SelectionOrdersTable)
	s.CleanUp(t, "DROP PROCEDURE IF EXISTS selection_count_orders")
	s.Execute(t, "DROP EVENT IF EXISTS selection_clean_logs")
	s.Execute(t, "CREATE EVENT selection_clean_logs ON SCHEDULE EVERY 1 DAY DISABLE DO DELETE FROM "+
		SelectionLogsTable)
	s.CleanUp(t, "DROP EVENT IF EXISTS selection_clean_logs")
}

// CreateTableSelectionTarget creates a restore database that already holds an included table with
// another row, which the restore replaces, and a table the backup does not contain, which it keeps.
func (s MysqlFamilyServer) CreateTableSelectionTarget(t *testing.T, prefix string) (string, *sqlx.DB) {
	t.Helper()

	restoredDatabaseName, restoredDB := s.CreateRestoreDatabase(t, prefix)
	s.Execute(t, "CREATE TABLE "+restoredDatabaseName+"."+selectionTargetTable+" (id INT PRIMARY KEY)")
	s.Execute(t, "INSERT INTO "+restoredDatabaseName+"."+selectionTargetTable+" VALUES (1)")
	s.Execute(t, "CREATE TABLE "+restoredDatabaseName+"."+SelectionOrdersTable+" (id INT PRIMARY KEY)")
	s.Execute(t, "INSERT INTO "+restoredDatabaseName+"."+SelectionOrdersTable+" VALUES (2)")

	return restoredDatabaseName, restoredDB
}

// VerifyTableSelectionRestored checks that the restore holds the included tables that are not
// excluded with their rows and their trigger, the whole-database procedure and event, and the
// target's own table, and nothing else of the source.
func VerifyTableSelectionRestored(t *testing.T, restoredDB *sqlx.DB, restoredDatabaseName string) {
	t.Helper()

	for _, keptTable := range []string{SelectionOrdersTable, SelectionItemsTable, selectionTargetTable} {
		if countRowsWithID(t, restoredDB, keptTable, 1) != 1 || countRows(t, restoredDB, keptTable) != 1 {
			t.Errorf("%s does not hold exactly its row with id 1 after the restore", keptTable)
		}
	}

	for _, leftOutTable := range []string{SelectionPaymentsTable, SelectionLogsTable, "test_data", "extra_table"} {
		if CountMysqlFamilyTables(t, restoredDB, restoredDatabaseName, leftOutTable) != 0 {
			t.Errorf("%s is restored although the backup leaves it out", leftOutTable)
		}
	}

	for _, restoredObject := range []struct {
		query         string
		name          string
		expectedCount int
	}{
		{
			"SELECT COUNT(*) FROM information_schema.TRIGGERS WHERE TRIGGER_SCHEMA = ? AND TRIGGER_NAME = ?",
			"selection_items_trigger", 1,
		},
		{
			"SELECT COUNT(*) FROM information_schema.TRIGGERS WHERE TRIGGER_SCHEMA = ? AND TRIGGER_NAME = ?",
			"selection_logs_trigger", 0,
		},
		{
			"SELECT COUNT(*) FROM information_schema.ROUTINES WHERE ROUTINE_SCHEMA = ? AND ROUTINE_NAME = ?",
			"selection_count_orders", 1,
		},
		{
			"SELECT COUNT(*) FROM information_schema.EVENTS WHERE EVENT_SCHEMA = ? AND EVENT_NAME = ?",
			"selection_clean_logs", 1,
		},
	} {
		var objectCount int
		if err := restoredDB.GetContext(t.Context(), &objectCount, restoredObject.query,
			restoredDatabaseName, restoredObject.name); err != nil {
			t.Fatalf("count %s: %v", restoredObject.name, err)
		}

		if objectCount != restoredObject.expectedCount {
			t.Errorf(
				"%s is restored %d times instead of %d",
				restoredObject.name,
				objectCount,
				restoredObject.expectedCount,
			)
		}
	}
}

func countRows(t *testing.T, db *sqlx.DB, tableName string) int {
	t.Helper()

	var rowCount int
	if err := db.GetContext(t.Context(), &rowCount, "SELECT COUNT(*) FROM "+tableName); err != nil {
		t.Fatalf("count the rows of %s: %v", tableName, err)
	}

	return rowCount
}

func countRowsWithID(t *testing.T, db *sqlx.DB, tableName string, id int) int {
	t.Helper()

	var rowCount int
	if err := db.GetContext(t.Context(), &rowCount, "SELECT COUNT(*) FROM "+tableName+" WHERE id = ?", id); err != nil {
		t.Fatalf("count the rows of %s with id %d: %v", tableName, id, err)
	}

	return rowCount
}
