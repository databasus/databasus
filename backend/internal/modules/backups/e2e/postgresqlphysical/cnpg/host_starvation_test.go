package cnpg_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
)

const starvedHostCleanupLimit = 2 * time.Minute

func TestCNPGFixtureHostStarvation(t *testing.T) {
	t.Run("a timed-out k3s start fails the later starts of the run at once", func(t *testing.T) {
		child := startCNPGChild(t, cnpgChildSpec{Mode: childHostStarvation, HostMarkerDirectory: t.TempDir()})

		output, err := child.wait(t)

		require.NoError(t, err, output)
	})
}

// requireStarvedHostFailsLaterStarts runs in a fixture child whose marker directory no other
// scenario shares, so the timed-out start below marks only this child and its grandchild.
func requireStarvedHostFailsLaterStarts(t *testing.T, fixtureID string) {
	t.Helper()

	healthy := startK3s(t, containers.K3sSpec{ID: fixtureID})
	require.Greater(t, healthy.GetCleanupLimit(), starvedHostCleanupLimit)

	err := startK3sThatMustFail(
		t,
		containers.K3sSpec{HostMarkerDirectory: hostMarkerDirectory, StartLimit: time.Second},
	)
	require.ErrorIs(t, err, containers.ErrK3sStartTimedOut)

	startedAt := time.Now()
	err = startK3sThatMustFail(t, containers.K3sSpec{HostMarkerDirectory: hostMarkerDirectory})
	require.ErrorIs(t, err, containers.ErrK3sHostStarved)
	require.ErrorContains(t, err, containers.ErrK3sStartTimedOut.Error()+" within 1s")
	require.Less(t, time.Since(startedAt), time.Second)

	grandchild := startCNPGChild(t, cnpgChildSpec{Mode: childStarvedHost})
	output, err := grandchild.wait(t)
	require.NoError(t, err, output)
	require.Contains(t, output, containers.ErrK3sStartTimedOut.Error()+" within 1s")

	require.Equal(t, starvedHostCleanupLimit, healthy.GetCleanupLimit())
}

func startK3sThatMustFail(t *testing.T, spec containers.K3sSpec) error {
	t.Helper()

	spec.Logf = t.Logf
	fixture, err := containers.StartK3s(t.Context(), spec)
	if err == nil {
		t.Cleanup(func() { require.NoError(t, fixture.Terminate(context.WithoutCancel(t.Context()))) })
	}

	return err
}
