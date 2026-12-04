package container

import (
	"context"
	"errors"
	"fmt"

	cerrdefs "github.com/containerd/errdefs"
)

// leftoverEngine is the Docker seam for removing labeled leftovers — the
// methods the unit tests fake, rather than the whole Docker surface.
type leftoverEngine interface {
	ListManagedContainers(ctx context.Context, labels map[string]string) ([]ManagedResource, error)
	RemoveContainer(ctx context.Context, containerID string) error
}

// removeLeftovers removes the containers that carry every given label. A
// failed removal does not skip the others, and a container that is already
// gone counts as removed, so a teardown racing this call cannot fail it.
func removeLeftovers(
	ctx context.Context, engine leftoverEngine, labels map[string]string,
) (removed int, err error) {
	containers, err := engine.ListManagedContainers(ctx, labels)
	if err != nil {
		return 0, fmt.Errorf("list containers: %w", err)
	}

	var errs []error

	for _, leftover := range containers {
		if err := engine.RemoveContainer(ctx, leftover.ID); err != nil && !cerrdefs.IsNotFound(err) {
			errs = append(errs, fmt.Errorf(
				"remove container %s of verification %s: %w", leftover.ID, leftover.VerificationID, err,
			))

			continue
		}

		removed++
	}

	return removed, errors.Join(errs...)
}

// removeAttemptLeftovers clears what an earlier attempt of the same
// verification left under these labels. A retry reuses the verification ID and
// so the container name, which a leftover container would otherwise keep taken.
func removeAttemptLeftovers(ctx context.Context, engine leftoverEngine, labels map[string]string) error {
	if _, err := removeLeftovers(ctx, engine, labels); err != nil {
		return fmt.Errorf("could not remove the leftovers of an earlier attempt: %w", err)
	}

	return nil
}

func agentLabels(agentID string) map[string]string {
	return map[string]string{LabelAgentID: agentID}
}

func attemptLabels(agentID, verificationID string) map[string]string {
	return map[string]string{LabelAgentID: agentID, LabelVerificationID: verificationID}
}
