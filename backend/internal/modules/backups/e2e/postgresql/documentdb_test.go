package postgresql

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestBackupOfDocumentDBCollections(t *testing.T) {
	t.Parallel()

	server := postgresqlServer{
		endpoint:          containers.StartDocumentDB(t),
		connectionOptions: postgresqlPlainConnection,
		admin:             nil,
	}
	server.admin = server.open(t, containers.DocumentDBDatabase)

	tm := enginetest.NewTeam(t)
	databaseSavedBeforeCollections := tm.CreateDatabase(t, newDocumentDBSettings(server, nil))
	failureRequestCount := attachFailureWebhook(t, tm, databaseSavedBeforeCollections)
	tm.EnableBackups(t, databaseSavedBeforeCollections.Id, tm.StorageID, apiclient.BackupEncryptionNONE)

	server.execute(t, `SELECT documentdb_api.insert('shop', '{"insert": "orders", "documents": [{"_id": 1}]}')`)

	t.Run("fails the backup of a database saved before its first collection and stores no file", func(t *testing.T) {
		t.Parallel()

		failedBackup := tm.WaitForBackupOutcome(t, tm.StartBackup(t, databaseSavedBeforeCollections.Id).Id)

		require.Equal(t, apiclient.LogicalBackupStatusFAILED, failedBackup.Status)
		require.NotNil(t, failedBackup.FailMessage)
		assert.Contains(t, *failedBackup.FailMessage, "DocumentDB collections")
		assert.Contains(t, *failedBackup.FailMessage, "MongoDB")

		for _, toolName := range []string{"FerretDB", "pg_dump", "pg_restore", "psql"} {
			assert.NotContains(t, *failedBackup.FailMessage, toolName)
		}

		tm.App.WaitForBackupRuns(t)
		tm.App.WaitForNotificationDeliveries(t)
		assert.Positive(t, failureRequestCount.Load(), "the failure notification reached the webhook")

		var copyCount int64
		tm.App.QuerySQL(t, &copyCount,
			`SELECT count(*) FROM backups_logical_copies WHERE backup_id = ?`, failedBackup.Id)
		assert.Zero(t, copyCount)

		// The deletion pass has not run yet, so an empty storage shows that the backup wrote nothing.
		var pending int
		tm.App.QuerySQL(
			t,
			&pending,
			"SELECT count(*) FROM storages_pending_file_deletions WHERE file_name LIKE '%' || ?",
			failedBackup.Id,
		)
		assert.Zero(t, pending)
		for _, fileName := range tm.App.ListLocalStorageFiles(t, "") {
			assert.NotContains(t, fileName, failedBackup.Id.String())
		}
	})

	// The image installs its extensions into public, and a restore that recreates public fails on
	// them for reasons of its own, so the user's tables sit in a schema of their own.
	t.Run(
		"backs up and restores the user's schema when the schema filter leaves the collections out",
		func(t *testing.T) {
			t.Parallel()

			schemaName := "shop_data_" + enginetest.NewUniqueSuffix()
			qualifiedTableName := schemaName + ".orders_report"
			server.execute(t, "CREATE SCHEMA "+schemaName+";"+createAndFillPostgresqlTableQuery(qualifiedTableName))
			server.cleanUp(t, "DROP SCHEMA IF EXISTS "+schemaName+" CASCADE")

			restored := server.backUpAndRestore(t, postgresqlCycle{
				settings:                newDocumentDBSettings(server, []string{schemaName}),
				encryption:              apiclient.BackupEncryptionNONE,
				changeTarget:            nil,
				prepareRestoredDatabase: nil,
			})

			assert.True(t, isPostgresqlTableRestored(t, restored.restoredDB,
				relationRef{SchemaName: schemaName, TableName: "orders_report"}))
			verifyPostgresqlRows(t, server.admin, restored.restoredDB, qualifiedTableName)
		},
	)
}

func newDocumentDBSettings(server postgresqlServer, includeSchemas []string) apiclient.PostgresqlLogicalSettings {
	settings := server.newScopedSettings(includeSchemas, nil, nil)
	settings.Database = new(containers.DocumentDBDatabase)

	return settings
}

// attachFailureWebhook links a webhook notifier to the database and returns the number of requests
// the webhook has received. The default backup config notifies on failed backups.
func attachFailureWebhook(t *testing.T, tm enginetest.Team, database apiclient.Database) *atomic.Int64 {
	t.Helper()

	requestCount := &atomic.Int64{}
	endpoint := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requestCount.Add(1)
		writer.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(endpoint.Close)

	var notifierSettings apiclient.NotifierSettings
	require.NoError(t, notifierSettings.FromWebhookNotifierSettings(apiclient.WebhookNotifierSettings{
		Type:               apiclient.WebhookNotifierSettingsTypeWEBHOOK,
		WebhookUrl:         endpoint.URL,
		WebhookMethod:      apiclient.WebhookNotifierSettingsWebhookMethodPOST,
		BodyTemplate:       nil,
		Headers:            []apiclient.WebhookHeader{},
		AcceptedCategories: []apiclient.NotificationCategory{apiclient.NotificationCategoryALL},
	}))
	notifier := apptest.CreateNotifier(t, tm.Owner, tm.Workspace.Id, notifierSettings)

	response, err := tm.Owner.Client.UpdateDatabaseWithResponse(t.Context(), database.Id, apiclient.DatabaseUpdate{
		Name:        database.Name,
		NotifierIds: []uuid.UUID{notifier.Id},
		Settings:    database.Settings,
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	return requestCount
}
