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

	"github.com/minio/minio-go/v7"

	io_utils "databasus-backend/internal/lib/iox"
)

type multipartUpload struct {
	bucket  *bucket
	core    *minio.Core
	key     string
	id      string
	owner   string
	options minio.PutObjectOptions
}

func (u *multipartUpload) start(ctx context.Context) error {
	u.options = u.bucket.putObjectOptions()
	if u.owner != "" {
		u.options.UserMetadata = map[string]string{"Probe-Owner": u.owner}
	}

	if err := u.bucket.prepareCreation(ctx, u.core.Client, &u.options); err != nil {
		return err
	}

	id, err := u.core.NewMultipartUpload(ctx, u.bucket.settings.Bucket, u.key, u.options)
	if err != nil {
		return err
	}

	if strings.TrimSpace(id) == "" {
		return errMissingUploadID
	}

	u.id = id
	return nil
}

func (u *multipartUpload) putPart(ctx context.Context, number int, data []byte) (minio.ObjectPart, error) {
	// S3 uses Content-MD5 for part integrity, not authentication.
	// nosemgrep: go.lang.security.audit.crypto.use_of_weak_crypto.use-of-md5
	digest := md5.Sum(data)
	return u.core.PutObjectPart(
		ctx,
		u.bucket.settings.Bucket,
		u.key,
		u.id,
		number,
		bytes.NewReader(data),
		int64(len(data)),
		minio.PutObjectPartOptions{Md5Base64: base64.StdEncoding.EncodeToString(digest[:])},
	)
}

func (u *multipartUpload) complete(ctx context.Context, parts []minio.CompletePart) (minio.UploadInfo, error) {
	completed, err := u.core.CompleteMultipartUpload(
		ctx,
		u.bucket.settings.Bucket,
		u.key,
		u.id,
		parts,
		minio.PutObjectOptions{},
	)
	if err == nil {
		u.id = ""
	}

	return completed, err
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

	_ = u.core.AbortMultipartUpload(cleanup, u.bucket.settings.Bucket, u.key, u.id)
}

type backupPart struct {
	number int
	data   []byte
}

func (u *multipartUpload) putBackupPart(
	ctx context.Context,
	logger *slog.Logger,
	piece backupPart,
) (minio.ObjectPart, error) {
	request := s3Request{name: "put_object_part", objectKey: u.key, partNumber: piece.number}
	spec := u.bucket.uploadRetrySpec(logger, request)
	var part minio.ObjectPart
	spec.Send = func(attemptCtx context.Context) error {
		var err error
		part, err = u.putPart(attemptCtx, piece.number, piece.data)
		return err
	}

	err := io_utils.RetryRequest(ctx, spec)
	if err != nil {
		if ctx.Err() != nil {
			return minio.ObjectPart{}, fmt.Errorf("upload cancelled: %w", ctx.Err())
		}

		return minio.ObjectPart{}, fmt.Errorf("failed to upload part %d of %s: %w", piece.number, u.key, err)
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
	var parts []minio.CompletePart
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

		parts = append(parts, minio.CompletePart{PartNumber: number, ETag: part.ETag})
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

	commit := committedObject{key: u.key, version: completed.VersionID, minimum: u.options.RetainUntilDate}
	if err := u.bucket.verifyCommit(ctx, u.core.Client, commit); err != nil {
		return objectSpan{}, false, err
	}

	if stream.singleSize == nil {
		span.SHA256 = hex.EncodeToString(checksum.Sum(nil))
	}

	return span, isLast, nil
}
