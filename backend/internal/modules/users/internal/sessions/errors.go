package sessions

import (
	"errors"

	"databasus-backend/internal/lib/apierror"
)

var (
	// ErrSessionNotFound covers a token that names no stored session and a session that has ended.
	ErrSessionNotFound = errors.New("the token names no active session")
	ErrNoSession       = &apierror.Problem{
		Code: apierror.CodeUnauthenticated, Detail: "sign-out requires a browser session", Errors: nil,
	}
	ErrInvalidCursor = apierror.NewInvalidFieldsProblem([]apierror.FieldError{
		{Field: "after", Detail: "is not a cursor of this list"},
	})
)
