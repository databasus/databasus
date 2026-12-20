package backups_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testwait"
)

const logicalBackupRetentionJobName = "backups_logical_retention"

//nolint:tparallel // The subtests share one source server.
func TestLogicalBackupRetention(t *testing.T) {
	t.Parallel()

	server := startRestoreServer(t, restoreServerImage)

	for _, policy := range []apiclient.LogicalRetention{keepingOneDayRetention(), {Policy: apiclient.LogicalRetentionPolicyCOUNT, Count: 1, Period: apiclient.RetentionPeriodFOREVER}} {
		t.Run("keeps the newest and a held backup with "+string(policy.Policy), func(t *testing.T) {
			tm := newTeam(t)
			databaseID := newBackupSourceDatabase(t, tm, server).databaseID
			remote := apptest.CreateLockedStorageNamespace(t, tm.owner, tm.workspace.Id)
			checks := remote.ObserveInspections(t, tm.owner)
			saveRetainedStorageList(t, tm, databaseID, policy, apptest.ToStorageInputs(remote.StorageID))
			oldest := completeRestorableBackup(t, tm.owner, databaseID).Id
			tm.app.Clock.Advance(time.Hour)
			held := completeRestorableBackup(t, tm.owner, databaseID).Id
			name := getBackupFileName(t, tm, held)
			remote.SetLegalHold(t, name, minio.LegalHoldEnabled)
			tm.app.Clock.Advance(2 * 24 * time.Hour)
			newest := completeRestorableBackup(t, tm.owner, databaseID).Id
			tm.app.Clock.Advance(2 * time.Hour)
			files := listCopyFiles(t, tm, oldest, held, newest)
			expired := listCopyFiles(t, tm, oldest)

			tm.app.RunJobPass(t, logicalBackupRetentionJobName)
			require.ElementsMatch(t, []uuid.UUID{newest, held}, listLogicalBackupIDs(t, tm.owner, databaseID))
			require.ElementsMatch(t, expired, listPendingDeletionsOfCopyFiles(t, tm, files))

			remote.SetLegalHold(t, name, minio.LegalHoldDisabled)
			checks.IsPolicyRestricted.Store(true)

			tm.app.RunJobPass(t, logicalBackupRetentionJobName)
			require.Equal(t, []uuid.UUID{newest}, listLogicalBackupIDs(t, tm.owner, databaseID))
		})
	}

	t.Run("keeps historical GFS points and their files after daily cleanup across months", func(t *testing.T) {
		tm := newTeam(t)
		source := newBackupSourceDatabase(t, tm, server)
		settings := newLogicalBackupSettings()
		settings.Retention = apiclient.LogicalRetention{
			Policy:    apiclient.LogicalRetentionPolicyGFS,
			Period:    apiclient.RetentionPeriodFOREVER,
			GfsDays:   2,
			GfsWeeks:  1,
			GfsMonths: 1,
		}

		saveLogicalBackupSettings(
			t,
			tm.owner,
			source.databaseID,
			source.storageID,
			settings,
			apiclient.BackupEncryptionNONE,
		)
		start := time.Date(2026, 10, 12, 12, 0, 0, 0, time.UTC)
		backupIDs := make(map[string]uuid.UUID)
		backupFiles := make(map[string]string)

		for day := range 53 {
			backupTime := start.AddDate(0, 0, day)
			tm.app.Clock.Set(backupTime)
			backup := completeRestorableBackup(t, tm.owner, source.databaseID)
			date := backupTime.Format(time.DateOnly)
			backupIDs[date] = backup.Id
			backupFiles[date] = getBackupFileName(t, tm, backup.Id)

			tm.app.Clock.Advance(2 * time.Hour)
			tm.app.RunJobPass(t, logicalBackupRetentionJobName)
			tm.app.RunJobPass(t, storageFileDeletionJobName)

			if day == 24 {
				assert.ElementsMatch(
					t,
					[]uuid.UUID{
						backupIDs["2026-11-05"],
						backupIDs["2026-11-04"],
						backupIDs["2026-11-01"],
						backupIDs["2026-10-31"],
					},
					listLogicalBackupIDs(t, tm.owner, source.databaseID),
				)
				for _, keptDate := range []string{"2026-11-05", "2026-11-04", "2026-11-01", "2026-10-31"} {
					assert.Equal(
						t,
						[]string{backupFiles[keptDate]},
						tm.app.ListLocalStorageFiles(t, backupFiles[keptDate]),
					)
				}
			}
		}

		assert.ElementsMatch(
			t,
			[]uuid.UUID{
				backupIDs["2026-12-03"],
				backupIDs["2026-12-02"],
				backupIDs["2026-11-30"],
				backupIDs["2026-11-29"],
			},
			listLogicalBackupIDs(t, tm.owner, source.databaseID),
		)
		assert.Empty(t, tm.app.ListLocalStorageFiles(t, backupFiles["2026-10-31"]))
		assert.Equal(t, []string{backupFiles["2026-11-30"]}, tm.app.ListLocalStorageFiles(t, backupFiles["2026-11-30"]))
	})

	t.Run("keeps the successful GFS candidate after newer cancelled and failed attempts", func(t *testing.T) {
		tm := newTeam(t)
		source := newBackupSourceDatabase(t, tm, server)
		settings := newLogicalBackupSettings()
		settings.Retention = apiclient.LogicalRetention{
			Policy:    apiclient.LogicalRetentionPolicyGFS,
			Period:    apiclient.RetentionPeriodFOREVER,
			GfsMonths: 1,
		}
		saveLogicalBackupSettings(
			t,
			tm.owner,
			source.databaseID,
			source.storageID,
			settings,
			apiclient.BackupEncryptionNONE,
		)

		tm.app.Clock.Set(time.Date(2026, 9, 30, 12, 0, 0, 0, time.UTC))
		septemberBackup := completeRestorableBackup(t, tm.owner, source.databaseID)

		tm.app.Clock.Set(time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC))
		octoberBackup := completeRestorableBackup(t, tm.owner, source.databaseID)

		tm.app.Clock.Set(time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC))
		cancelledBackup, releaseLock := startBlockedSourceBackup(t, tm, server, source)
		response := requestLogicalBackupCancel(t, tm.owner, cancelledBackup.Id)
		require.Equal(t, http.StatusAccepted, response.StatusCode())
		waitForRestorableBackupStatus(t, tm.owner, cancelledBackup.Id, apiclient.LogicalBackupStatusCANCELED)
		releaseLock()
		tm.app.WaitForBackupRuns(t)

		routeThroughBastionPort(t, tm, source, getClosedPort(t))
		failedBackup := startRestorableBackup(t, tm.owner, source.databaseID)
		waitForRestorableBackupStatus(t, tm.owner, failedBackup.Id, apiclient.LogicalBackupStatusFAILED)
		tm.app.Clock.Advance(2 * time.Hour)

		tm.app.RunJobPass(t, logicalBackupRetentionJobName)

		assert.ElementsMatch(
			t,
			[]uuid.UUID{septemberBackup.Id, octoberBackup.Id, cancelledBackup.Id, failedBackup.Id},
			listLogicalBackupIDs(t, tm.owner, source.databaseID),
		)

		tm.app.Clock.Advance(400 * 24 * time.Hour)
		tm.app.RunJobPass(t, logicalBackupRetentionJobName)

		assert.ElementsMatch(
			t,
			[]uuid.UUID{septemberBackup.Id, octoberBackup.Id, cancelledBackup.Id, failedBackup.Id},
			listLogicalBackupIDs(t, tm.owner, source.databaseID),
		)
	})

	t.Run("removes the two oldest of seven backups and deletes the file of each copy when the config keeps five",
		func(t *testing.T) {
			tm := newTeam(t)
			database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
			keepingFive := newLogicalBackupSettings().Retention
			keepingFive.Policy = apiclient.LogicalRetentionPolicyCOUNT
			keepingFive.Count = 5
			saveRetainedStorageList(t, tm, database.databaseID, keepingFive, database.listInputs())

			backupIDs := make([]uuid.UUID, 0, 7)
			for range 7 {
				completedBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
				deliverCopyUntil(t, tm, completedBackup.Id, database.bucket.StorageID,
					apiclient.LogicalBackupCopyStatusSTORED)
				backupIDs = append(backupIDs, completedBackup.Id)
				tm.app.Clock.Advance(time.Hour)
			}

			removedCopyFiles := listCopyFiles(t, tm, backupIDs[0], backupIDs[1])
			keptCopyFiles := listCopyFiles(t, tm, backupIDs[2])
			require.Len(t, removedCopyFiles, 4)
			require.Len(t, keptCopyFiles, 2)

			tm.app.RunJobPass(t, logicalBackupRetentionJobName)

			assert.Equal(t, []uuid.UUID{backupIDs[6], backupIDs[5], backupIDs[4], backupIDs[3], backupIDs[2]},
				listLogicalBackupIDs(t, tm.owner, database.databaseID))
			assert.ElementsMatch(t, removedCopyFiles, listPendingDeletionsOfCopyFiles(t, tm, removedCopyFiles))

			tm.app.RunJobPass(t, storageFileDeletionJobName)

			for _, removedCopyFile := range removedCopyFiles {
				assert.False(t, isCopyFilePresent(t, tm, database.bucket, removedCopyFile), removedCopyFile.FileName)
			}

			for _, keptCopyFile := range keptCopyFiles {
				assert.True(t, isCopyFilePresent(t, tm, database.bucket, keptCopyFile), keptCopyFile.FileName)
			}
		})

	t.Run("removes an expired backup stored in three storages and deletes the file of each copy", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		thirdBucket := apptest.CreateStorageNamespace(t, tm.owner, tm.workspace.Id)
		saveRetainedStorageList(t, tm, database.databaseID, keepingOneDayRetention(),
			append(database.listInputs(), apptest.ToStorageInputs(thirdBucket.StorageID)...))
		expiredBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		deliverCopyUntil(t, tm, expiredBackup.Id, database.bucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
		deliverCopyUntil(t, tm, expiredBackup.Id, thirdBucket.StorageID, apiclient.LogicalBackupCopyStatusSTORED)
		copyFiles := listCopyFiles(t, tm, expiredBackup.Id)
		require.Len(t, copyFiles, 3)
		tm.app.Clock.Advance(25 * time.Hour)

		tm.app.RunJobPass(t, logicalBackupRetentionJobName)

		assert.Empty(t, listLogicalBackupIDs(t, tm.owner, database.databaseID))
		assert.ElementsMatch(t, copyFiles, listPendingDeletionsOfCopyFiles(t, tm, copyFiles))

		tm.app.RunJobPass(t, storageFileDeletionJobName)

		assert.Empty(
			t,
			tm.app.ListLocalStorageFiles(t, getCopyFileIn(t, copyFiles, database.primaryStorageID).FileName),
		)
		assert.Empty(t, listBucketObjects(t, database.bucket))
		assert.Empty(t, listBucketObjects(t, thirdBucket))
	})

	t.Run("removes an expired backup while its copy is written and leaves its file in no storage", func(t *testing.T) {
		tm := newTeam(t)
		database := newCopiedDatabase(t, tm, server, apiclient.BackupEncryptionNONE)
		saveRetainedStorageList(t, tm, database.databaseID, keepingOneDayRetention(), database.listInputs())
		expiredBackup := completeRestorableBackup(t, tm.owner, database.databaseID)
		primaryFileName := getStoredCopyFileName(t, tm, expiredBackup.Id, database.primaryStorageID)
		heldUpload := database.bucket.HoldNextUpload(t, tm.owner, "")
		tm.app.RunJobPass(t, logicalBackupCopyDeliveryJobName)
		<-heldUpload.Started
		tm.app.Clock.Advance(25 * time.Hour)

		tm.app.RunJobPass(t, logicalBackupRetentionJobName)
		waitUntilUploadCanceled(t, heldUpload)
		<-heldUpload.Finished

		assert.Empty(t, listLogicalBackupIDs(t, tm.owner, database.databaseID))
		assert.Zero(t, countCopyRows(t, tm, expiredBackup.Id))
		testwait.Until(t, "the files of the expired backup are deleted", func(ctx context.Context) error {
			if err := tm.app.RunJobPassWithContext(ctx, storageFileDeletionJobName); err != nil {
				return err
			}

			if objectNames := listBucketObjects(t, database.bucket); len(objectNames) > 0 {
				return fmt.Errorf("%w: %v", errCopyFileKept, objectNames)
			}

			return nil
		})
		assert.Empty(t, tm.app.ListLocalStorageFiles(t, primaryFileName))
	})

	t.Run("removes the other expired backups when one removal fails", func(t *testing.T) {
		logSink := &errorLogSink{}
		testApp := apptest.New(t, apptest.WithLogSink(logSink))
		admin := testApp.CreateAdmin(t)
		tm := team{
			app:       testApp,
			admin:     admin,
			owner:     testApp.CreateNonAdminUser(t, admin),
			workspace: apiclient.Workspace{},
		}
		tm.workspace = apptest.CreateWorkspace(t, tm.owner, "Retention failure")
		source := newBackupSourceDatabase(t, tm, server)
		keepingOneSettings := newLogicalBackupSettings()
		keepingOneSettings.Retention.Policy = apiclient.LogicalRetentionPolicyCOUNT
		keepingOneSettings.Retention.Count = 1
		saveLogicalBackupSettings(t, tm.owner, source.databaseID, source.storageID, keepingOneSettings,
			apiclient.BackupEncryptionNONE)

		backupIDs := make([]uuid.UUID, 0, 4)
		for range 4 {
			backupIDs = append(backupIDs, completeRestorableBackup(t, tm.owner, source.databaseID).Id)
			tm.app.Clock.Advance(time.Hour)
		}

		refusedBackupID := backupIDs[2]
		tm.app.ExecuteSQL(t, fmt.Sprintf(`CREATE FUNCTION refuse_backup_removal() RETURNS trigger AS $$ BEGIN
			IF OLD.id = '%s' THEN RAISE EXCEPTION 'removal refused'; END IF;
			RETURN OLD; END $$ LANGUAGE plpgsql`, refusedBackupID))
		tm.app.ExecuteSQL(t, `CREATE TRIGGER refuse_backup_removal BEFORE DELETE ON backups_logical
			FOR EACH ROW EXECUTE FUNCTION refuse_backup_removal()`)

		tm.app.RunJobPass(t, logicalBackupRetentionJobName)

		assert.Equal(
			t,
			[]uuid.UUID{backupIDs[3], refusedBackupID},
			listLogicalBackupIDs(t, tm.owner, source.databaseID),
		)
		assert.True(t, logSink.hasErrorNaming(refusedBackupID.String()))

		tm.app.ExecuteSQL(t, "DROP TRIGGER refuse_backup_removal ON backups_logical")
		tm.app.RunJobPass(t, logicalBackupRetentionJobName)

		assert.Equal(t, []uuid.UUID{backupIDs[3]}, listLogicalBackupIDs(t, tm.owner, source.databaseID))
	})

	t.Run("keeps an expired backup while it runs and removes it at the first check after it ends",
		func(t *testing.T) {
			tm := newTeam(t)
			source := newBackupSourceDatabase(t, tm, server)
			keepingOneDaySettings := newLogicalBackupSettings()
			keepingOneDaySettings.Retention.Policy = apiclient.LogicalRetentionPolicyTIMEPERIOD
			keepingOneDaySettings.Retention.Period = apiclient.RetentionPeriodDAY
			saveLogicalBackupSettings(t, tm.owner, source.databaseID, source.storageID, keepingOneDaySettings,
				apiclient.BackupEncryptionNONE)
			runningBackup, releaseLock := startBlockedSourceBackup(t, tm, server, source)
			tm.app.Clock.Advance(25 * time.Hour)

			tm.app.RunJobPass(t, logicalBackupRetentionJobName)

			require.Equal(t, []uuid.UUID{runningBackup.Id}, listLogicalBackupIDs(t, tm.owner, source.databaseID))

			releaseLock()
			waitForNoRunningLogicalBackup(t, tm, source.databaseID)
			tm.app.RunJobPass(t, logicalBackupRetentionJobName)

			assert.Empty(t, listLogicalBackupIDs(t, tm.owner, source.databaseID))
		})

	t.Run("keeps a backup younger than one hour that the count no longer keeps", func(t *testing.T) {
		tm := newTeam(t)
		source := newBackupSourceDatabase(t, tm, server)
		keepingOneSettings := newLogicalBackupSettings()
		keepingOneSettings.Retention.Policy = apiclient.LogicalRetentionPolicyCOUNT
		keepingOneSettings.Retention.Count = 1
		saveLogicalBackupSettings(t, tm.owner, source.databaseID, source.storageID, keepingOneSettings,
			apiclient.BackupEncryptionNONE)
		olderBackup := completeRestorableBackup(t, tm.owner, source.databaseID)
		tm.app.Clock.Advance(time.Minute)
		newerBackup := completeRestorableBackup(t, tm.owner, source.databaseID)

		tm.app.RunJobPass(t, logicalBackupRetentionJobName)

		assert.Equal(
			t,
			[]uuid.UUID{newerBackup.Id, olderBackup.Id},
			listLogicalBackupIDs(t, tm.owner, source.databaseID),
		)
	})
}

var errCopyFileKept = errors.New("a storage still keeps the file of a copy")

type copyFile struct {
	StorageID uuid.UUID `gorm:"column:storage_id"`
	FileName  string    `gorm:"column:file_name"`
}

func keepingOneDayRetention() apiclient.LogicalRetention {
	retention := newLogicalBackupSettings().Retention
	retention.Policy = apiclient.LogicalRetentionPolicyTIMEPERIOD
	retention.Period = apiclient.RetentionPeriodDAY

	return retention
}

func saveRetainedStorageList(
	t *testing.T,
	tm team,
	databaseID uuid.UUID,
	retention apiclient.LogicalRetention,
	storageInputs []apiclient.BackupConfigStorageInput,
) {
	t.Helper()

	settings := newLogicalBackupSettings()
	settings.Retention = retention

	response := updateBackupConfig(t, tm.owner, databaseID, apiclient.BackupConfigInput{
		IsBackupsEnabled: true,
		Storages:         storageInputs,
		Encryption:       apiclient.BackupEncryptionNONE,
		Settings:         fromLogicalBackupSettings(t, settings),
	})
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
}

// The API never returns the file names of copies.
func listCopyFiles(t *testing.T, tm team, backupIDs ...uuid.UUID) []copyFile {
	t.Helper()

	var copyFiles []copyFile
	tm.app.QuerySQL(t, &copyFiles,
		"SELECT storage_id, file_name FROM backups_logical_copies WHERE backup_id IN ? AND status = 'STORED'",
		backupIDs)

	return copyFiles
}

// One row per requested deletion, so a file queued twice is listed twice.
func listPendingDeletionsOfCopyFiles(t *testing.T, tm team, copyFiles []copyFile) []copyFile {
	t.Helper()

	fileNames := make([]string, 0, len(copyFiles))
	for _, listedCopyFile := range copyFiles {
		fileNames = append(fileNames, listedCopyFile.FileName)
	}

	var pendingDeletions []copyFile
	tm.app.QuerySQL(t, &pendingDeletions,
		"SELECT storage_id, file_name FROM storages_pending_file_deletions WHERE file_name IN ?", fileNames)

	return pendingDeletions
}

func getCopyFileIn(t *testing.T, copyFiles []copyFile, storageID uuid.UUID) copyFile {
	t.Helper()

	index := slices.IndexFunc(copyFiles, func(listedCopyFile copyFile) bool {
		return listedCopyFile.StorageID == storageID
	})
	require.NotEqual(t, -1, index, "a copy is stored in %s", storageID)

	return copyFiles[index]
}

func isCopyFilePresent(t *testing.T, tm team, bucket apptest.StorageNamespace, file copyFile) bool {
	t.Helper()

	if file.StorageID == bucket.StorageID {
		return slices.Contains(listBucketObjects(t, bucket), file.FileName)
	}

	return tm.app.IsLocalStorageFilePresent(t, file.FileName)
}

// errorLogSink keeps the attributes of the error records the application logged.
type errorLogSink struct {
	mutex         sync.Mutex
	errorMessages []string
}

func (s *errorLogSink) Enabled(_ context.Context, level slog.Level) bool {
	return level >= slog.LevelError
}

func (s *errorLogSink) Handle(_ context.Context, record slog.Record) error {
	var message strings.Builder

	message.WriteString(record.Message)
	record.Attrs(func(attribute slog.Attr) bool {
		message.WriteString(" " + attribute.String())

		return true
	})

	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.errorMessages = append(s.errorMessages, message.String())

	return nil
}

func (s *errorLogSink) WithAttrs([]slog.Attr) slog.Handler { return s }

func (s *errorLogSink) WithGroup(string) slog.Handler { return s }

func (s *errorLogSink) hasErrorNaming(text string) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return slices.ContainsFunc(s.errorMessages, func(message string) bool {
		return strings.Contains(message, text)
	})
}
