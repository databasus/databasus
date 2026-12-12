package app

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/lib/testdb"
)

func TestServerLifecycle(t *testing.T) {
	t.Run("checks a target started once normally and stopped before any account as recoverable", func(t *testing.T) {
		databaseDsn := testdb.OpenEmpty(t)
		environment := newTestEnvironment(t, databaseDsn)
		startOrdinaryServerOnce(t, environment)
		generatedKey, err := os.ReadFile(environment.Config.SecretKeyPath)
		require.NoError(t, err)
		appliedBefore := readAppliedMigrations(t, databaseDsn)
		configureRecoveryFiles(t, environment, []byte("PGDMP not a Databasus backup"))

		err = OpenServerLifecycle(t.Context(), environment)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "not a complete, unmodified Databasus backup")
		keyAfter, readErr := os.ReadFile(environment.Config.SecretKeyPath)
		require.NoError(t, readErr)
		assert.Equal(t, generatedKey, keyAfter)
		assert.Equal(t, appliedBefore, readAppliedMigrations(t, databaseDsn))
	})

	t.Run("checks recovery before parsing the database connection for a console command", func(t *testing.T) {
		environment := newTestEnvironment(t, testdb.Open(t))
		environment.Config.DatabaseDsn = "invalid"
		directory := environment.Config.RecoveryStateDirectory
		require.NoError(t, os.MkdirAll(directory, 0o700))
		key := []byte("the key installed by the last recovery")
		require.NoError(t, os.WriteFile(environment.Config.SecretKeyPath, key, 0o600))
		path := filepath.Join(directory, "journal.json")
		journal := fmt.Sprintf(`{"publishedKeySha256":"%x"}`, sha256.Sum256(key))
		require.NoError(t, os.WriteFile(path, []byte(journal), 0o600))

		require.NoError(t, CheckConsoleStartup(environment))

		require.NoError(t, os.WriteFile(path, []byte(`{"operation":{"phase":"PUBLISHING"}}`), 0o600))
		require.ErrorContains(t, CheckConsoleStartup(environment), "start the server")
	})

	t.Run("ignores obsolete lock files when starting with an existing journal", func(t *testing.T) {
		environment := newTestEnvironment(t, testdb.OpenEmpty(t))
		directory := environment.Config.RecoveryStateDirectory
		require.NoError(t, os.MkdirAll(directory, 0o755))
		for _, name := range []string{"journal.lock", "lifecycle.lock"} {
			require.NoError(t, os.WriteFile(filepath.Join(directory, name), nil, 0o400))
		}
		path := filepath.Join(directory, "journal.json")
		journal := []byte(`{"publicationGeneration":1,"consumedStartupArchives":["previous"]}`)
		require.NoError(t, os.WriteFile(path, journal, 0o600))

		startOrdinaryServerOnce(t, environment)

		preserved, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, journal, preserved)
	})
}

// startOrdinaryServerOnce is an owner's first start without recovery files: migrations run, the key
// is generated and the sign-in page loads. The process then stops.
func startOrdinaryServerOnce(t *testing.T, environment *Environment) {
	t.Helper()

	require.NoError(t, OpenServerLifecycle(t.Context(), environment))
	info, err := os.Stat(environment.Config.RecoveryStateDirectory)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())

	application, err := New(t.Context(), environment)
	require.NoError(t, err)
	defer application.Close()

	handler, err := application.NewHandler()
	require.NoError(t, err)

	server := httptest.NewServer(handler)
	defer server.Close()

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/api/v1/sign-in-options", nil)
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusOK, response.StatusCode)
}

func configureRecoveryFiles(t *testing.T, environment *Environment, archive []byte) {
	t.Helper()

	recoveryDirectory := filepath.Join(environment.Config.DataDirectory, "recovery")
	require.NoError(t, os.MkdirAll(recoveryDirectory, 0o700))
	environment.Config.RecoveryDumpPath = filepath.Join(recoveryDirectory, "backup.dbbackup")
	environment.Config.RecoveryMasterKeyPath = filepath.Join(recoveryDirectory, "master.key")
	require.NoError(t, os.WriteFile(environment.Config.RecoveryDumpPath, archive, 0o600))
	require.NoError(t, os.WriteFile(environment.Config.RecoveryMasterKeyPath,
		[]byte("a source master key of at least thirty-two bytes"), 0o600))
}

func readAppliedMigrations(t *testing.T, databaseDsn string) []int64 {
	t.Helper()

	db, err := database.Open(t.Context(), databaseDsn)
	require.NoError(t, err)
	defer closeDatabase(db)

	versions, err := database.ReadAppliedMigrationVersions(t.Context(), db)
	require.NoError(t, err)

	return versions
}
