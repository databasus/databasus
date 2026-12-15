package apierror

import (
	"net/http"
)

// Code lists the ProblemCode values of the user and agent contracts.
type Code string

const (
	CodeInvalidRequest              Code = "invalid_request"
	CodeUnauthenticated             Code = "unauthenticated"
	CodePermissionDenied            Code = "permission_denied"
	CodeNotFound                    Code = "not_found"
	CodeRateLimited                 Code = "rate_limited"
	CodeHumanVerificationFailed     Code = "human_verification_failed"
	CodeEmailNotFound               Code = "email_not_found"
	CodePasswordIncorrect           Code = "password_incorrect"
	CodePasswordNotSet              Code = "password_not_set"
	CodePasswordNotSetGoogle        Code = "password_not_set_google"
	CodePasswordNotSetGitHub        Code = "password_not_set_github"
	CodePasswordNotSetGoogleGitHub  Code = "password_not_set_google_github"
	CodeUserDeactivated             Code = "user_deactivated"
	CodeRegistrationClosed          Code = "registration_closed"
	CodeEmailTaken                  Code = "email_taken"
	CodeInvalidResetCode            Code = "invalid_reset_code"
	CodeOAuthNotConfigured          Code = "oauth_not_configured"
	CodeOAuthFailed                 Code = "oauth_failed"
	CodePendingSignInNotUsable      Code = "pending_sign_in_not_usable"
	CodeSignInCodeNotSent           Code = "sign_in_code_not_sent"
	CodeTooManySignInCodes          Code = "too_many_sign_in_codes"
	CodeSignInCodeResentTooSoon     Code = "sign_in_code_resent_too_soon"
	CodeSignInCodeIncorrect         Code = "sign_in_code_incorrect"
	CodePendingSignInNotResendable  Code = "pending_sign_in_not_resendable"
	CodeSecondFactorInvalid         Code = "second_factor_invalid"
	CodeTooManyWrongCodes           Code = "too_many_wrong_codes"
	CodeAuthenticatorAppRequired    Code = "authenticator_app_required"
	CodeAuthenticatorSetupNotUsable Code = "authenticator_setup_not_usable"
	CodeEmailNotConfigured          Code = "email_not_configured"
	CodeAdminEmailMissing           Code = "admin_email_missing"
	CodeAlreadyMember               Code = "already_member"
	CodeUserNotFound                Code = "user_not_found"
	CodeInvitationNotFound          Code = "invitation_not_found"
	CodePublicURLNotConfigured      Code = "public_url_not_configured"
	CodeCannotChangeOwnRole         Code = "cannot_change_own_role"
	CodeOwnerRequiresTransfer       Code = "owner_requires_transfer"
	CodeWorkspaceNotEmpty           Code = "workspace_not_empty"
	CodeBackupDeletionBlocked       Code = "backup_deletion_blocked"
	CodeInUse                       Code = "in_use"
	CodeCleanupPending              Code = "cleanup_pending"
	CodeStorageTestChanged          Code = "storage_test_changed"
	CodeDatabaseConnectionFailed    Code = "database_connection_failed"
	CodeSlotWalLimitMissing         Code = "slot_wal_limit_missing"
	CodeSlotWalLimitNotSettable     Code = "slot_wal_limit_not_settable"
	CodeAlreadyRunning              Code = "already_running"
	CodeNoExtendableChain           Code = "no_extendable_chain"
	CodeNoRestorableBackup          Code = "no_restorable_backup"
	CodeTargetTimeUnreachable       Code = "target_time_unreachable"
	CodeBackupNotCompleted          Code = "backup_not_completed"
	CodeNotRunning                  Code = "not_running"
	CodeInsufficientDiskSpace       Code = "insufficient_disk_space"
	CodeVerificationGone            Code = "verification_gone"
	CodeInstanceUnhealthy           Code = "instance_unhealthy"
	CodeDatabasusBackupInUse        Code = "databasus_backup_in_use"
	CodeStorageUnavailable          Code = "storage_unavailable"
	CodeRecoveryIncompatible        Code = "recovery_incompatible"
	CodeRecoveryNotReady            Code = "recovery_not_ready"
	CodeIdentityProofInvalid        Code = "identity_proof_invalid"
	CodeIdentityProofUnavailable    Code = "identity_proof_unavailable"
	CodeArchiveTooLarge             Code = "archive_too_large"
	CodeOnboardingStepOutOfOrder    Code = "onboarding_step_out_of_order"
	CodeInternal                    Code = "internal"
)

func describeCode(code Code) (int, string) {
	switch code {
	case CodeInvalidRequest:
		return http.StatusBadRequest, "Invalid request"
	case CodeUnauthenticated:
		return http.StatusUnauthorized, "Unauthenticated"
	case CodePermissionDenied:
		return http.StatusForbidden, "Permission denied"
	case CodeNotFound:
		return http.StatusNotFound, "Not found"
	case CodeRateLimited:
		return http.StatusTooManyRequests, "Rate limited"
	case CodeHumanVerificationFailed:
		return http.StatusBadRequest, "Human verification failed"
	case CodeEmailNotFound:
		return http.StatusUnauthorized, "Email not found"
	case CodePasswordIncorrect:
		return http.StatusUnauthorized, "Incorrect password"
	case CodePasswordNotSet:
		return http.StatusUnauthorized, "Password not set"
	case CodePasswordNotSetGoogle:
		return http.StatusUnauthorized, "Password not set; use Google"
	case CodePasswordNotSetGitHub:
		return http.StatusUnauthorized, "Password not set; use GitHub"
	case CodePasswordNotSetGoogleGitHub:
		return http.StatusUnauthorized, "Password not set; use Google or GitHub"
	case CodeUserDeactivated:
		return http.StatusForbidden, "User deactivated"
	case CodeRegistrationClosed:
		return http.StatusForbidden, "Registration closed"
	case CodeEmailTaken:
		return http.StatusConflict, "Email taken"
	case CodeInvalidResetCode:
		return http.StatusBadRequest, "Invalid reset code"
	case CodeOAuthNotConfigured:
		return http.StatusConflict, "OAuth not configured"
	case CodeOAuthFailed:
		return http.StatusBadRequest, "OAuth failed"
	case CodePendingSignInNotUsable:
		return http.StatusGone, "Pending sign-in not usable"
	case CodeSignInCodeNotSent:
		return http.StatusServiceUnavailable, "Sign-in code not sent"
	case CodeTooManySignInCodes:
		return http.StatusTooManyRequests, "Too many sign-in codes"
	case CodeSignInCodeResentTooSoon:
		return http.StatusTooManyRequests, "Sign-in code resent too soon"
	case CodeSignInCodeIncorrect:
		return http.StatusBadRequest, "Sign-in code incorrect"
	case CodePendingSignInNotResendable:
		return http.StatusConflict, "Pending sign-in not resendable"
	case CodeSecondFactorInvalid:
		return http.StatusBadRequest, "Second factor invalid"
	case CodeTooManyWrongCodes:
		return http.StatusTooManyRequests, "Too many wrong codes"
	case CodeAuthenticatorAppRequired:
		return http.StatusConflict, "Authenticator app required"
	case CodeAuthenticatorSetupNotUsable:
		return http.StatusGone, "Authenticator setup not usable"
	case CodeEmailNotConfigured:
		return http.StatusConflict, "Email not configured"
	case CodeAdminEmailMissing:
		return http.StatusConflict, "Admin email missing"
	case CodeAlreadyMember:
		return http.StatusConflict, "Already a member"
	case CodeUserNotFound:
		return http.StatusNotFound, "User not found"
	case CodeInvitationNotFound:
		return http.StatusNotFound, "Invitation not found"
	case CodePublicURLNotConfigured:
		return http.StatusConflict, "Public URL not configured"
	case CodeCannotChangeOwnRole:
		return http.StatusConflict, "Cannot change own role"
	case CodeOwnerRequiresTransfer:
		return http.StatusConflict, "Owner requires transfer"
	case CodeWorkspaceNotEmpty:
		return http.StatusConflict, "Workspace not empty"
	case CodeStorageTestChanged:
		return http.StatusConflict, "Storage settings changed"
	case CodeCleanupPending:
		return http.StatusConflict, "Cleanup pending"
	case CodeBackupDeletionBlocked:
		return http.StatusConflict, "Backup deletion blocked"
	case CodeInUse:
		return http.StatusConflict, "In use"
	case CodeDatabaseConnectionFailed:
		return http.StatusBadRequest, "Database connection failed"
	case CodeSlotWalLimitMissing:
		return http.StatusBadRequest, "Slot WAL limit missing"
	case CodeSlotWalLimitNotSettable:
		return http.StatusConflict, "Slot WAL limit not settable"
	case CodeAlreadyRunning:
		return http.StatusConflict, "Already running"
	case CodeNoExtendableChain:
		return http.StatusConflict, "No extendable chain"
	case CodeNoRestorableBackup:
		return http.StatusConflict, "No restorable backup"
	case CodeTargetTimeUnreachable:
		return http.StatusConflict, "Target time unreachable"
	case CodeBackupNotCompleted:
		return http.StatusConflict, "Backup not completed"
	case CodeNotRunning:
		return http.StatusConflict, "Not running"
	case CodeInsufficientDiskSpace:
		return http.StatusConflict, "Insufficient disk space"
	case CodeVerificationGone:
		return http.StatusGone, "Verification gone"
	case CodeInstanceUnhealthy:
		return http.StatusServiceUnavailable, "Instance unhealthy"
	case CodeDatabasusBackupInUse:
		return http.StatusConflict, "Databasus backup destination in use"
	case CodeStorageUnavailable:
		return http.StatusConflict, "Storage unavailable"
	case CodeRecoveryIncompatible:
		return http.StatusConflict, "Recovery incompatible"
	case CodeRecoveryNotReady:
		return http.StatusConflict, "Recovery not ready"
	case CodeIdentityProofInvalid:
		return http.StatusBadRequest, "Identity proof invalid"
	case CodeIdentityProofUnavailable:
		return http.StatusConflict, "Identity proof unavailable"
	case CodeArchiveTooLarge:
		return http.StatusRequestEntityTooLarge, "Archive too large"
	case CodeOnboardingStepOutOfOrder:
		return http.StatusConflict, "Onboarding step out of order"
	case CodeInternal:
		return http.StatusInternalServerError, "Internal error"
	}

	return http.StatusInternalServerError, "Internal error"
}
