package container

import (
	"errors"
	"testing"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoveAttemptLeftovers(t *testing.T) {
	t.Run("removes the container when a previous attempt leaves one", func(t *testing.T) {
		host := &fakeDockerHost{}
		host.addContainer("old-container", attemptLabels("agent-1", "v1"))
		filter := formatLabels(attemptLabels("agent-1", "v1"))

		err := removeAttemptLeftovers(t.Context(), host, attemptLabels("agent-1", "v1"))

		require.NoError(t, err)
		assert.Empty(t, host.containerIDs())
		assert.Equal(t, []string{
			"list containers " + filter,
			"remove container old-container",
		}, host.log, "the attempt neither lists nor removes networks")
	})
	t.Run("succeeds when the leftover container is already removed", func(t *testing.T) {
		host := &fakeDockerHost{}
		host.addContainer("old-container", attemptLabels("agent-1", "v1"))
		host.failRemoval("old-container", cerrdefs.ErrNotFound)

		err := removeAttemptLeftovers(t.Context(), host, attemptLabels("agent-1", "v1"))

		require.NoError(t, err)
	})
	t.Run("removes nothing when there are no leftovers", func(t *testing.T) {
		host := &fakeDockerHost{}

		err := removeAttemptLeftovers(t.Context(), host, attemptLabels("agent-1", "v1"))

		require.NoError(t, err)
		assert.Equal(t, []string{"list containers " + formatLabels(attemptLabels("agent-1", "v1"))}, host.log)
	})
	t.Run("returns leftover error when container removal fails", func(t *testing.T) {
		host := &fakeDockerHost{}
		host.addContainer("old-container", attemptLabels("agent-1", "v1"))
		host.failRemoval("old-container", errors.New("removal refused"))

		err := removeAttemptLeftovers(t.Context(), host, attemptLabels("agent-1", "v1"))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "could not remove the leftovers of an earlier attempt")
		assert.Contains(t, err.Error(), "old-container")
	})
	t.Run("returns leftover error when listing fails", func(t *testing.T) {
		host := &fakeDockerHost{listContainersErr: errors.New("docker unreachable")}

		err := removeAttemptLeftovers(t.Context(), host, attemptLabels("agent-1", "v1"))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "could not remove the leftovers of an earlier attempt")
	})
	t.Run("leaves its container in place when another verification is running", func(t *testing.T) {
		host := &fakeDockerHost{}
		host.addContainer("running-container", attemptLabels("agent-1", "v2"))

		err := removeAttemptLeftovers(t.Context(), host, attemptLabels("agent-1", "v1"))

		require.NoError(t, err)
		assert.Equal(t, []string{"running-container"}, host.containerIDs())
	})
	t.Run("leaves its container in place when another agent has the same verification", func(t *testing.T) {
		host := &fakeDockerHost{}
		host.addContainer("foreign-container", attemptLabels("agent-2", "v1"))

		err := removeAttemptLeftovers(t.Context(), host, attemptLabels("agent-1", "v1"))

		require.NoError(t, err)
		assert.Equal(t, []string{"foreign-container"}, host.containerIDs())
	})
	t.Run("filters by agent and verification labels", func(t *testing.T) {
		host := &fakeDockerHost{}

		err := removeAttemptLeftovers(t.Context(), host, attemptLabels("agent-1", "v1"))

		require.NoError(t, err)
		assert.Equal(t, []string{
			"list containers " + LabelAgentID + "=agent-1," + LabelVerificationID + "=v1",
		}, host.log)
	})
}
