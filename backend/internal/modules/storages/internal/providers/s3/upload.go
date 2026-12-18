package s3

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/minio/minio-go/v7"

	io_utils "databasus-backend/internal/lib/iox"
	"databasus-backend/internal/modules/storages/internal/providers"
)

const (
	// One part in flight bounds memory and applies backpressure to the backup source.
	defaultInnerPartSize = 16 << 20

	// 4800 MiB stays below the 5 GiB object limit of compatible services.
	defaultMaxPartsPerObject = 300
)

type fileUpload struct {
	bucket       *bucket
	core         *minio.Core
	logger       *slog.Logger
	baseKey      string
	preparedSize *int64
}

func (b *bucket) saveFile(ctx context.Context, access providers.FileAccess, file io.Reader) error {
	logger, fileName := access.Logger, access.FileName

	if ctx.Err() != nil {
		return fmt.Errorf("upload cancelled before start: %w", ctx.Err())
	}

	client, err := b.getWriteClient(ctx)
	if err != nil {
		logger.ErrorContext(
			ctx,
			"failed to build the s3 client",
			slog.Any("bucket", b.settings.Bucket),
			slog.Any("error", err),
		)

		return err
	}

	baseKey := b.buildObjectKey(fileName)
	upload := fileUpload{
		bucket:       b,
		core:         &minio.Core{Client: client},
		logger:       logger,
		baseKey:      baseKey,
		preparedSize: access.PreparedSizeBytes,
	}

	innerPartSize := b.provider.partLayout.innerPartSize

	startedAt := time.Now().UTC()

	logger.DebugContext(ctx, "saving file to s3", slog.Any("file_name", fileName),
		slog.Any("bucket", b.settings.Bucket), slog.Any("object_key", baseKey))

	// One extra byte distinguishes a full single PUT from a multipart upload.
	firstPart := make([]byte, innerPartSize+1)
	firstPartLen, isSingle, err := readUploadPart(file, firstPart[:innerPartSize])
	if err != nil {
		return err
	}

	if !isSingle {
		_, readErr := io.ReadFull(file, firstPart[innerPartSize:])
		if readErr != nil && readErr != io.EOF {
			return fmt.Errorf("read error: %w", readErr)
		}

		isSingle = readErr == io.EOF
	}

	if isSingle {
		if access.PreparedSizeBytes != nil && int64(firstPartLen) != *access.PreparedSizeBytes {
			return errPreparedSize
		}

		request := s3Request{name: "put_object", objectKey: baseKey}
		if err := upload.putObject(ctx, request, firstPart[:firstPartLen]); err != nil {
			err = fmt.Errorf("failed to upload file to S3: %w", err)
			logger.ErrorContext(ctx, "failed to save file to s3", slog.Any("file_name", fileName),
				slog.Any("object_key", baseKey), slog.Any("error", err))

			return err
		}

		logger.DebugContext(ctx, "saved file to s3",
			slog.String("file_name", fileName),
			slog.String("object_key", baseKey),
			slog.Float64("size_mb", float64(firstPartLen)/(1024*1024)),
			slog.Duration("duration", time.Since(startedAt)))

		return nil
	}

	source := io.MultiReader(bytes.NewReader(firstPart), file)

	logger.DebugContext(ctx, "stream exceeds one part, using multipart upload",
		slog.Any("file_name", fileName), slog.Any("object_key", baseKey))

	if err := upload.uploadMultipart(ctx, source); err != nil {
		_ = b.deleteFile(context.WithoutCancel(ctx), access)
		logger.ErrorContext(ctx, "failed to save multipart file to s3", slog.Any("file_name", fileName),
			slog.Any("object_key", baseKey), slog.Any("error", err))

		return err
	}

	logger.DebugContext(ctx, "saved multipart file to s3",
		slog.String("file_name", fileName),
		slog.String("object_key", baseKey),
		slog.Duration("duration", time.Since(startedAt)))

	return nil
}

func (f *fileUpload) uploadMultipart(ctx context.Context, source io.Reader) error {
	layout := f.bucket.provider.partLayout
	stream := backupStream{
		logger:   f.logger,
		source:   source,
		buffer:   make([]byte, layout.innerPartSize),
		maxParts: layout.maxPartsPerObject,
	}

	if layout.fitsPreparedObject(f.preparedSize) {
		stream.singleSize = f.preparedSize
		stream.maxParts = int(*stream.singleSize/int64(layout.innerPartSize)) + 1

		upload := multipartUpload{bucket: f.bucket, core: f.core, key: f.baseKey}
		_, _, err := upload.writeObject(ctx, stream)

		return err
	}

	manifest := chunkedManifest{Version: manifestVersion}
	for {
		key := partObjectKey(f.baseKey, len(manifest.Parts)+1)
		upload := multipartUpload{bucket: f.bucket, core: f.core, key: key}
		span, isLast, err := upload.writeObject(ctx, stream)
		if err != nil {
			return err
		}

		if span.Size > 0 {
			manifest.Parts = append(manifest.Parts, span)
			manifest.TotalSize += span.Size
		}

		if isLast {
			break
		}
	}

	if f.preparedSize != nil && manifest.TotalSize != *f.preparedSize {
		return errPreparedSize
	}

	return f.writeManifest(ctx, manifest)
}

func (f *fileUpload) putObject(ctx context.Context, request s3Request, payload []byte) error {
	opts := f.bucket.putObjectOptions()
	opts.SendContentMd5 = true
	opts.ContentType = request.contentType
	client := f.core.Client

	spec := f.bucket.uploadRetrySpec(f.logger, request)
	if f.bucket.settings.ObjectLockDays != nil {
		spec.IsRetryableError = func(err error) bool {
			return !errors.Is(err, providers.ErrObjectLock) && isTemporaryRefusalBeforeCommit(err)
		}
	}

	spec.Send = func(attemptCtx context.Context) error {
		if err := f.bucket.prepareCreation(attemptCtx, client, &opts); err != nil {
			return err
		}

		uploaded, err := client.PutObject(
			attemptCtx,
			f.bucket.settings.Bucket,
			request.objectKey,
			bytes.NewReader(payload),
			int64(len(payload)),
			opts,
		)
		if err != nil {
			return err
		}

		return f.bucket.verifyCommit(
			attemptCtx,
			client,
			committedObject{key: request.objectKey, version: uploaded.VersionID, minimum: opts.RetainUntilDate},
		)
	}

	return io_utils.RetryRequest(ctx, spec)
}

func (layout partLayout) fitsPreparedObject(size *int64) bool {
	limit := layout.maxPreparedSize
	if limit == 0 {
		limit = 5 << 30
	}

	return size != nil && *size <= limit
}

func readUploadPart(source io.Reader, buffer []byte) (int, bool, error) {
	length, err := io.ReadFull(source, buffer)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return 0, false, fmt.Errorf("read error: %w", err)
	}

	return length, err != nil, nil
}
