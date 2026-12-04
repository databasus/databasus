package verifications

import (
	"errors"

	"databasus-backend/internal/lib/apierror"
)

var (
	ErrVerificationGone     = &apierror.Problem{Code: apierror.CodeVerificationGone, Detail: "verification gone"}
	ErrVerificationNotFound = &apierror.Problem{
		Code:   apierror.CodeNotFound,
		Detail: "verification not found",
		Errors: nil,
	}
	ErrDatabaseNotFound   = &apierror.Problem{Code: apierror.CodeNotFound, Detail: "database not found", Errors: nil}
	ErrBackupNotFound     = &apierror.Problem{Code: apierror.CodeNotFound, Detail: "backup not found", Errors: nil}
	ErrWalSegmentNotFound = &apierror.Problem{
		Code:   apierror.CodeNotFound,
		Detail: "WAL segment not found",
		Errors: nil,
	}
	ErrNoRestorableBackup = &apierror.Problem{
		Code:   apierror.CodeNoRestorableBackup,
		Detail: "the backup has no restorable set",
		Errors: nil,
	}
	ErrBackupNotCompleted = &apierror.Problem{
		Code:   apierror.CodeBackupNotCompleted,
		Detail: "only completed backups can be verified",
		Errors: nil,
	}
	ErrAlreadyRunning = &apierror.Problem{
		Code:   apierror.CodeAlreadyRunning,
		Detail: "a manual verification is already pending or running",
		Errors: nil,
	}
	ErrNotRunning = &apierror.Problem{
		Code:   apierror.CodeNotRunning,
		Detail: "verification is not pending or running",
		Errors: nil,
	}
	errClaimConflict = errors.New("verification claim failed: row no longer pending")
)

// restoreSetGoneError ends a verification whose restore set is gone when its agent opens the set.
type restoreSetGoneError struct {
	Failure VerificationFailure
}

func (e *restoreSetGoneError) Error() string {
	return "the restore set of the verification is gone"
}

func hideNotFound(err, errorForMissing error) error {
	var problem *apierror.Problem
	if errors.As(err, &problem) && problem.Code == apierror.CodeNotFound {
		return errorForMissing
	}
	return err
}
