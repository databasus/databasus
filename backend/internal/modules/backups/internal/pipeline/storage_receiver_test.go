package pipeline_test

import (
	"testing"

	"github.com/google/uuid"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/modules/backups/internal/pipeline"
	"databasus-backend/internal/modules/storages"
)

func TestStreamBeyondDiskCapacity(t *testing.T) {
	t.Parallel()
	pipeline.CheckDiskBudget(t, func() pipeline.DiskTarget {
		application := apptest.New(t)
		owner := application.CreateAdmin(t)
		workspace := apptest.CreateWorkspace(t, owner, "Streaming")
		return pipeline.DiskTarget{
			ID:   application.CreateLocalStorage(t, owner, workspace.Id),
			Path: application.GetLocalStorageFilePath(uuid.NewString()),
			DSN:  application.GetTestDatabaseDSN(),
		}
	}, func(dsn string) storages.Module {
		return apptest.OpenLocalStorageModule(t, dsn, "/destination")
	})
}
