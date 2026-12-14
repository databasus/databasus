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

const (
	dumpPreamble     = "-- MariaDB dump 10.20  Distrib 12.1-MariaDB\n/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;\n"
	saveNotes        = "/*M!100616 SET @OLD_NOTE_VERBOSITY=@@NOTE_VERBOSITY, NOTE_VERBOSITY=0 */;"
	restoreCollation = "/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;\n"
	resetNotes       = "/*M!100616 SET NOTE_VERBOSITY=@OLD_NOTE_VERBOSITY */;"
)

func testNoteRestore(t *testing.T, getServer func(*testing.T) testServer, image string) {
	t.Helper()

	t.Run("restores a routine and a marker when a newer client wrote the dump", func(t *testing.T) {
		server := getServer(t)
		dbName := server.createDatabase(t, "notes_")
		spec := newStubRestoreSpec()
		spec.Version = Version114
		dump := readDump(t, "dump-12.1.sql")

		err := server.newRootSource(t, dbName).Restore(t.Context(), spec, strings.NewReader(dump))
		require.NoError(t, err)

		rows, err := server.rootDB.QueryContext(t.Context(), "CALL "+dbName+".read_marker()")
		require.NoError(t, err)
		defer func() { require.NoError(t, rows.Close()) }()

		var markers []int
		for rows.Next() {
			var marker int
			require.NoError(t, rows.Scan(&marker))
			markers = append(markers, marker)
		}
		require.NoError(t, rows.Err())
		assert.Equal(t, []int{42}, markers)
	})

	t.Run("reports an unknown variable in the body", func(t *testing.T) {
		err := restoreAsRoot(
			t,
			getServer(t),
			Version114,
			dumpPreamble+saveNotes+"\nSET unknown_restore_setting=0;\n"+restoreCollation+resetNotes,
		)
		require.ErrorContains(t, err, "1193")
		assert.ErrorContains(t, err, "unknown_restore_setting")
	})

	if image == "mariadb:11.1.2" {
		t.Run("reports the server error when the header exceeds the limit", func(t *testing.T) {
			err := restoreAsRoot(
				t,
				getServer(t),
				Version114,
				"-- "+strings.Repeat("x", noteWindow)+"\n"+dumpPreamble+saveNotes+"\n",
			)
			require.ErrorContains(t, err, "1193")
			assert.ErrorContains(t, err, "NOTE_VERBOSITY")
		})
	}
}

func readDump(t *testing.T, name string) string {
	t.Helper()
	dump, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	return string(dump)
}

func restoreClientSQL(t *testing.T, dump string) string {
	t.Helper()
	tools, stubs := writeStubClientTools(t, Version1011, toolstub.Spec{IsReadingStdin: true, Script: ""})
	err := newStubSource(tools, false).Restore(t.Context(), newStubRestoreSpec(), strings.NewReader(dump))
	require.NoError(t, err)
	return string(stubs.mariadbClient.GetStdin(t))
}

func TestRestoreNoteStatements(t *testing.T) {
	t.Parallel()

	for _, version := range []string{"12.1", "12.3"} {
		t.Run("omits only the two note settings with a "+version+" dump", func(t *testing.T) {
			t.Parallel()
			dump := readDump(t, "dump-"+version+".sql")
			require.Contains(t, dump, saveNotes)
			require.Contains(t, dump, resetNotes)
			withoutNotes := strings.Replace(dump, saveNotes, "", 1)
			withoutNotes = strings.Replace(withoutNotes, resetNotes, "", 1)

			assert.Equal(t, withoutNotes, restoreClientSQL(t, dump))
		})
	}

	t.Run("preserves CRLF with mixed case and horizontal whitespace", func(t *testing.T) {
		t.Parallel()
		const save = "/*M!110000 sEt @Old_Note_Verbosity = @@Note_Verbosity,\tNote_Verbosity=0 */ ;"
		const reset = "/*M!110000 SeT Note_Verbosity = @Old_Note_Verbosity */\t;"
		crlf := func(sql string) string { return strings.ReplaceAll(sql, "\n", "\r\n") }
		dump := crlf(dumpPreamble + save + "\n" + restoreCollation + reset + "\n")

		assert.Equal(t, crlf(dumpPreamble+"\n"+restoreCollation+"\n"), restoreClientSQL(t, dump))
	})

	t.Run("filters a header with or without a final newline", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, dumpPreamble, restoreClientSQL(t, dumpPreamble+saveNotes))
		assert.Equal(t, dumpPreamble+"\n", restoreClientSQL(t, dumpPreamble+saveNotes+"\n"))
	})

	for _, scenario := range []struct{ name, prefix, suffix string }{
		{"keeps a save directive after ordinary SQL", "SELECT 1;", ""},
		{"keeps a multiline variable after a session statement", `/*!40101 SET NAMES utf8mb4 */; SET @message = "`, `";`},
		{"keeps a multiline row after a session statement", `/*!40101 SET NAMES utf8mb4 */; INSERT INTO messages VALUES ("`, `");`},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			dump := scenario.prefix + "\n" + dumpPreamble + saveNotes + "\n" + scenario.suffix
			assert.Equal(t, dump, restoreClientSQL(t, dump))
		})
	}

	t.Run("keeps matching text in rows and routines when both directives are present", func(t *testing.T) {
		t.Parallel()
		const body = `
INSERT INTO messages VALUES ('` + saveNotes + `');
CREATE PROCEDURE example() BEGIN
` + resetNotes + `
END;
/*M!100616 SET @NOTE_VERBOSITY_MARKER=42 */;
`
		dump := dumpPreamble + saveNotes + body + restoreCollation + resetNotes

		assert.Equal(t, dumpPreamble+body+restoreCollation, restoreClientSQL(t, dump))
	})

	t.Run("filters the footer alone when the header sets another variable", func(t *testing.T) {
		t.Parallel()
		header := dumpPreamble + strings.Replace(saveNotes, "=0 ", "=0, @other=1 ", 1) + "\n"
		assert.Equal(t, header+restoreCollation, restoreClientSQL(t, header+restoreCollation+resetNotes))
	})

	for _, scenario := range []struct{ name, footer string }{
		{"keeps the footer with another assignment", strings.Replace(resetNotes, " */", ", @other=1 */", 1)},
		{"keeps the footer with more SQL after it", resetNotes + "\nSELECT 1;"},
		{"keeps the footer when the statement is incomplete", "/*M!100616 SET NOTE_VERBOSITY="},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			tail := "\n" + restoreCollation + scenario.footer
			assert.Equal(t, dumpPreamble+tail, restoreClientSQL(t, dumpPreamble+saveNotes+tail))
		})
	}
}
