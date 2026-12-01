package databases_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func newDocumentDBSettings(server containers.Endpoint) apiclient.PostgresqlLogicalSettings {
	settings := newLogicalSettings(server)
	settings.Database = new(containers.DocumentDBDatabase)

	return settings
}

func createDocumentDBCollection(t *testing.T, server containers.Endpoint) {
	t.Helper()

	_, err := connectAsAdmin(t, server, containers.DocumentDBDatabase).Exec(t.Context(), fmt.Sprintf(
		`SELECT documentdb_api.insert('%s', '{"insert": "orders", "documents": [{"_id": 1}]}')`,
		newUniqueName("shop_"),
	))
	require.NoError(t, err)
}

func TestPostgresqlDocumentDBRefusal(t *testing.T) {
	t.Parallel()

	serverWithCollection := containers.StartDocumentDB(t)
	createDocumentDBCollection(t, serverWithCollection)

	t.Run("answers the DocumentDB reason when unsaved settings reach DocumentDB collections", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)

		testResult := testUnsavedSettings(
			t,
			tm.owner,
			newSettingsTarget(
				tm.workspace.Id,
				nil,
				fromLogicalSettings(t, newDocumentDBSettings(serverWithCollection)),
			),
		)

		assert.False(t, testResult.IsConnected)
		require.NotNil(t, testResult.Reason)
		assert.Equal(t, apiclient.DatabaseConnectionFailureDOCUMENTDBCOLLECTIONS, *testResult.Reason)
		require.NotNil(t, testResult.Error)
		assert.Contains(t, *testResult.Error, "MongoDB")
		assert.NotContains(t, *testResult.Error, "FerretDB")
	})

	t.Run("refuses creation when the database holds DocumentDB collections", func(t *testing.T) {
		t.Parallel()

		tm := newTeam(t)

		response, err := tm.owner.Client.CreateDatabaseWithResponse(t.Context(), apiclient.DatabaseCreate{
			WorkspaceId: tm.workspace.Id,
			Name:        "DocumentDB",
			NotifierIds: []uuid.UUID{},
			Settings:    fromLogicalSettings(t, newDocumentDBSettings(serverWithCollection)),
		})

		require.NoError(t, err)
		requireProblem(
			t,
			response.StatusCode(),
			response.Body,
			http.StatusBadRequest,
			apiclient.ProblemCodeDatabaseConnectionFailed,
		)
		assert.Contains(t, string(response.Body), "DocumentDB collections")
		assert.Empty(t, tm.listDatabaseIDs(t))
	})

	t.Run("keeps stored settings when an update meets a collection created after the save", func(t *testing.T) {
		t.Parallel()

		server := containers.StartDocumentDB(t)
		tm := newTeam(t)
		savedDatabase := tm.createDatabase(t, fromLogicalSettings(t, newDocumentDBSettings(server)))
		databaseBeforeUpdate := tm.readDatabase(t, savedDatabase.Id)
		createDocumentDBCollection(t, server)
		update := toUpdate(savedDatabase)
		update.Name = "Renamed"

		response := updateDatabase(t, tm.owner, savedDatabase.Id, update)

		requireProblem(
			t,
			response.StatusCode(),
			response.Body,
			http.StatusBadRequest,
			apiclient.ProblemCodeDatabaseConnectionFailed,
		)
		assert.Contains(t, string(response.Body), "DocumentDB collections")
		assert.Equal(t, databaseBeforeUpdate, tm.readDatabase(t, savedDatabase.Id))
	})
}
