package s3

import (
	"cmp"
	"context"
	"errors"
	"fmt"
)

// These are terminal on the read path: retrying re-reads the same wrong bytes, and passing them
// downstream would corrupt a stream the decryptor cannot resynchronise (see chunkedManifest).
var (
	ErrChunkSizeMismatch     = errors.New("s3 chunk size mismatch")
	ErrChunkChecksumMismatch = errors.New("s3 chunk checksum mismatch")
)

var (
	errUnsupportedInspection = errors.New("S3 inspection unsupported")
	errRequestFailed         = errors.New("S3 request failed")
	errInspectionUnavailable = errors.New("S3 inspection unavailable")
	errInspectionRefused     = fmt.Errorf("%w: server refused request", errInspectionUnavailable)
)

var (
	errGarageVersioningUnsupported = errors.New("versioning unsupported on Garage 2")
	errDeleteRefused               = errors.New("S3 refused deletion")

	ErrBucketLock      = fmt.Errorf("%w (ObjectLockedByBucketPolicy)", errDeleteRefused)
	ErrActiveRetention = errors.New("S3 retention active")

	errNoObjectLock     = errors.New("S3 bucket has no object lock configuration")
	errRestrictedPolicy = errors.New("S3 policy read restricted")
	errUnsetPolicy      = errors.New("S3 object lock policy unset")
	errMissingUploadID  = errors.New("S3 did not return a multipart upload ID")
	errMissingVersion   = errors.New("S3 version disappeared")
)

var errProbeTimeout = fmt.Errorf("failed to connect to the bucket. Please check params: %w", context.DeadlineExceeded)

var (
	errProbeReadDenied     = errors.New("credentials cannot read back")
	errMissingProbeVersion = errors.New("S3 did not return a version ID for the connection probe")
	errProbeContent        = errors.New("storage returned different content than was written")
	errPermissionDenied    = errors.New("S3 permission denied")
)
var errPreparedSize = errors.New("prepared stream length does not match its declared size")

type responseError struct {
	Code       string
	Message    string
	StatusCode int

	hasProtectionReason bool
}

func (failure responseError) Error() string {
	switch {
	case failure.Code == "InvalidStorageClass":
		return "The storage class is not supported"
	case failure.Code == s3ErrCodeNoSuchBucket:
		return "The specified bucket does not exist"
	case failure.StatusCode == 403 || failure.Code == s3ErrCodeAccessDenied:
		return cmp.Or(failure.Message, "Access Denied")
	default:
		return fmt.Sprintf("S3 request failed: HTTP %d", failure.StatusCode)
	}
}
