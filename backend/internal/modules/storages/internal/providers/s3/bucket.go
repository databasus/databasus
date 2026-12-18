package s3

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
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

	connectionTestObjectName    = "connection-test"
	connectionTestObjectContent = "databasus connection test"

	s3ErrCodeNoSuchBucket = "NoSuchBucket"
	s3ErrCodeAccessDenied = "AccessDenied"
	s3ErrCodeNoSuchKey    = "NoSuchKey"
)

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
