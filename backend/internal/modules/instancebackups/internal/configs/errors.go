package configs

import (
	"errors"

	"databasus-backend/internal/lib/apierror"
)

var errConfigMissing = errors.New("the Databasus backup settings row is missing")

const (
	selectedStorageIDsField = "selectedStorageIds"
	excludedStorageIDsField = "excludedStorageIds"
)

// ErrDatabasusBackupInUse refuses deleting a storage, or a workspace, that holds every Databasus
// backup destination, so the deletion would leave Databasus nowhere to back up.
var ErrDatabasusBackupInUse = &apierror.Problem{
	Code: apierror.CodeDatabasusBackupInUse,
	Detail: "the storage holds the last Databasus backup destination; add another destination or ask " +
		"the server administrator to turn off Databasus backups to it first",
	Errors: nil,
}

func newInvalidStorageIDsProblem(field, detail string) *apierror.Problem {
	return apierror.NewInvalidFieldsProblem([]apierror.FieldError{{Field: field, Detail: detail}})
}

func newInvalidScheduleProblem(detail string) *apierror.Problem {
	return apierror.NewInvalidFieldsProblem([]apierror.FieldError{{Field: "schedule", Detail: detail}})
}

func newInvalidRetentionProblem() *apierror.Problem {
	return apierror.NewInvalidFieldsProblem([]apierror.FieldError{
		{Field: "retentionDays", Detail: "the retention must be between 1 and 3650 days"},
	})
}

func newInvalidCursorProblem() *apierror.Problem {
	return apierror.NewInvalidFieldsProblem([]apierror.FieldError{{Field: "after", Detail: "the cursor is not valid"}})
}
