package httpserver

import (
	"errors"

	"databasus-backend/internal/lib/apierror"
)

var (
	ErrUnknownAccessMark    = errors.New("the contract has an unknown access mark")
	ErrNotOneContractServer = errors.New("the contract must declare exactly one server")
)

var errCrossOriginRequest = &apierror.Problem{
	Code:   apierror.CodePermissionDenied,
	Detail: "the request came from another site",
	Errors: nil,
}
