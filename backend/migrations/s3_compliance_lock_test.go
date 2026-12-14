package migrations_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"

	"databasus-backend/migrations"
)

func TestS3ComplianceLock(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"empty", "bound", "protected", "malformed", "empty bucket"} {
		t.Run("preserves data when the fixture is "+state, func(t *testing.T) {
			t.Parallel()
			const migrationName = "20261214110923_s3_compliance_lock.sql"
			db := openDatabaseMigratedBefore(t, migrationName)
			id := uuid.New()
			if state != "empty" {
				execute(
					t,
					db,
					"INSERT INTO storages(id,type,name,workspace_id) VALUES (?,'S3','Backups',?)",
					id,
					insertWorkspace(t, db),
				)
				execute(
					t,
					db,
					"INSERT INTO storages_s3(storage_id,s3_bucket,s3_region,s3_access_key,s3_secret_key) VALUES (?,'original','region','access','secret')",
					id,
				)
				execute(
					t,
					db,
					"INSERT INTO storages_pending_file_deletions(storage_id,file_name) VALUES (?,'backup')",
					id,
				)
			}
			if state == "malformed" {
				execute(t, db, "UPDATE storages_s3 SET s3_endpoint=? WHERE storage_id=?", "?region=x", id)
			}
			if state == "empty bucket" {
				execute(t, db, "UPDATE storages_s3 SET s3_bucket='' WHERE storage_id=?", id)
			}
			sqlDB, err := db.DB()
			require.NoError(t, err)
			provider, err := goose.NewProvider(
				goose.DialectPostgres,
				sqlDB,
				migrations.Files,
				goose.WithDisableGlobalRegistry(true),
			)
			require.NoError(t, err)
			_, err = provider.UpTo(t.Context(), 20261214110923)
			require.NoError(t, err)
			if state == "malformed" {
				require.Equal(
					t,
					[]uuid.UUID{id},
					listIDs(
						t,
						db,
						`SELECT storage_id FROM storages_file_destinations JOIN storages_pending_file_deletions USING(storage_id,file_name) WHERE endpoint IS NULL AND file_name='backup'`,
					),
				)
			}
			if state == "protected" {
				execute(t, db, "UPDATE storages_s3 SET object_lock_days=30")
				execute(t, db, "UPDATE storages_file_destinations SET protected_until='2099-01-01'")
			}
			_, err = provider.Down(t.Context())
			if state == "empty" {
				require.NoError(t, err)
				_, err = provider.UpTo(t.Context(), 20261214110923)
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, "Cannot discard")
			if state == "empty bucket" {
				require.Equal(
					t,
					[]uuid.UUID{id},
					listIDs(
						t,
						db,
						`SELECT storage_id FROM storages_file_destinations JOIN storages_pending_file_deletions USING(storage_id,file_name) WHERE bucket IS NULL AND file_name='backup'`,
					),
				)
				return
			}
			require.Equal(
				t,
				[]uuid.UUID{id},
				listIDs(t, db, "SELECT storage_id FROM storages_file_destinations WHERE bucket='original'"),
			)
			if state == "protected" {
				require.Equal(
					t,
					[]uuid.UUID{id},
					listIDs(
						t,
						db,
						"SELECT storage_id FROM storages_file_destinations JOIN storages_s3 USING(storage_id) WHERE object_lock_days=30 AND protected_until='2099-01-01'",
					),
				)
			}
		})
	}
}

func TestS3CompliancePublishedFiles(t *testing.T) {
	t.Parallel()
	db := openDatabaseMigratedBefore(t, physicalSourceClustersMigrationName)
	workspaceID := insertWorkspace(t, db)
	storageID := uuid.New()
	execute(
		t,
		db,
		"INSERT INTO storages(id,type,name,workspace_id) VALUES (?,'S3','Backups',?)",
		storageID,
		workspaceID,
	)
	execute(
		t,
		db,
		"INSERT INTO storages_s3(storage_id,s3_bucket,s3_region,s3_access_key,s3_secret_key) VALUES (?,'original','region','access','secret')",
		storageID,
	)
	seedPhysicalHistory(
		t,
		db,
		physicalHistorySeed{
			WorkspaceID:      workspaceID,
			StorageID:        storageID,
			Version:          "17",
			SystemIdentifier: new("7706636905256173607"),
			HasWal:           true,
		},
	)
	insertStoredLogicalBackup(t, db, insertMigratedDatabase(t, db, &workspaceID), storageID, time.Now())
	archiveID := uuid.New()
	execute(
		t,
		db,
		"INSERT INTO instancebackups_backups(id,status,dump_status,trigger,source_release,started_at) VALUES (?,'COMPLETED','COMPLETED','MANUAL','test',now())",
		archiveID,
	)
	execute(
		t,
		db,
		"INSERT INTO instancebackups_copies(backup_id,storage_id,destination_generation,storage_name,workspace_name,status,file_name) VALUES (?,?,1,'Backups','Team','STORED','archive')",
		archiveID,
		storageID,
	)
	applyAllMigrations(t, db, physicalSourceClustersMigrationName)
	var files []string
	require.NoError(
		t,
		db.WithContext(t.Context()).
			Raw(`SELECT split_part(file_name,'-',1) FROM storages_file_destinations WHERE storage_id=? AND bucket='original' AND region='region' AND protected_until IS NULL AND NOT requires_lock AND NOT has_legal_hold AND NOT has_failed_check`, storageID).
			Scan(&files).
			Error,
	)
	require.ElementsMatch(
		t,
		[]string{"backup", "backup", "backup", "manifest", "manifest", "wal", "history", "archive"},
		files,
	)
}
