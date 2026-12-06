package sessions

import (
	"errors"

	"databasus-backend/internal/lib/apierror"
)

var (
	// ErrSessionNotFound covers a token that names no stored session and a session that has ended.
	ErrSessionNotFound = errors.New("the token names no active session")
	ErrNoSession       = errors.New("the request runs in no session")
	ErrInvalidCursor   = apierror.NewInvalidFieldsProblem([]apierror.FieldError{
		{Field: "after", Detail: "is not a cursor of this list"},
	})
)
