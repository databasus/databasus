package s3

import (
	"errors"
	"fmt"
	"log/slog"

	io_utils "databasus-backend/internal/lib/iox"
	"databasus-backend/internal/modules/storages/internal/providers"
)

type s3Request struct {
	contentType string
	name        string
	objectKey   string
	partNumber  int
}

func (b *bucket) uploadRetrySpec(logger *slog.Logger, request s3Request) io_utils.RequestRetrySpec {
	description := fmt.Sprintf("%s of %s", request.name, request.objectKey)
	attributes := []slog.Attr{slog.String("request", request.name), slog.String("object_key", request.objectKey)}
	if request.partNumber > 0 {
		description = fmt.Sprintf("part %d of %s", request.partNumber, request.objectKey)
		attributes = append(attributes, slog.Int("part_number", request.partNumber))
	}

	return io_utils.RequestRetrySpec{
		Logger:             logger,
		RetryPolicySpec:    b.provider.uploadRetry,
		RequestDescription: description,
		LogAttributes:      attributes,
		IsRetryableError: func(err error) bool {
			return !errors.Is(err, providers.ErrObjectLock) && isRetryableS3Error(err)
		},
	}
}
