package databases_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

//nolint:tparallel // The subtests share one MySQL and one MariaDB source server.
func TestDatabaseIncludedTables(t *testing.T) {
	t.Parallel()

	mysqlServer := containers.StartMysql(t, "mysql:8.0")
	mariadbServer := containers.StartMariadb(t, "mariadb:11.8")

	t.Run("stores trimmed unique included tables and copies them when they are pasted over several lines",
		func(t *testing.T) {
			tm := newTeam(t)
			ordersTable, itemsTable := createSourceTables(t, mysqlServer)
			mysql := newMysqlSettings(mysqlServer)
			mysql.IncludeTables = &[]string{ordersTable + ", " + itemsTable, "\n" + ordersTable, " "}

			createdDatabase := tm.createDatabase(t, fromMysqlSettings(t, mysql))
			copiedDatabase := copyDatabase(t, tm.owner, createdDatabase.Id)

			assert.Equal(t, []string{ordersTable, itemsTable},
				getValue(getMysqlSettings(t, getDatabase(t, tm.owner, createdDatabase.Id)).IncludeTables))
			assert.Equal(t, []string{ordersTable, itemsTable},
				getValue(getMysqlSettings(t, getDatabase(t, tm.owner, copiedDatabase.Id)).IncludeTables))
		})

	t.Run("stores an empty included list after an update without it", func(t *testing.T) {
		tm := newTeam(t)
		ordersTable, _ := createSourceTables(t, mariadbServer)
		mariadb := newMariadbSettings(mariadbServer)
		mariadb.IncludeTables = &[]string{ordersTable}
		createdDatabase := tm.createDatabase(t, fromMariadbSettings(t, mariadb))
		readMariadb := getMariadbSettings(t, createdDatabase)
		require.Equal(t, []string{ordersTable}, getValue(readMariadb.IncludeTables))
		readMariadb.IncludeTables = nil
		update := toUpdate(createdDatabase)
		update.Settings = fromMariadbSettings(t, readMariadb)

		response := updateDatabase(t, tm.owner, createdDatabase.Id, update)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Empty(t, getValue(getMariadbSettings(t, getDatabase(t, tm.owner, createdDatabase.Id)).IncludeTables))
	})

	t.Run("returns 400 on the included tables without connecting when every one of them is excluded",
		func(t *testing.T) {
			tm := newTeam(t)
			unreachableMysql := newMysqlSettings(containers.Endpoint{Host: "127.0.0.1", Port: 1})
			unreachableMysql.IncludeTables = &[]string{"orders"}
			unreachableMysql.ExcludeTables = []string{"orders"}

			response, err := tm.owner.Client.CreateDatabaseWithResponse(t.Context(),
				newCreation(tm, fromMysqlSettings(t, unreachableMysql)))

			require.NoError(t, err)
			requireInvalidField(t, response.StatusCode(), response.Body, "settings.includeTables")
			assert.Empty(t, listDatabases(t, tm.owner, tm.workspace.Id))
		})

	t.Run("returns 400 database_connection_failed naming the table when an included table does not exist",
		func(t *testing.T) {
			tm := newTeam(t)
			ordersTable, _ := createSourceTables(t, mysqlServer)
			mysql := newMysqlSettings(mysqlServer)
			mysql.IncludeTables = &[]string{ordersTable, "missing_" + ordersTable}

			response, err := tm.owner.Client.CreateDatabaseWithResponse(t.Context(),
				newCreation(tm, fromMysqlSettings(t, mysql)))

			require.NoError(t, err)
			requireProblem(t, response.StatusCode(), response.Body, http.StatusBadRequest,
				apiclient.ProblemCodeDatabaseConnectionFailed)
			assert.Contains(t, response.ApplicationproblemJSON400.Detail, "missing_"+ordersTable)
			assert.Empty(t, listDatabases(t, tm.owner, tm.workspace.Id))
		})

	t.Run("saves a missing included table when it is also excluded", func(t *testing.T) {
		tm := newTeam(t)
		ordersTable, _ := createSourceTables(t, mysqlServer)
		mysql := newMysqlSettings(mysqlServer)
		mysql.IncludeTables = &[]string{ordersTable, "missing_" + ordersTable}
		mysql.ExcludeTables = []string{"missing_" + ordersTable}

		createdDatabase := tm.createDatabase(t, fromMysqlSettings(t, mysql))

		assert.Equal(t, []string{ordersTable, "missing_" + ordersTable},
			getValue(getMysqlSettings(t, createdDatabase).IncludeTables))
	})
}

// createSourceTables creates two uniquely named tables in the test database of a server from
// containers.StartMysql or containers.StartMariadb, which share their database name.
func createSourceTables(t *testing.T, server containers.Endpoint) (string, string) {
	t.Helper()

	ordersTable := newUniqueName("orders_")
	itemsTable := newUniqueName("items_")
	rootConn := openMysql(t, server, mysqlRootUsername, containers.MysqlRootPassword)

	for _, tableName := range []string{ordersTable, itemsTable} {
		_, err := rootConn.ExecContext(t.Context(), fmt.Sprintf("CREATE TABLE `%s` (id INT PRIMARY KEY)", tableName))
		require.NoError(t, err)
	}

	return ordersTable, itemsTable
}

func getValue[T any](pointer *T) T {
	var zeroValue T
	if pointer == nil {
		return zeroValue
	}

	return *pointer
}
