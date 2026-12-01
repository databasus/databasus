package containers

import (
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// DocumentDBImage is FerretDB's PostgreSQL 17 build with the documentdb extension, the storage
// FerretDB and DocumentDB's own gateway keep their collections in.
const DocumentDBImage = "ghcr.io/ferretdb/postgres-documentdb:17-0.107.0-ferretdb-2.7.0"

// DocumentDBDatabase is the only database that holds the extension: pg_cron, which documentdb
// requires, may be created only in the database named by cron.database_name.
const DocumentDBDatabase = "postgres"

func StartDocumentDB(t *testing.T) Endpoint {
	t.Helper()

	return start(t, documentDBRequest(), postgresPort)
}

// The init scripts restart the temporary server to preload the extension's libraries and then
// create the extension, so the server logs readiness three times and only the third one comes
// after CREATE EXTENSION.
func documentDBRequest() testcontainers.ContainerRequest {
	env := postgresEnv()
	env["POSTGRES_DB"] = DocumentDBDatabase

	return testcontainers.ContainerRequest{
		Image:        DocumentDBImage,
		ExposedPorts: []string{postgresPort},
		Env:          env,
		Cmd:          []string{"-c", "fsync=off", "-c", "full_page_writes=off", "-c", "synchronous_commit=off"},
		Tmpfs:        map[string]string{"/var/lib/postgresql/data": dataDirTmpfsOptions},
		WaitingFor: wait.ForAll(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(3).WithStartupTimeout(postgresStartupTimeout),
			wait.ForListeningPort(postgresPort),
		),
	}
}
