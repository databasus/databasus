package s3

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/minio/minio-go/v7"
)

func (b *bucket) openFile(ctx context.Context, logger *slog.Logger, fileName string) (io.ReadCloser, error) {
	client, err := b.getClient(ctx)
	if err != nil {
		logger.ErrorContext(
			ctx,
			"failed to build the s3 client",
			slog.Any("bucket", b.settings.Bucket),
			slog.Any("error", err),
		)

		return nil, err
	}

	baseKey := b.buildObjectKey(fileName)

	logger.DebugContext(ctx, "reading file from s3", slog.Any("file_name", fileName), slog.Any("object_key", baseKey))

	manifest, hasManifest, err := b.readManifest(ctx, client, baseKey)
	if err != nil {
		return nil, err
	}

	parts := manifest.Parts
	if !hasManifest {
		objectInfo, err := client.StatObject(ctx, b.settings.Bucket, baseKey, minio.StatObjectOptions{})
		if err != nil {
			if minio.ToErrorResponse(err).StatusCode == http.StatusNotFound {
				return nil, fmt.Errorf("file does not exist in S3: %w", err)
			}

			return nil, fmt.Errorf("failed to stat file in S3: %w", err)
		}

		parts = []objectSpan{{Key: baseKey, Size: objectInfo.Size}}
	}

	return newReassemblingReader(reassemblingReaderSpec{
		streamCtx:           ctx,
		logger:              logger,
		coreClient:          &minio.Core{Client: client},
		bucket:              b.settings.Bucket,
		parts:               parts,
		hasManifestChecksum: hasManifest,
	}), nil
}
