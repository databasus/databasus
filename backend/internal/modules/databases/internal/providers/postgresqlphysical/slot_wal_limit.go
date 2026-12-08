package postgresqlphysical

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	pgphysical "databasus-backend/internal/engines/postgresql/physical"
	"databasus-backend/internal/modules/databases/internal/providers"
)

var _ providers.SlotWalLimiter = (*Provider)(nil)

func (p *Provider) CheckSlotWalLimit(
	ctx context.Context,
	logger *slog.Logger,
	settings providers.Settings,
) (providers.SlotWalLimitCheck, error) {
	connectedDatabase, err := p.openConnectedDatabase(ctx, settings)
	if err != nil {
		return providers.SlotWalLimitCheck{}, err
	}
	defer connectedDatabase.Close()

	engineCheck, err := connectedDatabase.tunnel.GetSource().
		CheckSlotWalLimit(ctx, logger, getOwnSlotNames(connectedDatabase.settings))
	if err != nil {
		return providers.SlotWalLimitCheck{}, err
	}

	return toSlotWalLimitCheck(engineCheck), nil
}

func toSlotWalLimitCheck(engineCheck pgphysical.SlotWalLimitCheck) providers.SlotWalLimitCheck {
	proposedLimitBytes := pgphysical.ProposeSlotWalLimitBytes(engineCheck.DatabasesSizeBytes)

	return providers.SlotWalLimitCheck{
		LimitBytes:                    engineCheck.LimitBytes,
		ProposedLimitBytes:            proposedLimitBytes,
		CanSetLimit:                   engineCheck.CanSetLimit,
		HasOtherSlots:                 engineCheck.HasOtherSlots,
		IsOtherSlotAboveProposedLimit: engineCheck.LargestOtherSlotWalBytes > proposedLimitBytes,
		IsManagedService:              engineCheck.IsManagedService,
	}
}

func (p *Provider) SetSlotWalLimit(
	ctx context.Context,
	logger *slog.Logger,
	settings providers.Settings,
) (providers.SlotWalLimitSet, error) {
	connectedDatabase, err := p.openConnectedDatabase(ctx, settings)
	if err != nil {
		return providers.SlotWalLimitSet{}, err
	}
	defer connectedDatabase.Close()

	engineSet, err := connectedDatabase.tunnel.GetSource().SetSlotWalLimit(ctx, logger,
		getOwnSlotNames(connectedDatabase.settings), pgphysical.ProposeSlotWalLimitBytes)
	if errors.Is(err, pgphysical.ErrSlotWalLimitNotSettable) {
		return providers.SlotWalLimitSet{}, fmt.Errorf("%w: %w", providers.ErrSlotWalLimitNotSettable, err)
	}

	if err != nil {
		return providers.SlotWalLimitSet{}, err
	}

	return providers.SlotWalLimitSet{LimitBytes: engineSet.LimitBytes, IsChanged: engineSet.IsChanged}, nil
}

func (p *Provider) openConnectedDatabase(ctx context.Context, settings providers.Settings) (*connectedDatabase, error) {
	physicalSettings, err := providers.CastSettings[Settings](settings)
	if err != nil {
		return nil, err
	}

	engineSettings, err := p.decryptEngineSettings(physicalSettings)
	if err != nil {
		return nil, err
	}

	return openConnectedDatabase(ctx, p.logger, connection{settings: physicalSettings, engineSettings: engineSettings})
}

func getOwnSlotNames(settings Settings) []string {
	ownSlotNames := make([]string, 0, 2)

	for _, slotName := range []string{settings.ReplicationSlotName, settings.BackupSlotName} {
		if slotName != "" {
			ownSlotNames = append(ownSlotNames, slotName)
		}
	}

	return ownSlotNames
}
