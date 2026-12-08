package slotwallimit

import "databasus-backend/internal/lib/apierror"

var ErrTypeWithoutSlotWalLimit = apierror.NewInvalidFieldsProblem([]apierror.FieldError{
	{Field: "settings.type", Detail: "must be physical PostgreSQL, the only type whose source keeps WAL for a slot"},
})

func newNotSettableError(cause error) error {
	return &apierror.Problem{
		Code:   apierror.CodeSlotWalLimitNotSettable,
		Detail: cause.Error(),
		Errors: nil,
	}
}
