package mariadb

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	mariadb_engine "databasus-backend/internal/engines/mariadb"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/crypto"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/toolstub"
)

func testEncryptedMariadbRestore(t *testing.T, endpoint containers.Endpoint) {
	t.Helper()

	const header = "/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;\n"
	const body = "\nINSERT INTO orders VALUES ('encryption-marker-7f3a');\n/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;\n"
	const dump = header + "/*M!100616 SET @OLD_NOTE_VERBOSITY=@@NOTE_VERBOSITY, NOTE_VERBOSITY=0 */ ;" + body + "/*M!100616 SET NOTE_VERBOSITY=@OLD_NOTE_VERBOSITY */\t;\n"

	team, client := newDumpTeam(t, dump)
	server := enginetest.ConnectToMysqlFamily(t, endpoint, containers.MariadbRootPassword, "")
	database := team.CreateDatabase(t, server.NewMariadbSettings(apiclient.MariadbVersionN114))
	plain := team.BackUp(t, database.Id, apiclient.BackupEncryptionNONE)
	backup := team.BackUp(t, database.Id, apiclient.BackupEncryptionENCRYPTED)

	var names []string
	team.App.QuerySQL(t, &names, "SELECT file_name FROM backups_logical_copies WHERE backup_id = ?", backup.Id)
	require.Len(t, names, 1)
	stored, err := os.ReadFile(team.App.GetLocalStorageFilePath(names[0]))
	require.NoError(t, err)
	require.True(t, crypto.IsEncryptedStreamStart(stored))
	require.NotContains(t, string(stored), "encryption-marker-7f3a")

	compressed := team.DownloadBackup(t, backup.Id)
	require.Equal(t, team.DownloadBackup(t, plain.Id), compressed)
	require.Equal(t, []byte(dump), decodeDump(t, compressed))

	target, _ := server.CreateRestoreDatabase(t, "encrypted_notes")
	team.Restore(t, backup.Id, toMariadbRestoreTarget(t, server.NewMariadbTarget(target)))
	require.Equal(t, []byte(header+body+"\n"), client.GetStdin(t))
}

func newDumpTeam(t *testing.T, dump string) (enginetest.Team, *toolstub.Stub) {
	t.Helper()
	tools := t.TempDir()
	bin := filepath.Join(
		tools,
		"mariadb",
		"mariadb-"+string(mariadb_engine.GetClientVersionForServer(mariadb_engine.Version114)),
		"bin",
	)
	toolstub.Write(t, filepath.Join(bin, "mariadb-dump"), toolstub.Spec{Script: "cat <<'SQL'\n" + dump + "SQL"})
	client := toolstub.Write(t, filepath.Join(bin, "mariadb"), toolstub.Spec{IsReadingStdin: true})

	return enginetest.NewTeam(t, apptest.WithClientToolsDir(tools)), client
}
