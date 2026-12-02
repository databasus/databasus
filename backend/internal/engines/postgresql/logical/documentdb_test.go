package logical

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestValidateNoDocumentDBCollections(t *testing.T) {
	t.Parallel()

	server := startDocumentDBTestServer(t)
	documentDB := server.openDocumentDBDatabase(t)
	documentDB.createCollection(t, "orders")

	t.Run("refuses the connection test when the backup would contain a collection", func(t *testing.T) {
		t.Parallel()

		_, err := documentDB.newAdminSource().TestConnection(t.Context(), newTestLogger(t), DumpCheck{
			Filter:                           DumpFilter{},
			IsSkipUserMappings:               false,
			ShouldCheckDocumentDBCollections: true,
		})

		requireDocumentDBRefusal(t, err)
	})

	t.Run("names DocumentDB and MongoDB and no gateway or tool in the refusal", func(t *testing.T) {
		t.Parallel()

		err := documentDB.newAdminSource().ValidateNoDocumentDBCollections(t.Context(), newTestLogger(t), DumpFilter{})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "DocumentDB")
		assert.Contains(t, err.Error(), "MongoDB")

		for _, hiddenName := range []string{"FerretDB", "pg_dump", "pg_restore", "psql"} {
			assert.NotContains(t, err.Error(), hiddenName)
		}
	})

	t.Run("refuses before the privilege check when the role cannot read the collection tables", func(t *testing.T) {
		t.Parallel()

		limitedRole := documentDB.createLoginRole(t, "documentdb_reader")
		// DocumentDB's hooks resolve its own objects for every query, so any role that can query this
		// database at all holds USAGE on these schemas, while only documentdb_admin_role reads the
		// collection tables.
		documentDB.exec(t, fmt.Sprintf(
			`GRANT USAGE ON SCHEMA documentdb_core, documentdb_api_internal, documentdb_api_catalog, documentdb_api TO "%s"`,
			limitedRole.Name,
		))

		_, err := documentDB.newSource(limitedRole).TestConnection(t.Context(), newTestLogger(t), DumpCheck{
			Filter:                           DumpFilter{},
			IsSkipUserMappings:               true,
			ShouldCheckDocumentDBCollections: true,
		})

		requireDocumentDBRefusal(t, err)
	})

	t.Run("passes when the schema filter leaves out the collections", func(t *testing.T) {
		t.Parallel()

		err := documentDB.newAdminSource().ValidateNoDocumentDBCollections(t.Context(), newTestLogger(t), DumpFilter{
			IncludeSchemas:           []string{"public"},
			ExcludeTablePatterns:     nil,
			ExcludeTableDataPatterns: nil,
		})

		require.NoError(t, err)
	})

	t.Run("passes when whole-table exclusions match every collection table", func(t *testing.T) {
		t.Parallel()

		err := documentDB.newAdminSource().ValidateNoDocumentDBCollections(t.Context(), newTestLogger(t), DumpFilter{
			IncludeSchemas:           nil,
			ExcludeTablePatterns:     []string{"documentdb_data.*"},
			ExcludeTableDataPatterns: nil,
		})

		require.NoError(t, err)
	})

	t.Run("refuses when only the rows of every collection table are excluded", func(t *testing.T) {
		t.Parallel()

		err := documentDB.newAdminSource().ValidateNoDocumentDBCollections(t.Context(), newTestLogger(t), DumpFilter{
			IncludeSchemas:           nil,
			ExcludeTablePatterns:     nil,
			ExcludeTableDataPatterns: []string{"documentdb_data.*"},
		})

		requireDocumentDBRefusal(t, err)
	})

	t.Run("passes for another database of the same server", func(t *testing.T) {
		t.Parallel()

		otherDatabase := server.createDatabase(t)

		_, err := otherDatabase.newAdminSource().TestConnection(t.Context(), newTestLogger(t), DumpCheck{
			Filter:                           DumpFilter{},
			IsSkipUserMappings:               false,
			ShouldCheckDocumentDBCollections: true,
		})

		require.NoError(t, err)
	})

	t.Run("skips the check when the connection test does not ask for it", func(t *testing.T) {
		t.Parallel()

		_, err := documentDB.newAdminSource().TestConnection(t.Context(), newTestLogger(t), DumpCheck{
			Filter:                           DumpFilter{},
			IsSkipUserMappings:               false,
			ShouldCheckDocumentDBCollections: false,
		})

		require.NoError(t, err)
	})
}

func TestValidateNoDocumentDBCollectionsWithoutCollections(t *testing.T) {
	t.Parallel()

	t.Run("passes when the extension holds no collection yet", func(t *testing.T) {
		t.Parallel()

		documentDB := startDocumentDBTestServer(t).openDocumentDBDatabase(t)

		_, err := documentDB.newAdminSource().TestConnection(t.Context(), newTestLogger(t), DumpCheck{
			Filter:                           DumpFilter{},
			IsSkipUserMappings:               false,
			ShouldCheckDocumentDBCollections: true,
		})

		require.NoError(t, err)
	})
}

func requireDocumentDBRefusal(t *testing.T, err error) {
	t.Helper()

	connectionTestErr, isConnectionTestError := errors.AsType[*pgshared.ConnectionTestError](err)
	require.True(t, isConnectionTestError, "expected a classified refusal, got %v", err)
	require.Equal(t, pgshared.ConnErrDocumentDBCollections, connectionTestErr.Code)
}

// startDocumentDBTestServer adds the database the shared helpers connect to for administration,
// because the DocumentDB image creates only DocumentDBDatabase.
func startDocumentDBTestServer(t *testing.T) testServer {
	t.Helper()

	server := testServer{endpoint: containers.StartDocumentDB(t), version: pgshared.Version("17")}
	adminConn := server.connectAs(t, getAdminRole(), containers.DocumentDBDatabase)

	_, err := adminConn.Exec(t.Context(), fmt.Sprintf(`CREATE DATABASE "%s"`, containers.PostgresDatabase))
	require.NoError(t, err)

	return server
}

// Scenarios share this database because the extension exists in no other database, so each one
// names its collections uniquely.
func (s testServer) openDocumentDBDatabase(t *testing.T) testDatabase {
	t.Helper()

	createdRoleNames := &[]string{}
	documentDB := testDatabase{
		server:           s,
		name:             containers.DocumentDBDatabase,
		admin:            s.connectAs(t, getAdminRole(), containers.DocumentDBDatabase),
		createdRoleNames: createdRoleNames,
	}

	t.Cleanup(func() {
		ctx := context.WithoutCancel(t.Context())

		for _, roleName := range *createdRoleNames {
			_, _ = documentDB.admin.Exec(ctx, fmt.Sprintf(`DROP OWNED BY "%s"`, roleName))
			_, _ = documentDB.admin.Exec(ctx, fmt.Sprintf(`DROP ROLE IF EXISTS "%s"`, roleName))
		}
	})

	return documentDB
}

func (d testDatabase) createCollection(t *testing.T, collectionName string) {
	t.Helper()

	d.exec(t, fmt.Sprintf(
		`SELECT documentdb_api.insert('shop_%s', '{"insert": "%s", "documents": [{"_id": 1}]}')`,
		newNameSuffix(), collectionName,
	))
}
