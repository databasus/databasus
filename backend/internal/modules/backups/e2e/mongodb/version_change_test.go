package mongodb

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
)

func TestMongodbVersionChange(t *testing.T) {
	t.Parallel()

	mongodb7Server := connectToMongodb(t, containers.StartMongodb(t, "mongo:7.0"), "")
	mongodb7Server.createTestDataCollection(t)
	mongodb8Server := connectToMongodb(t, containers.StartMongodb(t, "mongo:8.2.12-noble"), "")
	mongodb8Server.createTestDataCollection(t)

	t.Run("records 8 and restores the backup onto 8 after an upgrade from 7", func(t *testing.T) {
		t.Parallel()
		switched := newSwitchedMongodbDatabase(t, mongodb7Server, apiclient.MongodbVersionN7)

		switched.proxy.SwitchTarget(mongodb8Server.endpoint)
		backup := switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

		assert.Equal(t, "8", switched.getRecordedVersion(t))
		restoredDatabaseName := mongodb8Server.newRestoreDatabaseName(t, "restored_mongodb_upgrade")
		switched.tm.Restore(t, backup.Id, toMongodbRestoreTarget(t, mongodb8Server.newTarget(restoredDatabaseName)))
		mongodb8Server.verifyRestoredDocuments(t, restoredDatabaseName)
	})

	t.Run("records 7 after a downgrade from 8 and refuses the 8 backup onto 7", func(t *testing.T) {
		t.Parallel()
		switched := newSwitchedMongodbDatabase(t, mongodb8Server, apiclient.MongodbVersionN8)
		newerBackup := switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

		switched.proxy.SwitchTarget(mongodb7Server.endpoint)
		switched.tm.BackUp(t, switched.database.Id, apiclient.BackupEncryptionNONE)

		assert.Equal(t, "7", switched.getRecordedVersion(t))
		restoredDatabaseName := mongodb7Server.newRestoreDatabaseName(t, "restored_mongodb_downgrade")
		response, err := switched.tm.Owner.Client.StartRestoreWithResponse(t.Context(), apiclient.RestoreStart{
			BackupId: newerBackup.Id,
			Target:   toMongodbRestoreTarget(t, mongodb7Server.newTarget(restoredDatabaseName)),
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusBadRequest, response.StatusCode(), string(response.Body))
		assert.Contains(t, string(response.Body), "MongoDB 8")
		assert.Contains(t, string(response.Body), "MongoDB 7")
	})
}

// switchedMongodbDatabase is a database saved with the address of a proxy, behind which the test
// replaces one server by another. Every server holds the same test_data collection.
type switchedMongodbDatabase struct {
	tm       enginetest.Team
	proxy    containers.SwitchableProxy
	database apiclient.Database
}

func newSwitchedMongodbDatabase(
	t *testing.T,
	firstServer mongodbServer,
	version apiclient.MongodbVersion,
) switchedMongodbDatabase {
	t.Helper()

	proxy := containers.StartSwitchableProxy(t, firstServer.endpoint)
	settings := firstServer.newSettings(version)
	proxyPort := proxy.Endpoint.Port
	settings.Host = proxy.Endpoint.Host
	settings.Port = &proxyPort

	tm := enginetest.NewTeam(t)

	return switchedMongodbDatabase{tm: tm, proxy: proxy, database: tm.CreateDatabase(t, settings)}
}

func (d switchedMongodbDatabase) getRecordedVersion(t *testing.T) string {
	t.Helper()

	settings, err := d.tm.GetDatabase(t, d.database.Id).Settings.AsMongodbSettings()
	require.NoError(t, err)
	require.NotNil(t, settings.Version)

	return string(*settings.Version)
}
