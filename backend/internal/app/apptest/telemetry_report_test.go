package apptest_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	"databasus-backend/internal/lib/agentclient"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestTelemetryReport(t *testing.T) {
	t.Parallel()
	t.Run("reports empty selections with and without a saved configuration", func(t *testing.T) {
		t.Parallel()
		receiver, telemetry := newTelemetryReceiver(t)
		team := enginetest.NewTeam(t, telemetry)
		team.App.InsertSqliteDatabase(t, team.Workspace.Id)
		empty := team.App.InsertSqliteDatabase(t, team.Workspace.Id)
		local := team.App.InsertSqliteDatabase(t, team.Workspace.Id)
		apptest.SaveBackupConfigWithStorages(t, team.Owner, empty)
		apptest.SaveBackupConfigWithStorages(t, team.Owner, local, team.StorageID)
		team.App.RunJobPass(t, "telemetry_ping")
		team.App.Clock.Advance(time.Minute)
		team.App.RunJobPass(t, "telemetry_ping")
		reports := receiver.getReports()
		require.Len(t, reports, 1)
		records, ok := reports[0]["databases"].([]any)
		require.True(t, ok)
		var selections []any
		for _, record := range records {
			entry, isEntry := record.(map[string]any)
			require.True(t, isEntry)
			require.NotContains(t, entry, "storageCount")
			selections = append(selections, entry["storageTypes"])
		}
		require.ElementsMatch(t, []any{[]any{}, []any{}, []any{"LOCAL"}}, selections)
	})
	t.Run("reports a SQLite database with an empty version and without its file path", func(t *testing.T) {
		t.Parallel()

		receiver, telemetry := newTelemetryReceiver(t)
		team := enginetest.NewTeam(t, telemetry)
		const sqliteFilePath = "/srv/vaultwarden/db.sqlite3"
		databaseID := team.App.InsertSqliteDatabase(t, team.Workspace.Id)
		team.App.ExecuteSQL(t, "UPDATE databases_sqlite SET file_path = ? WHERE database_id = ?",
			sqliteFilePath, databaseID)
		backupID := uuid.New()
		team.App.InsertLogicalBackupRow(t, apptest.LogicalBackupRow{
			ID:         backupID,
			DatabaseID: databaseID,
			StorageID:  team.StorageID,
			Status:     "COMPLETED",
			FileName:   "backup-" + backupID.String(),
			CreatedAt:  team.App.Clock.Now(),
		})
		team.App.ExecuteSQL(t,
			"UPDATE backups_logical SET backup_size_mb = 1.1, backup_raw_db_size_mb = 4.1 WHERE id = ?", backupID)

		team.App.RunJobPass(t, "telemetry_ping")
		team.App.Clock.Advance(time.Minute)
		team.App.RunJobPass(t, "telemetry_ping")

		reports := receiver.getReports()
		require.Len(t, reports, 1)
		entries, isArray := reports[0]["databases"].([]any)
		require.True(t, isArray)
		require.Len(t, entries, 1)
		assert.Equal(t, map[string]any{
			"storageTypes":       []any{},
			"type":               "SQLITE",
			"version":            "",
			"isSshTunnelEnabled": false,
			"backupSizeMb":       float64(2),
			"rawSizeMb":          float64(5),
		}, entries[0])
		encoded, err := json.Marshal(reports[0])
		require.NoError(t, err)
		for _, privateValue := range []string{sqliteFilePath, "vaultwarden", "db.sqlite3", databaseID.String()} {
			assert.NotContains(t, string(encoded), privateValue)
		}
	})

	t.Run("reports a Files database with its backup sizes and without its paths or patterns", func(t *testing.T) {
		t.Parallel()

		receiver, telemetry := newTelemetryReceiver(t)
		team := enginetest.NewTeam(t, telemetry)
		databaseID := team.App.InsertFilesDatabase(t, team.Workspace.Id,
			[]string{"/srv/vaultwarden"}, []string{"/srv/vaultwarden/icon_cache"})
		backupID := uuid.New()
		team.App.InsertLogicalBackupRow(t, apptest.LogicalBackupRow{
			ID:         backupID,
			DatabaseID: databaseID,
			StorageID:  team.StorageID,
			Status:     "COMPLETED",
			FileName:   "backup-" + backupID.String(),
			CreatedAt:  team.App.Clock.Now(),
		})
		team.App.ExecuteSQL(t,
			"UPDATE backups_logical SET backup_size_mb = 2.2, backup_raw_db_size_mb = 7.4 WHERE id = ?", backupID)

		team.App.RunJobPass(t, "telemetry_ping")
		team.App.Clock.Advance(time.Minute)
		team.App.RunJobPass(t, "telemetry_ping")

		reports := receiver.getReports()
		require.Len(t, reports, 1)
		entries, isArray := reports[0]["databases"].([]any)
		require.True(t, isArray)
		require.Len(t, entries, 1)
		assert.Equal(t, map[string]any{
			"storageTypes":       []any{},
			"type":               "FILES",
			"version":            "",
			"isSshTunnelEnabled": false,
			"backupSizeMb":       float64(3),
			"rawSizeMb":          float64(8),
		}, entries[0])
		encoded, err := json.Marshal(reports[0])
		require.NoError(t, err)
		for _, privateValue := range []string{"/srv", "vaultwarden", "icon_cache", databaseID.String()} {
			assert.NotContains(t, string(encoded), privateValue)
		}
	})

	t.Run("joins backups by database and selects completed full backups deterministically", func(t *testing.T) {
		t.Parallel()

		receiver, telemetry := newTelemetryReceiver(t)
		team := enginetest.NewTeam(t, telemetry)
		team.App.Clock.Advance(team.App.Clock.Now().Truncate(time.Microsecond).Sub(team.App.Clock.Now()))

		source := containers.StartPhysicalPostgres(t, "postgres:18")
		logical := team.CreateDatabase(t, apiclient.PostgresqlLogicalSettings{
			Host:      source.Host,
			Port:      source.Port,
			Username:  containers.PostgresUsername,
			Password:  new(containers.PostgresPassword),
			Database:  new(containers.PostgresDatabase),
			SslMode:   apiclient.PostgresqlSslModeDisable,
			SshTunnel: enginetest.NewDisabledSSHTunnelSettings(),
			CpuCount:  1,
		})
		secondLogical := team.CreateDatabase(t, apiclient.PostgresqlLogicalSettings{
			Host:      source.Host,
			Port:      source.Port,
			Username:  containers.PostgresUsername,
			Password:  new(containers.PostgresPassword),
			Database:  new(containers.PostgresDatabase),
			SslMode:   apiclient.PostgresqlSslModeDisable,
			SshTunnel: enginetest.NewDisabledSSHTunnelSettings(),
			CpuCount:  1,
		})
		physical := team.CreateDatabase(t, apiclient.PostgresqlPhysicalSettings{
			Host:       source.Host,
			Port:       source.Port,
			Username:   containers.PostgresUsername,
			Password:   new(containers.PostgresPassword),
			SslMode:    apiclient.PostgresqlSslModeDisable,
			SshTunnel:  enginetest.NewDisabledSSHTunnelSettings(),
			BackupType: apiclient.PhysicalBackupTypeFULL,
		})

		for _, databaseID := range []uuid.UUID{logical.Id, secondLogical.Id, physical.Id} {
			team.App.ExecuteSQL(t, "UPDATE databases SET health_status = 'AVAILABLE' WHERE id = ?", databaseID)
		}
		logicalBackup := team.BackUp(t, logical.Id, apiclient.BackupEncryptionNONE)
		team.App.ExecuteSQL(
			t,
			"UPDATE backups_logical SET backup_size_mb = 0.1, backup_raw_db_size_mb = 2.1 WHERE id = ?",
			logicalBackup.Id,
		)
		team.App.ExecuteSQL(t, "UPDATE databases_postgresql_logical SET port = 1 WHERE database_id = ?", logical.Id)
		failedBackup := team.WaitForBackupOutcome(t, team.StartBackup(t, logical.Id).Id)
		require.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)

		create := func(settings apiclient.StorageSettings) uuid.UUID {
			return apptest.CreateStorage(t, team.Owner, team.Workspace.Id, settings).Id
		}
		s3ID := create(newTelemetryS3(t))
		secondS3ID := create(newTelemetryS3(t))
		sftpID := create(newTelemetrySFTP(t))
		var nas, ftp apiclient.StorageSettings
		require.NoError(
			t,
			nas.FromNasStorageSettings(
				apiclient.NasStorageSettings{
					Type:     apiclient.NasStorageSettingsTypeNAS,
					Host:     "private-host",
					Port:     445,
					Username: "private-user",
					Password: new("private-password"),
					Share:    "private-share",
				},
			),
		)
		require.NoError(
			t,
			ftp.FromFtpStorageSettings(
				apiclient.FtpStorageSettings{
					Type:     apiclient.FtpStorageSettingsTypeFTP,
					Host:     "private-host",
					Port:     21,
					Username: "private-user",
					Password: new("private-password"),
				},
			),
		)
		nasID, ftpID := create(nas), create(ftp)
		saveLogical := func(ids ...uuid.UUID) {
			current := apptest.GetBackupConfig(t, team.Owner, logical.Id)
			saved, err := team.Owner.Client.UpdateBackupConfigWithResponse(
				t.Context(),
				logical.Id,
				apiclient.BackupConfigInput{
					IsBackupsEnabled: false,
					Storages:         apptest.ToStorageInputs(ids...),
					Settings:         current.Settings,
					Encryption:       current.Encryption,
				},
			)
			require.NoError(t, err)
			require.NotNil(t, saved.JSON200, string(saved.Body))
			require.True(t, slices.Equal(ids, apptest.GetStorageIDs(*saved.JSON200)))
		}
		saveLogical(s3ID, team.StorageID)
		apptest.SaveBackupConfigWithStorages(t, team.Owner, secondLogical.Id, s3ID, secondS3ID)
		apptest.SaveBackupConfigWithStorages(t, team.Owner, physical.Id, nasID, ftpID)
		physicalTime := team.App.Clock.Now()
		firstFull := team.App.InsertPhysicalFullBackup(
			t,
			apptest.PhysicalFullBackupSeed{
				DatabaseID: physical.Id,
				StorageID:  nasID,
				CreatedAt:  physicalTime,
				StartLSN:   new("0/1000000"), StopLSN: new("0/2000000"),
				BackupSizeMb: new(5.1),
				RawSizeMb:    new(8.1),
			},
		)
		secondFull := team.App.InsertPhysicalFullBackup(
			t,
			apptest.PhysicalFullBackupSeed{
				DatabaseID: physical.Id,
				StorageID:  nasID,
				CreatedAt:  physicalTime,
				StartLSN:   new("0/1000000"), StopLSN: new("0/2000000"),
				BackupSizeMb: new(6.1),
				RawSizeMb:    new(9.1),
			},
		)
		selectedSize := float64(6)
		selectedRaw := float64(9)
		if firstFull.ID.String() < secondFull.ID.String() {
			selectedSize = 7
			selectedRaw = 10
		}
		team.App.InsertPhysicalFullBackup(
			t,
			apptest.PhysicalFullBackupSeed{
				DatabaseID:   physical.Id,
				StorageID:    nasID,
				CreatedAt:    physicalTime.Add(time.Minute),
				Status:       "ERROR",
				BackupSizeMb: new(900.0),
			},
		)
		team.App.InsertPhysicalIncrementalBackup(
			t,
			apptest.PhysicalIncrementalBackupSeed{
				DatabaseID:       physical.Id,
				StorageID:        nasID,
				RootFullBackupID: firstFull.ID,
				CreatedAt:        physicalTime.Add(2 * time.Minute),
				StartLSN:         new("0/2000000"), StopLSN: new("0/3000000"),
				BackupSizeMb: new(800.0),
			},
		)

		config, err := team.Owner.Client.UpdateVerificationConfigWithResponse(
			t.Context(),
			logical.Id,
			apiclient.VerificationConfigInput{
				IsAutomaticVerificationEnabled: true,
				ScheduleType:                   apiclient.VerificationScheduleTypeINTERVAL,
				Schedule: apiclient.Schedule{
					Type:      apiclient.ScheduleTypeDAILY,
					TimeOfDay: new("10:00"),
				},
				AfterBackupKinds:     []apiclient.PhysicalBackupKind{},
				NotificationTriggers: []apiclient.VerificationNotificationTrigger{},
			},
		)
		require.NoError(t, err)
		require.NotNil(t, config.JSON200, string(config.Body))

		agent := team.App.CreateVerificationAgent(t, team.Admin)
		heartbeat, err := team.App.NewAgentClient(t, agent).
			RecordHeartbeatWithResponse(t.Context(), agent.Agent.ID, agentclient.HeartbeatRequest{MaxCPU: 2, MaxRAMMb: 512, MaxDiskGb: 7, MaxConcurrentJobs: 3, CurrentVerificationIDs: []uuid.UUID{}})
		require.NoError(t, err)
		require.NotNil(t, heartbeat.JSON200)

		team.App.ExecuteSQL(t, `INSERT INTO backups_physical_copies
 (backup_id,storage_id,config_storage_id,file_name,manifest_file_name,status,attempt_count,last_failed_at,last_error)
 SELECT ?,storage_id,id,'','','PENDING',1,now(),'private-failure' FROM backups_config_storages
 WHERE database_id=? AND storage_id=?`, secondFull.ID, physical.Id, ftpID)
		var failures int
		team.App.QuerySQL(
			t,
			&failures,
			"SELECT count(*) FROM backups_physical_copies WHERE backup_id=? AND storage_id=? AND last_error IS NOT NULL",
			secondFull.ID,
			ftpID,
		)
		require.Equal(t, 1, failures)
		team.App.RunJobPass(t, "telemetry_ping")
		team.App.Clock.Advance(time.Minute)
		team.App.RunJobPass(t, "telemetry_ping")
		reports := receiver.getReports()
		require.Len(t, reports, 1)
		entries, isArray := reports[0]["databases"].([]any)
		require.True(t, isArray)
		require.Len(t, entries, 3)

		hasLogicalSize, hasPhysicalSize, hasMissingSize := false, false, false
		requireReportFields(t, reports[0])
		fields := []string{"type", "version", "isSshTunnelEnabled", "storageTypes"}
		for _, rawEntry := range entries {
			entry, isObject := rawEntry.(map[string]any)
			require.True(t, isObject)
			switch {
			case entry["type"] == "POSTGRES_PHYSICAL":
				hasPhysicalSize = true
				require.ElementsMatch(
					t,
					append(fields, "backupType", "backupSizeMb", "rawSizeMb"),
					slices.Collect(maps.Keys(entry)),
				)
				assert.Equal(t, []any{"FTP", "NAS"}, entry["storageTypes"])
				assert.InDelta(t, selectedSize, entry["backupSizeMb"], 0)
				assert.InDelta(t, selectedRaw, entry["rawSizeMb"], 0)
				assert.Equal(t, "FULL", entry["backupType"])
			case entry["backupSizeMb"] != nil:
				hasLogicalSize = true
				require.ElementsMatch(
					t,
					append(fields, "backupSizeMb", "rawSizeMb", "verification"),
					slices.Collect(maps.Keys(entry)),
				)
				assert.Equal(t, []any{"LOCAL", "S3"}, entry["storageTypes"])
				assert.InDelta(t, 1, entry["backupSizeMb"], 0)
				assert.InDelta(t, 3, entry["rawSizeMb"], 0)
				verificationConfig, isVerification := entry["verification"].(map[string]any)
				require.True(t, isVerification)
				require.ElementsMatch(
					t,
					[]string{"isEnabled", "scheduleType", "intervalType"},
					slices.Collect(maps.Keys(verificationConfig)),
				)
				assert.Equal(t, "DAILY", verificationConfig["intervalType"])
			default:
				hasMissingSize = true
				require.ElementsMatch(t, fields, slices.Collect(maps.Keys(entry)))
				assert.Equal(t, []any{"S3", "S3"}, entry["storageTypes"])
				assert.NotContains(t, entry, "rawSizeMb")
			}
			assert.Equal(t, "18", entry["version"])
			assert.Equal(t, false, entry["isSshTunnelEnabled"])
		}
		assert.True(t, hasLogicalSize && hasPhysicalSize && hasMissingSize)
		assert.Equal(
			t,
			[]any{
				map[string]any{
					"maxCpu":            float64(2),
					"maxRamMb":          float64(512),
					"maxDiskGb":         float64(7),
					"maxConcurrentJobs": float64(3),
				},
			},
			reports[0]["verificationAgents"],
		)

		encoded, err := json.Marshal(reports[0])
		require.NoError(t, err)
		for _, privateValue := range []string{"private-", logical.Id.String(), team.StorageID.String(), s3ID.String(), secondS3ID.String(), ftpID.String(), nasID.String(), sftpID.String(), secondLogical.Id.String(), physical.Id.String(), logical.Name, team.Workspace.Id.String(), containers.PostgresPassword, agent.Token, source.Host} {
			assert.NotContains(t, string(encoded), privateValue)
		}

		saveLogical(team.StorageID, s3ID)
		apptest.SaveBackupConfigWithStorages(t, team.Owner, physical.Id, ftpID, nasID)
		team.App.Clock.Advance(25 * time.Hour)
		team.App.RunJobPass(t, "telemetry_ping")
		reordered := receiver.getReports()
		require.Len(t, reordered, 2)
		require.Equal(t, entries, reordered[1]["databases"])

		var fileName string
		team.App.QuerySQL(
			t,
			&fileName,
			"SELECT file_name FROM backups_logical_copies WHERE backup_id=? AND storage_id=?",
			logicalBackup.Id,
			team.StorageID,
		)
		require.NotEmpty(t, fileName)
		saveLogical(s3ID, sftpID)
		// Removing the last stored copy through the API also removes its history. Restore that history to simulate a retained copy.
		team.App.InsertLogicalBackupRow(
			t,
			apptest.LogicalBackupRow{
				ID:         logicalBackup.Id,
				DatabaseID: logical.Id,
				StorageID:  team.StorageID,
				Status:     "COMPLETED",
				FileName:   fileName,
				CreatedAt:  logicalBackup.CreatedAt,
			},
		)
		var retained int
		team.App.QuerySQL(
			t,
			&retained,
			"SELECT count(*) FROM backups_logical_copies WHERE backup_id=? AND storage_id=?",
			logicalBackup.Id,
			team.StorageID,
		)
		require.Equal(t, 1, retained)
		apptest.SaveBackupConfigWithStorages(t, team.Owner, secondLogical.Id, s3ID, secondS3ID, team.StorageID)
		team.App.ExecuteSQL(t, "UPDATE databases SET health_status='UNAVAILABLE' WHERE id=?", secondLogical.Id)
		team.App.Clock.Advance(25 * time.Hour)
		team.App.RunJobPass(t, "telemetry_ping")
		changed := receiver.getReports()
		require.Len(t, changed, 3)
		available, ok := changed[2]["databases"].([]any)
		require.True(t, ok)
		require.Len(t, available, 2)
		var selections []any
		for _, record := range available {
			entry, isEntry := record.(map[string]any)
			require.True(t, isEntry)
			selections = append(selections, entry["storageTypes"])
		}
		require.ElementsMatch(t, []any{[]any{"S3", "SFTP"}, []any{"FTP", "NAS"}}, selections)
		reportAt := team.App.Clock.Now().Add(25 * time.Hour)
		boundary := reportAt.Add(-7 * 24 * time.Hour)
		team.App.ExecuteSQL(
			t,
			"UPDATE databases SET health_status = NULL WHERE id IN ?",
			[]uuid.UUID{logical.Id, secondLogical.Id, physical.Id},
		)
		team.App.ExecuteSQL(t, "UPDATE backups_logical SET created_at = ? WHERE id = ?", boundary, logicalBackup.Id)
		team.App.ExecuteSQL(t, "UPDATE databases SET last_backup_time = ? WHERE id = ?", boundary, physical.Id)
		team.App.Clock.Advance(25 * time.Hour)
		team.App.RunJobPass(t, "telemetry_ping")
		boundaryReports := receiver.getReports()
		require.Len(t, boundaryReports, 4)
		boundaryEntries, isBoundaryArray := boundaryReports[3]["databases"].([]any)
		require.True(t, isBoundaryArray)
		require.Len(t, boundaryEntries, 1)
		boundaryEntry, isBoundaryObject := boundaryEntries[0].(map[string]any)
		require.True(t, isBoundaryObject)
		assert.Equal(t, "POSTGRES_LOGICAL", boundaryEntry["type"])

		reportAt = team.App.Clock.Now().Add(25 * time.Hour)
		boundary = reportAt.Add(-7 * 24 * time.Hour)
		team.App.ExecuteSQL(
			t,
			"UPDATE backups_logical SET created_at = ? WHERE id = ?",
			boundary.Add(-time.Second),
			logicalBackup.Id,
		)
		team.App.ExecuteSQL(
			t,
			"UPDATE databases SET last_backup_time = ? WHERE id = ?",
			boundary.Add(time.Second),
			physical.Id,
		)
		team.App.Clock.Advance(25 * time.Hour)
		team.App.RunJobPass(t, "telemetry_ping")
		boundaryReports = receiver.getReports()
		require.Len(t, boundaryReports, 5)
		boundaryEntries, isBoundaryArray = boundaryReports[4]["databases"].([]any)
		require.True(t, isBoundaryArray)
		require.Len(t, boundaryEntries, 1)
		boundaryEntry, isBoundaryObject = boundaryEntries[0].(map[string]any)
		require.True(t, isBoundaryObject)
		assert.Equal(t, "POSTGRES_PHYSICAL", boundaryEntry["type"])
	})
}

func newTelemetryS3(t *testing.T) apiclient.StorageSettings {
	t.Helper()
	var settings apiclient.StorageSettings
	require.NoError(
		t,
		settings.FromS3StorageSettings(
			apiclient.S3StorageSettings{
				Type:        apiclient.S3StorageSettingsTypeS3,
				S3Bucket:    "private-bucket",
				S3AccessKey: new("private-access"),
				S3SecretKey: new("private-secret"),
			},
		),
	)
	return settings
}

func newTelemetrySFTP(t *testing.T) apiclient.StorageSettings {
	t.Helper()
	var settings apiclient.StorageSettings
	require.NoError(
		t,
		settings.FromSftpStorageSettings(
			apiclient.SftpStorageSettings{
				Type:        apiclient.SftpStorageSettingsTypeSFTP,
				Host:        "private-host",
				Port:        22,
				Username:    "private-user",
				Password:    new("private-password"),
				AuthMethods: []apiclient.SftpAuthMethod{apiclient.SftpAuthMethodPASSWORD},
			},
		),
	)
	return settings
}
