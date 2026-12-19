package s3

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"regexp"
	"syscall"

	"databasus-backend/internal/modules/storages/internal/providers"
)

func missingBucketError(name string) error {
	return fmt.Errorf("bucket '%s' does not exist", name)
}

func (b *bucket) probeWriteFailure(key string, err error) error {
	if b.settings.ObjectLockDays != nil && isLockProbeFailure(err) {
		return providers.ErrObjectLock
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return errProbeTimeout
	}

	switch getErrorCode(err) {
	case s3ErrCodeNoSuchBucket:
		return missingBucketError(b.settings.Bucket)
	case s3ErrCodeAccessDenied:
		return fmt.Errorf("credentials cannot write to '%s' in bucket '%s'", key, b.settings.Bucket)
	}

	if cause, hasErrno := errors.AsType[syscall.Errno](err); hasErrno {
		return fmt.Errorf("failed to upload test file to S3: %w", cause)
	}

	return fmt.Errorf("failed to upload test file to S3: %s", b.probeDiagnostic(err))
}

func (b *bucket) probeReadFailure(key string, err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return errProbeTimeout
	}

	if getErrorCode(err) == s3ErrCodeAccessDenied {
		return fmt.Errorf("%w from '%s', so restores would fail", errProbeReadDenied, key)
	}

	if errors.Is(err, providers.ErrObjectLock) {
		return providers.ErrObjectLock
	}

	return fmt.Errorf("failed to read test file from S3: %s", b.probeDiagnostic(err))
}

func (b *bucket) probeFailure(stage string, err error) error {
	isLockFailure := errors.Is(err, providers.ErrObjectLock)
	if stage == "INITIATE" && b.settings.ObjectLockDays != nil && !isLockFailure {
		if response, isResponseError := getResponseError(err); isResponseError && response.StatusCode < 500 {
			switch response.Code {
			case s3ErrCodeAccessDenied, "InvalidRequest", "InvalidArgument":
				isLockFailure = response.hasProtectionReason
			case "InvalidObjectLockConfiguration",
				"ObjectLockConfigurationNotFoundError",
				"InvalidRetentionPeriod":
				isLockFailure = true
			}
		}
	}

	return &providers.MultipartProbeError{
		Stage:         stage,
		Diagnostic:    b.probeDiagnostic(err),
		IsLockFailure: isLockFailure,
	}
}

func (b *bucket) probeDiagnostic(err error) string {
	switch {
	case errors.Is(err, providers.ErrObjectLock) && getStatusCode(err) == 0:
		return providers.ErrObjectLock.Error()
	case errors.Is(err, context.DeadlineExceeded):
		return "S3 request timed out"
	case errors.Is(err, errMissingUploadID),
		errors.Is(err, errMissingProbeVersion),
		errors.Is(err, errProbeContent),
		errors.Is(err, errProbeOwnership):
		return err.Error()
	}

	response, isResponseError := getResponseError(err)
	if !isResponseError {
		return "S3 did not return a valid response"
	}

	reason := cmp.Or(response.Code, fmt.Sprintf("S3 returned HTTP %d", response.StatusCode))

	if response.Message != "" {
		return reason + ": " + response.Message
	}

	return reason
}

var probeProtectionReason = regexp.MustCompile(
	`(?i)\b((put|get)objectretention|retention|retain-until-date|object[ -]?lock)\b`,
)
