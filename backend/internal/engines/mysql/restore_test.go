package mysql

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

	t.Run("feeds the SQL into the mysql client", func(t *testing.T) {
		t.Parallel()
		clientTools, stubs := writeStubClientTools(t, Version80, toolstub.Spec{IsReadingStdin: true})

		err := newStubSource(clientTools, true).Restore(
			t.Context(), newStubRestoreSpec(), bytes.NewReader([]byte("INSERT INTO orders VALUES (1);")),
		)

		require.NoError(t, err)
		assert.Equal(t, "INSERT INTO orders VALUES (1);", string(stubs.mysqlClient.GetStdin(t)))
		assert.Equal(t, []string{
			"--binary-mode", "--local-infile=0",
			"--host=db.example.com", "--port=3306", "--user=backup_user",
			"--verbose", "--max-allowed-packet=1G", "--ssl-mode=REQUIRED",
			"--database=orders",
		}, stubs.mysqlClient.GetLastArgs(t)[1:])
	})

	t.Run("reports the client error written after the client exited", func(t *testing.T) {
		t.Parallel()
		clientTools, _ := writeStubClientTools(t, Version80, toolstub.Spec{
			IsReadingStdin: true,
			IsDelayed:      true,
			Diagnostic:     "ERROR 1064 (42000) at line 53465: You have an error in your SQL syntax",
			ExitCode:       1,
		})

		err := newStubSource(clientTools, false).Restore(
			t.Context(), newStubRestoreSpec(), bytes.NewReader([]byte("INSERT INTO orders VALUES (1);")),
		)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "SQL syntax")
	})

	t.Run("names the backed up database when the target database does not exist", func(t *testing.T) {
		t.Parallel()
		clientTools, _ := writeStubClientTools(t, Version80, toolstub.Spec{
			IsReadingStdin: true,
			Diagnostic:     "ERROR 1049 (42000): Unknown database 'orders'", ExitCode: 1,
		})
		spec := newStubRestoreSpec()
		spec.SourceDatabaseName = "shop"

		err := newStubSource(clientTools, false).Restore(t.Context(), spec, bytes.NewReader(nil))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "target database does not exist (backup db shop).")
	})

	t.Run("keeps a dash-led database name out of the options with every shipped mysql client", func(t *testing.T) {
		t.Parallel()

		for _, version := range getSupportedVersions() {
			t.Run("version "+string(version), func(t *testing.T) {
				t.Parallel()
				clientTools := getClientTools(t)
				if clientTools.RequireBundle(version) != nil {
					t.Skip("this architecture ships no client for the version")
				}
				teePath := filepath.Join(t.TempDir(), "restore.log")
				source := newClosedPortSource(t, clientTools, "--tee="+teePath)
				mysqlClient, err := clientTools.GetExecutable(version, ExecutableMysql)
				require.NoError(t, err)

				toolOutput := mysqlfamilytest.RunClientTool(
					t, mysqlClient, append([]string{"--no-defaults"}, source.buildRestoreArgs()...),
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
		t.Parallel()
		server := getServer(t)
		markerPath := filepath.Join(t.TempDir(), "marker")

		err := restoreAsRoot(t, server, version, "\\! echo marker >\""+filepath.ToSlash(markerPath)+"\"\nSELECT 1;\n")

		assert.NoFileExists(t, markerPath)
		require.Error(t, err)
		assert.Contains(t, err.Error(), `Unknown command '\!'`)
	})

	t.Run("restore fails without running a shell command from a system command line", func(t *testing.T) {
		t.Parallel()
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
		t.Parallel()
		server := getServer(t)
		databaseName := server.createDatabase(t, "db_")
		server.createTable(t, databaseName, "loaded")
		server.exec(t, "SET GLOBAL local_infile = 1")
		hostFilePath := filepath.Join(t.TempDir(), "host-secret")
		require.NoError(t, os.WriteFile(hostFilePath, []byte("host-secret-content\n"), 0o600))
		spec := newStubRestoreSpec()
		spec.Version = version

		err := server.newRootClientToolSource(t, databaseName).Restore(t.Context(), spec, strings.NewReader(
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

	return server.newRootClientToolSource(t, server.createDatabase(t, "db_")).
		Restore(t.Context(), spec, strings.NewReader(restoreInput))
}

func newStubRestoreSpec() RestoreSpec {
	return RestoreSpec{
		Version:            Version80,
		SourceDatabaseName: "",
		Logger:             slog.New(slog.DiscardHandler),
	}
}
