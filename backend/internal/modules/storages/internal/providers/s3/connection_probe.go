package s3

import (
	"bytes"
	"context"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"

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

func (b *bucket) removeProbe(ctx context.Context, client *minio.Client, object committedObject) {
	// Neither the key nor a null version can distinguish a replacement after readback.
	if !object.hasImmutableVersion() {
		return
	}

	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()

	_ = client.RemoveObject(
		cleanup,
		b.settings.Bucket,
		object.key,
		minio.RemoveObjectOptions{VersionID: object.version},
	)
}

func (b *bucket) writeProbe(ctx context.Context, client *minio.Client, isMultipart bool) (probeObject, error) {
	key := b.buildObjectKey(connectionTestObjectName + "-" + uuid.NewString())
	content := []byte(connectionTestObjectContent)
	ownership := uuid.NewString()
	var options minio.PutObjectOptions
	var uploaded minio.UploadInfo
	var err error

	if isMultipart {
		upload := multipartUpload{bucket: b, core: &minio.Core{Client: client}, key: key, owner: ownership}
		uploaded, err = upload.probe(ctx, content)
		if err != nil {
			return probeObject{}, err
		}

		options = upload.options
	} else {
		options = b.putObjectOptions()
		options.SendContentMd5 = true
		options.UserMetadata = map[string]string{"Probe-Owner": ownership}
		if err = b.prepareCreation(ctx, client, &options); err != nil {
			return probeObject{}, err
		}

		uploaded, err = client.PutObject(
			ctx,
			b.settings.Bucket,
			key,
			bytes.NewReader(content),
			int64(len(content)),
			options,
		)
		if err != nil {
			return probeObject{}, b.probeWriteFailure(key, err)
		}
	}

	return probeObject{
		object: committedObject{key: key, version: uploaded.VersionID, minimum: options.RetainUntilDate},
		owner:  ownership,
	}, nil
}

type probeObject struct {
	object committedObject
	owner  string
}

func (b *bucket) verifyProbe(ctx context.Context, client *minio.Client, probe probeObject) error {
	key, version, ownership := probe.object.key, probe.object.version, probe.owner
	content := []byte(connectionTestObjectContent)
	if err := b.verifyCommit(ctx, client, probe.object); err != nil {
		return err
	}

	if version == "" && b.inspectVersioning(ctx, client) != neverVersioned {
		return errMissingProbeVersion
	}

	core := minio.Core{Client: client}
	object, _, headers, err := core.GetObject(ctx, b.settings.Bucket, key, minio.GetObjectOptions{VersionID: version})
	if err != nil {
		return err
	}

	defer func() { _ = object.Close() }()
	stored, err := io.ReadAll(io.LimitReader(object, int64(len(content)+1)))
	if err != nil {
		return err
	}

	if !bytes.Equal(stored, content) {
		return errProbeContent
	}

	if !probe.object.hasImmutableVersion() && headers.Get("X-Amz-Meta-Probe-Owner") != ownership {
		return errProbeOwnership
	}

	return nil
}

func (u *multipartUpload) probe(ctx context.Context, data []byte) (minio.UploadInfo, error) {
	if err := u.start(ctx); err != nil {
		return minio.UploadInfo{}, u.bucket.probeFailure("INITIATE", err)
	}

	defer u.abort(ctx)

	part, err := u.putPart(ctx, 1, data)
	if err != nil {
		return minio.UploadInfo{}, u.bucket.probeFailure("UPLOAD_PART", err)
	}

	completed, err := u.complete(ctx, []minio.CompletePart{{PartNumber: 1, ETag: part.ETag}})
	if err != nil {
		return minio.UploadInfo{}, u.bucket.probeFailure("COMPLETE", err)
	}

	return completed, nil
}
