package apptest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
)

func (a *App) DamageLocalBackup(tb testing.TB, backupID uuid.UUID, damagedBytes []byte) {
	tb.Helper()

	if err := os.WriteFile(
		filepath.Join(a.dataFolder, a.getPrimaryCopyFileName(tb, backupID)),
		damagedBytes,
		0o600,
	); err != nil {
		tb.Fatalf("damage the stored backup: %v", err)
	}
}

func (a *App) RemoveLocalBackupFile(tb testing.TB, backupID uuid.UUID) {
	tb.Helper()

	if err := os.Remove(filepath.Join(a.dataFolder, a.getPrimaryCopyFileName(tb, backupID))); err != nil {
		tb.Fatalf("remove the stored backup: %v", err)
	}
}

func (a *App) getPrimaryCopyFileName(tb testing.TB, backupID uuid.UUID) string {
	tb.Helper()

	backups, err := a.app.GetLogicalBackups(tb.Context(), []uuid.UUID{backupID})
	if err != nil {
		tb.Fatalf("read the backup file name: %v", err)
	}

	if len(backups) != 1 || len(backups[0].Copies) == 0 || backups[0].Copies[0].FileName == "" {
		tb.Fatal("the backup has no stored file")
	}

	return backups[0].Copies[0].FileName
}
