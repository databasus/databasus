package apptest

import (
	"log/slog"
	"testing"

	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/modules/storages"
)

func (a *App) GetTestDatabaseDSN() string { return a.databaseDsn }

func OpenLocalStorageModule(t *testing.T, dsn, folder string) storages.Module {
	t.Helper()
	module, _ := openLocalStorage(t, dsn, folder)
	return module
}

func (a *App) OpenLocalStorage(t *testing.T) (storages.Module, *database.Transactor) {
	t.Helper()
	return openLocalStorage(t, a.databaseDsn, a.dataFolder)
}

func openLocalStorage(t *testing.T, dsn, folder string) (storages.Module, *database.Transactor) {
	t.Helper()
	db, err := database.Open(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeConnections(db) })
	transactor := database.NewTransactor(db)
	return storages.New(storages.Deps{
		S3MaxPartsPerObject: 0,
		DB:                  db,
		Transactor:          transactor,
		Logger:              slog.Default(),
		AuditLog:            nil,
		FieldEncryptor:      nil,
		Users:               nil,
		Workspaces:          nil,
		Clock:               clock.NewSystem(),
		LocalFolders:        storages.LocalFolders{DataFolder: folder, TempFolder: "/tmp", ReservedFolders: nil},
		FileTimings:         storages.ProductionFileTimings(),
	}), transactor
}
