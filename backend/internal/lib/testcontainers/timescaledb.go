package containers

import (
	"strings"
	"testing"

	"github.com/testcontainers/testcontainers-go"
)

func StartTimescaleDB(t *testing.T, image string) Endpoint {
	t.Helper()

	return start(t, timescaleDBRequest(image), postgresPort)
}

func timescaleDBRequest(image string) testcontainers.ContainerRequest {
	dataDir := "/var/lib/postgresql/data"
	options := dataDirTmpfsOptions
	if strings.HasPrefix(image, "timescale/timescaledb-ha:") {
		dataDir = "/home/postgres/pgdata"
		options += ",uid=1000,gid=1000"
	}

	return testcontainers.ContainerRequest{
		Image:        image,
		ExposedPorts: []string{postgresPort},
		Env:          postgresEnv(),
		Cmd:          []string{"-c", "fsync=off", "-c", "full_page_writes=off", "-c", "synchronous_commit=off"},
		Tmpfs:        map[string]string{dataDir: options},
		WaitingFor:   postgresReady(),
	}
}
