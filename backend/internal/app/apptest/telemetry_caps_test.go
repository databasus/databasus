package apptest_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestTelemetryCollectionCaps(t *testing.T) {
	t.Parallel()

	t.Run("limits every array to 200 when the instance contains more entries", func(t *testing.T) {
		t.Parallel()

		receiver, telemetry := newTelemetryReceiver(t)
		team := enginetest.NewTeam(t, telemetry)
		source := containers.StartPostgres(t, "postgres:18")
		var notifierSettings apiclient.NotifierSettings
		require.NoError(t, notifierSettings.FromWebhookNotifierSettings(apiclient.WebhookNotifierSettings{
			Type:               apiclient.WebhookNotifierSettingsTypeWEBHOOK,
			WebhookMethod:      apiclient.WebhookNotifierSettingsWebhookMethodPOST,
			WebhookUrl:         "http://localhost/private-destination",
			Headers:            []apiclient.WebhookHeader{},
			AcceptedCategories: []apiclient.NotificationCategory{apiclient.NotificationCategoryALL},
		}))

		s3ID := apptest.CreateStorage(t, team.Owner, team.Workspace.Id, newTelemetryS3(t)).Id
		lastID := team.App.InsertSqliteDatabase(t, team.Workspace.Id)

		apptest.SaveBackupConfigWithStorages(t, team.Owner, lastID, s3ID)

		for index := range 201 {
			if index < 200 {
				created, err := team.Owner.Client.CreateDatabaseWithResponse(t.Context(), apiclient.DatabaseCreate{
					WorkspaceId: team.Workspace.Id,
					Name:        fmt.Sprintf("A-%03d", index),
					NotifierIds: []uuid.UUID{},
					Settings: enginetest.NewDatabaseSettings(t, apiclient.PostgresqlLogicalSettings{
						Host:      source.Host,
						Port:      source.Port,
						Username:  containers.PostgresUsername,
						Password:  new(containers.PostgresPassword),
						Database:  new(containers.PostgresDatabase),
						SslMode:   apiclient.PostgresqlSslModeDisable,
						SshTunnel: enginetest.NewDisabledSSHTunnelSettings(),
						CpuCount:  1,
					}),
				})
				require.NoError(t, err)
				require.NotNil(t, created.JSON201, string(created.Body))
				database := created.JSON201
				team.App.ExecuteSQL(t, "UPDATE databases SET health_status = 'AVAILABLE' WHERE id = ?", database.Id)
				apptest.SaveBackupConfigWithStorages(t, team.Owner, database.Id, s3ID)
				team.App.CreateLocalStorage(t, team.Owner, team.Workspace.Id)
			}
			apptest.CreateNotifier(t, team.Owner, team.Workspace.Id, notifierSettings)
			agent, err := team.Admin.Client.CreateVerificationAgentWithResponse(
				t.Context(),
				apiclient.VerificationAgentInput{Name: fmt.Sprintf("private agent %d", index)},
			)
			require.NoError(t, err)
			require.NotNil(t, agent.JSON201, string(agent.Body))
		}

		var activeIDs []uuid.UUID
		team.App.QuerySQL(t, &activeIDs, "SELECT id FROM databases WHERE health_status='AVAILABLE' ORDER BY name,id")
		require.Len(t, activeIDs, 201)
		require.Equal(t, lastID, activeIDs[200])

		team.App.RunJobPass(t, "telemetry_ping")
		team.App.Clock.Advance(time.Minute)
		team.App.RunJobPass(t, "telemetry_ping")

		reports := receiver.getReports()
		require.Len(t, reports, 1)
		for _, collection := range []string{"databases", "storages", "notifiers", "verificationAgents"} {
			assert.Len(t, reports[0][collection], 200)
		}
		databases, ok := reports[0]["databases"].([]any)
		require.True(t, ok)
		for _, raw := range databases {
			entry, isEntry := raw.(map[string]any)
			require.True(t, isEntry)
			require.Equal(t, "POSTGRES_LOGICAL", entry["type"])
			require.Equal(t, []any{"S3"}, entry["storageTypes"])
		}

		storageTypes, isStorageArray := reports[0]["storages"].([]any)
		require.True(t, isStorageArray)
		for _, storageType := range storageTypes {
			assert.Equal(t, "LOCAL", storageType)
		}
		notifierTypes, isNotifierArray := reports[0]["notifiers"].([]any)
		require.True(t, isNotifierArray)
		for _, notifierType := range notifierTypes {
			assert.Equal(t, "WEBHOOK", notifierType)
		}
	})
}
