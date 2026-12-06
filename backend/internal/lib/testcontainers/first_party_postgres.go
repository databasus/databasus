package containers

import (
	"testing"
)

// StartPostgresFromFirstPartyImage boots a PostgreSQL server from an image the test itself built
// from a first-party recipe, such as the verification image recipe. The image exists only on the
// local daemon, so it has no test-catalog record to pin; its recipe pins every input instead.
func StartPostgresFromFirstPartyImage(t *testing.T, image string) Endpoint {
	t.Helper()

	container := bootResolvedContainer(t, postgresRequest(image), image)

	return endpointOf(t, container, postgresPort)
}
