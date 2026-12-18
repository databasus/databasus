package s3

import (
	"bytes"
	"context"
	"errors"
	"io"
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

func (b *bucket) removeProbe(ctx context.Context, client *s3.Client, object committedObject) {
	// Neither the key nor a null version can distinguish a replacement after readback.
	if !object.hasImmutableVersion() {
		return
	}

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
	object committedObject
	owner  string
}

func (b *bucket) verifyProbe(ctx context.Context, client *s3.Client, probe probeObject) error {
	key, version, ownership := probe.object.key, probe.object.version, probe.owner
	content := []byte(connectionTestObjectContent)
	if err := b.verifyCommit(ctx, client, probe.object); err != nil {
		return err
	}

	if version == "" && b.inspectVersioning(ctx, client) != neverVersioned {
		return errMissingProbeVersion
	}

	object, err := client.GetObject(
		ctx,
		&s3.GetObjectInput{Bucket: &b.settings.Bucket, Key: &key, VersionId: optionalValue(version)},
	)
	if err != nil {
		return err
	}

	defer func() { _ = object.Body.Close() }()
	stored, err := io.ReadAll(io.LimitReader(object.Body, int64(len(content)+1)))
	if err != nil {
		return err
	}

	if !bytes.Equal(stored, content) {
		return errProbeContent
	}

	if !probe.object.hasImmutableVersion() && object.Metadata["probe-owner"] != ownership {
		return errProbeOwnership
	}

	return nil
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
