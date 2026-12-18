package s3

import (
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
	errInspectionUnavailable = errors.New("S3 inspection unavailable")
	errInspectionRefused     = fmt.Errorf("%w: server refused request", errInspectionUnavailable)
)

var (
	errGarageVersioningUnsupported = errors.New("versioning unsupported on Garage 2")
	errDeleteRefused               = errors.New("S3 refused deletion")

	errNoObjectLock    = errors.New("S3 bucket has no object lock configuration")
	errUnsetPolicy     = errors.New("S3 object lock policy unset")
	errMissingUploadID = errors.New("S3 did not return a multipart upload ID")
	errMissingVersion  = errors.New("S3 version disappeared")
)

var (
	errProbeReadDenied     = errors.New("credentials cannot read back")
	errMissingProbeVersion = errors.New("S3 did not return a version ID for the connection probe")
	errProbeContent        = errors.New("storage returned different content than was written")
	errProbeOwnership      = errors.New("S3 probe ownership could not be verified")
)
var errPreparedSize = errors.New("prepared stream length does not match its declared size")

type responseError struct {
	Code       string
	Message    string
	StatusCode int
}

type accessDeniedError struct{ cause error }

func (accessDeniedError) Error() string { return "Access Denied" }

func (failure accessDeniedError) Unwrap() error { return failure.cause }
