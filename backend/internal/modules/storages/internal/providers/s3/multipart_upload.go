package s3

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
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
	return u.core.CompleteMultipartUpload(ctx, u.bucket.settings.Bucket, u.key, u.id, parts, minio.PutObjectOptions{})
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
	var part minio.ObjectPart
	err := u.bucket.retryRequest(
		ctx,
		logger,
		s3Request{name: "put_object_part", objectKey: u.key, partNumber: piece.number},
		func(attemptCtx context.Context) error {
			var err error
			part, err = u.putPart(attemptCtx, piece.number, piece.data)
			return err
		},
	)
	if err != nil {
		if ctx.Err() != nil {
			return minio.ObjectPart{}, fmt.Errorf("upload cancelled: %w", ctx.Err())
		}

		return minio.ObjectPart{}, fmt.Errorf("failed to upload part %d of %s: %w", piece.number, u.key, err)
	}

	return part, nil
}
