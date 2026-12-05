// Package filescan runs file scans: previews of Files settings that count what a backup would hold
// without reading file content. Scans live only in memory, because one process owns all in-memory
// state; a restart forgets them, which costs the user one more click.
package filescan

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/modules/databases/internal/providers"
	"databasus-backend/internal/modules/databases/internal/userdatabase"
	"databasus-backend/internal/modules/users"
	"databasus-backend/internal/modules/workspaces"
)

const finishedScanRetention = 10 * time.Minute

type Deps struct {
	Databases  *userdatabase.Service
	Registry   *providers.Registry
	Workspaces workspaces.Module
	Clock      clock.Source
	Logger     *slog.Logger
	// A test application shortens it.
	TimeLimit time.Duration
}

type Service struct {
	databases  *userdatabase.Service
	registry   *providers.Registry
	workspaces workspaces.Module
	clock      clock.Source
	logger     *slog.Logger
	timeLimit  time.Duration
	runs       *background.Group

	mutex    sync.Mutex
	lifetime context.Context
	scans    map[uuid.UUID]*fileScan
}

func NewService(deps Deps) *Service {
	return &Service{
		databases:  deps.Databases,
		registry:   deps.Registry,
		workspaces: deps.Workspaces,
		clock:      deps.Clock,
		logger:     deps.Logger,
		timeLimit:  deps.TimeLimit,
		runs:       background.New(background.Deps{Logger: deps.Logger}),
		mutex:      sync.Mutex{},
		lifetime:   nil,
		scans:      map[uuid.UUID]*fileScan{},
	}
}

// Start begins a lifetime of the application: scans run until ctx ends, and none from an earlier
// lifetime is known.
func (s *Service) Start(ctx context.Context) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.lifetime = ctx
	s.scans = map[uuid.UUID]*fileScan{}
}

func (s *Service) Wait(ctx context.Context) error {
	return s.runs.Wait(ctx)
}

// StartScan resolves the target as a connection test does, so the same requests are refused before
// anything connects, and starts the scan in the background. A running scan of the same user ends.
func (s *Service) StartScan(
	ctx context.Context,
	actor users.Actor,
	target userdatabase.SettingsTarget,
) (Snapshot, error) {
	resolvedTarget, err := s.databases.ResolveSettingsTarget(ctx, actor, target)
	if err != nil {
		return Snapshot{}, err
	}

	provider, err := s.registry.GetProvider(resolvedTarget.Settings.GetType())
	if err != nil {
		return Snapshot{}, err
	}

	scanner, isScanner := provider.(providers.FileScanner)
	if !isScanner {
		return Snapshot{}, ErrTypeNotScannable
	}

	engineScan, err := scanner.NewFileScan(resolvedTarget.Settings)
	if err != nil {
		return Snapshot{}, err
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.lifetime == nil {
		return Snapshot{}, ErrNotStarted
	}

	now := s.clock.Now()
	s.dropExpired(now)

	for _, otherScan := range s.scans {
		if otherScan.userID == actor.UserID && otherScan.isRunning() {
			otherScan.cancel(errReplaced)
		}
	}

	scanCtx, cancelScan := context.WithCancelCause(s.lifetime)
	startedScan := &fileScan{
		id:                uuid.New(),
		userID:            actor.UserID,
		workspaceID:       target.WorkspaceID,
		exclusionPatterns: engineScan.GetExclusionPatterns(),
		engineScan:        engineScan,
		cancel:            cancelScan,
		startedAt:         now,
		ended:             make(chan struct{}),
		mutex:             sync.Mutex{},
		status:            StatusRunning,
		endedAt:           time.Time{},
		failureReason:     "",
	}
	s.scans[startedScan.id] = startedScan

	scanCtx = logging.With(scanCtx,
		slog.String("file_scan_id", startedScan.id.String()),
		slog.String("workspace_id", target.WorkspaceID.String()),
	)
	s.runs.Go(scanCtx, "file scan", func(ctx context.Context) error {
		s.run(ctx, startedScan)

		return nil
	})

	return startedScan.getSnapshot(now), nil
}

func (s *Service) GetScan(ctx context.Context, actor users.Actor, fileScanID uuid.UUID) (Snapshot, error) {
	foundScan, err := s.getAuthorizedScan(ctx, actor, fileScanID)
	if err != nil {
		return Snapshot{}, err
	}

	return foundScan.getSnapshot(s.clock.Now()), nil
}

// CancelScan ends a running scan and waits until its SFTP session is closed. A scan that already
// ended is returned unchanged.
func (s *Service) CancelScan(ctx context.Context, actor users.Actor, fileScanID uuid.UUID) (Snapshot, error) {
	foundScan, err := s.getAuthorizedScan(ctx, actor, fileScanID)
	if err != nil {
		return Snapshot{}, err
	}

	foundScan.cancel(errCanceledByUser)

	select {
	case <-foundScan.ended:
	case <-ctx.Done():
		return Snapshot{}, ctx.Err()
	}

	return foundScan.getSnapshot(s.clock.Now()), nil
}

// getAuthorizedScan answers a scan of another user exactly as a missing one, then authorizes its
// workspace as a connection test does, so a starter who left the workspace gets 404.
func (s *Service) getAuthorizedScan(ctx context.Context, actor users.Actor, fileScanID uuid.UUID) (*fileScan, error) {
	s.mutex.Lock()
	s.dropExpired(s.clock.Now())
	foundScan, isFound := s.scans[fileScanID]
	s.mutex.Unlock()

	if !isFound || foundScan.userID != actor.UserID {
		return nil, ErrFileScanNotFound
	}

	err := s.workspaces.Authorize(ctx, actor, foundScan.workspaceID, workspaces.ActionEditContent)
	if err != nil {
		return nil, err
	}

	return foundScan, nil
}

// dropExpired runs under the mutex: expiry on access needs no periodic job.
func (s *Service) dropExpired(now time.Time) {
	for scanID, knownScan := range s.scans {
		if knownScan.isEndedBefore(now.Add(-finishedScanRetention)) {
			delete(s.scans, scanID)
		}
	}
}

func (s *Service) run(ctx context.Context, runningScan *fileScan) {
	ctx, cancelTimeout := context.WithTimeoutCause(ctx, s.timeLimit, errTimeLimit)
	defer cancelTimeout()

	scanErr := runningScan.engineScan.Run(ctx, s.logger)
	endCause := context.Cause(ctx)
	endedAt := s.clock.Now()

	switch {
	case scanErr == nil:
		runningScan.end(StatusCompleted, "", endedAt)
	case errors.Is(endCause, errCanceledByUser), errors.Is(endCause, errReplaced):
		runningScan.end(StatusCanceled, "", endedAt)
	case errors.Is(endCause, errTimeLimit):
		runningScan.end(StatusFailed, errTimeLimit.Error(), endedAt)
	case endCause != nil:
		runningScan.end(StatusFailed, errStopping.Error(), endedAt)
	default:
		s.logger.InfoContext(ctx, "file scan failed", slog.Any("error", scanErr))
		runningScan.end(StatusFailed, scanErr.Error(), endedAt)
	}
}
