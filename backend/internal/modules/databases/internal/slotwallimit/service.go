// Package slotwallimit checks and, on request, sets max_slot_wal_keep_size on the source of a
// physical PostgreSQL database, as the spec physical-backups/slot-wal-limit requires before a save.
package slotwallimit

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/modules/databases/internal/providers"
	"databasus-backend/internal/modules/databases/internal/userdatabase"
	"databasus-backend/internal/modules/users"
)

const (
	checkTimeout = 15 * time.Second
	// Setting reruns the check, writes the setting and waits for the reload to apply it.
	setTimeout = 30 * time.Second

	bytesPerMegabyte = 1024 * 1024
)

type Deps struct {
	Databases *userdatabase.Service
	Registry  *providers.Registry
	Logger    *slog.Logger
}

// Service needs the right to change the workspace's content for both operations, because each of them
// connects to the host in the request, with the stored secrets of a named database while its resource
// address stays the stored one.
type Service struct {
	databases *userdatabase.Service
	registry  *providers.Registry
	logger    *slog.Logger
}

func NewService(deps Deps) *Service {
	return &Service{
		databases: deps.Databases,
		registry:  deps.Registry,
		logger:    deps.Logger,
	}
}

func (s *Service) CheckSlotWalLimit(
	ctx context.Context,
	actor users.Actor,
	target userdatabase.SettingsTarget,
) (providers.SlotWalLimitCheck, error) {
	resolvedTarget, err := s.databases.ResolveSettingsTarget(ctx, actor, target)
	if err != nil {
		return providers.SlotWalLimitCheck{}, err
	}

	limiter, err := s.getSlotWalLimiter(resolvedTarget.Settings)
	if err != nil {
		return providers.SlotWalLimitCheck{}, err
	}

	ctx, cancel := context.WithTimeout(
		logging.With(ctx, slog.String("workspace_id", target.WorkspaceID.String())),
		checkTimeout,
	)
	defer cancel()

	slotWalLimitCheck, err := limiter.CheckSlotWalLimit(ctx, s.logger, resolvedTarget.Settings)
	if err != nil {
		return providers.SlotWalLimitCheck{}, userdatabase.ToConnectionError(err)
	}

	return slotWalLimitCheck, nil
}

// SetSlotWalLimit is not cancelled with the request, so a client that disconnects after ALTER SYSTEM
// still gets the setting reloaded and the audit event recorded.
func (s *Service) SetSlotWalLimit(
	ctx context.Context,
	actor users.Actor,
	target userdatabase.SettingsTarget,
) (int64, error) {
	resolvedTarget, err := s.databases.ResolveSettingsTarget(ctx, actor, target)
	if err != nil {
		return 0, err
	}

	limiter, err := s.getSlotWalLimiter(resolvedTarget.Settings)
	if err != nil {
		return 0, err
	}

	setCtx, cancel := context.WithTimeout(
		logging.With(context.WithoutCancel(ctx), slog.String("workspace_id", target.WorkspaceID.String())),
		setTimeout,
	)
	defer cancel()

	slotWalLimitSet, err := limiter.SetSlotWalLimit(setCtx, s.logger, resolvedTarget.Settings)
	if errors.Is(err, providers.ErrSlotWalLimitNotSettable) {
		return 0, newNotSettableError(err)
	}

	if err != nil {
		return 0, userdatabase.ToConnectionError(err)
	}

	if !slotWalLimitSet.IsChanged {
		return slotWalLimitSet.LimitBytes, nil
	}

	message := fmt.Sprintf(
		"Slot WAL limit set to %d MB for a new database",
		slotWalLimitSet.LimitBytes/bytesPerMegabyte,
	)
	if resolvedTarget.Database != nil {
		message = fmt.Sprintf("Slot WAL limit set to %d MB for database: %s",
			slotWalLimitSet.LimitBytes/bytesPerMegabyte, resolvedTarget.Database.Name)
	}

	if err := s.databases.RecordAudit(setCtx, actor, target.WorkspaceID, message); err != nil {
		return 0, err
	}

	return slotWalLimitSet.LimitBytes, nil
}

func (s *Service) getSlotWalLimiter(settings providers.Settings) (providers.SlotWalLimiter, error) {
	provider, err := s.registry.GetProvider(settings.GetType())
	if err != nil {
		return nil, err
	}

	limiter, isLimiter := provider.(providers.SlotWalLimiter)
	if !isLimiter {
		return nil, ErrTypeWithoutSlotWalLimit
	}

	return limiter, nil
}
