package s3

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"syscall"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"

	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/modules/storages/internal/providers"
)

// Backup credentials can intentionally deny deletion, so removal is best effort.
func (b *bucket) testConnection(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s3ConnectionTestTimeout)
	defer cancel()

	client, err := b.getClientWithAttempts(ctx, 1)
	if err != nil {
		return err
	}

	if err = b.checkProbe(ctx, client, false); err != nil {
		return err
	}
	return b.checkProbe(ctx, client, true)
}

func (b *bucket) checkProbe(ctx context.Context, client *minio.Client, isMultipart bool) error {
	key := b.buildObjectKey(connectionTestObjectName + "-" + uuid.NewString())
	content := []byte(connectionTestObjectContent)
	ownership := uuid.NewString()
	var options minio.PutObjectOptions
	var uploaded minio.UploadInfo
	var err error

	if isMultipart {
		upload := multipartUpload{bucket: b, core: &minio.Core{Client: client}, key: key, owner: ownership}
		uploaded, err = upload.probe(ctx, content)
		if err != nil {
			return err
		}
		options = upload.options
	} else {
		options = b.putObjectOptions()
		options.SendContentMd5 = true
		options.UserMetadata = map[string]string{"Probe-Owner": ownership}
		if err = b.prepareCreation(ctx, client, &options); err != nil {
			return err
		}

		uploaded, err = client.PutObject(
			ctx,
			b.settings.Bucket,
			key,
			bytes.NewReader(content),
			int64(len(content)),
			options,
		)
		if err != nil {
			if b.settings.ObjectLockDays != nil && isLockProbeFailure(err) {
				return providers.ErrObjectLock
			}
			if errors.Is(err, context.DeadlineExceeded) {
				return fmt.Errorf("failed to connect to the bucket. Please check params: %w", context.DeadlineExceeded)
			}
			switch minio.ToErrorResponse(err).Code {
			case s3ErrCodeNoSuchBucket:
				return fmt.Errorf("bucket '%s' does not exist", b.settings.Bucket)
			case s3ErrCodeAccessDenied:
				return fmt.Errorf("credentials cannot write to '%s' in bucket '%s'", key, b.settings.Bucket)
			}
			if cause, ok := errors.AsType[syscall.Errno](err); ok {
				return fmt.Errorf("failed to upload test file to S3: %w", cause)
			}
			return fmt.Errorf("failed to upload test file to S3: %s", b.probeDiagnostic(err))
		}
	}

	err = b.verifyProbe(
		ctx,
		client,
		probeObject{
			object: committedObject{key: key, version: uploaded.VersionID, minimum: options.RetainUntilDate},
			owner:  ownership,
		},
	)
	if err == nil {
		return nil
	}
	if isMultipart {
		return b.probeFailure("READ_BACK", err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("failed to connect to the bucket. Please check params: %w", context.DeadlineExceeded)
	}
	if response, ok := errors.AsType[minio.ErrorResponse](err); ok && response.Code == s3ErrCodeAccessDenied {
		return fmt.Errorf("%w from '%s', so restores would fail", errProbeReadDenied, key)
	}
	if errors.Is(err, providers.ErrObjectLock) {
		return providers.ErrObjectLock
	}
	return fmt.Errorf("failed to read test file from S3: %s", b.probeDiagnostic(err))
}

type probeObject struct {
	object committedObject
	owner  string
}

func (b *bucket) verifyProbe(ctx context.Context, client *minio.Client, probe probeObject) error {
	key, version, ownership := probe.object.key, probe.object.version, probe.owner
	content := []byte(connectionTestObjectContent)
	if err := b.verifyCommit(
		ctx,
		client,
		probe.object,
	); err != nil {
		return err
	}
	if version == "" && b.inspectVersioning(ctx, client) != neverVersioned {
		return errMissingProbeVersion
	}

	core := minio.Core{Client: client}
	object, _, headers, err := core.GetObject(ctx, b.settings.Bucket, key, minio.GetObjectOptions{VersionID: version})
	if err != nil {
		return err
	}
	defer func() { _ = object.Close() }()
	stored, err := io.ReadAll(io.LimitReader(object, int64(len(content)+1)))
	if err != nil {
		return err
	}
	if !bytes.Equal(stored, content) {
		return errProbeContent
	}
	if version == "" || version == "null" {
		if headers.Get("X-Amz-Meta-Probe-Owner") != ownership {
			return errProbeOwnership
		}
		// An ETag cannot distinguish a replacement with identical bytes.
		return nil
	}
	_ = client.RemoveObject(ctx, b.settings.Bucket, key, minio.RemoveObjectOptions{VersionID: version})
	return nil
}

func (u *multipartUpload) probe(ctx context.Context, data []byte) (minio.UploadInfo, error) {
	if err := u.start(ctx); err != nil {
		return minio.UploadInfo{}, u.bucket.probeFailure("INITIATE", err)
	}

	part, err := u.putPart(ctx, 1, data)
	if err != nil {
		u.abort(ctx)
		return minio.UploadInfo{}, u.bucket.probeFailure("UPLOAD_PART", err)
	}

	result, err := u.complete(ctx, []minio.CompletePart{{PartNumber: 1, ETag: part.ETag}})
	if err != nil {
		u.abort(ctx)
		return minio.UploadInfo{}, u.bucket.probeFailure("COMPLETE", err)
	}
	return result, nil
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
