package apptest

import (
	"testing"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/database"
)

func (a *App) insertPhysicalCatalogRow(tb testing.TB, table string, row any) {
	tb.Helper()
	db, err := database.Open(tb.Context(), a.databaseDsn)
	if err != nil {
		tb.Fatalf("open the physical catalog database: %v", err)
	}
	defer closeConnections(db)
	if err := db.WithContext(tb.Context()).Table(table).Create(row).Error; err != nil {
		tb.Fatalf("insert a row in %s: %v", table, err)
	}
}

// markCurrentHistoryGeneration puts a seeded backup into the history generation its config has now,
// as if the backup started after the config's last history reset.
func (a *App) markCurrentHistoryGeneration(tb testing.TB, backupID, databaseID uuid.UUID) {
	tb.Helper()
	a.ExecuteSQL(tb, `UPDATE backups_physical SET history_generation=COALESCE(
		(SELECT history_generation FROM backups_configs WHERE database_id=?), history_generation) WHERE id=?`,
		databaseID, backupID)
}
