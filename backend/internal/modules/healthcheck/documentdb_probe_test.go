package healthcheck_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestHealthcheckProbeDocumentDB(t *testing.T) {
	t.Parallel()

	t.Run("records available when a collection appeared after the save", func(t *testing.T) {
		t.Parallel()

		endpoint := containers.StartDocumentDB(t)
		team := enginetest.NewTeam(t)
		settings := newLogicalSettings(endpoint, enginetest.NewDisabledSSHTunnelSettings())
		settings.Database = new(containers.DocumentDBDatabase)
		checkedTeam := healthcheckTeam{Team: team, Database: team.CreateDatabase(t, settings)}
		createDocumentDBCollection(t, endpoint)

		checkedTeam.pass(t)

		attempts := checkedTeam.getAttempts(t)
		require.Len(t, attempts, 1)
		assert.Equal(t, apiclient.DatabaseHealthStatusAVAILABLE, *attempts[0].Status)
	})
}

func createDocumentDBCollection(t *testing.T, endpoint containers.Endpoint) {
	t.Helper()

	conn, err := pgx.Connect(t.Context(), fmt.Sprintf(
		"host=%s port=%d user='%s' password='%s' dbname=%s sslmode=disable",
		endpoint.Host, endpoint.Port, containers.PostgresUsername, containers.PostgresPassword,
		containers.DocumentDBDatabase,
	))
	require.NoError(t, err)
	defer func() { _ = conn.Close(t.Context()) }()

	_, err = conn.Exec(t.Context(), fmt.Sprintf(
		`SELECT documentdb_api.insert('shop_%s', '{"insert": "orders", "documents": [{"_id": 1}]}')`,
		strings.ReplaceAll(uuid.NewString(), "-", "")[:12],
	))
	require.NoError(t, err)
}
