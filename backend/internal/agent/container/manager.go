package container

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"time"

	"databasus-backend/internal/agent/containerexec"
	"databasus-backend/internal/agent/psql"
)

const (
	containerReadyTimeout = 60 * time.Second
	readyPollInterval     = 1 * time.Second
	readyAttemptTimeout   = 5 * time.Second
)

// containerUser is the unprivileged user every Postgres image the agent runs
// ships. Starting as this user makes the official entrypoint skip its switch
// from root, so no step in the container needs a capability and all of them
// are dropped. It replaces the kernel's no_new_privs flag: on rootful Podman
// with crun and AppArmor that flag stacks the container's AppArmor profile on
// crun's, which denies every signal between the container's processes and
// hangs Postgres.
// With an empty bounding set, a setuid binary still yields no capability.
// The agent's execs (dd, pg_restore, psql, du) run as this user too.
const containerUser = "postgres"

// The restore container is destroyed
// after verification, so durability is irrelevant: fsync=off and
// full_page_writes=off cut WAL volume, faster checkpoints recycle pg_wal
// sooner. max_wal_senders=0 is mandatory under wal_level=minimal — Postgres
// refuses to start otherwise. The first arg stays "postgres" so the official
// image entrypoint still runs initdb.
func getRestoreTunedPostgresCmd() []string {
	return []string{
		"postgres",
		"-c", "fsync=off",
		"-c", "full_page_writes=off",
		"-c", "synchronous_commit=off",
		"-c", "wal_level=minimal",
		"-c", "max_wal_senders=0",
		"-c", "max_wal_size=1GB",
	}
}

type managerEngine interface {
	Exec(context.Context, string, []string, io.Reader, []string) (containerexec.Result, error)
	imageEngine
	leftoverEngine
	verificationImageEngine
	verificationImageRegistryHost
	Ping(context.Context) error
	GetHostCapabilities(context.Context) (HostCapabilities, error)
	CreateContainer(context.Context, SpawnSpec) (string, error)
	StartContainer(context.Context, string) error
}

type Manager struct {
	engine              managerEngine
	agentID             string
	engineImageRepo     string
	pinnedVersions      PinnedPostgresVersions
	timescaleImages     timescaleImages
	imageRefresh        *verificationImageRefresh
	isCPULimitSupported bool
	log                 *slog.Logger
}

type Deps struct {
	Engine          managerEngine
	AgentID         string
	EngineImageRepo string
	Logger          *slog.Logger
}

func NewManager(deps Deps) (*Manager, error) {
	pinnedVersions, err := LoadPinnedPostgresVersions()
	if err != nil {
		return nil, err
	}

	images, err := parseTimescaleImages(timescaleHADocument, pinnedVersions)
	if err != nil {
		return nil, err
	}

	return &Manager{
		engine:              deps.Engine,
		agentID:             deps.AgentID,
		engineImageRepo:     deps.EngineImageRepo,
		pinnedVersions:      pinnedVersions,
		timescaleImages:     images,
		imageRefresh:        newVerificationImageRefresh(deps.Engine, deps.Logger),
		isCPULimitSupported: true,
		log:                 deps.Logger,
	}, nil
}

func (m *Manager) GetPinnedPostgresMajors() []string {
	return m.pinnedVersions.GetMajors()
}

func (m *Manager) StartupSelfCheck(ctx context.Context) error {
	if err := m.engine.Ping(ctx); err != nil {
		return fmt.Errorf("docker daemon unreachable: %w", err)
	}

	m.log.InfoContext(ctx, "docker daemon is reachable")

	capabilities, err := m.engine.GetHostCapabilities(ctx)
	if err != nil {
		// The CPU limit stays on: dropping it on a transient failure would
		// silently unlimit hosts that support it.
		m.log.WarnContext(ctx, "could not determine docker host capabilities", slog.Any("error", err))
		return nil
	}

	if !capabilities.IsUserNSRemapEnabled {
		m.log.WarnContext(ctx, "docker user-namespace remapping is OFF — the strongest control "+
			"against a container escape is absent; enable userns-remap on the "+
			"verification host")
	}

	m.isCPULimitSupported = capabilities.IsCPULimitSupported
	if !m.isCPULimitSupported {
		m.log.WarnContext(ctx, "docker host does not support CPU CFS quota — verification containers "+
			"run without a CPU limit, so a restore can use every CPU core on the host")
	}

	return nil
}

// PurgeContainers removes every container this agent owns so each
// process starts from a clean slate. Call once at startup, after
// StartupSelfCheck (Docker must be reachable) and before any job is claimed.
// See purgeAgentContainers for why blanket removal is safe under one agent.
func (m *Manager) PurgeContainers(ctx context.Context) {
	purgeAgentContainers(ctx, m.engine, m.agentID, m.log)
}

// RemoveSupersededImages removes the verification images this release no
// longer restores into. Call once at startup, after PurgeContainers, so no
// container of this agent still holds such an image.
func (m *Manager) RemoveSupersededImages(ctx context.Context) {
	removeSupersededVerificationImages(ctx, m.engine, m.engineImageRepo, m.pinnedVersions, m.log)
}

// Spawn's every failure is pre-pg_restore — the runner reports it with no exit
// code (retryable AgentSetupFailed), never BackupRejected.
func (m *Manager) Spawn(jobCtx context.Context, req SpawnRequest) (*PostgresContainer, error) {
	if req.IsPhysical {
		return m.spawnPhysical(jobCtx, req)
	}

	haImage := m.timescaleImages[timescalePair{req.PgMajor, req.TimescaledbVersion}]
	image, err := ensureJobImage(jobCtx, m.engine, m.imageRefresh, jobImageRequest{
		spawn:           req,
		haImage:         haImage,
		engineImageRepo: m.engineImageRepo,
		pinnedVersions:  m.pinnedVersions,
	}, m.log)
	if err != nil {
		return nil, err
	}

	password, err := randomPassword()
	if err != nil {
		return nil, fmt.Errorf("generate password: %w", err)
	}

	// Both labels are load-bearing for leftover removal: the startup purge
	// filters on LabelAgentID, and the next attempt of this verification on
	// both. A container created without them leaks until the host is cleaned by
	// hand, and a leftover container blocks every retry by its name.
	labels := attemptLabels(m.agentID, req.VerificationID.String())

	if err := removeAttemptLeftovers(jobCtx, m.engine, labels); err != nil {
		return nil, err
	}

	spec := m.buildSpec(spawnPlan{
		verificationID: req.VerificationID,
		image:          image,
		password:       password,
		cpuPerJob:      req.CPUPerJob,
		ramMbPerJob:    req.RAMMbPerJob,
		labels:         labels,
		isIdle:         false,
	})

	containerID, err := m.engine.CreateContainer(jobCtx, spec)
	if err != nil {
		return nil, fmt.Errorf("create container: %w", err)
	}

	c := &PostgresContainer{
		engine:        m.engine,
		isTimescaleHA: haImage != "",
		id:            containerID,
		password:      password,
		log:           m.log,
	}

	if err := m.engine.StartContainer(jobCtx, containerID); err != nil {
		_ = c.Terminate(jobCtx)
		return nil, fmt.Errorf("start container: %w", err)
	}

	readiness := psql.NewClient(c, c.GetInContainerConn())
	if err := waitForReady(jobCtx, readiness, containerReadyTimeout); err != nil {
		_ = c.Terminate(jobCtx)
		return nil, fmt.Errorf("container never became ready: %w", err)
	}

	if c.isTimescaleHA {
		if err := c.checkTimescaleHA(jobCtx, req); err != nil {
			_ = c.Terminate(jobCtx)
			return nil, fmt.Errorf("check TimescaleDB HA environment: %w", err)
		}
	}

	return c, nil
}

// spawnPhysical starts the container without waiting for a server: the restored cluster answers
// only after its recovery, which the runner waits for while the server process lives.
func (m *Manager) spawnPhysical(jobCtx context.Context, req SpawnRequest) (*PostgresContainer, error) {
	image, err := physicalImageForJob(jobImageRequest{
		spawn:           req,
		engineImageRepo: m.engineImageRepo,
		pinnedVersions:  m.pinnedVersions,
	})
	if err != nil {
		return nil, err
	}

	labels := attemptLabels(m.agentID, req.VerificationID.String())
	host := physicalContainerHost{manager: m, request: req, labels: labels}

	return startPhysicalContainer(jobCtx, host, m.imageRefresh, image)
}

func (m *Manager) buildSpec(plan spawnPlan) SpawnSpec {
	cmd := getRestoreTunedPostgresCmd()
	env := []string{"POSTGRES_PASSWORD=" + plan.password}
	if plan.isIdle {
		cmd = getIdleContainerCmd()
		env = nil
	}

	return SpawnSpec{
		Name:        "databasus-verif-" + plan.verificationID.String(),
		Image:       plan.image,
		Cmd:         cmd,
		Env:         env,
		Labels:      plan.labels,
		NanoCPUs:    m.getNanoCPUs(plan.cpuPerJob),
		MemoryBytes: int64(plan.ramMbPerJob) * 1024 * 1024,
		PidsLimit:   containerPidsLimit,

		CapDropAll: true,
		User:       containerUser,
		// The restore runs code from the backup as the database superuser, so it
		// must not reach the agent host, its network or a cloud metadata
		// endpoint. The agent needs no network either: every client of the
		// restored database runs inside the container.
		IsNetworkDisabled: true,
		// rootfs is writable because the official image needs a writable PGDATA;
		// the per-job disk budget is enforced by the agent's disk watcher, not a
		// Docker cap. The dominant controls (no network, unprivileged user, no
		// capabilities, pids, memory, userns, ephemeral lifecycle) remain in force.
		ReadonlyRootfs: false,
	}
}

// getNanoCPUs returns 0 on hosts without CFS quota support, which Docker
// treats as no CPU limit; any other value makes the daemon reject the container.
func (m *Manager) getNanoCPUs(cpuPerJob int) int64 {
	if !m.isCPULimitSupported {
		return 0
	}

	return int64(cpuPerJob) * 1_000_000_000
}

type readinessChecker interface {
	CheckReady(ctx context.Context) error
}

func waitForReady(ctx context.Context, readiness readinessChecker, timeout time.Duration) error {
	readyCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	ticker := time.NewTicker(readyPollInterval)
	defer ticker.Stop()

	// The deadline alone hides why Postgres stayed unreachable: a refused
	// connection, a server nobody answers and a rejected login need different
	// fixes, and only the last readiness error tells them apart.
	var lastReadinessErr error

	for {
		attemptCtx, cancelAttempt := context.WithTimeout(readyCtx, readyAttemptTimeout)
		err := readiness.CheckReady(attemptCtx)
		isAttemptCutShort := attemptCtx.Err() != nil

		cancelAttempt()

		if err == nil {
			return nil
		}

		// An attempt a deadline cut short says nothing about Postgres, so it
		// never replaces the error of an attempt that finished on its own.
		if !isAttemptCutShort || lastReadinessErr == nil {
			lastReadinessErr = err
		}

		select {
		case <-readyCtx.Done():
			return fmt.Errorf("%w; last readiness error: %w", readyCtx.Err(), lastReadinessErr)
		case <-ticker.C:
		}
	}
}

func randomPassword() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return hex.EncodeToString(buf), nil
}
