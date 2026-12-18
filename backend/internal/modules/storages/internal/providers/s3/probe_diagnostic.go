package s3

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"syscall"

	"github.com/minio/minio-go/v7"

	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/modules/storages/internal/providers"
)

func (b *bucket) probeWriteFailure(key string, err error) error {
	if b.settings.ObjectLockDays != nil && isLockProbeFailure(err) {
		return providers.ErrObjectLock
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf(
			"failed to connect to the bucket. Please check params: %w",
			context.DeadlineExceeded,
		)
	}

	switch minio.ToErrorResponse(err).Code {
	case s3ErrCodeNoSuchBucket:
		return fmt.Errorf("bucket '%s' does not exist", b.settings.Bucket)
	case s3ErrCodeAccessDenied:
		return fmt.Errorf(
			"credentials cannot write to '%s' in bucket '%s'",
			key,
			b.settings.Bucket,
		)
	}

	if cause, ok := errors.AsType[syscall.Errno](err); ok {
		return fmt.Errorf("failed to upload test file to S3: %w", cause)
	}

	return fmt.Errorf("failed to upload test file to S3: %s", b.probeDiagnostic(err))
}

func (b *bucket) probeReadFailure(key string, err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf(
			"failed to connect to the bucket. Please check params: %w",
			context.DeadlineExceeded,
		)
	}

	if response, ok := errors.AsType[minio.ErrorResponse](err); ok && response.Code == s3ErrCodeAccessDenied {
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
		if response, ok := errors.AsType[minio.ErrorResponse](err); ok && response.StatusCode < 500 {
			switch response.Code {
			case s3ErrCodeAccessDenied, "InvalidRequest", "InvalidArgument":
				isLockFailure = probeProtectionReason.MatchString(response.Message)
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
	case errors.Is(err, providers.ErrObjectLock):
		return providers.ErrObjectLock.Error()
	case errors.Is(err, context.DeadlineExceeded):
		return "S3 request timed out"
	case errors.Is(err, errMissingUploadID),
		errors.Is(err, errMissingProbeVersion),
		errors.Is(err, errProbeContent),
		errors.Is(err, errProbeOwnership):
		return err.Error()
	}

	response, ok := errors.AsType[minio.ErrorResponse](err)
	if !ok {
		return "S3 did not return a valid response"
	}

	// A provider can echo signed headers, credentials or URLs in either XML field.
	params, paramsErr := b.getClientParams()
	if paramsErr != nil {
		return "S3 request failed"
	}

	safe := func(value string) bool {
		return value != "" && !strings.Contains(value, params.accessKey) &&
			!strings.Contains(value, params.secretKey) &&
			logging.Redact(value) == value
	}

	reason := fmt.Sprintf("S3 returned HTTP %d", response.StatusCode)
	if probeCode.MatchString(response.Code) && safe(response.Code) {
		reason = response.Code
	}

	if probeMessage.MatchString(response.Message) && safe(response.Message) {
		return reason + ": " + response.Message
	}

	return reason
}

var (
	probeProtectionReason = regexp.MustCompile(
		`(?i)\b((put|get)objectretention|retention|retain-until-date|object[ -]?lock)\b`,
	)
	probeCode    = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]{0,63}$`)
	probeMessage = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9 .,()'-]{0,255}$`)
)
