package migrations_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const verifyPhysicalBackupsMigrationName = "20261204100331_verify_physical_backups.sql"

func TestVerifyPhysicalBackupsMigration(t *testing.T) {
	t.Parallel()

	t.Run("existing verifications become logical and keep their backup", func(t *testing.T) {
		t.Parallel()
		db := openDatabaseMigratedBefore(t, verifyPhysicalBackupsMigrationName)
		fixture := insertCurrentVerificationFixture(t, db)
		verificationID := insertVerificationRun(t, db, fixture, "COMPLETED")

		applyAllMigrations(t, db, verifyPhysicalBackupsMigrationName)

		var migratedRun struct {
			Method   string
			BackupID uuid.UUID
		}
		require.NoError(t, db.WithContext(t.Context()).Raw(
			"SELECT method, backup_id FROM verification_runs WHERE id = ?", verificationID,
		).Scan(&migratedRun).Error)
		assert.Equal(t, "LOGICAL", migratedRun.Method)
		assert.Equal(t, fixture.backupID, migratedRun.BackupID)
	})

	t.Run("a physical verification without a backup keeps its details", func(t *testing.T) {
		t.Parallel()
		db := openMigratedVerificationDatabase(t)
		fixture := insertCurrentVerificationFixture(t, db)
		physicalRunID := insertPhysicalRun(t, db, fixture.databaseID)
		chosenBackupID := uuid.New()

		require.NoError(
			t,
			insertPhysicalDetails(t, db, physicalDetailsRow{RunID: physicalRunID, BackupID: &chosenBackupID}),
		)

		var storedDetails struct{ BackupID string }
		require.NoError(t, db.WithContext(t.Context()).Raw(
			"SELECT backup_id::text AS backup_id FROM verification_runs_physical WHERE run_id = ?", physicalRunID,
		).Scan(&storedDetails).Error)
		assert.Equal(t, chosenBackupID.String(), storedDetails.BackupID)
	})

	t.Run("a physical verification naming a logical backup is rejected", func(t *testing.T) {
		t.Parallel()
		db := openMigratedVerificationDatabase(t)
		fixture := insertCurrentVerificationFixture(t, db)

		err := db.WithContext(t.Context()).Exec(`INSERT INTO verification_runs
			(id, database_id, backup_id, status, trigger, method)
			VALUES (?, ?, ?, 'PENDING', 'MANUAL', 'PHYSICAL')`, uuid.New(), fixture.databaseID, fixture.backupID).Error

		require.Error(t, err)
		assert.Contains(t, err.Error(), "chk_verification_runs_backup_by_method")
	})

	t.Run("physical details of a logical verification are rejected by the composite key", func(t *testing.T) {
		t.Parallel()
		db := openMigratedVerificationDatabase(t)
		fixture := insertCurrentVerificationFixture(t, db)
		logicalRunID := insertVerificationRun(t, db, fixture, "PENDING")

		err := insertPhysicalDetails(t, db, physicalDetailsRow{RunID: logicalRunID})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "fk_verification_runs_physical_run")
	})

	t.Run("details naming both a backup and a target time are rejected", func(t *testing.T) {
		t.Parallel()
		db := openMigratedVerificationDatabase(t)
		fixture := insertCurrentVerificationFixture(t, db)
		physicalRunID := insertPhysicalRun(t, db, fixture.databaseID)
		chosenBackupID := uuid.New()
		targetTime := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

		err := insertPhysicalDetails(
			t, db,
			physicalDetailsRow{RunID: physicalRunID, BackupID: &chosenBackupID, TargetTime: &targetTime},
		)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "chk_verification_runs_physical_one_target")
	})

	t.Run("deleting a physical verification deletes its details", func(t *testing.T) {
		t.Parallel()
		db := openMigratedVerificationDatabase(t)
		fixture := insertCurrentVerificationFixture(t, db)
		physicalRunID := insertPhysicalRun(t, db, fixture.databaseID)
		require.NoError(t, insertPhysicalDetails(t, db, physicalDetailsRow{RunID: physicalRunID}))

		execute(t, db, "DELETE FROM verification_runs WHERE id = ?", physicalRunID)

		var detailsCount int64
		require.NoError(t, db.WithContext(t.Context()).Raw(
			"SELECT COUNT(*) FROM verification_runs_physical WHERE run_id = ?", physicalRunID,
		).Scan(&detailsCount).Error)
		assert.Zero(t, detailsCount)
	})

	t.Run("after-backup kinds default to an empty list", func(t *testing.T) {
		t.Parallel()
		db := openMigratedVerificationDatabase(t)
		fixture := insertCurrentVerificationFixture(t, db)
		execute(t, db, `INSERT INTO verification_configs (database_id, schedule_type, interval_type)
			VALUES (?, 'AFTER_BACKUP', 'WEEKLY')`, fixture.databaseID)

		var kindsCount int
		require.NoError(t, db.WithContext(t.Context()).Raw(
			"SELECT cardinality(after_backup_kinds) FROM verification_configs WHERE database_id = ?",
			fixture.databaseID,
		).Scan(&kindsCount).Error)
		assert.Zero(t, kindsCount)
	})
}

type physicalDetailsRow struct {
	RunID      uuid.UUID
	BackupID   *uuid.UUID
	TargetTime *time.Time
}

// insertCurrentVerificationFixture inserts a logical backup in the schema of the latest migrations,
// where its storage lives on the copy rather than on the backup.
func insertCurrentVerificationFixture(t *testing.T, db *gorm.DB) verificationFixture {
	t.Helper()

	workspaceID := insertWorkspace(t, db)
	databaseID := insertMigratedDatabase(t, db, &workspaceID)
	backupID := uuid.New()
	execute(t, db, `INSERT INTO backups_logical (id, database_id, status) VALUES (?, ?, 'COMPLETED')`,
		backupID, databaseID)

	return verificationFixture{workspaceID: workspaceID, databaseID: databaseID, backupID: backupID}
}

func openMigratedVerificationDatabase(t *testing.T) *gorm.DB {
	t.Helper()

	db := openDatabaseMigratedBefore(t, verifyPhysicalBackupsMigrationName)
	applyAllMigrations(t, db, verifyPhysicalBackupsMigrationName)

	return db
}

func insertPhysicalRun(t *testing.T, db *gorm.DB, databaseID uuid.UUID) uuid.UUID {
	t.Helper()

	runID := uuid.New()
	execute(t, db, `INSERT INTO verification_runs (id, database_id, status, trigger, method)
		VALUES (?, ?, 'PENDING', 'MANUAL', 'PHYSICAL')`, runID, databaseID)

	return runID
}

func insertPhysicalDetails(t *testing.T, db *gorm.DB, row physicalDetailsRow) error {
	t.Helper()

	return db.WithContext(t.Context()).Exec(
		`INSERT INTO verification_runs_physical (run_id, backup_id, target_time) VALUES (?, ?, ?)`,
		row.RunID, row.BackupID, row.TargetTime,
	).Error
}
