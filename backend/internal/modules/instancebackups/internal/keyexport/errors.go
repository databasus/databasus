package keyexport

import "databasus-backend/internal/lib/apierror"

var ErrTokenNotUsable = &apierror.Problem{
	Code:   apierror.CodeUnauthenticated,
	Detail: "the download token is unknown, used or expired",
	Errors: nil,
}
