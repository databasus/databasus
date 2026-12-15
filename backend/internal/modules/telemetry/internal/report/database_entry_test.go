package report

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/databases"
	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/verification"
)

func TestDatabaseEntry(t *testing.T) {
	t.Parallel()
	t.Run("requires a type for every configured storage", func(t *testing.T) {
		t.Parallel()
		first, second, local := uuid.New(), uuid.New(), uuid.New()
		types := map[uuid.UUID]storages.Type{first: "S3", second: "S3", local: "LOCAL"}
		selected, err := getConfiguredStorageTypes([]uuid.UUID{first, second, local}, types)
		require.NoError(t, err)
		require.Equal(t, []string{"LOCAL", "S3", "S3"}, selected)
		empty, err := getConfiguredStorageTypes(nil, types)
		require.NoError(t, err)
		require.Equal(t, []string{}, empty)
		_, err = getConfiguredStorageTypes([]uuid.UUID{first, uuid.New()}, types)
		require.ErrorIs(t, err, errMissingStorageType)
	})

	t.Run("keeps engine facts when mapping each supported database type", func(t *testing.T) {
		t.Parallel()
		for _, databaseType := range []databases.Type{databases.TypePostgresqlLogical, databases.TypePostgresqlPhysical, databases.TypeMysql, databases.TypeMariadb, databases.TypeMongodb, databases.TypeSqlite, databases.TypeFiles} {
			database := databases.TelemetryEntry{
				Type:               databaseType,
				Version:            "server-version",
				IsSSHTunnelEnabled: true,
			}

			entry := buildDatabaseEntry(database)

			assert.Equal(t, string(databaseType), entry.Type)
			assert.Equal(t, "server-version", entry.Version)
			assert.True(t, entry.IsSSHTunnelEnabled)
		}
	})
	t.Run("omits unused fields when a verification runs after a backup", func(t *testing.T) {
		t.Parallel()
		config := verification.VerificationConfig{ScheduleType: verification.ScheduleAfterBackup}
		encoded, err := json.Marshal(buildVerificationEntry(config))
		require.NoError(t, err)
		assert.NotContains(t, string(encoded), "intervalType")

		encoded, err = json.Marshal(DatabaseEntry{Type: "MYSQL", Version: "8.4"})
		require.NoError(t, err)
		for _, field := range []string{"backupType", "backupSizeMb", "rawSizeMb", "verification"} {
			assert.NotContains(t, string(encoded), field)
		}
	})
}
