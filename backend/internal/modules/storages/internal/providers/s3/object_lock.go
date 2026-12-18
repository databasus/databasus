package s3

import (
	"context"
	"encoding/xml"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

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

type creationOptions struct {
	Mode            types.ObjectLockMode
	RetainUntilDate *time.Time
}

func (b *bucket) readLockConfiguration(ctx context.Context, client *s3.Client, output any) error {
	request := inspectResponse(
		client.GetObjectLockConfiguration,
		&s3.GetObjectLockConfigurationInput{Bucket: &b.settings.Bucket},
	)
	return b.readInspection(ctx, request, output)
}

func (b *bucket) prepareCreation(ctx context.Context, client *s3.Client, opts *creationOptions) error {
	if b.settings.ObjectLockDays == nil {
		return nil
	}
	var configuration struct {
		XMLName xml.Name   `xml:"ObjectLockConfiguration"`
		Enabled xmlField   `xml:"ObjectLockEnabled"`
		Other   []struct{} `xml:",any"`
		Text    string     `xml:",chardata"`
	}
	err := b.readLockConfiguration(ctx, client, &configuration)
	if err != nil || configuration.Enabled.value != "Enabled" || len(configuration.Other) != 0 ||
		strings.TrimSpace(configuration.Text) != "" {
		return providers.ErrObjectLock
	}

	opts.Mode = types.ObjectLockModeCompliance
	deadline, err := getDeadline(b.provider.clock.Now(), *b.settings.ObjectLockDays)
	opts.RetainUntilDate = &deadline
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

func (b *bucket) verifyCommit(ctx context.Context, client *s3.Client, object committedObject) error {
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
	request := inspectResponse(client.GetObjectRetention, &s3.GetObjectRetentionInput{
		Bucket: &b.settings.Bucket, Key: &object.key, VersionId: &object.version,
	})
	err := b.readInspection(ctx, request, &retention)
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

func (b *bucket) getWriteClient(ctx context.Context) (*s3.Client, error) {
	if b.settings.ObjectLockDays != nil {
		return b.getClientWithAttempts(ctx, 1)
	}
	return b.getClient(ctx)
}

func isTemporaryRefusalBeforeCommit(err error) bool {
	if operation, ok := errors.AsType[*net.OpError](err); ok && operation.Op == "dial" {
		return true
	}
	response, ok := getResponseError(err)
	return ok && (response.StatusCode == 429 || response.Code == "SlowDown" || response.Code == "Throttling")
}

func isLockProbeFailure(err error) bool {
	if isTemporaryRefusalBeforeCommit(err) {
		return false
	}
	response, ok := getResponseError(err)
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
