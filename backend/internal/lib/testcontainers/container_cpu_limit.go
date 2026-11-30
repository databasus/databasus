package containers

import (
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
)

// LimitCPU caps the running container's processor share, so its processes react as slowly as on a
// loaded host. Applied after start, the limit leaves the container's boot at full speed.
func (handle ContainerHandle) LimitCPU(t *testing.T, cpus float64) {
	t.Helper()

	docker, err := testcontainers.NewDockerClientWithOpts(t.Context())
	require.NoError(t, err)
	defer func() { _ = docker.Close() }()

	_, err = docker.ContainerUpdate(
		t.Context(),
		handle.Container.GetContainerID(),
		client.ContainerUpdateOptions{
			Resources:     &container.Resources{NanoCPUs: int64(cpus * 1e9)},
			RestartPolicy: nil,
		},
	)
	require.NoError(t, err)
}
