package invitations

import (
	"errors"

	"databasus-backend/internal/lib/apierror"
)

var (
	ErrInvitationNotFound = &apierror.Problem{
		Code:   apierror.CodeNotFound,
		Detail: "the invitation does not exist",
		Errors: nil,
	}
	// ErrInvitationNotUsable answers alike for an expired, used, revoked or unknown link, so the
	// answer tells nothing about which.
	ErrInvitationNotUsable = &apierror.Problem{
		Code:   apierror.CodeInvitationNotFound,
		Detail: "the invitation does not exist or expired",
		Errors: nil,
	}
	ErrWorkspaceNotFound = &apierror.Problem{
		Code:   apierror.CodeNotFound,
		Detail: "the workspace does not exist",
		Errors: nil,
	}
	ErrInvitationNotAllowed = &apierror.Problem{
		Code:   apierror.CodePermissionDenied,
		Detail: "the instance does not allow this user to invite users",
		Errors: nil,
	}
	ErrEmailNotConfigured = &apierror.Problem{
		Code:   apierror.CodeEmailNotConfigured,
		Detail: "the instance has no mail server to email the invitation",
		Errors: nil,
	}
	ErrPublicURLNotConfigured = &apierror.Problem{
		Code:   apierror.CodePublicURLNotConfigured,
		Detail: "DATABASUS_URL is not set, so an emailed invitation has no link",
		Errors: nil,
	}
	ErrActorNotFound = &apierror.Problem{
		Code:   apierror.CodeNotFound,
		Detail: "the signed-in user does not exist",
		Errors: nil,
	}
	ErrRoleNotAssignable = apierror.NewInvalidFieldsProblem([]apierror.FieldError{
		{Field: "role", Detail: "must be WORKSPACE_ADMIN, WORKSPACE_MEMBER or WORKSPACE_VIEWER"},
	})
	ErrTemporaryNameMissing = apierror.NewInvalidFieldsProblem([]apierror.FieldError{
		{Field: "temporaryName", Detail: "is required"},
	})
	ErrInvalidCursor = apierror.NewInvalidFieldsProblem([]apierror.FieldError{
		{Field: "after", Detail: "is not a cursor of this list"},
	})
)

var errWorkspaceMissing = errors.New("an invitation names a workspace that does not exist")
