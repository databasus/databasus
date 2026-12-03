package container

import (
	"bytes"
	"errors"
	"log/slog"
	"testing"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/stretchr/testify/assert"
)

func TestPurgeAgentContainers(t *testing.T) {
	t.Run("removes every container of this agent", func(t *testing.T) {
		host := &fakeDockerHost{}
		host.addContainer("c1", attemptLabels("agent-1", "v1"))
		host.addContainer("c2", attemptLabels("agent-1", "v2"))

		purgeAgentContainers(t.Context(), host, "agent-1", slog.New(slog.DiscardHandler))

		assert.Empty(t, host.containerIDs())
		assert.Equal(t, []string{
			"list containers " + LabelAgentID + "=agent-1",
			"remove container c1",
			"remove container c2",
		}, host.log, "the purge neither lists nor removes networks")
	})
	t.Run("removes nothing when nothing has this agent label", func(t *testing.T) {
		host := &fakeDockerHost{}

		purgeAgentContainers(t.Context(), host, "agent-1", slog.New(slog.DiscardHandler))

		assert.Equal(t, []string{"list containers " + LabelAgentID + "=agent-1"}, host.log)
	})
	t.Run("logs and continues with remaining containers when one removal fails", func(t *testing.T) {
		host := &fakeDockerHost{}
		host.addContainer("c1", attemptLabels("agent-1", "v1"))
		host.addContainer("c2", attemptLabels("agent-1", "v2"))
		host.failRemoval("c1", errors.New("container in use"))
		log, logs := captureLogger()

		assert.NotPanics(t, func() {
			purgeAgentContainers(t.Context(), host, "agent-1", log)
		})

		assert.Equal(t, []string{"c1"}, host.containerIDs())
		assert.Contains(t, logs.String(), "level=WARN msg=\"startup purge left some containers in place\"")
		assert.Contains(t, logs.String(), "remove container c1 of verification v1: container in use")
	})
	t.Run("leaves them in place when containers belong to another agent", func(t *testing.T) {
		host := &fakeDockerHost{}
		host.addContainer("foreign-container", attemptLabels("agent-2", "v1"))

		purgeAgentContainers(t.Context(), host, "agent-1", slog.New(slog.DiscardHandler))

		assert.Equal(t, []string{"foreign-container"}, host.containerIDs())
	})
	t.Run("filters by agent label only", func(t *testing.T) {
		host := &fakeDockerHost{}

		purgeAgentContainers(t.Context(), host, "agent-1", slog.New(slog.DiscardHandler))

		assert.Equal(t, []string{"list containers " + formatLabels(agentLabels("agent-1"))}, host.log)
	})
	t.Run("logs a warning when container listing fails", func(t *testing.T) {
		host := &fakeDockerHost{listContainersErr: errors.New("docker unreachable")}
		host.addContainer("c1", attemptLabels("agent-1", "v1"))
		log, logs := captureLogger()

		assert.NotPanics(t, func() {
			purgeAgentContainers(t.Context(), host, "agent-1", log)
		})

		assert.Equal(t, []string{"c1"}, host.containerIDs())
		assert.Contains(t, logs.String(), "level=WARN msg=\"startup purge left some containers in place\"")
		assert.Contains(t, logs.String(), "list containers: docker unreachable")
	})
	t.Run("continues with remaining containers when removal returns not found", func(t *testing.T) {
		host := &fakeDockerHost{}
		host.addContainer("c1", attemptLabels("agent-1", "v1"))
		host.addContainer("c2", attemptLabels("agent-1", "v2"))
		host.failRemoval("c1", cerrdefs.ErrNotFound)
		log, logs := captureLogger()

		purgeAgentContainers(t.Context(), host, "agent-1", log)

		assert.NotContains(t, logs.String(), "level=WARN")
		assert.Contains(t, logs.String(), "startup purge removed stale containers")
		assert.Contains(t, logs.String(), "removed=2")
	})
}

func captureLogger() (*slog.Logger, *bytes.Buffer) {
	buffer := &bytes.Buffer{}
	return slog.New(slog.NewTextHandler(buffer, &slog.HandlerOptions{Level: slog.LevelDebug})), buffer
}
