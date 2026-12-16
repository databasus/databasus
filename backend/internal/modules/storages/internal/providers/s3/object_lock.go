package s3

import (
	"context"
	"encoding/xml"
	"errors"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"

	"databasus-backend/internal/modules/storages/internal/providers"
)

func getDeadline(now time.Time, days int) (time.Time, error) {
	if days < 1 || days > 366*10000 {
		return time.Time{}, providers.ErrObjectLock
	}
	deadline := now.UTC().AddDate(0, 0, days)
	if deadline.Nanosecond() != 0 {
		deadline = deadline.Truncate(time.Second).Add(time.Second)
	}
	if deadline.Year() > 9999 {
		return time.Time{}, providers.ErrObjectLock
	}
	return deadline, nil
}

func (b *bucket) prepareCreation(ctx context.Context, client *minio.Client, opts *minio.PutObjectOptions) error {
	if b.settings.ObjectLockDays == nil {
		return nil
	}
	var configuration struct {
		XMLName xml.Name   `xml:"ObjectLockConfiguration"`
		Enabled xmlField   `xml:"ObjectLockEnabled"`
		Other   []struct{} `xml:",any"`
		Text    string     `xml:",chardata"`
	}
	err := b.readInspection(ctx, client, s3Inspection{query: url.Values{"object-lock": {""}}, output: &configuration})
	if err != nil || configuration.Enabled.value != "Enabled" || len(configuration.Other) != 0 ||
		strings.TrimSpace(configuration.Text) != "" {
		return providers.ErrObjectLock
	}
	opts.Mode = minio.Compliance
	opts.RetainUntilDate, err = getDeadline(b.provider.clock.Now(), *b.settings.ObjectLockDays)
	return err
}

type committedObject struct {
	key     string
	version string
	minimum time.Time
}

func (object committedObject) hasImmutableVersion() bool {
	return object.version != "" && object.version != "null"
}

func (b *bucket) verifyCommit(ctx context.Context, client *minio.Client, object committedObject) error {
	if object.minimum.IsZero() {
		return nil
	}
	if !object.hasImmutableVersion() {
		return providers.ErrObjectLock
	}
	var retention struct {
		XMLName xml.Name `xml:"Retention"`
		Mode    xmlField
		Until   xmlField `xml:"RetainUntilDate"`
	}
	err := b.readInspection(
		ctx,
		client,
		s3Inspection{
			key:    object.key,
			query:  url.Values{"retention": {""}, "versionId": {object.version}},
			output: &retention,
		},
	)
	until, parseErr := time.Parse(time.RFC3339, retention.Until.value)
	if err != nil || parseErr != nil || retention.Mode.value != "COMPLIANCE" || until.Before(object.minimum) {
		return providers.ErrObjectLock
	}
	if b.recordDeadline != nil {
		if err := b.recordDeadline(ctx, until); err != nil {
			return errors.Join(providers.ErrObjectLock, err)
		}
	}
	return nil
}

func (b *bucket) getWriteClient(ctx context.Context) (*minio.Client, error) {
	if b.settings.ObjectLockDays != nil {
		return b.getClientWithAttempts(ctx, 1)
	}
	return b.getClient(ctx)
}

func (b *bucket) canRetry(request s3Request, err error) bool {
	if errors.Is(err, providers.ErrObjectLock) {
		return false
	}
	if b.settings.ObjectLockDays == nil || request.name == "put_object_part" || request.name == "new_multipart_upload" {
		return isRetryableS3Error(err)
	}
	return isTemporaryRefusalBeforeCommit(err)
}

func isTemporaryRefusalBeforeCommit(err error) bool {
	if operation, ok := errors.AsType[*net.OpError](err); ok && operation.Op == "dial" {
		return true
	}
	response, ok := errors.AsType[minio.ErrorResponse](err)
	return ok && (response.StatusCode == 429 || response.Code == "SlowDown" || response.Code == "Throttling")
}

func isLockProbeFailure(err error) bool {
	if isTemporaryRefusalBeforeCommit(err) {
		return false
	}
	response, ok := errors.AsType[minio.ErrorResponse](err)
	if !ok {
		return true
	}
	switch response.Code {
	case "InvalidStorageClass",
		"NoSuchBucket",
		"InvalidAccessKeyId",
		"SignatureDoesNotMatch",
		"InvalidBucketName",
		"ExpiredToken",
		"InvalidToken",
		"AuthorizationHeaderMalformed":
		return false
	}
	return true
}
