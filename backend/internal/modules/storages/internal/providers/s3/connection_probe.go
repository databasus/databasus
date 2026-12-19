package s3

import (
	"bytes"
	"cmp"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"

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

	if err = b.verifyProbe(ctx, client, &first); err != nil {
		return b.probeReadFailure(first.object.key, err)
	}

	second, err := b.writeProbe(ctx, client, true)
	if err != nil {
		b.removeProbe(ctx, client, first)
		return err
	}

	// A missing version on potentially versioned storage makes cleanup unsafe for both probes.
	err = b.verifyProbe(ctx, client, &second)
	if errors.Is(err, errMissingProbeVersion) ||
		(errors.Is(err, providers.ErrObjectLock) && !second.object.hasImmutableVersion()) {
		return b.probeFailure("READ_BACK", err)
	}

	b.removeProbe(ctx, client, first)
	if err != nil {
		return b.probeFailure("READ_BACK", err)
	}

	b.removeProbe(ctx, client, second)
	return nil
}

func (b *bucket) removeProbe(ctx context.Context, client *s3.Client, probe probeObject) {
	// Neither the key nor a null version can distinguish a replacement after readback.
	if !probe.hasConfirmedVersion {
		return
	}

	object := probe.object
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()

	_, _ = client.DeleteObject(
		cleanup,
		&s3.DeleteObjectInput{Bucket: &b.settings.Bucket, Key: &object.key, VersionId: &object.version},
	)
}

func (b *bucket) writeProbe(ctx context.Context, client *s3.Client, isMultipart bool) (probeObject, error) {
	key := b.buildObjectKey(connectionTestObjectName + "-" + uuid.NewString())
	content := []byte(connectionTestObjectContent)
	ownership := uuid.NewString()

	var uploaded committedObject
	var err error

	if isMultipart {
		upload := multipartUpload{bucket: b, client: client, key: key, owner: ownership}
		uploaded, err = upload.probe(ctx, content)
		if err != nil {
			return probeObject{}, err
		}
	} else {
		uploaded, err = b.put(ctx, client, objectWrite{key: key, owner: ownership, payload: content})
		if err != nil {
			return probeObject{}, b.probeWriteFailure(key, err)
		}
	}

	return probeObject{object: uploaded, owner: ownership}, nil
}

type probeObject struct {
	object              committedObject
	owner               string
	hasConfirmedVersion bool
}

func (b *bucket) verifyProbe(ctx context.Context, client *s3.Client, probe *probeObject) error {
	if err := b.verifyCommit(ctx, client, probe.object); err != nil {
		return err
	}

	version := probe.object.version
	var readErr error

	if version != "" {
		readErr = b.readProbe(ctx, client, probe)
		if readErr == nil && (probe.hasConfirmedVersion || version == "null") {
			return nil
		}

		isUnsupported := getStatusCode(readErr) == http.StatusNotImplemented &&
			getErrorCode(readErr) == "NotImplemented"
		if !probe.object.minimum.IsZero() &&
			(readErr == nil || errors.Is(readErr, errMissingVersion) || isUnsupported) {
			return errors.Join(providers.ErrObjectLock, readErr)
		}

		if readErr != nil && !isUnsupported {
			return readErr
		}
	}

	if b.inspectVersioning(ctx, client) == versionHistory {
		if version == "" {
			return errMissingProbeVersion
		}

		return cmp.Or(readErr, errMissingVersion)
	}

	if version != "" && readErr == nil {
		return nil
	}

	byKey := *probe
	byKey.object.version = ""
	return b.readProbe(ctx, client, &byKey)
}

func (b *bucket) readProbe(ctx context.Context, client *s3.Client, probe *probeObject) error {
	request := inspectResponse(client.GetObject, &s3.GetObjectInput{
		Bucket: &b.settings.Bucket, Key: &probe.object.key, VersionId: optionalValue(probe.object.version),
	})

	var verification error
	err := request(ctx, func(response *http.Response) {
		verification = probe.checkReadback(response)
	})
	if err != nil {
		return err
	}

	return verification
}

func (probe *probeObject) checkReadback(response *http.Response) error {
	if response.StatusCode != http.StatusOK {
		return probeResponseFailure(response)
	}

	if !hasConsistentErrorHeaders(response, "") {
		return errInspectionUnavailable
	}

	owners := response.Header.Values("X-Amz-Meta-Probe-Owner")
	if len(owners) != 1 || owners[0] != probe.owner {
		return errProbeOwnership
	}

	content := []byte(connectionTestObjectContent)
	stored, err := io.ReadAll(io.LimitReader(response.Body, int64(len(content)+1)))
	if err != nil {
		return safeTransportError(err)
	}

	if !bytes.Equal(stored, content) {
		return errProbeContent
	}

	versions := response.Header.Values("X-Amz-Version-Id")
	version := probe.object.version
	if len(versions) == 0 {
		return nil
	}

	if len(versions) != 1 || versions[0] == "" || version != "" && versions[0] != version {
		return errMissingVersion
	}

	probe.hasConfirmedVersion = probe.object.hasImmutableVersion()
	return nil
}

func probeResponseFailure(response *http.Response) error {
	var failure struct {
		XMLName       xml.Name `xml:"Error"`
		Code, Message xmlField
	}

	status := response.StatusCode
	if decodeInspection(response.Body, &failure) != nil || !hasConsistentErrorHeaders(response, failure.Code.value) {
		return responseError{StatusCode: status}
	}

	return responseError{
		StatusCode: status,
		Code:       getResponseCode(failure.Code.value),
		Message:    getSafeMessage(failure.Message.value),
	}
}

func (u *multipartUpload) probe(ctx context.Context, data []byte) (committedObject, error) {
	if err := u.start(ctx); err != nil {
		return committedObject{}, u.bucket.probeFailure("INITIATE", err)
	}

	defer u.abort(ctx)

	part, err := u.putPart(ctx, backupPart{number: 1, data: data})
	if err != nil {
		return committedObject{}, u.bucket.probeFailure("UPLOAD_PART", err)
	}

	completed, err := u.complete(ctx, []types.CompletedPart{{PartNumber: aws.Int32(1), ETag: part.ETag}})
	if err != nil {
		return committedObject{}, u.bucket.probeFailure("COMPLETE", err)
	}

	return completed, nil
}
