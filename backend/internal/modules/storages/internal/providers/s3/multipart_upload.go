package s3

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	io_utils "databasus-backend/internal/lib/iox"
)

type multipartUpload struct {
	bucket  *bucket
	client  *s3.Client
	key     string
	id      string
	owner   string
	options creationOptions
}

func (u *multipartUpload) start(ctx context.Context) error {
	if err := u.bucket.prepareCreation(ctx, u.client, &u.options); err != nil {
		return err
	}

	started, err := u.client.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{
		Bucket:                    &u.bucket.settings.Bucket,
		Key:                       &u.key,
		StorageClass:              types.StorageClass(u.bucket.settings.StorageClass),
		Metadata:                  probeMetadata(u.owner),
		ObjectLockMode:            u.options.Mode,
		ObjectLockRetainUntilDate: u.options.RetainUntilDate,
	})
	if err != nil {
		return err
	}

	id := aws.ToString(started.UploadId)
	if strings.TrimSpace(id) == "" {
		return errMissingUploadID
	}

	u.id = id
	return nil
}

func contentMD5(payload []byte) *string {
	// S3 uses Content-MD5 for part integrity, not authentication.
	// nosemgrep: go.lang.security.audit.crypto.use_of_weak_crypto.use-of-md5
	digest := md5.Sum(payload)
	return aws.String(base64.StdEncoding.EncodeToString(digest[:]))
}

func (u *multipartUpload) putPart(ctx context.Context, piece backupPart) (*s3.UploadPartOutput, error) {
	return u.client.UploadPart(ctx, &s3.UploadPartInput{
		Bucket:     &u.bucket.settings.Bucket,
		Key:        &u.key,
		UploadId:   &u.id,
		PartNumber: aws.Int32(int32(piece.number)),
		Body:       bytes.NewReader(piece.data),
		ContentMD5: contentMD5(piece.data),
	})
}

func (u *multipartUpload) complete(ctx context.Context, parts []types.CompletedPart) (committedObject, error) {
	completed, err := u.client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket:          &u.bucket.settings.Bucket,
		Key:             &u.key,
		UploadId:        &u.id,
		MultipartUpload: &types.CompletedMultipartUpload{Parts: parts},
	}, func(options *s3.Options) { options.RetryMaxAttempts = 1 })
	if err != nil {
		return committedObject{}, err
	}

	u.id = ""
	return committedObject{
		key:     u.key,
		version: aws.ToString(completed.VersionId),
		minimum: aws.ToTime(u.options.RetainUntilDate),
	}, nil
}

func (u *multipartUpload) abort(ctx context.Context) {
	if u.id == "" {
		return
	}

	timeout := s3DeleteTimeout
	if u.owner != "" {
		timeout = 2 * time.Second
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()

	_, _ = u.client.AbortMultipartUpload(
		cleanup,
		&s3.AbortMultipartUploadInput{Bucket: &u.bucket.settings.Bucket, Key: &u.key, UploadId: &u.id},
	)
}

type backupPart struct {
	number int
	data   []byte
}

func (u *multipartUpload) putBackupPart(
	ctx context.Context,
	logger *slog.Logger,
	piece backupPart,
) (*s3.UploadPartOutput, error) {
	request := s3Request{name: "put_object_part", objectKey: u.key, partNumber: piece.number}
	spec := u.bucket.uploadRetrySpec(logger, request)
	var part *s3.UploadPartOutput
	spec.Send = func(attemptCtx context.Context) error {
		var err error
		part, err = u.putPart(attemptCtx, piece)
		return err
	}

	err := io_utils.RetryRequest(ctx, spec)
	if err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("upload cancelled: %w", ctx.Err())
		}

		return nil, fmt.Errorf("failed to upload part %d of %s: %w", piece.number, u.key, err)
	}

	return part, nil
}

type backupStream struct {
	logger     *slog.Logger
	source     io.Reader
	buffer     []byte
	maxParts   int
	singleSize *int64
}

func (u *multipartUpload) writeObject(ctx context.Context, stream backupStream) (objectSpan, bool, error) {
	spec := u.bucket.uploadRetrySpec(stream.logger, s3Request{name: "new_multipart_upload", objectKey: u.key})
	spec.Send = u.start
	if err := io_utils.RetryRequest(ctx, spec); err != nil {
		return objectSpan{}, false, fmt.Errorf("failed to initiate multipart upload for %s: %w", u.key, err)
	}

	defer u.abort(ctx)

	span := objectSpan{Key: u.key}
	checksum := sha256.New()
	var parts []types.CompletedPart
	isLast := false
	for number := 1; number <= stream.maxParts; number++ {
		if err := ctx.Err(); err != nil {
			return objectSpan{}, false, fmt.Errorf("upload cancelled: %w", err)
		}

		length, isEnd, err := readUploadPart(stream.source, stream.buffer)
		if err != nil {
			return objectSpan{}, false, err
		}

		isLast = isEnd
		if length == 0 {
			break
		}

		piece := backupPart{number: number, data: stream.buffer[:length]}
		part, err := u.putBackupPart(ctx, stream.logger, piece)
		if err != nil {
			return objectSpan{}, false, err
		}

		parts = append(parts, types.CompletedPart{PartNumber: aws.Int32(int32(number)), ETag: part.ETag})
		span.Size += int64(length)
		if stream.singleSize == nil {
			checksum.Write(piece.data)
		}

		if isLast {
			break
		}
	}

	// An exact object boundary is only visible on the next read.
	if len(parts) == 0 {
		return objectSpan{}, true, nil
	}

	if stream.singleSize != nil && span.Size != *stream.singleSize {
		return objectSpan{}, false, errPreparedSize
	}

	// Replaying completion after a lost response can return NoSuchUpload.
	completed, err := u.complete(ctx, parts)
	if err != nil {
		return objectSpan{}, false, fmt.Errorf("failed to complete multipart upload for %s: %w", u.key, err)
	}

	if err := u.bucket.verifyCommit(ctx, u.client, completed); err != nil {
		return objectSpan{}, false, err
	}

	if stream.singleSize == nil {
		span.SHA256 = hex.EncodeToString(checksum.Sum(nil))
	}

	return span, isLast, nil
}
