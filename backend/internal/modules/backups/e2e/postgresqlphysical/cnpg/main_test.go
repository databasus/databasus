package cnpg_test

import (
	"context"
	"os"
	"testing"
	"time"

	"databasus-backend/internal/lib/config"
	containers "databasus-backend/internal/lib/testcontainers"
)

// hostMarkerVariable passes the run's k3s host marker directory to fixture child processes, so a
// k3s start that timed out in any process of the run fails the later starts at once.
const hostMarkerVariable = "DATABASUS_CNPG_HOST_MARKER"

// The package's scenarios share k3s containers through one pool, which TestMain removes after the
// run.
//
//nolint:gochecknoglobals // Process-level fixture synchronization for the package's scenarios.
var (
	sharedPool          *containers.CNPGPool
	hostMarkerDirectory string
)

func TestMain(m *testing.M) {
	variables, _, err := config.ReadVariables(config.LoadSpec{})
	if err != nil {
		panic(err)
	}

	hostMarkerDirectory = variables[hostMarkerVariable]
	if hostMarkerDirectory == "" {
		hostMarkerDirectory, err = os.MkdirTemp("", "databasus-k3s-host-")
		if err != nil {
			panic(err)
		}

		defer removeHostMarkerDirectory(hostMarkerDirectory)
	}

	pool, err := containers.NewCNPGPool(containers.CNPGPoolSpec{
		Capacity:            containers.CNPGClustersPerK3s,
		Logf:                nil,
		HostMarkerDirectory: hostMarkerDirectory,
	})
	if err != nil {
		panic(err)
	}

	sharedPool = pool
	defer closePool(pool)

	m.Run()
}

func closePool(pool *containers.CNPGPool) {
	//nolint:forbidigo // TestMain has no testing.T context; removing the pool has a bounded lifetime.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	if err := pool.Close(ctx); err != nil {
		panic(err)
	}
}

func removeHostMarkerDirectory(directory string) {
	if err := os.RemoveAll(directory); err != nil {
		panic(err)
	}
}
