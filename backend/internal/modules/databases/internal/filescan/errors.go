package filescan

import (
	"errors"

	"databasus-backend/internal/lib/apierror"
)

var (
	ErrFileScanNotFound = &apierror.Problem{
		Code:   apierror.CodeNotFound,
		Detail: "the file scan does not exist",
		Errors: nil,
	}
	ErrTypeNotScannable = apierror.NewInvalidFieldsProblem([]apierror.FieldError{
		{Field: "settings.type", Detail: "must be a type that offers a file scan"},
	})
	// ErrNotStarted refuses a scan before the module started, so no scan outlives the application.
	ErrNotStarted = errors.New("the file scans have not started")

	errCanceledByUser = errors.New("the user cancelled the scan")
	errReplaced       = errors.New("the user started another scan")
	errTimeLimit      = errors.New("the scan reached its 30-minute limit")
	errStopping       = errors.New("the application was stopping")
)
