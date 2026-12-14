package verification_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

type physicalBackupRow struct {
	ID     uuid.UUID `json:"id"`
	Type   string    `json:"type"`
	Status string    `json:"status"`
}

// newPhysicalBackupTeam is a team with a physical database of a real PostgreSQL 17 server that backs
// up FULL and INCREMENTAL into the team's storage.
func newPhysicalBackupTeam(t *testing.T) verificationTeam {
	t.Helper()
	team := enginetest.NewTeam(t)
	source := containers.StartPhysicalPostgres(t, "postgres:17")

	var databaseSettings apiclient.DatabaseSettings
	require.NoError(t, databaseSettings.FromPostgresqlPhysicalSettings(apiclient.PostgresqlPhysicalSettings{
		Type:       apiclient.PostgresqlPhysicalSettingsTypePOSTGRESPHYSICAL,
		Host:       source.Host,
		Port:       source.Port,
		Username:   "testuser",
		Password:   new("testpassword"),
		SslMode:    apiclient.PostgresqlSslModeDisable,
		SshTunnel:  enginetest.NewDisabledSSHTunnelSettings(),
		BackupType: apiclient.PhysicalBackupTypeFULLINCREMENTAL,
	}))
	database := apptest.CreateDatabase(t, team.Owner, team.Workspace.Id, databaseSettings)

	config := apptest.GetBackupConfig(t, team.Owner, database.Id)
	settings, err := config.Settings.AsPhysicalBackupSettings()
	require.NoError(t, err)
	settings.FullBackupSchedule = apiclient.Schedule{Type: apiclient.ScheduleTypeDAILY, TimeOfDay: new("04:00")}
	settings.IncrementalBackupSchedule = &apiclient.Schedule{Type: apiclient.ScheduleTypeHOURLY}

	var backupSettings apiclient.BackupSettings
	require.NoError(t, backupSettings.FromPhysicalBackupSettings(settings))
	response, err := team.Owner.Client.UpdateBackupConfigWithResponse(
		t.Context(),
		database.Id,
		apiclient.BackupConfigInput{
			IsBackupsEnabled: true,
			Storages:         apptest.ToStorageInputs(team.StorageID),
			Encryption:       apiclient.BackupEncryptionNONE,
			Settings:         backupSettings,
		},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), "%s", response.Body)

	return verificationTeam{Team: team, Database: database}
}

// runPhysicalBackup starts a backup of kind, FULL or INCREMENTAL, and waits until it ends.
func (team verificationTeam) runPhysicalBackup(t *testing.T, kind string) physicalBackupRow {
	t.Helper()
	earlierBackupIDs := map[uuid.UUID]bool{}
	for _, backup := range team.listPhysicalBackups(t) {
		earlierBackupIDs[backup.ID] = true
	}

	status, body := team.App.CallPhysicalAPI(t, team.Owner, apptest.PhysicalStartRequest(team.Database.Id, kind))
	require.Equal(t, http.StatusAccepted, status, "%s", body)
	team.App.RunJobPass(t, "backups_physical_scheduler")

	var finishedBackup physicalBackupRow
	testwait.Until(t, "the physical backup ends", func(context.Context) error {
		for _, backup := range team.listPhysicalBackups(t) {
			if !earlierBackupIDs[backup.ID] && backup.Type == kind && backup.Status != "IN_PROGRESS" {
				finishedBackup = backup
				return nil
			}
		}

		return errors.New("the backup is still running")
	})
	require.Equal(t, "COMPLETED", finishedBackup.Status)

	return finishedBackup
}

func (team verificationTeam) listPhysicalBackups(t *testing.T) []physicalBackupRow {
	t.Helper()
	status, body := team.App.CallPhysicalAPI(
		t,
		team.Owner,
		apptest.PhysicalListRequest(team.Database.Id, "?limit=1000"),
	)
	require.Equal(t, http.StatusOK, status, "%s", body)

	var page struct {
		Items []physicalBackupRow `json:"items"`
	}
	require.NoError(t, json.Unmarshal(body, &page))

	return page.Items
}
