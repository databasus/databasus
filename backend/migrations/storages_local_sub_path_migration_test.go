package migrations_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStoragesLocalSubPathMigration(t *testing.T) {
	t.Parallel()

	t.Run("gives an empty sub-path to a local storage saved before the migration", func(t *testing.T) {
		t.Parallel()
		const migrationName = "20261204154838_add_local_storage_sub_path.sql"
		db := openDatabaseMigratedBefore(t, migrationName)
		workspaceID := insertWorkspace(t, db)
		storageID := uuid.New()
		execute(t, db, "INSERT INTO storages (id, type, name, workspace_id) VALUES (?, 'LOCAL', 'local', ?)",
			storageID, workspaceID)
		execute(t, db, "INSERT INTO storages_local (storage_id) VALUES (?)", storageID)

		applyAllMigrations(t, db, migrationName)

		var subPaths []string
		require.NoError(t, db.WithContext(t.Context()).
			Raw("SELECT sub_path FROM storages_local WHERE storage_id = ?", storageID).Scan(&subPaths).Error)
		assert.Equal(t, []string{""}, subPaths)
	})
}
