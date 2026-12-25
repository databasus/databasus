package httpapi

import (
	"errors"

	"databasus-backend/internal/lib/apierror"
)

var errSetupMissing = errors.New("a pending sign-in that waits for a setup came without its secret")

var (
	errMixedCredentials = &apierror.Problem{
		Code: apierror.CodeInvalidRequest, Detail: "send either a session cookie or a Bearer token", Errors: nil,
	}
	errUnauthenticated = &apierror.Problem{
		Code:   apierror.CodeUnauthenticated,
		Detail: "the request has no valid user credential",
		Errors: nil,
	}
	errNotAdmin = &apierror.Problem{
		Code:   apierror.CodePermissionDenied,
		Detail: "the operation is for instance admins",
		Errors: nil,
	}
)
