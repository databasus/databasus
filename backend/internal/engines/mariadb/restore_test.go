package mariadb

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/mysqlfamily/mysqlfamilytest"
	"databasus-backend/internal/lib/toolstub"
)

func TestRestore(t *testing.T) {
	t.Parallel()

	t.Run("feeds the SQL into the mariadb client with Galera replication off", func(t *testing.T) {
		t.Parallel()
		clientTools, stubs := writeStubClientTools(t, Version1011, toolstub.Spec{IsReadingStdin: true})

		err := newStubSource(clientTools, false).Restore(
			t.Context(), newStubRestoreSpec(), bytes.NewReader([]byte("INSERT INTO orders VALUES (1);")),
		)

		require.NoError(t, err)
		assert.Equal(t, "INSERT INTO orders VALUES (1);", string(stubs.mariadbClient.GetStdin(t)))
		assert.Equal(t, []string{
			"--binary-mode", "--local-infile=0",
			"--host=db.example.com", "--port=3306", "--user=backup_user",
			"--verbose", "--init-command=SET SESSION wsrep_on=OFF",
			"--max-allowed-packet=1G", "--skip-ssl",
			"--database=orders",
		}, stubs.mariadbClient.GetLastArgs(t)[1:])
	})

	t.Run("keeps Galera replication on when its disabling is skipped", func(t *testing.T) {
		t.Parallel()
		clientTools, stubs := writeStubClientTools(t, Version1011, toolstub.Spec{IsReadingStdin: true})
		spec := newStubRestoreSpec()
		spec.IsSkipGaleraDisable = true

		err := newStubSource(clientTools, false).Restore(t.Context(), spec, bytes.NewReader(nil))

		require.NoError(t, err)
		assert.NotContains(t, stubs.mariadbClient.GetLastArgs(t), "--init-command=SET SESSION wsrep_on=OFF")
	})

	t.Run("reports the Galera writeset limit", func(t *testing.T) {
		t.Parallel()
		clientTools, _ := writeStubClientTools(t, Version1011, toolstub.Spec{
			IsReadingStdin: true,
			Diagnostic:     "ERROR 1180 (HY000): Maximum writeset size exceeded", ExitCode: 1,
		})

		err := newStubSource(clientTools, false).Restore(t.Context(), newStubRestoreSpec(), bytes.NewReader(nil))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "MariaDB Galera Cluster writeset size limit exceeded.")
	})

	t.Run("keeps a dash-led database name out of the options with every shipped mariadb client", func(t *testing.T) {
		t.Parallel()

		for _, serverVersion := range getServerVersionPerShippedClient(t) {
			t.Run("client "+string(GetClientVersionForServer(serverVersion)), func(t *testing.T) {
				t.Parallel()
				clientTools := getClientTools(t)
				teePath := filepath.Join(t.TempDir(), "restore.log")
				source := newClosedPortSource(t, clientTools, "--tee="+teePath)
				mariadbClient, err := clientTools.GetExecutable(serverVersion, ExecutableMariadb)
				require.NoError(t, err)
				restoreSpec := newStubRestoreSpec()
				restoreSpec.Version = serverVersion

				toolOutput := mysqlfamilytest.RunClientTool(
					t, mariadbClient, append([]string{"--no-defaults"}, source.buildRestoreArgs(restoreSpec)...),
				)

				assert.NoFileExists(t, teePath)
				assert.True(t, mysqlfamilytest.IsConnectionFailure(toolOutput), toolOutput)
			})
		}
	})
}

func testRestoreRunsOnlySQL(t *testing.T, getServer func(*testing.T) testServer, version Version) {
	t.Helper()

	t.Run("restore fails without running a shell command from a backslash command line", func(t *testing.T) {
		server := getServer(t)
		markerPath := filepath.Join(t.TempDir(), "marker")

		err := restoreAsRoot(t, server, version, "\\! echo marker >\""+filepath.ToSlash(markerPath)+"\"\nSELECT 1;\n")

		assert.NoFileExists(t, markerPath)
		require.Error(t, err)
		assert.Contains(t, err.Error(), `Unknown command '\!'`)
	})

	t.Run("restore fails without running a shell command from a system command line", func(t *testing.T) {
		server := getServer(t)
		markerPath := filepath.Join(t.TempDir(), "marker")

		err := restoreAsRoot(
			t,
			server,
			version,
			"system echo marker >\""+filepath.ToSlash(markerPath)+"\"\nSELECT 1;\n",
		)

		assert.NoFileExists(t, markerPath)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "SQL syntax")
	})

	t.Run("restore fails without sending a host file to the server", func(t *testing.T) {
		server := getServer(t)
		databaseName := server.createDatabase(t, "db_")
		server.createTable(t, databaseName, "loaded")
		server.exec(t, "SET GLOBAL local_infile = 1")
		hostFilePath := filepath.Join(t.TempDir(), "host-secret")
		require.NoError(t, os.WriteFile(hostFilePath, []byte("host-secret-content\n"), 0o600))
		spec := newStubRestoreSpec()
		spec.Version = version

		err := server.newRootSource(t, databaseName).Restore(t.Context(), spec, strings.NewReader(
			"LOAD DATA LOCAL INFILE '"+filepath.ToSlash(hostFilePath)+"' INTO TABLE loaded (data);\n",
		))

		var loadedRowCount int
		require.NoError(t, server.rootDB.QueryRowContext(t.Context(),
			fmt.Sprintf("SELECT COUNT(*) FROM `%s`.`loaded`", databaseName),
		).Scan(&loadedRowCount))
		assert.Zero(t, loadedRowCount)
		assert.Error(t, err)
	})
}

func restoreAsRoot(t *testing.T, server testServer, version Version, restoreInput string) error {
	t.Helper()

	spec := newStubRestoreSpec()
	spec.Version = version

	return server.newRootSource(t, server.createDatabase(t, "db_")).
		Restore(t.Context(), spec, strings.NewReader(restoreInput))
}

func newStubRestoreSpec() RestoreSpec {
	return RestoreSpec{
		Version:             Version1011,
		SourceDatabaseName:  "",
		IsSkipGaleraDisable: false,
		Logger:              slog.New(slog.DiscardHandler),
	}
}
