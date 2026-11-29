package httpapi

import (
	"context"

	"databasus-backend/internal/modules/instancebackups/internal/onboarding"
	"databasus-backend/internal/modules/users"
)

func (h *Handler) CompleteOnboardingStep(
	ctx context.Context,
	request CompleteOnboardingStepRequestObject,
) (CompleteOnboardingStepResponseObject, error) {
	actor, err := users.RequireActor(ctx)
	if err != nil {
		return nil, errNoActor
	}

	step := onboarding.Step(request.OnboardingStep)
	if err := h.onboarding.CompleteStep(ctx, actor, step, request.Body.IsCompleted); err != nil {
		return nil, err
	}

	return CompleteOnboardingStep200JSONResponse{IsCompleted: true}, nil
}

func fromOnboardingSteps(steps []onboarding.Step) []OnboardingStep {
	converted := make([]OnboardingStep, 0, len(steps))
	for _, step := range steps {
		converted = append(converted, OnboardingStep(step))
	}

	return converted
}
