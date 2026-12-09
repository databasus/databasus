package httpapi

import (
	"context"

	"databasus-backend/internal/modules/users"
)

func (h *Handler) CheckSlotWalLimit(
	ctx context.Context,
	request CheckSlotWalLimitRequestObject,
) (CheckSlotWalLimitResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, err
	}

	target, err := toSettingsTarget(*request.Body)
	if err != nil {
		return nil, err
	}

	slotWalLimitCheck, err := h.slotWalLimits.CheckSlotWalLimit(ctx, actor, target)
	if err != nil {
		return nil, err
	}

	return CheckSlotWalLimit200JSONResponse{
		IsLimitSet:                    slotWalLimitCheck.LimitBytes != nil,
		LimitBytes:                    slotWalLimitCheck.LimitBytes,
		ProposedLimitBytes:            slotWalLimitCheck.ProposedLimitBytes,
		CanSetLimit:                   slotWalLimitCheck.CanSetLimit,
		HasOtherSlots:                 slotWalLimitCheck.HasOtherSlots,
		IsOtherSlotAboveProposedLimit: slotWalLimitCheck.IsOtherSlotAboveProposedLimit,
		IsManagedService:              slotWalLimitCheck.IsManagedService,
	}, nil
}

func (h *Handler) SetSlotWalLimit(
	ctx context.Context,
	request SetSlotWalLimitRequestObject,
) (SetSlotWalLimitResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, err
	}

	target, err := toSettingsTarget(*request.Body)
	if err != nil {
		return nil, err
	}

	limitBytes, err := h.slotWalLimits.SetSlotWalLimit(ctx, actor, target)
	if err != nil {
		return nil, err
	}

	return SetSlotWalLimit201JSONResponse{LimitBytes: limitBytes}, nil
}
