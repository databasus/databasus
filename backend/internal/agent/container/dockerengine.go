// Package container owns the ephemeral Postgres container lifecycle. Every
// Docker-SDK call is confined to this file; the Manager builds a hardened
// SpawnSpec (unit-tested) that this file translates 1:1 to Docker.
package container

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/distribution/reference"
	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/system"
	"github.com/moby/moby/client"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/lib/background"
)

const (
	// LabelVerificationID / LabelAgentID tag every container so the startup
	// purge can remove this agent's leftovers by agent ID, and a retried attempt
	// can remove those of its verification by both labels
	LabelVerificationID = "databasus.verification.verification_id"
	LabelAgentID        = "databasus.verification.agent_id"

	containerPidsLimit = 512

	// pgInternalPort is the Postgres port on the container's loopback; nothing
	// publishes it to the host.
	pgInternalPort = 5432

	// networkModeNone leaves the container only its loopback interface.
	networkModeNone = "none"
)

type DockerEngine struct {
	cli *client.Client
	log *slog.Logger
}

func NewDockerEngine(log *slog.Logger) (*DockerEngine, error) {
	cli, err := client.New(client.FromEnv)
	if err != nil {
		return nil, fmt.Errorf("create docker client: %w", err)
	}

	return &DockerEngine{cli: cli, log: log}, nil
}

func (e *DockerEngine) Ping(ctx context.Context) error {
	_, err := e.cli.Ping(ctx, client.PingOptions{})
	return err
}

func (e *DockerEngine) GetHostCapabilities(ctx context.Context) (HostCapabilities, error) {
	result, err := e.cli.Info(ctx, client.InfoOptions{})
	if err != nil {
		return HostCapabilities{}, err
	}

	return toHostCapabilities(result.Info), nil
}

// toHostCapabilities requires both CFS flags because that is the daemon's own
// condition for accepting NanoCPUs; older daemons track them separately.
func toHostCapabilities(info system.Info) HostCapabilities {
	isUserNSRemapEnabled := slices.ContainsFunc(info.SecurityOptions, func(opt string) bool {
		return strings.Contains(opt, "name=userns")
	})

	return HostCapabilities{
		IsUserNSRemapEnabled: isUserNSRemapEnabled,
		IsCPULimitSupported:  info.CPUCfsPeriod && info.CPUCfsQuota,
	}
}

func (e *DockerEngine) EnsureImage(ctx context.Context, ref string) error {
	if _, err := e.cli.ImageInspect(ctx, ref); err == nil {
		return nil
	}

	return e.PullImage(ctx, ref)
}

// PullImage pulls the reference even when a local image already holds it, so the tag moves to
// what the registry publishes now. A registry refusal can arrive inside the progress stream after
// the request succeeded, so the stream is read to its end for errors.
func (e *DockerEngine) PullImage(ctx context.Context, ref string) error {
	pull, err := e.cli.ImagePull(ctx, ref, client.ImagePullOptions{})
	if err != nil {
		return fmt.Errorf("image pull: %w", err)
	}

	if err := pull.Wait(ctx); err != nil {
		return fmt.Errorf("image pull: %w", err)
	}

	return nil
}

func (e *DockerEngine) GetImageID(ctx context.Context, ref string) (string, bool, error) {
	inspected, err := e.cli.ImageInspect(ctx, ref)
	if cerrdefs.IsNotFound(err) {
		return "", false, nil
	}

	if err != nil {
		return "", false, fmt.Errorf("inspect image %s: %w", ref, err)
	}

	return inspected.ID, true, nil
}

// RemoveUntaggedImage removes an image by its ID only when no tag points to it any more. Docker
// would otherwise remove an image's last remaining tag along with it, and that tag may belong to
// the host's owner. Removal is never forced, so Docker refuses while a container uses the image.
func (e *DockerEngine) RemoveUntaggedImage(ctx context.Context, imageID string) error {
	inspected, err := e.cli.ImageInspect(ctx, imageID)
	if err != nil {
		return fmt.Errorf("inspect image %s: %w", imageID, err)
	}

	if len(inspected.RepoTags) > 0 {
		return fmt.Errorf("%w: %s", ErrImageStillTagged, strings.Join(inspected.RepoTags, ", "))
	}

	return e.RemoveImageTag(ctx, imageID)
}

// ListImageTags returns the local tags of one repository. Docker's reference
// filter also returns an image whose other tag belongs to the repository, so
// every tag is matched against the repository again.
func (e *DockerEngine) ListImageTags(ctx context.Context, repository string) ([]ImageTag, error) {
	filters := make(client.Filters)
	filters.Add("reference", repository)

	listed, err := e.cli.ImageList(ctx, client.ImageListOptions{Filters: filters})
	if err != nil {
		return nil, fmt.Errorf("list images: %w", err)
	}

	var repositoryTags []ImageTag
	for _, listedImage := range listed.Items {
		for _, repoTag := range listedImage.RepoTags {
			named, err := reference.ParseNormalizedNamed(repoTag)
			if err != nil {
				continue
			}

			tagged, isTagged := named.(reference.NamedTagged)
			if !isTagged || !isSameImageRepository(named.Name(), repository) {
				continue
			}

			repositoryTags = append(repositoryTags, ImageTag{Reference: repoTag, Tag: tagged.Tag()})
		}
	}

	return repositoryTags, nil
}

// RemoveImageTag removes one tag without force: Docker refuses while a
// container uses the image, and an image with other tags only loses this one.
func (e *DockerEngine) RemoveImageTag(ctx context.Context, imageReference string) error {
	_, err := e.cli.ImageRemove(ctx, imageReference, client.ImageRemoveOptions{
		Platforms:     nil,
		Force:         false,
		PruneChildren: true,
	})
	if err != nil {
		return fmt.Errorf("remove image %s: %w", imageReference, err)
	}

	return nil
}

func (e *DockerEngine) CreateContainer(ctx context.Context, spec SpawnSpec) (string, error) {
	config, hostConfig := toContainerConfigs(spec)

	resp, err := e.cli.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config:     config,
		HostConfig: hostConfig,
		Name:       spec.Name,
	})
	if err != nil {
		return "", err
	}

	return resp.ID, nil
}

// toContainerConfigs is the 1:1 translation of a SpawnSpec into the engine's
// create request; a unit test pins the hardening it carries.
func toContainerConfigs(spec SpawnSpec) (*container.Config, *container.HostConfig) {
	capDrop := []string{}
	if spec.CapDropAll {
		capDrop = append(capDrop, "ALL")
	}

	var pidsLimit *int64
	if spec.PidsLimit > 0 {
		limit := spec.PidsLimit
		pidsLimit = &limit
	}

	var networkMode container.NetworkMode
	if spec.IsNetworkDisabled {
		networkMode = networkModeNone
	}

	hostConfig := &container.HostConfig{
		CapDrop:        capDrop,
		ReadonlyRootfs: spec.ReadonlyRootfs,
		NetworkMode:    networkMode,
		NanoCPUs:       spec.NanoCPUs,
		Memory:         spec.MemoryBytes,
		PidsLimit:      pidsLimit,
	}

	config := &container.Config{
		Image:  spec.Image,
		User:   spec.User,
		Cmd:    spec.Cmd,
		Env:    spec.Env,
		Labels: spec.Labels,
	}

	return config, hostConfig
}

func (e *DockerEngine) StartContainer(ctx context.Context, containerID string) error {
	_, err := e.cli.ContainerStart(ctx, containerID, client.ContainerStartOptions{})
	return err
}

func (e *DockerEngine) Exec(
	ctx context.Context,
	containerID string,
	cmd []string,
	stdin io.Reader,
	env []string,
) (containerexec.Result, error) {
	created, err := e.cli.ExecCreate(ctx, containerID, toExecOptions(cmd, env, stdin != nil))
	if err != nil {
		return containerexec.Result{}, fmt.Errorf("exec create: %w", err)
	}

	attached, err := e.cli.ExecAttach(ctx, created.ID, client.ExecAttachOptions{})
	if err != nil {
		return containerexec.Result{}, fmt.Errorf("exec attach: %w", err)
	}
	defer attached.Close()

	// The hijacked conn's Read/Write are not ctx-aware: a container that wedges
	// while consuming stdin (or producing output) would otherwise hang Exec
	// indefinitely, defeating jobCtx/heartbeat-abort. Closing it on cancellation
	// unblocks the in-flight copy; the deferred Close above is then a harmless
	// second close.
	stopOnCancel := context.AfterFunc(ctx, func() { attached.Close() })
	defer stopOnCancel()

	var copyErr chan error
	if stdin != nil {
		copyErr = make(chan error, 1)
		group := background.New(background.Deps{Logger: e.log})

		group.Go(ctx, "container_exec_stdin", func(ctx context.Context) error {
			err := background.RunRecovering(ctx, func(context.Context) error {
				_, err := io.Copy(attached.Conn, stdin)
				return err
			})
			_ = attached.CloseWrite()
			copyErr <- err
			return err
		})
	}

	var stdout, stderr bytes.Buffer
	_, streamErr := stdcopy.StdCopy(&stdout, &stderr, attached.Reader)

	if copyErr != nil {
		_ = attached.CloseWrite()
		if err := <-copyErr; err != nil {
			return containerexec.Result{Stderr: stderr.String()}, fmt.Errorf("exec stdin copy: %w", err)
		}
	}

	if streamErr != nil {
		return containerexec.Result{Stderr: stderr.String()}, fmt.Errorf("exec stream copy: %w", streamErr)
	}

	inspect, err := e.cli.ExecInspect(ctx, created.ID, client.ExecInspectOptions{})
	if err != nil {
		return containerexec.Result{}, fmt.Errorf("exec inspect: %w", err)
	}

	if inspect.Running {
		return containerexec.Result{Stderr: stderr.String()}, fmt.Errorf("exec stream closed while command was running")
	}

	return containerexec.Result{
		ExitCode: inspect.ExitCode,
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
	}, nil
}

// toExecOptions builds the engine's exec request. It names no user, so the
// command runs as the container's user, the same unprivileged user the
// container starts as; a unit test pins that.
func toExecOptions(cmd, env []string, isStdinAttached bool) client.ExecCreateOptions {
	return client.ExecCreateOptions{
		Cmd:          cmd,
		Env:          env,
		AttachStdin:  isStdinAttached,
		AttachStdout: true,
		AttachStderr: true,
	}
}

func (e *DockerEngine) RemoveContainer(ctx context.Context, containerID string) error {
	_, err := e.cli.ContainerRemove(ctx, containerID, client.ContainerRemoveOptions{
		Force:         true,
		RemoveVolumes: true,
	})
	return err
}

func (e *DockerEngine) ListManagedContainers(
	ctx context.Context, labels map[string]string,
) ([]ManagedResource, error) {
	listed, err := e.cli.ContainerList(ctx, client.ContainerListOptions{
		All:     true,
		Filters: labelFilters(labels),
	})
	if err != nil {
		return nil, err
	}

	managed := make([]ManagedResource, 0, len(listed.Items))
	for _, s := range listed.Items {
		managed = append(managed, ManagedResource{ID: s.ID, VerificationID: s.Labels[LabelVerificationID]})
	}

	return managed, nil
}

// labelFilters passes every label as its own value of the label filter, which
// Docker combines with AND; one value holding several labels would match none.
func labelFilters(labels map[string]string) client.Filters {
	filters := make(client.Filters)
	for key, value := range labels {
		filters.Add("label", key+"="+value)
	}

	return filters
}
