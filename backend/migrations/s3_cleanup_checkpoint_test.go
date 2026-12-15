package migrations_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestS3CleanupCheckpoint(t *testing.T) {
	t.Parallel()
	t.Run("preserves pending work on upgrade and drops progress after completion", func(t *testing.T) {
		t.Parallel()
		const migrationName = "20261213142547_s3_cleanup_checkpoint.sql"
		db := openDatabaseMigratedBefore(t, migrationName)
		storageID := insertStorage(t, db, insertWorkspace(t, db))
		deletionID := uuid.New()
		execute(
			t,
			db,
			"INSERT INTO storages_pending_file_deletions (id,storage_id,file_name) VALUES (?,?,'backup')",
			deletionID,
			storageID,
		)

		applyAllMigrations(t, db, migrationName)
		require.Equal(t, []uuid.UUID{deletionID}, listIDs(t, db, "SELECT id FROM storages_pending_file_deletions"))
		execute(
			t,
			db,
			"INSERT INTO storages_file_cleanup_checkpoints VALUES (?,array_fill(0::smallint,ARRAY[32]),false,false,false,false,'{}','{}','{}')",
			deletionID,
		)
		for _, invalid := range []string{
			"is_deleting=true",
			"scan_cursor=ROW(NULL,'token')",
			"verified_data=1",
			"data=ARRAY[ROW(NULL,'v','')::storages_cleanup_entry]",
			"data=ARRAY[ROW('backup','','')::storages_cleanup_entry]",
			"is_unversioned=true, data=ARRAY[ROW('backup','v','')::storages_cleanup_entry]",
			"markers=ARRAY[ROW('backup','','')::storages_cleanup_entry]",
			"is_multipart=true, uploads=ARRAY[ROW('backup','',NULL)::storages_cleanup_entry]",
		} {
			err := db.WithContext(t.Context()).Exec("UPDATE storages_file_cleanup_checkpoints SET " + invalid).Error
			require.ErrorContains(t, err, "ck_storages_cleanup_progress", invalid)
		}
		execute(
			t,
			db,
			"UPDATE storages_file_cleanup_checkpoints SET has_deleted_keys=true, is_unversioned=false, requires_versions=true",
		)
		execute(t, db, "DELETE FROM storages_pending_file_deletions WHERE id=?", deletionID)
		require.Empty(t, listIDs(t, db, "SELECT deletion_id FROM storages_file_cleanup_checkpoints"))
	})
}
