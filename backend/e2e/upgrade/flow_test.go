//go:build linux

package upgrade

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"databasus-backend/e2e/upgrade/upgradecheck"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

const (
	instancePublishedPort = "4005/tcp"
	instanceDataPath      = "/databasus-data"
	cleanupTimeout        = 2 * time.Minute
	// Removing the containers, network and volume in sequence can take more than two minutes
	// while other suites share the Docker daemon.
	installationCleanupTimeout = 5 * time.Minute
	// startupLimit matches the limit of the testcontainers start-up waits. An upgraded instance also
	// runs its migrations during this wait, which can take longer than an ordinary wait's limit.
	startupLimit = 5 * time.Minute
)

var errInstanceExited = errors.New("the instance exited during start-up")

type upgradeSpec struct {
	previousImage           string
	currentImage            string
	shouldCheckAgentUpgrade bool
	// currentEntrypoint replaces the entrypoint of the current image when set, so a test can make
	// the current instance fail at start-up.
	currentEntrypoint []string
}

// runUpgrade upgrades an instance of the previous image with data to the current image and checks
// the data and a restore of its backup. It returns an error instead of failing the test, so a test
// can drive it into a failure on purpose. It removes everything it created before it returns, and
// it returns the names it generated, so a caller can check that nothing remains.
func runUpgrade(t *testing.T, spec upgradeSpec) (resources upgradeResources, err error) {
	t.Helper()

	resources, err = newUpgradeResources()
	if err != nil {
		return resources, err
	}

	docker, err := newDockerHost()
	if err != nil {
		return resources, err
	}
	defer docker.Close()

	defer func() {
		cleanupCtx, cancelCleanup := context.WithTimeout(context.WithoutCancel(t.Context()), installationCleanupTimeout)
		defer cancelCleanup()

		err = errors.Join(err, docker.removeResources(cleanupCtx, resources))
	}()

	err = runUpgradeSteps(t, docker, spec, resources)

	return resources, err
}

func runUpgradeSteps(t *testing.T, docker *dockerHost, spec upgradeSpec, resources upgradeResources) error {
	t.Helper()

	ctx := t.Context()

	err := docker.CreateNetwork(ctx, resources.networkName)
	if err != nil {
		return err
	}

	err = docker.CreateVolume(ctx, resources.volumeName)
	if err != nil {
		return err
	}

	sourceHostPort, err := prepareSourceServer(t, docker, resources)
	if err != nil {
		return err
	}

	err = prepareEngineSources(t, docker, resources)
	if err != nil {
		return err
	}

	writtenData, err := writeThroughPreviousRelease(t, docker, spec, resources, sourceHostPort)
	if err != nil {
		return err
	}

	err = addRowAfterBackup(ctx, sourceHostPort)
	if err != nil {
		return err
	}

	err = docker.StopContainer(ctx, resources.previousContainerName)
	if err != nil {
		return err
	}

	return checkThroughCurrentCode(t, docker, spec, resources, writtenData, sourceHostPort)
}

func prepareSourceServer(t *testing.T, docker *dockerHost, resources upgradeResources) (int, error) {
	t.Helper()

	err := startSourceServer(t.Context(), docker, resources)
	if err != nil {
		return 0, err
	}

	var sourceHostPort int

	err = testwait.Within(startupLimit).
		Poll(t, "the source server to accept connections", func(ctx context.Context) error {
			state, stateErr := docker.GetContainerState(ctx, resources.sourceContainerName, sourcePublishedPort)
			if stateErr != nil {
				return stateErr
			}

			if !state.IsRunning {
				return fmt.Errorf("container %s is not running", resources.sourceContainerName)
			}

			connection, connectErr := connectToSourceDatabase(ctx, state.HostPort, sourceDatabaseName)
			if connectErr != nil {
				return connectErr
			}

			sourceHostPort = state.HostPort

			return connection.Close(ctx)
		})
	if err != nil {
		return 0, docker.WithLogTail(t.Context(), resources.sourceContainerName, err)
	}

	err = fillSourceDatabase(t.Context(), sourceHostPort)
	if err != nil {
		return 0, err
	}

	return sourceHostPort, nil
}

func writeThroughPreviousRelease(
	t *testing.T,
	docker *dockerHost,
	spec upgradeSpec,
	resources upgradeResources,
	sourceHostPort int,
) (writtenUpgradeData, error) {
	t.Helper()

	previousAPI, err := startInstance(t, docker, containers.RunSpec{
		Name:          resources.previousContainerName,
		Image:         spec.previousImage,
		Entrypoint:    nil,
		Env:           nil,
		Mount:         resources.volumeName + ":" + instanceDataPath,
		NetworkName:   resources.networkName,
		NetworkAlias:  resources.previousContainerName,
		PublishedPort: instancePublishedPort,
	})
	if err != nil {
		return writtenUpgradeData{}, err
	}

	writtenData, err := writeUpgradeData(t, previousAPI, sourceHostPort)
	if err != nil {
		return writtenUpgradeData{}, docker.WithLogTail(t.Context(), resources.previousContainerName,
			fmt.Errorf("write through the previous release: %w", err))
	}

	err = writePreviousPhysicalHistory(
		t.Context(), docker, resources.previousContainerName, writtenData.physicalDatabaseID,
	)
	if err != nil {
		return writtenUpgradeData{}, err
	}

	return writtenData, nil
}

func checkThroughCurrentCode(
	t *testing.T,
	docker *dockerHost,
	spec upgradeSpec,
	resources upgradeResources,
	writtenData writtenUpgradeData,
	sourceHostPort int,
) error {
	t.Helper()

	ctx := t.Context()

	currentAPI, err := startInstance(t, docker, containers.RunSpec{
		Name:          resources.currentContainerName,
		Image:         spec.currentImage,
		Entrypoint:    spec.currentEntrypoint,
		Env:           nil,
		Mount:         resources.volumeName + ":" + instanceDataPath,
		NetworkName:   resources.networkName,
		NetworkAlias:  resources.currentContainerName,
		PublishedPort: instancePublishedPort,
	})
	if err != nil {
		return err
	}

	requireImageAdmins(t, docker, resources.currentContainerName)
	err = checkPreviousSessionRefused(ctx, currentAPI, writtenData.previousSessionToken)
	if err != nil {
		return docker.WithLogTail(ctx, resources.currentContainerName, err)
	}

	listedItems, err := readUpgradeData(ctx, currentAPI)
	if err != nil {
		return docker.WithLogTail(ctx, resources.currentContainerName, err)
	}

	verificationItems, err := readVerificationItems(ctx, currentAPI, verificationReferences{
		databaseID: writtenData.databaseIDs[databaseName], verificationID: writtenData.verificationID,
	})
	if err != nil {
		return docker.WithLogTail(ctx, resources.currentContainerName, err)
	}
	listedItems = append(listedItems, verificationItems...)

	healthcheckItems, err := readHealthcheckItems(ctx, currentAPI, writtenData.databaseIDs[databaseName])
	if err != nil {
		return docker.WithLogTail(ctx, resources.currentContainerName, err)
	}
	listedItems = append(listedItems, healthcheckItems...)

	instanceBackupItems, err := readInstanceBackupItems(ctx, currentAPI)
	if err != nil {
		return docker.WithLogTail(ctx, resources.currentContainerName, err)
	}
	listedItems = append(listedItems, instanceBackupItems...)

	err = upgradecheck.Compare(writtenData.items, listedItems)
	if err != nil {
		return err
	}

	err = checkPhysicalBackup(ctx, currentAPI, writtenData)
	if err != nil {
		return docker.WithLogTail(ctx, resources.currentContainerName, err)
	}

	err = checkPhysicalBackupCopies(ctx, docker, resources.currentContainerName, writtenData.physicalDatabaseID)
	if err != nil {
		return docker.WithLogTail(ctx, resources.currentContainerName, err)
	}

	err = checkStoredCredentials(ctx, currentAPI, writtenData.databaseIDs)
	if err != nil {
		return docker.WithLogTail(ctx, resources.currentContainerName, err)
	}

	err = checkInstanceNotRecovered(ctx, currentAPI)
	if err != nil {
		return docker.WithLogTail(ctx, resources.currentContainerName, err)
	}

	err = createRestoredDatabase(ctx, sourceHostPort)
	if err != nil {
		return err
	}

	err = restoreBackup(t, currentAPI, writtenData.backupID)
	if err != nil {
		return docker.WithLogTail(ctx, resources.currentContainerName, err)
	}

	if err := checkRestoredRows(ctx, sourceHostPort); err != nil {
		return err
	}

	if spec.shouldCheckAgentUpgrade {
		checkReleasedAgentUpgrade(
			t,
			releasedAgentUpgradeSpec{
				docker:       docker,
				api:          currentAPI,
				currentImage: spec.currentImage,
				upgradeData:  writtenData,
			},
		)
	}

	return nil
}

// startInstance starts a Databasus container and waits until it answers its health check. When it
// stops during start-up or never answers, the error carries the end of its log.
func startInstance(t *testing.T, docker *dockerHost, spec containers.RunSpec) (*apiClient, error) {
	t.Helper()

	err := docker.StartContainer(t.Context(), spec)
	if err != nil {
		return nil, err
	}

	var (
		hasExited bool
		hostPort  int
	)

	err = testwait.Within(startupLimit).
		Poll(t, "instance "+spec.Name+" to answer its health check", func(ctx context.Context) error {
			state, stateErr := docker.GetContainerState(ctx, spec.Name, instancePublishedPort)
			if stateErr != nil {
				return stateErr
			}

			if !state.IsRunning {
				hasExited = true

				return nil
			}

			hostPort = state.HostPort

			return newAPIClient(hostPort).get(ctx, "/system/health", nil)
		})
	if err != nil {
		return nil, docker.WithLogTail(t.Context(), spec.Name, err)
	}

	if hasExited {
		return nil, docker.WithLogTail(t.Context(), spec.Name,
			fmt.Errorf("%w: %s from %s", errInstanceExited, spec.Name, spec.Image))
	}

	return newAPIClient(hostPort), nil
}
