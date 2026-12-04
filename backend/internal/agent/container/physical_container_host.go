package container

import (
	"context"
	"fmt"
)

// physicalContainerHost starts idle containers of one physical verification attempt on the
// manager's Docker engine.
type physicalContainerHost struct {
	manager *Manager
	request SpawnRequest
	labels  map[string]string
}

func (h physicalContainerHost) EnsureImage(ctx context.Context, ref string) error {
	return h.manager.engine.EnsureImage(ctx, ref)
}

func (h physicalContainerHost) PullImage(ctx context.Context, ref string) error {
	return h.manager.engine.PullImage(ctx, ref)
}

func (h physicalContainerHost) StartIdleContainer(ctx context.Context, image string) (*PostgresContainer, error) {
	if err := removeAttemptLeftovers(ctx, h.manager.engine, h.labels); err != nil {
		return nil, err
	}

	spec := h.manager.buildSpec(spawnPlan{
		verificationID: h.request.VerificationID,
		image:          image,
		password:       "",
		cpuPerJob:      h.request.CPUPerJob,
		ramMbPerJob:    h.request.RAMMbPerJob,
		labels:         h.labels,
		isIdle:         true,
	})

	containerID, err := h.manager.engine.CreateContainer(ctx, spec)
	if err != nil {
		return nil, fmt.Errorf("create container: %w", err)
	}

	jobContainer := &PostgresContainer{engine: h.manager.engine, id: containerID, password: "", log: h.manager.log}

	if err := h.manager.engine.StartContainer(ctx, containerID); err != nil {
		_ = jobContainer.Terminate(ctx)

		return nil, fmt.Errorf("start container: %w", err)
	}

	return jobContainer, nil
}
