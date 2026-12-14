package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	mongooptions "go.mongodb.org/mongo-driver/v2/mongo/options"

	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testdb"
	"databasus-backend/internal/lib/testplatform"
)

func checkDesktopBackups(t *testing.T) {
	t.Helper()
	t.Parallel()
	host := newDesktopHost(t, false)
	host.useProfileTelemetry()
	require.NoError(
		t,
		os.WriteFile(
			filepath.Join(host.profile, ".env"),
			[]byte("IS_DISABLE_ANONYMOUS_TELEMETRY=true\nPROFILE_ONLY=private\n"),
			0o600,
		),
	)
	host.install(t, "first")
	stop := host.launch(t)
	host.checkUI(t, "first")
	team := host.createTeam(t)
	source, target, verify := newPostgresRoundTrip(t, false)
	profileEvents, systemEvents := watchDirectory(t, host.tempDir), watchDirectory(t, host.systemTemp)
	checked, err := team.Owner.Client.TestDatabaseSettingsWithResponse(t.Context(), apiclient.DatabaseSettingsTarget{
		WorkspaceId: team.Workspace.Id, Settings: enginetest.NewDatabaseSettings(t, source),
	})
	require.NoError(t, err)
	require.Equal(t, 200, checked.StatusCode(), string(checked.Body))
	require.Contains(t, profileEvents(), "pgcreds_")
	require.NotContains(t, systemEvents(), "pgcreds_")
	remaining, err := filepath.Glob(filepath.Join(host.tempDir, "pgcreds_*"))
	require.NoError(t, err)
	require.Empty(t, remaining)
	database := team.CreateDatabase(t, source)
	backup := team.BackUp(t, database.Id, apiclient.BackupEncryptionNONE)
	require.NotContains(t, stop(), "IS_DISABLE_ANONYMOUS_TELEMETRY=true")
	host.checkInvocation(t, "pg_dump")
	previous := host.markers
	require.NoError(t, os.RemoveAll(previous))
	require.NoError(t, os.Mkdir(previous, 0o700))
	key := readHostFile(t, filepath.Join(host.dataDirectory, "secret.key"))
	host.install(t, "second")
	stop = host.launch(t)
	host.checkUI(t, "second")
	team.Owner.Client = host.waitForSignIn(
		t,
		signInCredentials{email: team.Owner.Email, password: targetRootPassword},
	)
	require.Equal(t, key, readHostFile(t, filepath.Join(host.dataDirectory, "secret.key")))
	team.BackUp(t, database.Id, apiclient.BackupEncryptionNONE)
	team.Restore(t, backup.Id, target)
	verify(t)
	tlsSource, tlsTarget, verifyTLS := newPostgresRoundTrip(t, true)
	tlsDatabase := team.CreateDatabase(t, tlsSource)
	tlsBackup := team.BackUp(t, tlsDatabase.Id, apiclient.BackupEncryptionNONE)
	team.Restore(t, tlsBackup.Id, tlsTarget)
	verifyTLS(t)
	require.FileExists(t, filepath.Join(host.markers, "pg_dump.tls"))
	require.FileExists(t, filepath.Join(host.markers, "pg_restore.tls"))
	host.checkInvocation(t, "pg_dump", "pg_restore")
	checkMysqlBackups(t, team)
	host.checkInvocation(t, "mysqldump", "mysql", "mariadb-dump", "mariadb")
	checkMongoBackup(t, team)
	host.checkInvocation(t, "mongodump", "mongorestore")
	require.NotContains(t, stop(), "IS_DISABLE_ANONYMOUS_TELEMETRY=true")
	entries, err := os.ReadDir(previous)
	require.NoError(t, err)
	require.Empty(t, entries)
}

func (h clientChecks) checkInvocation(t *testing.T, commands ...string) {
	t.Helper()
	for _, command := range commands {
		mark := filepath.Join(h.markers, command)
		require.FileExists(t, mark)
		require.FileExists(t, mark+".version")
		if !strings.HasPrefix(command, "mongo") {
			files := strings.TrimSpace(string(readHostFile(t, mark+".files")))
			require.NotEmpty(t, files)
			for file := range strings.SplitSeq(files, "\n") {
				require.NoFileExists(t, file)
				require.NoDirExists(t, filepath.Dir(file))
			}
		}
	}
}

func newPostgresRoundTrip(
	t *testing.T, isTLS bool,
) (apiclient.PostgresqlLogicalSettings, apiclient.RestoreTarget, func(*testing.T)) {
	t.Helper()
	var endpoint containers.Endpoint
	var clientCert, clientKey, rootCert *string
	mode := apiclient.PostgresqlSslModeDisable
	options := "sslmode=disable"
	if isTLS {
		directory, err := filepath.Abs("../../internal/modules/backups/e2e/postgresql/testdata/mtls")
		require.NoError(t, err)
		endpoint = containers.StartPostgresMtls(t, directory)
		mode = apiclient.PostgresqlSslModeVerifyCa
		paths := filepath.ToSlash(t.TempDir())
		read := func(name string) *string {
			content := readHostFile(t, filepath.Join(directory, name))
			require.NoError(t, os.WriteFile(filepath.Join(paths, name), content, 0o600))
			return new(string(content))
		}
		clientCert, clientKey, rootCert = read("client.crt"), read("client.key"), read("ca.crt")
		options = fmt.Sprintf(
			"sslmode=verify-ca sslcert='%s/client.crt' sslkey='%s/client.key' sslrootcert='%s/ca.crt'",
			paths,
			paths,
			paths,
		)
	} else {
		endpoint = containers.StartPostgres(t, "postgres:17")
	}
	connect := func(database string) *pgx.Conn {
		dsn := fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s %s",
			endpoint.Host,
			endpoint.Port,
			containers.PostgresUsername,
			containers.PostgresPassword,
			database, options,
		)
		connection, err := pgx.Connect(t.Context(), dsn)
		require.NoError(t, err)
		t.Cleanup(func() { _ = connection.Close(context.WithoutCancel(t.Context())) })
		return connection
	}
	source := connect(containers.PostgresDatabase)
	_, err := source.Exec(t.Context(), "CREATE TABLE notes AS SELECT 'desktop' AS note")
	require.NoError(t, err)
	_, err = source.Exec(t.Context(), "CREATE DATABASE restored")
	require.NoError(t, err)
	destination := connect("restored")
	settings := apiclient.PostgresqlLogicalSettings{
		Host:             endpoint.Host,
		Port:             endpoint.Port,
		Username:         containers.PostgresUsername,
		Password:         new(containers.PostgresPassword),
		Database:         new(containers.PostgresDatabase),
		SslMode:          mode,
		SslClientCert:    clientCert,
		SslClientKey:     clientKey,
		SslRootCert:      rootCert,
		SshTunnel:        enginetest.NewDisabledSSHTunnelSettings(),
		IncludeSchemas:   []string{},
		ExcludeTables:    []string{},
		ExcludeTableData: []string{},
		CpuCount:         1,
	}
	var target apiclient.RestoreTarget
	require.NoError(
		t,
		target.FromPostgresqlRestoreTarget(
			apiclient.PostgresqlRestoreTarget{
				Type:          apiclient.PostgresqlRestoreTargetTypePOSTGRESLOGICAL,
				Host:          endpoint.Host,
				Port:          endpoint.Port,
				Username:      settings.Username,
				Password:      settings.Password,
				Database:      "restored",
				SslMode:       settings.SslMode,
				SslClientCert: clientCert,
				SslClientKey:  clientKey,
				SslRootCert:   rootCert,
				SshTunnel:     settings.SshTunnel,
				CpuCount:      1,
			},
		),
	)
	return settings, target, func(t *testing.T) {
		t.Helper()
		var note string
		require.NoError(t, destination.QueryRow(t.Context(), "SELECT note FROM notes").Scan(&note))
		require.Equal(t, "desktop", note)
	}
}

func checkMysqlBackups(t *testing.T, team enginetest.Team) {
	t.Helper()
	for _, isMariaDB := range []bool{false, true} {
		var server enginetest.MysqlFamilyServer
		if isMariaDB {
			server = enginetest.ConnectToMysqlFamily(
				t,
				containers.StartMariadb(t, "mariadb:10.6"),
				containers.MariadbRootPassword,
				"",
			)
		} else {
			server = enginetest.ConnectToMysqlFamily(
				t,
				containers.StartMysql(t, "mysql:8.0"),
				containers.MysqlRootPassword,
				"",
			)
		}

		server.CreateTestDataTable(t)
		name, restored := server.CreateRestoreDatabase(t, "desktop")
		var database apiclient.Database
		var target apiclient.RestoreTarget
		if isMariaDB {
			database = team.CreateDatabase(t, server.NewMariadbSettings(apiclient.MariadbVersionN106))
			require.NoError(t, target.FromMariadbRestoreTarget(server.NewMariadbTarget(name)))
		} else {
			database = team.CreateDatabase(t, server.NewMysqlSettings(apiclient.MysqlVersionN80))
			require.NoError(t, target.FromMysqlRestoreTarget(server.NewMysqlTarget(name)))
		}

		backup := team.BackUp(t, database.Id, apiclient.BackupEncryptionNONE)
		team.Restore(t, backup.Id, target)
		enginetest.VerifyMysqlFamilyRows(t, server.Admin, restored)
	}
}

func checkMongoBackup(t *testing.T, team enginetest.Team) {
	t.Helper()
	endpoint := containers.StartMongodb(t, "mongo:7.0")
	uri := fmt.Sprintf(
		"mongodb://%s:%s@%s:%d/?authSource=%s",
		containers.MongodbUsername,
		containers.MongodbPassword,
		endpoint.Host,
		endpoint.Port,
		containers.MongodbAuthDatabase,
	)
	client, err := mongo.Connect(mongooptions.Client().ApplyURI(uri))
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Disconnect(context.WithoutCancel(t.Context())) })
	document := bson.M{"_id": "desktop", "note": "hello"}
	_, err = client.Database(containers.MongodbDatabase).Collection("notes").InsertOne(t.Context(), document)
	require.NoError(t, err)
	settings := apiclient.MongodbSettings{
		Host:               endpoint.Host,
		Port:               &endpoint.Port,
		Username:           containers.MongodbUsername,
		Password:           new(containers.MongodbPassword),
		Database:           containers.MongodbDatabase,
		AuthDatabase:       containers.MongodbAuthDatabase,
		Version:            new(apiclient.MongodbVersionN7),
		CpuCount:           1,
		ExcludeCollections: []string{},
		SshTunnel:          enginetest.NewDisabledSSHTunnelSettings(),
	}
	database := team.CreateDatabase(t, settings)
	backup := team.BackUp(t, database.Id, apiclient.BackupEncryptionNONE)
	var target apiclient.RestoreTarget
	require.NoError(
		t,
		target.FromMongodbRestoreTarget(
			apiclient.MongodbRestoreTarget{
				Type:         apiclient.MongodbRestoreTargetTypeMONGODB,
				Host:         endpoint.Host,
				Port:         &endpoint.Port,
				Username:     settings.Username,
				Password:     settings.Password,
				Database:     "restored",
				AuthDatabase: settings.AuthDatabase,
				CpuCount:     1,
				SshTunnel:    settings.SshTunnel,
			},
		),
	)
	team.Restore(t, backup.Id, target)
	var restored bson.M
	require.NoError(t, client.Database("restored").Collection("notes").FindOne(t.Context(), bson.M{}).Decode(&restored))
	require.Equal(t, document, restored)
}

//nolint:paralleltest // The dump inherits the operator's process environment.
func TestDockerDumpEnvironment(t *testing.T) {
	testplatform.Require(t, "cmd/databasus")
	t.Setenv("EMPTY_OPERATOR", "")
	t.Setenv("APP_VERSION", "")
	host := newOperatorHost(t)
	checks := clientChecks{markers: t.TempDir(), tempDir: t.TempDir()}
	t.Setenv("TMPDIR", checks.tempDir)
	installClients(t, clientInstallation{root: host.getClientToolsRoot(t), beforeRun: checks.wrapper(`
if [ "${0##*/}" = pg_dump ] && [ "$1" != "--version" ]; then
 test "$EMPTY_OPERATOR" = ""
 if printenv DATABASUS_TEST_FILE_ONLY >/dev/null; then exit 3; fi
fi`)})
	root := filepath.Dir(host.workingDirectory)
	require.NoError(
		t,
		os.WriteFile(
			filepath.Join(root, ".env"),
			[]byte("DATABASUS_TEST_FILE_ONLY=private\nAPP_VERSION=dump-environment-test\n"),
			0o600,
		),
	)
	server := newRebuildingServer(t, host, testdb.Open(t))
	require.Equal(t, "dump-environment-test", server.environment.Config.AppVersion)
	server.environment.ClientToolsDir = host.getClientToolsRoot(t)
	require.NoError(t, server.environment.CheckClientTools(t.Context()))
	server.start(t)
	team := server.createTeam(t)
	source, _, _ := newPostgresRoundTrip(t, false)
	team.BackUp(t, team.CreateDatabase(t, source).Id, apiclient.BackupEncryptionNONE)
	checkMysqlBackups(t, team)
	checks.checkInvocation(t, "pg_dump", "mysqldump", "mysql", "mariadb-dump", "mariadb")
}
