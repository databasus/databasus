package backups_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testplatform"
)

//nolint:tparallel // The subtests share one physical PostgreSQL server.
func TestDeleteDatabaseWithPhysicalBackups(t *testing.T) {
	testplatform.Require(t, "internal/modules/backups")
	t.Parallel()

	physicalServer := containers.StartPhysicalPostgres(t, "postgres:17")

	t.Run(
		"removes every physical record and requests the deletion of each copy's files when the database has a chain and WAL in two storages",
		func(t *testing.T) {
			tm := newTeam(t)
			physicalDatabase := tm.createPhysicalDatabase(
				t,
				physicalServer,
				apiclient.PhysicalBackupTypeFULLINCREMENTALWALSTREAM,
			)

			storageID := tm.createLocalStorage(t)
			secondStorageID := tm.createLocalStorage(t)
			var secondFileNames []string
			insertSecondCopy := func(insert func(testing.TB, apptest.PhysicalArtifactCopySeed), artifactID uuid.UUID) string {
				fileName := "second-" + uuid.NewString()
				insert(t, apptest.PhysicalArtifactCopySeed{
					ArtifactID: artifactID,
					DatabaseID: physicalDatabase.Id,
					StorageID:  secondStorageID,
					FileName:   fileName,
				})
				secondFileNames = append(secondFileNames, fileName)
				return fileName
			}
			insertSecondBackupCopy := func(backupID uuid.UUID) {
				fileName := insertSecondCopy(tm.app.InsertPhysicalBackupCopy, backupID)
				secondFileNames = append(secondFileNames, fileName+".manifest")
			}
			fullID := insertCompletedPhysicalFullBackup(t, tm, physicalDatabase.Id, storageID)
			fullFileName := "full-" + fullID.String()
			fileNames := []string{fullFileName, "full-manifest"}

			tm.app.ExecuteSQL(
				t,
				"UPDATE backups_physical_copies SET manifest_file_name = ? WHERE backup_id = ?",
				"full-manifest",
				fullID,
			)
			insertSecondBackupCopy(fullID)

			parentIncrementalID := &fullID
			for range 2 {
				incrementalID := uuid.New()
				fileName := "incremental-" + incrementalID.String()
				manifestName := fileName + "-manifest"
				tm.app.InsertPhysicalIncrementalBackup(t, apptest.PhysicalIncrementalBackupSeed{
					ID: incrementalID, DatabaseID: physicalDatabase.Id, StorageID: storageID,
					RootFullBackupID: fullID, ParentIncrementalBackupID: parentIncrementalID,
					Status: "COMPLETED", FileName: &fileName, ManifestFileName: &manifestName,
					StartLSN: new("0/2000138"), StopLSN: new("0/3000028"),
				})
				fileNames = append(fileNames, fileName, manifestName)
				insertSecondBackupCopy(incrementalID)
				parentIncrementalID = &incrementalID
			}

			tm.app.InsertPhysicalIncrementalBackup(t, apptest.PhysicalIncrementalBackupSeed{
				DatabaseID: physicalDatabase.Id, StorageID: storageID,
				RootFullBackupID: fullID, ParentIncrementalBackupID: parentIncrementalID, Status: "IN_PROGRESS",
			})

			for _, segment := range []struct {
				fileName string
				startLSN string
				endLSN   string
			}{
				{"wal-first", "0/1000000", "0/2000000"}, {"wal-second", "0/2000000", "0/3000000"},
			} {
				walSegment := tm.app.InsertPhysicalWalSegment(t, apptest.PhysicalWalSegmentSeed{
					DatabaseID: physicalDatabase.Id, StorageID: storageID, FileName: &segment.fileName,
					WalFilename: segment.fileName, StartLSN: segment.startLSN, EndLSN: segment.endLSN,
				})
				fileNames = append(fileNames, segment.fileName)
				insertSecondCopy(tm.app.InsertPhysicalWalSegmentCopy, walSegment.ID)
			}

			historyFile := tm.app.InsertPhysicalWalHistoryFile(t, apptest.PhysicalWalHistoryFileSeed{
				DatabaseID: physicalDatabase.Id, StorageID: storageID, TimelineID: 2,
				FileName: "timeline-history", HistoryFilename: "00000002.history",
			})
			fileNames = append(fileNames, "timeline-history")
			insertSecondCopy(tm.app.InsertPhysicalWalHistoryFileCopy, historyFile.ID)

			tm.app.ExecuteSQL(
				t,
				`INSERT INTO backups_physical_wal_streamers (database_id, status) VALUES (?, 'RUNNING')`,
				physicalDatabase.Id,
			)

			tm.app.ExecuteSQL(t, `INSERT INTO backups_physical_wal_stream_samples
   (database_id, sampled_at, session_started_at, source_state, archived_segments, archived_wal_bytes,
   archived_stored_bytes, wal_segment_size_bytes, highest_concurrent_uploads, local_queue_bytes,
   local_queue_pause_bytes, receiver_restarts, receiver_pauses, is_receiver_running, is_forced_rotation_denied)
   VALUES (?, NOW(), NOW(), 'REACHABLE', 2, 33554432, 100, 16777216, 1, 0, 0, 0, 0, TRUE, FALSE)`, physicalDatabase.Id)

			response, err := tm.owner.Client.DeleteDatabaseWithResponse(t.Context(), physicalDatabase.Id)

			require.NoError(t, err)
			require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))

			for _, table := range []string{"backups_physical", "backups_physical_wal_segments", "backups_physical_wal_history_files", "backups_physical_wal_streamers", "backups_physical_wal_stream_samples"} {
				assert.Zero(
					t,
					countRows(t, tm, "SELECT COUNT(*) FROM "+table+" WHERE database_id = ?", physicalDatabase.Id),
					table,
				)
			}
			for _, copyTable := range []string{"backups_physical_copies", "backups_physical_wal_segment_copies", "backups_physical_wal_history_file_copies"} {
				assert.Zero(t, countRows(t, tm, "SELECT COUNT(*) FROM "+copyTable+" WHERE storage_id IN (?, ?)",
					storageID, secondStorageID), copyTable)
			}
			for pendingStorageID, storedFileNames := range map[uuid.UUID][]string{
				storageID: fileNames, secondStorageID: secondFileNames,
			} {
				var pendingFileNames []string
				tm.app.QuerySQL(t, &pendingFileNames,
					"SELECT file_name FROM storages_pending_file_deletions WHERE storage_id = ?", pendingStorageID)
				assert.ElementsMatch(t, storedFileNames, pendingFileNames)
			}
		},
	)

	t.Run("rolls back both kinds of cleanup when either pending change fails", func(t *testing.T) {
		tm := newTeam(t)
		source := tm.createPhysicalDatabase(t, physicalServer, apiclient.PhysicalBackupTypeFULLINCREMENTALWALSTREAM)
		primary := tm.createLocalStorage(t)
		target := tm.createLocalStorage(t)
		full := insertCompletedPhysicalFullBackup(t, tm, source.Id, primary)
		tm.app.InsertPhysicalBackupCopy(
			t,
			apptest.PhysicalArtifactCopySeed{
				ArtifactID: full,
				DatabaseID: source.Id,
				StorageID:  target,
				FileName:   "unfinished",
			},
		)
		tm.app.ExecuteSQL(
			t,
			"UPDATE backups_physical_copies SET status='COPYING',stored_at=NULL WHERE storage_id=?",
			target,
		)
		tm.app.WriteUnpublishedFile(t, target, "unfinished")
		snapshot := func() string {
			var rows string
			tm.app.QuerySQL(t, &rows, `SELECT jsonb_build_array(
 (SELECT jsonb_agg(b ORDER BY id) FROM backups_physical b),
 (SELECT jsonb_agg(c ORDER BY id) FROM backups_physical_copies c),
 (SELECT jsonb_agg(q ORDER BY id) FROM storages_pending_file_deletions q))::text`)
			return rows
		}
		before := snapshot()
		tm.app.ExecuteSQL(
			t,
			`CREATE FUNCTION refuse_cleanup() RETURNS trigger AS $$ BEGIN RAISE EXCEPTION 'cleanup refused'; END $$ LANGUAGE plpgsql`,
		)
		for _, operation := range []string{"INSERT", "UPDATE"} {
			tm.app.ExecuteSQL(
				t,
				"CREATE TRIGGER refuse_cleanup BEFORE "+operation+" ON storages_pending_file_deletions FOR EACH ROW EXECUTE FUNCTION refuse_cleanup()",
			)
			response, err := tm.owner.Client.DeleteDatabaseWithResponse(t.Context(), source.Id)
			require.NoError(t, err)
			require.Equal(t, http.StatusInternalServerError, response.StatusCode(), string(response.Body))
			assert.Equal(t, before, snapshot())
			tm.app.ExecuteSQL(t, "DROP TRIGGER refuse_cleanup ON storages_pending_file_deletions")
		}
		response, err := tm.owner.Client.DeleteDatabaseWithResponse(t.Context(), source.Id)
		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Equal(
			t,
			1,
			countRows(
				t,
				tm,
				"SELECT count(*) FROM storages_pending_file_deletions WHERE storage_id=? AND generation>0",
				target,
			),
		)
		assert.Equal(
			t,
			1,
			countRows(t, tm, "SELECT count(*) FROM storages_pending_file_deletions WHERE storage_id=?", target),
		)
		assert.Positive(
			t,
			countRows(t, tm, "SELECT count(*) FROM storages_pending_file_deletions WHERE storage_id=?", primary),
		)
	})
	t.Run("deletes the database when its stored password does not decrypt", func(t *testing.T) {
		tm := newTeam(t)
		physicalDatabase := tm.createPhysicalDatabase(
			t,
			physicalServer,
			apiclient.PhysicalBackupTypeFULLINCREMENTALWALSTREAM,
		)

		passwordEncryptedUnderAnotherKey := "enc:AAAAAAAAAAAAAAAA:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
		tm.app.ExecuteSQL(
			t,
			"UPDATE databases_postgresql_physical SET password = ? WHERE database_id = ?",
			passwordEncryptedUnderAnotherKey,
			physicalDatabase.Id,
		)

		response, err := tm.owner.Client.DeleteDatabaseWithResponse(t.Context(), physicalDatabase.Id)

		require.NoError(t, err)
		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		assert.Zero(t, countRows(t, tm, "SELECT COUNT(*) FROM databases WHERE id = ?", physicalDatabase.Id))
	})
}
