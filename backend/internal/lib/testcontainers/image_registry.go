package containers

import (
	"fmt"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const imageRegistryPort = "5000/tcp"

// StartImageRegistry boots an empty container image registry and returns its address as
// 127.0.0.1:<port>. Docker treats registries on 127.0.0.0/8 as insecure by default, so the daemon
// pushes to and pulls from it over plain HTTP without any daemon configuration.
func StartImageRegistry(t *testing.T) string {
	t.Helper()

	req := testcontainers.ContainerRequest{
		Image:        "registry:3.1.2",
		ExposedPorts: []string{imageRegistryPort},
		WaitingFor: wait.ForHTTP("/v2/").WithPort(imageRegistryPort).
			WithStartupTimeout(120 * time.Second),
	}

	endpoint := start(t, req, imageRegistryPort)

	return fmt.Sprintf("127.0.0.1:%d", endpoint.Port)
}
