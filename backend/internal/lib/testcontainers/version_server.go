package containers

import (
	"sync"
	"testing"
)

//nolint:gochecknoglobals // Nested container and network constructors need the same cleanup owner during startup.
var versionOwners sync.Map

// Only the shared server outlives the child that first requests it.
func CleanupOwner(t *testing.T) *testing.T {
	t.Helper()
	value, _ := versionOwners.Load(t)
	if owner, ok := value.(*testing.T); ok {
		return owner
	}
	return t
}

func NewVersionServer[Server any](
	t *testing.T,
	image string,
	start func(*testing.T, string) Server,
) func(*testing.T) Server {
	t.Helper()
	version := t
	var once sync.Once
	var server Server
	var ready bool
	return func(t *testing.T) Server {
		t.Helper()
		skipUnavailableImage(t, image)
		once.Do(func() {
			versionOwners.Store(t, version)
			defer versionOwners.Delete(t)
			server = start(t, image)
			ready = true
		})
		if !ready {
			t.Fatalf("shared %s server failed to start", image)
		}
		return server
	}
}
