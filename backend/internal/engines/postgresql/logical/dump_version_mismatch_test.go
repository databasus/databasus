package logical

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/clienttools"
	pgshared "databasus-backend/internal/engines/postgresql/shared"
)

func TestDumpVersionMismatch(t *testing.T) {
	t.Parallel()

	t.Run("says the versions do not match when the server is newer than pg_dump", func(t *testing.T) {
		t.Parallel()
		database := startTestServer(t, "postgres:19").createDatabase(t)
		workingDirectory, err := os.Getwd()
		require.NoError(t, err)
		clientToolsDir, err := clienttools.FindBundleRoot(workingDirectory)
		require.NoError(t, err)

		err = database.newAdminSource().Dump(t.Context(),
			newStubDumpSpec(pgshared.ClientTools{Root: clientToolsDir}, pgshared.Version18), &bytes.Buffer{})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "server and client versions do not match")
		assert.Contains(t, err.Error(), "pg_dump: error: aborting because of server version mismatch")
		assert.NotContains(t, err.Error(), "connection or authentication error")
	})
}
