package e2e_test

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"testing"

	"github.com/distribution/reference"
	"github.com/google/uuid"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	agent_container "databasus-backend/internal/agent/container"
	"databasus-backend/internal/app/apptest"
	"databasus-backend/internal/app/apptest/enginetest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

func TestRestoreContainer(t *testing.T) {
	t.Parallel()

	t.Run("runs the pinned server version without root or capabilities when restoring a backup", func(t *testing.T) {
		t.Parallel()

		endpoint := containers.StartPostgres(t, "postgres:18")
		team := enginetest.NewTeam(t, apptest.WithAgentBinariesDir(currentBinaryDirectory))
		database := team.CreateDatabase(t, seedSource(t, endpoint, false))
		backup := team.BackUp(t, database.Id, apiclient.BackupEncryptionENCRYPTED)

		credentials := team.App.CreateVerificationAgent(t, team.Admin)
		engine := newEngine(t, credentials.Agent.ID)
		gate := newGateway(t, team.App.URL, gatewayOptions{isStreamHeld: true})
		agent := newAgentProcess(t, currentBinaryDirectory)
		agentImage := agent.provideVerificationImage(t, engine, "18")
		verificationID := team.App.EnqueueVerification(t, team.Owner, backup.Id)
		agent.start(t, gate.url, credentials)
		agent.getPID(t)

		restoreContainer := waitForHeldRestoreContainer(t, heldRestore{
			team:           team,
			engine:         engine,
			gate:           gate,
			agentID:        credentials.Agent.ID,
			verificationID: verificationID,
		})
		restoreContainerID := restoreContainer.ID

		assertSameImageName(t, agentImage, restoreContainer.Image)
		restoreServerVersion := runInContainer(t, engine, restoreContainerID, "postgres", "--version")
		assert.Contains(t, restoreServerVersion, "(PostgreSQL) "+getPinnedPostgresVersion(t, "18")+" ")
		status := readContainerStatus(t, engine, restoreContainerID)

		var hasUID, hasCapabilities bool
		for line := range strings.SplitSeq(status, "\n") {
			fields := strings.Fields(line)
			if strings.HasPrefix(line, "Uid:") {
				require.Len(t, fields, 5)
				for _, uid := range fields[1:] {
					assert.NotEqual(t, "0", uid)
				}
				hasUID = true
			}
			if strings.HasPrefix(line, "CapBnd:") {
				require.Len(t, fields, 2)
				assert.Equal(t, "0000000000000000", fields[1])
				hasCapabilities = true
			}
		}

		require.True(t, hasUID)
		require.True(t, hasCapabilities)

		gate.releaseStream()
		requireCompleted(t, waitForVerification(t, team.App, team.Owner, verificationID))
		requireNoLeftovers(t, engine, credentials.Agent.ID)
	})

	t.Run("reaches neither the host nor outside addresses when restoring a backup", func(t *testing.T) {
		t.Parallel()

		endpoint := containers.StartPostgres(t, "postgres:18")
		team := enginetest.NewTeam(t, apptest.WithAgentBinariesDir(currentBinaryDirectory))
		database := team.CreateDatabase(t, seedSource(t, endpoint, false))
		backup := team.BackUp(t, database.Id, apiclient.BackupEncryptionENCRYPTED)

		credentials := team.App.CreateVerificationAgent(t, team.Admin)
		engine := newEngine(t, credentials.Agent.ID)
		gate := newGateway(t, team.App.URL, gatewayOptions{isStreamHeld: true})
		agent := newAgentProcess(t, currentBinaryDirectory)
		agent.provideVerificationImage(t, engine, "18")
		verificationID := team.App.EnqueueVerification(t, team.Owner, backup.Id)
		agent.start(t, gate.url, credentials)

		restoreContainerID := waitForHeldRestoreContainer(t, heldRestore{
			team:           team,
			engine:         engine,
			gate:           gate,
			agentID:        credentials.Agent.ID,
			verificationID: verificationID,
		}).ID

		restoreContainer, err := engine.ContainerInspect(
			t.Context(),
			restoreContainerID,
			client.ContainerInspectOptions{},
		)
		require.NoError(t, err)
		assert.Equal(t, "none", string(restoreContainer.Container.HostConfig.NetworkMode))
		assert.Empty(t, restoreContainer.Container.HostConfig.PortBindings)
		requireLoopbackOnly(t, engine, restoreContainerID)

		hostPort := listenOnEveryHostAddress(t)
		for _, address := range []string{
			net.JoinHostPort(getDefaultBridgeGateway(t, engine), hostPort),
			net.JoinHostPort(getNonLoopbackHostAddress(t), hostPort),
			"169.254.169.254:80",
		} {
			assert.False(t, canConnectFromContainer(t, engine, restoreContainerID, address),
				"the restore container must not reach %s", address)
		}

		agentNetworks, err := engine.NetworkList(
			t.Context(),
			client.NetworkListOptions{Filters: agentFilter(credentials.Agent.ID)},
		)
		require.NoError(t, err)
		assert.Empty(t, agentNetworks.Items, "the agent creates no network for a verification")

		gate.releaseStream()
		requireCompleted(t, waitForVerification(t, team.App, team.Owner, verificationID))
		requireNoLeftovers(t, engine, credentials.Agent.ID)
	})
}

func requireLoopbackOnly(t *testing.T, engine *client.Client, containerID string) {
	t.Helper()

	// Linux can create disabled fallback tunnels in every network namespace, even with Docker's
	// network set to none. A tunnel that is up, or any other device, breaks isolation.
	tunnelTypes := map[string]int{"tunl0": unix.ARPHRD_TUNNEL, "ip6tnl0": unix.ARPHRD_TUNNEL6}
	interfaces := strings.Fields(runInContainer(t, engine, containerID, "ls", "/sys/class/net"))
	require.Contains(t, interfaces, "lo")
	for _, name := range interfaces {
		if name == "lo" {
			continue
		}

		tunnelType, isTunnel := tunnelTypes[name]
		require.True(t, isTunnel, "unexpected network interface %s", name)
		path := "/sys/class/net/" + name
		properties := strings.Fields(runInContainer(t, engine, containerID, "cat", path+"/type", path+"/flags"))
		require.Len(t, properties, 2)
		require.Equal(t, strconv.Itoa(tunnelType), properties[0])

		flags, err := strconv.ParseUint(properties[1], 0, 32)
		require.NoError(t, err)
		require.Zero(t, flags&unix.IFF_UP, "tunnel %s is up", name)
	}
}

type heldRestore struct {
	team           enginetest.Team
	engine         *client.Client
	gate           *gateway
	agentID        uuid.UUID
	verificationID uuid.UUID
}

// waitForHeldRestoreContainer waits until the agent asks for the backup stream the gateway holds,
// which happens after the restore container is ready, and returns that container.
func waitForHeldRestoreContainer(t *testing.T, held heldRestore) container.Summary {
	t.Helper()

	testwait.Until(
		t,
		"the agent requests the backup stream after starting its container",
		func(context.Context) error {
			select {
			case <-held.gate.streamRequested:
				return nil
			default:
			}

			// A verification that ended without its container never requests the stream, so
			// waiting further would last until the timeout.
			verification := held.team.App.GetVerification(t, held.team.Owner, held.verificationID)
			if verification.Status == "COMPLETED" || verification.Status == "FAILED" {
				require.FailNow(
					t,
					"the verification ended before requesting the stream",
					fmt.Sprint(verification.FailMessage),
				)
			}

			return fmt.Errorf("the stream has not been requested")
		},
	)

	filters := agentFilter(held.agentID)
	filters.Add("label", agent_container.LabelVerificationID+"="+held.verificationID.String())
	instances, err := held.engine.ContainerList(t.Context(), client.ContainerListOptions{Filters: filters})
	require.NoError(t, err)
	require.Len(t, instances.Items, 1)

	return instances.Items[0]
}

// listenOnEveryHostAddress listens on all interfaces rather than on 127.0.0.1, so a container that
// had a network could connect to the host through its bridge gateway or its external address.
func listenOnEveryHostAddress(t *testing.T) string {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp4", "0.0.0.0:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	address, isTCPAddress := listener.Addr().(*net.TCPAddr)
	require.True(t, isTCPAddress)

	return strconv.Itoa(address.Port)
}

func getDefaultBridgeGateway(t *testing.T, engine *client.Client) string {
	t.Helper()

	bridge, err := engine.NetworkInspect(t.Context(), "bridge", client.NetworkInspectOptions{})
	require.NoError(t, err)
	require.NotEmpty(t, bridge.Network.IPAM.Config)

	return bridge.Network.IPAM.Config[0].Gateway.String()
}

func getNonLoopbackHostAddress(t *testing.T) string {
	t.Helper()

	addresses, err := net.InterfaceAddrs()
	require.NoError(t, err)

	for _, address := range addresses {
		ipNetwork, isIPNetwork := address.(*net.IPNet)
		if isIPNetwork && !ipNetwork.IP.IsLoopback() && ipNetwork.IP.To4() != nil {
			return ipNetwork.IP.String()
		}
	}

	require.FailNow(t, "the test host has no non-loopback IPv4 address")

	return ""
}

func canConnectFromContainer(t *testing.T, engine *client.Client, containerID, address string) bool {
	t.Helper()

	host, port, err := net.SplitHostPort(address)
	require.NoError(t, err)

	exitCode := getContainerCommandExitCode(t, engine, containerID,
		"timeout", "5", "bash", "-c", `exec 3<>"/dev/tcp/$1/$2"`, "connect", host, port)

	return exitCode == 0
}

// Docker lists a container's image under the name it was started with, while Podman lists the fully
// qualified name, so the names are compared in their normalized form.
func assertSameImageName(t *testing.T, agentImage, containerImage string) {
	t.Helper()

	agentImageName, err := reference.ParseNormalizedNamed(agentImage)
	require.NoError(t, err)
	containerImageName, err := reference.ParseNormalizedNamed(containerImage)
	require.NoError(t, err)

	assert.Equal(t, agentImageName.String(), containerImageName.String())
}
