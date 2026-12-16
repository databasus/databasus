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
	"time"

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

	first, err := b.writeProbe(ctx, client, false)
	if err != nil {
		return err
	}
	if err = b.verifyProbe(ctx, client, first); err != nil {
		return b.probeReadFailure(first.object.key, err)
	}

	second, err := b.writeProbe(ctx, client, true)
	if err != nil {
		b.removeProbe(ctx, client, first.object)
		return err
	}

	// A missing version on potentially versioned storage makes cleanup unsafe for both probes.
	err = b.verifyProbe(ctx, client, second)
	if errors.Is(err, errMissingProbeVersion) ||
		(errors.Is(err, providers.ErrObjectLock) && !second.object.hasImmutableVersion()) {
		return b.probeFailure("READ_BACK", err)
	}

	b.removeProbe(ctx, client, first.object)
	if err != nil {
		return b.probeFailure("READ_BACK", err)
	}
	b.removeProbe(ctx, client, second.object)
	return nil
}

func (b *bucket) removeProbe(ctx context.Context, client *minio.Client, object committedObject) {
	// Neither the key nor a null version can distinguish a replacement after readback.
	if !object.hasImmutableVersion() {
		return
	}

	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()

	_ = client.RemoveObject(
		cleanup,
		b.settings.Bucket,
		object.key,
		minio.RemoveObjectOptions{VersionID: object.version},
	)
}

func (b *bucket) writeProbe(ctx context.Context, client *minio.Client, isMultipart bool) (probeObject, error) {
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
			return probeObject{}, err
		}
		options = upload.options
	} else {
		options = b.putObjectOptions()
		options.SendContentMd5 = true
		options.UserMetadata = map[string]string{"Probe-Owner": ownership}
		if err = b.prepareCreation(ctx, client, &options); err != nil {
			return probeObject{}, err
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
				return probeObject{}, providers.ErrObjectLock
			}
			if errors.Is(err, context.DeadlineExceeded) {
				return probeObject{}, fmt.Errorf(
					"failed to connect to the bucket. Please check params: %w",
					context.DeadlineExceeded,
				)
			}
			switch minio.ToErrorResponse(err).Code {
			case s3ErrCodeNoSuchBucket:
				return probeObject{}, fmt.Errorf("bucket '%s' does not exist", b.settings.Bucket)
			case s3ErrCodeAccessDenied:
				return probeObject{}, fmt.Errorf(
					"credentials cannot write to '%s' in bucket '%s'",
					key,
					b.settings.Bucket,
				)
			}
			if cause, ok := errors.AsType[syscall.Errno](err); ok {
				return probeObject{}, fmt.Errorf("failed to upload test file to S3: %w", cause)
			}
			return probeObject{}, fmt.Errorf("failed to upload test file to S3: %s", b.probeDiagnostic(err))
		}
	}

	return probeObject{
		object: committedObject{key: key, version: uploaded.VersionID, minimum: options.RetainUntilDate},
		owner:  ownership,
	}, nil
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
	if !probe.object.hasImmutableVersion() && headers.Get("X-Amz-Meta-Probe-Owner") != ownership {
		return errProbeOwnership
	}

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
