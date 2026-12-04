package container

import (
	"context"
	"fmt"
	"io"

	"databasus-backend/internal/agent/containerexec"
)

// getIdleContainerCmd keeps a physical verification's container running without a server: the
// official entrypoint execs any command other than "postgres" as it is, so no initdb runs, and
// the agent starts the restored cluster itself.
func getIdleContainerCmd() []string {
	return []string{"sleep", "infinity"}
}

type physicalImageHost[C toolProbedContainer] interface {
	EnsureImage(ctx context.Context, ref string) error
	PullImage(ctx context.Context, ref string) error
	StartIdleContainer(ctx context.Context, image string) (C, error)
}

type toolProbedContainer interface {
	Exec(ctx context.Context, cmd []string, stdin io.Reader, env []string) (containerexec.Result, error)
	Terminate(ctx context.Context) error
}

// physicalImageForJob has no fallback to the official PostgreSQL image: a physical verification
// unpacks zstd-compressed backups and WAL, and that image has no zstd.
func physicalImageForJob(request jobImageRequest) (string, error) {
	image, err := pinnedImage(request.engineImageRepo, request)
	if err != nil {
		return "", err
	}

	if isOfficialPostgresRepository(request.engineImageRepo) {
		return "", fmt.Errorf(
			"a physical verification cannot run in %s: the official PostgreSQL image has no zstd; "+
				"configure the Databasus verification image repository", image,
		)
	}

	return image, nil
}

// startPhysicalContainer starts an idle container of the image and checks that it has zstd. A
// host may hold a copy of the tag built before the image gained zstd, and EnsureImage keeps a
// local image as it is, so a copy without zstd is pulled again once.
func startPhysicalContainer[C toolProbedContainer](
	ctx context.Context, host physicalImageHost[C], image string,
) (C, error) {
	var noContainer C

	if err := host.EnsureImage(ctx, image); err != nil {
		return noContainer, fmt.Errorf("verification image %s is unavailable: %w", image, err)
	}

	jobContainer, hasZstd, err := startAndProbeZstd(ctx, host, image)
	if err != nil || hasZstd {
		return jobContainer, err
	}

	if err := host.PullImage(ctx, image); err != nil {
		return noContainer, fmt.Errorf("verification image %s has no zstd, and pulling it again failed: %w", image, err)
	}

	jobContainer, hasZstd, err = startAndProbeZstd(ctx, host, image)
	if err != nil || hasZstd {
		return jobContainer, err
	}

	return noContainer, fmt.Errorf(
		"verification image %s has no zstd, which a physical verification needs to unpack backups and WAL",
		image,
	)
}

// startAndProbeZstd returns the started container only when it has zstd; otherwise it removes it.
func startAndProbeZstd[C toolProbedContainer](
	ctx context.Context, host physicalImageHost[C], image string,
) (C, bool, error) {
	var noContainer C

	jobContainer, err := host.StartIdleContainer(ctx, image)
	if err != nil {
		return noContainer, false, err
	}

	probe, err := jobContainer.Exec(ctx, []string{"zstd", "--version"}, nil, nil)
	if err != nil {
		_ = jobContainer.Terminate(ctx)

		return noContainer, false, fmt.Errorf("check zstd in %s: %w", image, err)
	}

	if probe.ExitCode != 0 {
		_ = jobContainer.Terminate(ctx)

		return noContainer, false, nil
	}

	return jobContainer, true, nil
}
