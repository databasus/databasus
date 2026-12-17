package containers

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	garagePort   = "3900/tcp"
	GarageRegion = "garage"
	GarageBucket = "backups"
)

type Garage struct {
	Endpoint  Endpoint
	AccessKey string `json:"accessKeyId"`
	SecretKey string `json:"secretAccessKey"`
}

func StartGarage(t *testing.T) Garage {
	t.Helper()

	port, err := network.ParsePort(garagePort)
	require.NoError(t, err)

	handle := startContainer(t, testcontainers.ContainerRequest{
		Image:        "dxflrs/garage:v2.6.0",
		Env:          map[string]string{"GARAGE_CONFIG_FILE": "/garage.toml", "RUST_LOG": "error"},
		Files:        []testcontainers.ContainerFile{garageConfig(t)},
		ExposedPorts: []string{garagePort},
		HostConfigModifier: func(host *container.HostConfig) {
			host.PortBindings = network.PortMap{port: {{HostIP: netip.MustParseAddr(loopbackIP)}}}
		},
		WaitingFor: wait.ForAll(
			wait.ForListeningPort(garagePort).SkipInternalCheck(),
			wait.ForExec([]string{"/garage", "status"}),
		),
	}, garagePort)

	run := func(args ...string) []byte {
		t.Helper()

		code, output, err := handle.Container.Exec(
			t.Context(),
			append([]string{"/garage"}, args...),
			tcexec.Multiplexed(),
		)
		require.NoError(t, err)
		require.Zero(t, code, "Garage %s failed", args[0])

		body, err := io.ReadAll(output)
		require.NoError(t, err)

		return body
	}

	nodeID, _, _ := strings.Cut(strings.TrimSpace(string(run("node", "id", "-q"))), "@")
	run("layout", "assign", "-z", "local", "-c", "1G", nodeID)
	run("layout", "apply", "--version", "1")
	run("health")

	server := Garage{Endpoint: handle.Endpoint}
	key := run("json-api", "CreateKey", `{"name":"test"}`)
	require.NoError(t, json.Unmarshal(key, &server))
	require.NotEmpty(t, server.AccessKey)
	require.NotEmpty(t, server.SecretKey)

	run("bucket", "create", GarageBucket)
	run("bucket", "allow", "--read", "--write", "--key", "test", GarageBucket)

	return server
}

func garageConfig(t *testing.T) testcontainers.ContainerFile {
	t.Helper()

	var rpcSecret [32]byte
	_, _ = rand.Read(rpcSecret[:])
	config := fmt.Sprintf(`metadata_dir = "/meta"
data_dir = "/data"
db_engine = "sqlite"
replication_factor = 1
rpc_bind_addr = "127.0.0.1:3901"
rpc_public_addr = "127.0.0.1:3901"
rpc_secret = "%x"
[s3_api]
s3_region = "%s"
api_bind_addr = "0.0.0.0:3900"
`, rpcSecret, GarageRegion)

	path := filepath.Join(t.TempDir(), "garage.toml")
	require.NoError(t, os.WriteFile(path, []byte(config), 0o600))

	return testcontainers.ContainerFile{HostFilePath: path, ContainerFilePath: "/garage.toml", FileMode: 0o600}
}
