package s3

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	io_utils "databasus-backend/internal/lib/iox"
	"databasus-backend/internal/modules/storages/internal/providers"
)

// bucket is one S3 storage while a call runs: the settings it was called with and the provider
// that keeps the connections.
type bucket struct {
	recordDeadline func(context.Context, time.Time) error
	provider       *Provider
	settings       Settings
}

const (
	s3ConnectTimeout      = 30 * time.Second
	s3ResponseTimeout     = 30 * time.Second
	s3IdleConnTimeout     = 90 * time.Second
	s3TLSHandshakeTimeout = 30 * time.Second
	s3DeleteTimeout       = 30 * time.Second

	s3ConnectionTestTimeout = 10 * time.Second

	connectionTestObjectName    = "databasus-connection-test"
	connectionTestObjectContent = "databasus connection test"

	// defaultInnerPartSize is the multipart part we feed S3 for one object. 16 MiB balances
	// memory against request count and creates backpressure to pg_dump: we keep one part in
	// flight and wait for S3 to confirm it before reading the next, so pipeline memory does not
	// grow with the database size (docs/architecture.md, "Backup data flow").
	defaultInnerPartSize = 16 * 1024 * 1024

	// defaultMaxPartsPerObject caps inner parts per object; once reached we roll to the next
	// object. Effective object size = defaultMaxPartsPerObject * defaultInnerPartSize = 4800 MiB,
	// under the 5 GiB object cap that AWS sets for a single upload and that S3-compatible services
	// copy for whole objects (Neon Object Storage documents 10 GiB, other sources give it 5 GiB).
	// Because we stream dumps of unknown size, we write blind to that smallest common cap, so one
	// backup fits any service without knowing its real limit; the object count, not memory, scales
	// with the database size. Reading follows the manifest, so files written with larger objects
	// still read back.
	defaultMaxPartsPerObject = 300

	manifestSuffix  = ".parts"
	partSuffix      = ".part"
	partIndexDigits = 6
	manifestVersion = 1

	s3ErrCodeNoSuchBucket = "NoSuchBucket"
	s3ErrCodeAccessDenied = "AccessDenied"
	s3ErrCodeNoSuchKey    = "NoSuchKey"
)

func (b *bucket) saveFile(ctx context.Context, access providers.FileAccess, file io.Reader) error {
	logger, fileName := access.Logger, access.FileName
	select {
	case <-ctx.Done():
		return fmt.Errorf("upload cancelled before start: %w", ctx.Err())
	default:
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
	innerPartSize := b.provider.partLayout.innerPartSize

	startedAt := time.Now().UTC()

	logger.DebugContext(ctx, "saving file to s3", slog.Any("file_name", fileName),
		slog.Any("bucket", b.settings.Bucket), slog.Any("object_key", baseKey))

	// Look ahead by one inner part to choose the layout. A stream that fits in a single inner part
	// (WAL segments, .manifest files, small dumps, empty files) is written as one
	// plain object {fileName} with no manifest, exactly as legacy backups are. Anything larger is
	// split across {fileName}.partNNNNNN objects described by a {fileName}.parts manifest.
	firstPart := make([]byte, innerPartSize)
	firstPartLen, readErr := io.ReadFull(file, firstPart)
	if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
		return fmt.Errorf("read error: %w", readErr)
	}

	if readErr == io.EOF || readErr == io.ErrUnexpectedEOF {
		if err := b.uploadSingleObject(ctx, logger, client, baseKey, firstPart[:firstPartLen]); err != nil {
			logger.ErrorContext(ctx, "failed to save file to s3", slog.Any("file_name", fileName),
				slog.Any("object_key", baseKey), slog.Any("error", err))

			return err
		}

		reportSaveToS3(
			ctx,
			logger,
			savedObject{FileName: fileName, ObjectKey: baseKey, SizeBytes: int64(firstPartLen), StartedAt: startedAt},
		)

		return nil
	}

	// The first part filled exactly: peek one more byte to tell "stream is exactly one inner part"
	// (still single object, e.g. a 16 MiB WAL segment) from "stream is larger" (chunked).
	peek := make([]byte, 1)
	peekLen, peekErr := io.ReadFull(file, peek)
	if peekErr != nil && peekErr != io.EOF {
		return fmt.Errorf("read error: %w", peekErr)
	}

	if peekLen == 0 {
		if err := b.uploadSingleObject(ctx, logger, client, baseKey, firstPart); err != nil {
			logger.ErrorContext(ctx, "failed to save file to s3", slog.Any("file_name", fileName),
				slog.Any("object_key", baseKey), slog.Any("error", err))

			return err
		}

		reportSaveToS3(
			ctx,
			logger,
			savedObject{FileName: fileName, ObjectKey: baseKey, SizeBytes: int64(len(firstPart)), StartedAt: startedAt},
		)

		return nil
	}

	coreClient := &minio.Core{Client: client}

	source := io.MultiReader(bytes.NewReader(firstPart), bytes.NewReader(peek[:peekLen]), file)

	logger.DebugContext(ctx, "stream exceeds one part, saving to s3 as a chunked object",
		slog.Any("file_name", fileName), slog.Any("object_key", baseKey))

	if err := b.uploadChunked(ctx, logger, coreClient, client, baseKey, source); err != nil {
		_ = b.deleteFile(context.WithoutCancel(ctx), access)
		logger.ErrorContext(ctx, "failed to save chunked file to s3", slog.Any("file_name", fileName),
			slog.Any("object_key", baseKey), slog.Any("error", err))

		return err
	}

	logger.DebugContext(ctx, "saved chunked file to s3",
		slog.String("file_name", fileName),
		slog.String("object_key", baseKey),
		slog.Duration("duration", time.Since(startedAt)))

	return nil
}

type savedObject struct {
	FileName  string
	ObjectKey string
	SizeBytes int64
	StartedAt time.Time
}

func reportSaveToS3(ctx context.Context, logger *slog.Logger, saved savedObject) {
	logger.DebugContext(ctx, "saved file to s3",
		slog.String("file_name", saved.FileName),
		slog.String("object_key", saved.ObjectKey),
		slog.Float64("size_mb", float64(saved.SizeBytes)/(1024*1024)),
		slog.Duration("duration", time.Since(saved.StartedAt)))
}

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

	coreClient := &minio.Core{Client: client}

	baseKey := b.buildObjectKey(fileName)

	logger.DebugContext(ctx, "reading file from s3", slog.Any("file_name", fileName), slog.Any("object_key", baseKey))

	manifest, hasManifest, err := b.readManifest(ctx, coreClient.Client, baseKey)
	if err != nil {
		return nil, err
	}

	if hasManifest {
		return newReassemblingReader(reassemblingReaderSpec{
			streamCtx:           ctx,
			logger:              logger,
			coreClient:          coreClient,
			bucket:              b.settings.Bucket,
			parts:               manifest.Parts,
			hasManifestChecksum: true,
		}), nil
	}

	objectInfo, err := coreClient.StatObject(ctx, b.settings.Bucket, baseKey, minio.StatObjectOptions{})
	if err != nil {
		if minio.ToErrorResponse(err).StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("file does not exist in S3: %w", err)
		}

		return nil, fmt.Errorf("failed to stat file in S3: %w", err)
	}

	return newReassemblingReader(reassemblingReaderSpec{
		streamCtx:  ctx,
		logger:     logger,
		coreClient: coreClient,
		bucket:     b.settings.Bucket,
		parts:      []objectSpan{{Key: baseKey, Size: objectInfo.Size}},
	}), nil
}

// Backup credentials can intentionally deny deletion, so removal is best effort.
func (b *bucket) testConnection(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s3ConnectionTestTimeout)
	defer cancel()

	client, err := b.getWriteClient(ctx)
	if err != nil {
		return err
	}

	key := b.buildObjectKey(connectionTestObjectName + "-" + uuid.NewString())
	content := []byte(connectionTestObjectContent)
	ownership := uuid.NewString()
	options := b.putObjectOptions()
	options.SendContentMd5 = true
	options.UserMetadata = map[string]string{"Probe-Owner": ownership}
	if err = b.prepareCreation(ctx, client, &options); err != nil {
		return err
	}

	uploaded, err := client.PutObject(
		ctx,
		b.settings.Bucket,
		key,
		bytes.NewReader(content),
		int64(len(content)),
		options,
	)
	if err != nil {
		if b.settings.ObjectLockDays != nil && isLockProbeFailure(err) {
			return providers.ErrObjectLock
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return errors.New("failed to connect to the bucket. Please check params")
		}
		switch minio.ToErrorResponse(err).Code {
		case s3ErrCodeNoSuchBucket:
			return fmt.Errorf("bucket '%s' does not exist", b.settings.Bucket)
		case s3ErrCodeAccessDenied:
			return fmt.Errorf("credentials cannot write to '%s' in bucket '%s'", key, b.settings.Bucket)
		}
		return fmt.Errorf("failed to upload test file to S3: %w", err)
	}

	version := uploaded.VersionID
	if err = b.verifyCommit(
		ctx,
		client,
		committedObject{key: key, version: version, minimum: options.RetainUntilDate},
	); err != nil {
		return err
	}
	if version == "" && b.inspectVersioning(ctx, client) != neverVersioned {
		return errors.New("S3 did not return a version ID for the connection probe")
	}

	core := minio.Core{Client: client}
	object, _, headers, err := core.GetObject(ctx, b.settings.Bucket, key, minio.GetObjectOptions{VersionID: version})
	if err != nil {
		return b.describeConnectionProbeReadError(err, key)
	}
	defer func() { _ = object.Close() }()
	stored, err := io.ReadAll(io.LimitReader(object, int64(len(content)+1)))
	if err != nil {
		return b.describeConnectionProbeReadError(err, key)
	}
	if !bytes.Equal(stored, content) {
		return fmt.Errorf("storage returned different content than was written to '%s'", key)
	}
	if version == "" || version == "null" {
		if headers.Get("X-Amz-Meta-Probe-Owner") != ownership {
			return errors.New("S3 probe ownership could not be verified")
		}
		// An ETag cannot distinguish a replacement with identical bytes.
		return nil
	}
	_ = client.RemoveObject(ctx, b.settings.Bucket, key, minio.RemoveObjectOptions{VersionID: version})
	return nil
}

func (b *bucket) describeConnectionProbeReadError(err error, objectKey string) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return errors.New("failed to connect to the bucket. Please check params")
	}

	if minio.ToErrorResponse(err).Code == s3ErrCodeAccessDenied {
		return fmt.Errorf("credentials cannot read back from '%s', so restores would fail", objectKey)
	}

	return fmt.Errorf("failed to read test file from S3: %w", err)
}

func (b *bucket) uploadSingleObject(
	ctx context.Context,
	logger *slog.Logger,
	client *minio.Client,
	objectKey string,
	data []byte,
) error {
	opts := b.putObjectOptions()
	opts.SendContentMd5 = true

	err := b.putObject(
		ctx,
		logger,
		client,
		objectUpload{request: s3Request{name: "put_object", objectKey: objectKey}, data: data, options: opts},
	)
	if err != nil {
		return fmt.Errorf("failed to upload file to S3: %w", err)
	}

	return nil
}

func (b *bucket) uploadChunked(
	ctx context.Context,
	logger *slog.Logger,
	coreClient *minio.Core,
	client *minio.Client,
	baseKey string,
	source io.Reader,
) error {
	innerPartSize := b.provider.partLayout.innerPartSize
	maxParts := b.provider.partLayout.maxPartsPerObject
	buf := make([]byte, innerPartSize)

	var objectSpans []objectSpan
	var totalSize int64

	abortUpload := func(objectKey, uploadID string) {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s3DeleteTimeout)
		defer cancel()

		_ = coreClient.AbortMultipartUpload(cleanupCtx, b.settings.Bucket, objectKey, uploadID)
	}

	objectIndex := 1
	sourceEnded := false

	for !sourceEnded {
		objectKey := partObjectKey(baseKey, objectIndex)

		var creation minio.PutObjectOptions
		uploadID, err := b.startMultipartUpload(ctx, logger, coreClient, objectKey, &creation)
		if err != nil {
			return fmt.Errorf("failed to initiate multipart upload for %s: %w", objectKey, err)
		}

		var parts []minio.CompletePart
		objectHasher := sha256.New()
		var objectSize int64

		for partNumber := 1; partNumber <= maxParts; partNumber++ {
			select {
			case <-ctx.Done():
				abortUpload(objectKey, uploadID)
				return fmt.Errorf("upload cancelled: %w", ctx.Err())
			default:
			}

			partLen, readErr := io.ReadFull(source, buf)
			if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
				abortUpload(objectKey, uploadID)
				return fmt.Errorf("read error: %w", readErr)
			}

			if partLen == 0 && readErr == io.EOF {
				sourceEnded = true
				break
			}

			if err := b.putInnerPart(
				ctx,
				logger,
				coreClient,
				objectKey,
				uploadID,
				partNumber,
				buf[:partLen],
				objectHasher,
				&parts,
			); err != nil {
				abortUpload(objectKey, uploadID)
				return err
			}

			objectSize += int64(partLen)

			if readErr == io.EOF || readErr == io.ErrUnexpectedEOF {
				sourceEnded = true
				break
			}
		}

		// The source ended exactly on the previous object's boundary, so this object got no data.
		if len(parts) == 0 {
			abortUpload(objectKey, uploadID)
			break
		}

		completed, err := coreClient.CompleteMultipartUpload(
			ctx,
			b.settings.Bucket,
			objectKey,
			uploadID,
			parts,
			b.putObjectOptions(),
		)
		if err != nil {
			abortUpload(objectKey, uploadID)
			return fmt.Errorf("failed to complete multipart upload for %s: %w", objectKey, err)
		}

		if err = b.verifyCommit(
			ctx,
			client,
			committedObject{key: objectKey, version: completed.VersionID, minimum: creation.RetainUntilDate},
		); err != nil {
			return err
		}

		objectSpans = append(objectSpans, objectSpan{
			Key:    objectKey,
			Size:   objectSize,
			SHA256: hex.EncodeToString(objectHasher.Sum(nil)),
		})
		totalSize += objectSize
		objectIndex++
	}

	manifest := chunkedManifest{
		Version:   manifestVersion,
		TotalSize: totalSize,
		Parts:     objectSpans,
	}

	if err := b.writeManifest(ctx, logger, client, baseKey, manifest); err != nil {
		return err
	}

	return nil
}

func (b *bucket) startMultipartUpload(
	ctx context.Context,
	logger *slog.Logger,
	coreClient *minio.Core,
	objectKey string,
	creation *minio.PutObjectOptions,
) (string, error) {
	var uploadID string

	err := b.retryRequest(ctx, logger, s3Request{name: "new_multipart_upload", objectKey: objectKey, partNumber: 0},
		func(attemptCtx context.Context) error {
			*creation = b.putObjectOptions()
			if err := b.prepareCreation(attemptCtx, coreClient.Client, creation); err != nil {
				return err
			}
			startedUploadID, err := coreClient.NewMultipartUpload(
				attemptCtx, b.settings.Bucket, objectKey, *creation,
			)
			uploadID = startedUploadID

			return err
		})

	return uploadID, err
}

func (b *bucket) putInnerPart(
	ctx context.Context,
	logger *slog.Logger,
	coreClient *minio.Core,
	objectKey string,
	uploadID string,
	partNumber int,
	partData []byte,
	objectHasher hash.Hash,
	parts *[]minio.CompletePart,
) error {
	// S3 requires a Content-MD5 checksum for each part; it checks integrity, not authenticity.
	// nosemgrep: go.lang.security.audit.crypto.use_of_weak_crypto.use-of-md5
	partMd5 := md5.Sum(partData)
	md5Base64 := base64.StdEncoding.EncodeToString(partMd5[:])

	var part minio.ObjectPart

	err := b.retryRequest(ctx, logger, s3Request{name: "put_object_part", objectKey: objectKey, partNumber: partNumber},
		func(attemptCtx context.Context) error {
			uploadedPart, err := coreClient.PutObjectPart(
				attemptCtx,
				b.settings.Bucket,
				objectKey,
				uploadID,
				partNumber,
				bytes.NewReader(partData),
				int64(len(partData)),
				minio.PutObjectPartOptions{Md5Base64: md5Base64},
			)
			part = uploadedPart

			return err
		})
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("upload cancelled: %w", ctx.Err())
		}

		return fmt.Errorf("failed to upload part %d of %s: %w", partNumber, objectKey, err)
	}

	objectHasher.Write(partData)
	*parts = append(*parts, minio.CompletePart{PartNumber: partNumber, ETag: part.ETag})

	return nil
}

// s3Request names one request of an upload in retry warnings and in the error once its budget is spent.
type s3Request struct {
	name       string
	objectKey  string
	partNumber int
}

func (r s3Request) describe() string {
	if r.partNumber > 0 {
		return fmt.Sprintf("part %d of %s", r.partNumber, r.objectKey)
	}

	return fmt.Sprintf("%s of %s", r.name, r.objectKey)
}

func (r s3Request) getLogAttributes() []slog.Attr {
	attributes := []slog.Attr{slog.String("request", r.name), slog.String("object_key", r.objectKey)}

	if r.partNumber > 0 {
		attributes = append(attributes, slog.Int("part_number", r.partNumber))
	}

	return attributes
}

// Only a request that is safe to send twice goes through here; completing a multipart upload is
// not, because a repeat after a lost success answers NoSuchUpload.
func (b *bucket) retryRequest(
	ctx context.Context,
	logger *slog.Logger,
	request s3Request,
	send func(ctx context.Context) error,
) error {
	return io_utils.RetryRequest(ctx, io_utils.RequestRetrySpec{
		Logger:             logger,
		RetryPolicySpec:    b.provider.uploadRetry,
		RequestDescription: request.describe(),
		LogAttributes:      request.getLogAttributes(),
		IsRetryableError:   func(err error) bool { return b.canRetry(request, err) },
		Send:               send,
	})
}

func (b *bucket) putObjectOptions() minio.PutObjectOptions {
	return minio.PutObjectOptions{
		StorageClass: b.settings.StorageClass,
	}
}

func (b *bucket) buildObjectKey(fileName string) string {
	if b.settings.Prefix == "" {
		return fileName
	}

	prefix := b.settings.Prefix
	prefix = strings.TrimPrefix(prefix, "/")

	if !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	return prefix + fileName
}

func (b *bucket) getClient(ctx context.Context) (*minio.Client, error) {
	return b.getClientWithAttempts(ctx, 0)
}

func (b *bucket) getClientWithAttempts(ctx context.Context, maxAttempts int) (*minio.Client, error) {
	params, err := b.getClientParams()
	if err != nil {
		return nil, err
	}

	region := b.settings.Region
	if region == "" {
		region = b.provider.bucketRegions.getRegion(ctx, params, b.settings.Bucket)
	}

	minioClient, err := newMinioClient(params, region, maxAttempts)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize MinIO client: %w", err)
	}

	return minioClient, nil
}

type clientParams struct {
	endpoint     string
	useSSL       bool
	accessKey    string
	secretKey    string
	bucketLookup minio.BucketLookupType
	transport    *http.Transport
}

func newMinioClient(params clientParams, region string, maxAttempts int) (*minio.Client, error) {
	return minio.New(params.endpoint, &minio.Options{
		MaxRetries:   maxAttempts,
		Creds:        credentials.NewStaticV4(params.accessKey, params.secretKey, ""),
		Secure:       params.useSSL,
		Region:       region,
		BucketLookup: params.bucketLookup,
		Transport:    params.transport,
	})
}

func (b *bucket) getClientParams() (clientParams, error) {
	endpoint := b.settings.Endpoint
	useSSL := true

	if after, ok := strings.CutPrefix(endpoint, "http://"); ok {
		useSSL = false
		endpoint = after
	} else if after, ok := strings.CutPrefix(endpoint, "https://"); ok {
		endpoint = after
	}

	if endpoint == "" {
		endpoint = fmt.Sprintf("s3.%s.amazonaws.com", b.settings.Region)
	}

	accessKey, err := b.provider.fieldEncryptor.Decrypt(b.settings.AccessKey)
	if err != nil {
		return clientParams{}, fmt.Errorf("failed to decrypt S3 access key: %w", err)
	}

	secretKey, err := b.provider.fieldEncryptor.Decrypt(b.settings.SecretKey)
	if err != nil {
		return clientParams{}, fmt.Errorf("failed to decrypt S3 secret key: %w", err)
	}

	bucketLookup := minio.BucketLookupAuto
	if b.settings.IsVirtualHostedStyle {
		bucketLookup = minio.BucketLookupDNS
	}

	return clientParams{
		endpoint:     endpoint,
		useSSL:       useSSL,
		accessKey:    accessKey,
		secretKey:    secretKey,
		bucketLookup: bucketLookup,
		transport:    b.provider.transports.get(b.settings.IsSkipTLSVerify),
	}, nil
}

type objectUpload struct {
	request s3Request
	data    []byte
	options minio.PutObjectOptions
}

func (b *bucket) putObject(ctx context.Context, logger *slog.Logger, client *minio.Client, upload objectUpload) error {
	request, data, opts := upload.request, upload.data, upload.options
	return b.retryRequest(ctx, logger, request, func(attemptCtx context.Context) error {
		if err := b.prepareCreation(attemptCtx, client, &opts); err != nil {
			return err
		}
		uploaded, err := client.PutObject(
			attemptCtx, b.settings.Bucket, request.objectKey, bytes.NewReader(data), int64(len(data)), opts,
		)
		if err != nil {
			return err
		}
		return b.verifyCommit(
			attemptCtx,
			client,
			committedObject{key: request.objectKey, version: uploaded.VersionID, minimum: opts.RetainUntilDate},
		)
	})
}
