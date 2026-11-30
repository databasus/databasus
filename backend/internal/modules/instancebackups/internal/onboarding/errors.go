package onboarding

import "databasus-backend/internal/lib/apierror"

var (
	ErrStepOutOfOrder = &apierror.Problem{
		Code:   apierror.CodeOnboardingStepOutOfOrder,
		Detail: "an earlier onboarding step is still pending",
		Errors: nil,
	}
	ErrCompletionNotRequested = apierror.NewInvalidFieldsProblem([]apierror.FieldError{{
		Field:  "isCompleted",
		Detail: "a step can only be recorded as completed",
	}})
)
