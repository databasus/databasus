//go:build linux

package e2e_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"testing"
	"testing/iotest"
	"time"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/google/uuid"
	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/require"

	agent_container "databasus-backend/internal/agent/container"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

func TestDockerEngineExec(t *testing.T) {
	if host := getEngineHost(); host != "" {
		t.Setenv("DOCKER_HOST", host)
	}

	agentID := uuid.New()
	id := createStrayContainer(t, newEngine(t, agentID), agentID)
	engine, err := agent_container.NewDockerEngine(slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	cmd := []string{"sh", "-c", "echo 'No space left on device' >&2; exit 1"}

	execution, err := engine.Exec(t.Context(), id, cmd, iotest.ErrReader(io.ErrClosedPipe), nil)

	require.ErrorIs(t, err, io.ErrClosedPipe)
	require.Contains(t, execution.Stderr, "No space left on device")
}

func newEngine(t *testing.T, agentID uuid.UUID) *client.Client {
	t.Helper()
	options := []client.Opt{client.FromEnv}
	if host := getEngineHost(); host != "" {
		options = append(options, client.WithHost(host))
	}

	engine, err := client.New(options...)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, engine.Close()) })
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Minute)
		defer cancel()

		containers, err := engine.ContainerList(
			ctx,
			client.ContainerListOptions{All: true, Filters: agentFilter(agentID)},
		)
		require.NoError(t, err)
		for _, instance := range containers.Items {
			_, err := engine.ContainerRemove(
				ctx,
				instance.ID,
				client.ContainerRemoveOptions{Force: true, RemoveVolumes: true},
			)
			if cerrdefs.IsConflict(err) {
				removal := engine.ContainerWait(ctx, instance.ID, client.ContainerWaitOptions{
					Condition: container.WaitConditionRemoved,
				})
				select {
				case <-removal.Result:
				case waitErr := <-removal.Error:
					requireRemovedOrGone(t, waitErr)
				}
				_, err = engine.ContainerInspect(ctx, instance.ID, client.ContainerInspectOptions{})
				require.True(
					t,
					cerrdefs.IsNotFound(err),
					"container %s still present after removal: %v",
					instance.ID,
					err,
				)
				continue
			}
			requireRemovedOrGone(t, err)
		}

		networks, err := engine.NetworkList(ctx, client.NetworkListOptions{Filters: agentFilter(agentID)})
		require.NoError(t, err)
		for _, network := range networks.Items {
			_, err := engine.NetworkRemove(ctx, network.ID, client.NetworkRemoveOptions{})
			requireRemovedOrGone(t, err)
		}
	})

	return engine
}

// requireRemovedOrGone accepts a resource the agent removed itself between the listing and the
// removal: an agent that is still stopping when the test ends cleans up its own job resources.
func requireRemovedOrGone(t *testing.T, err error) {
	t.Helper()

	if cerrdefs.IsNotFound(err) {
		return
	}

	require.NoError(t, err)
}

func agentFilter(agentID uuid.UUID) client.Filters {
	filters := make(client.Filters)
	filters.Add("label", agent_container.LabelAgentID+"="+agentID.String())
	return filters
}

func requireNoLeftovers(t *testing.T, engine *client.Client, agentID uuid.UUID) {
	t.Helper()
	testwait.Until(t, "the agent removes its containers", func(ctx context.Context) error {
		containers, err := engine.ContainerList(
			ctx,
			client.ContainerListOptions{All: true, Filters: agentFilter(agentID)},
		)
		if err != nil {
			return err
		}
		if len(containers.Items) > 0 {
			return fmt.Errorf("%d containers remain", len(containers.Items))
		}
		return nil
	})
}

// createNetwork leaves a network the way an earlier agent release left the network of a verification
// attempt.
func createNetwork(t *testing.T, engine *client.Client, agentID, verificationID uuid.UUID) string {
	t.Helper()

	return createBridgeNetwork(t, engine, "databasus-verif-"+verificationID.String(), map[string]string{
		agent_container.LabelAgentID:        agentID.String(),
		agent_container.LabelVerificationID: verificationID.String(),
	})
}

func createUnlabeledNetwork(t *testing.T, engine *client.Client) string {
	t.Helper()

	networkID := createBridgeNetwork(t, engine, "databasus-unrelated-"+uuid.NewString(), nil)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Minute)
		defer cancel()

		_, err := engine.NetworkRemove(ctx, networkID, client.NetworkRemoveOptions{})
		requireRemovedOrGone(t, err)
	})

	return networkID
}

func createBridgeNetwork(t *testing.T, engine *client.Client, name string, labels map[string]string) string {
	t.Helper()
	var networkID string

	err := containers.WithFreeSubnet(t.Context(), func(ipam *network.IPAM) error {
		created, err := engine.NetworkCreate(
			t.Context(),
			name,
			client.NetworkCreateOptions{Driver: "bridge", IPAM: ipam, Labels: labels},
		)
		networkID = created.ID

		return err
	})
	require.NoError(t, err)

	return networkID
}

func readContainerStatus(t *testing.T, engine *client.Client, containerID string) string {
	t.Helper()

	return runInContainer(t, engine, containerID, "cat", "/proc/1/status")
}

func runInContainer(t *testing.T, engine *client.Client, containerID string, command ...string) string {
	t.Helper()

	output, exitCode := execInContainer(t, engine, containerID, command)
	require.Zero(t, exitCode, output)

	return output
}

func getContainerCommandExitCode(t *testing.T, engine *client.Client, containerID string, command ...string) int {
	t.Helper()

	_, exitCode := execInContainer(t, engine, containerID, command)

	return exitCode
}

func execInContainer(t *testing.T, engine *client.Client, containerID string, command []string) (string, int) {
	t.Helper()
	execution, err := engine.ExecCreate(
		t.Context(),
		containerID,
		client.ExecCreateOptions{Cmd: command, AttachStdout: true, AttachStderr: true},
	)
	require.NoError(t, err)

	attached, err := engine.ExecAttach(t.Context(), execution.ID, client.ExecAttachOptions{})
	require.NoError(t, err)
	defer attached.Close()

	var contents bytes.Buffer
	_, err = stdcopy.StdCopy(&contents, &contents, attached.Reader)
	require.NoError(t, err)

	inspection, err := engine.ExecInspect(t.Context(), execution.ID, client.ExecInspectOptions{})
	require.NoError(t, err)

	return contents.String(), inspection.ExitCode
}

func createStrayContainer(t *testing.T, engine *client.Client, agentID uuid.UUID) string {
	t.Helper()

	return startSleepingContainer(
		t, engine, "databasus-stray-"+uuid.NewString(),
		map[string]string{agent_container.LabelAgentID: agentID.String()},
	)
}

// createLeftoverAttemptContainer leaves a container under the name and labels an earlier attempt of
// the verification would have, so the next attempt cannot create its own until it removes this one.
func createLeftoverAttemptContainer(t *testing.T, engine *client.Client, agentID, verificationID uuid.UUID) string {
	t.Helper()

	return startSleepingContainer(t, engine, "databasus-verif-"+verificationID.String(), map[string]string{
		agent_container.LabelAgentID:        agentID.String(),
		agent_container.LabelVerificationID: verificationID.String(),
	})
}

func startSleepingContainer(t *testing.T, engine *client.Client, name string, labels map[string]string) string {
	t.Helper()
	strayImage := getLocalImageID(t, engine, getPinnedVerificationImage(t, "18"))

	instance, err := engine.ContainerCreate(
		t.Context(),
		client.ContainerCreateOptions{
			Config: &container.Config{
				Image:  strayImage,
				Cmd:    []string{"sleep", "600"},
				Labels: labels,
			},
			Name: name,
		},
	)
	require.NoError(t, err)
	_, err = engine.ContainerStart(t.Context(), instance.ID, client.ContainerStartOptions{})
	require.NoError(t, err)
	return instance.ID
}

func getEngineHost() string {
	//nolint:forbidigo // The test task selects the agent engine independently of the application's configuration.
	return os.Getenv("DATABASUS_AGENT_E2E_ENGINE_HOST")
}
