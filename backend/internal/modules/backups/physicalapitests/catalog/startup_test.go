package catalog_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestRestartPhysicalCleanup(t *testing.T) {
	t.Parallel()

	t.Run("removes the interrupted archive and manifest after restart under a sub-path", func(t *testing.T) {
		t.Parallel()
		catalog := newCatalog(t)
		var settings apiclient.StorageSettings
		require.NoError(
			t,
			settings.FromLocalStorageSettings(
				apiclient.LocalStorageSettings{Type: apiclient.LocalStorageSettingsTypeLOCAL, SubPath: new("nfs/team")},
			),
		)
		storageID := apptest.CreateStorage(t, catalog.Owner, catalog.WorkspaceID, settings).Id
		catalog.saveStorageConfig(t, storageID)
		previous := catalog.seedStoredFull(
			t,
			storedFullSpec{StorageIDs: []uuid.UUID{storageID}, Content: []byte("previous")},
		)
		seed := newInProgressFull(
			inProgressFullSpec{DatabaseID: catalog.DatabaseID, StorageID: storageID, TimelineID: 1},
		)
		seed.FileName = new("partial")
		seed.ManifestFileName = new("partial.manifest")
		catalog.insertFull(t, seed)
		for _, name := range []string{"partial", "partial.manifest"} {
			catalog.App.WriteUnpublishedFile(t, storageID, name)
		}
		catalog.App.RestartModules(t)
		var status string
		catalog.App.QuerySQL(t, &status, "SELECT status||':'||error_reason FROM backups_physical WHERE id=?", seed.ID)
		assert.Equal(t, "ERROR:APPLICATION_RESTART", status)
		catalog.App.RunJobPass(t, storageFileDeletionJobName)
		assert.Empty(t, catalog.App.ListLocalStorageFiles(t, "nfs/team/partial"))
		for _, name := range previous.FileNames {
			assert.True(t, catalog.App.IsLocalStorageFilePresent(t, "nfs/team/"+name))
		}
	})
	t.Run("drops the orphan backup slot after failing a backup left running by a crash", func(t *testing.T) {
		t.Parallel()

		catalog := newConnectedCatalog(t)
		catalog.seedRunningBackupAndStreamer(t)

		database, err := catalog.Owner.Client.GetDatabaseWithResponse(t.Context(), catalog.DatabaseID)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, database.StatusCode())
		settings, err := database.JSON200.Settings.AsPostgresqlPhysicalSettings()
		require.NoError(t, err)

		connection, err := pgx.Connect(
			t.Context(),
			fmt.Sprintf(
				"postgres://testuser:testpassword@%s:%d/postgres?sslmode=disable",
				settings.Host,
				settings.Port,
			),
		)
		require.NoError(t, err)
		t.Cleanup(func() { _ = connection.Close(t.Context()) })

		var slotName string
		catalog.App.QuerySQL(
			t,
			&slotName,
			"SELECT backup_slot_name FROM databases_postgresql_physical WHERE database_id=?",
			catalog.DatabaseID,
		)
		_, err = connection.Exec(t.Context(), "SELECT pg_create_physical_replication_slot($1,true)", slotName)
		require.NoError(t, err)

		catalog.App.RestartModules(t)

		var slots int
		require.NoError(
			t,
			connection.QueryRow(t.Context(), "SELECT count(*) FROM pg_replication_slots WHERE slot_name=$1", slotName).
				Scan(&slots),
		)

		assert.Zero(t, slots)
		assert.Nil(t, catalog.getRunningBackupID(t))
	})
}
