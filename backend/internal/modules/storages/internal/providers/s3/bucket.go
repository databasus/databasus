package s3

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	endpoints "github.com/aws/smithy-go/endpoints"
	"github.com/aws/smithy-go/logging"
	"github.com/aws/smithy-go/middleware"

	"databasus-backend/internal/lib/apierror"
)

// bucket is one S3 storage while a call runs: the settings it was called with and the provider
// that keeps the connections.
type bucket struct {
	recordDeadline func(context.Context, time.Time) error
	provider       *Provider
	settings       Settings
}

const (
	gcsHost = "storage.googleapis.com"

	s3ConnectTimeout      = 30 * time.Second
	s3ResponseTimeout     = 30 * time.Second
	s3IdleConnTimeout     = 90 * time.Second
	s3TLSHandshakeTimeout = 30 * time.Second
	s3DeleteTimeout       = 30 * time.Second

	s3ConnectionTestTimeout = 30 * time.Second

	connectionTestObjectName    = "connection-test"
	connectionTestObjectContent = "databasus connection test"

	s3ErrCodeNoSuchBucket = "NoSuchBucket"
	s3ErrCodeAccessDenied = "AccessDenied"
	s3ErrCodeNoSuchKey    = "NoSuchKey"
)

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

func (b *bucket) getClient(ctx context.Context) (*s3.Client, error) {
	return b.getClientWithAttempts(ctx, 0)
}

func (b *bucket) getClientWithAttempts(ctx context.Context, maxAttempts int) (*s3.Client, error) {
	params, err := b.getClientParams()
	if err != nil {
		return nil, err
	}

	return b.resolveClient(ctx, params, maxAttempts)
}

func (b *bucket) resolveClient(ctx context.Context, params clientParams, maxAttempts int) (*s3.Client, error) {
	region := b.settings.Region
	if region == "" {
		var err error
		region, err = b.provider.bucketRegions.getRegion(ctx, params, b.settings.Bucket)
		if err != nil {
			return nil, err
		}

		if params.isDerived {
			params.endpoint.Host = getAWSHost(region)
		}
	}

	return params.newClient(region, maxAttempts), nil
}

type clientParams struct {
	isDerived bool
	endpoint  url.URL
	accessKey string
	secretKey string
	isVirtual bool
	transport *http.Transport
}

func (params clientParams) newClient(region string, maxAttempts int) *s3.Client {
	options := []func(*middleware.Stack) error{protectResponseErrors}

	if strings.EqualFold(params.endpoint.Hostname(), gcsHost) {
		// Google changes Accept-Encoding before verifying the signature.
		options = append(options, func(stack *middleware.Stack) error {
			_, err := stack.Finalize.Remove("DisableAcceptEncodingGzip")
			return err
		})
	}

	return s3.New(s3.Options{
		APIOptions:                 options,
		BaseEndpoint:               aws.String(params.endpoint.String()),
		Region:                     region,
		EndpointResolverV2:         bucketEndpoint{address: params.endpoint, isVirtual: params.isVirtual},
		Credentials:                credentials.NewStaticCredentialsProvider(params.accessKey, params.secretKey, ""),
		RetryMaxAttempts:           maxAttempts,
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
		Logger:                     logging.Nop{},
		HTTPClient: &http.Client{
			Transport:     params.transport,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	})
}

func (b *bucket) getClientParams() (clientParams, error) {
	name := b.settings.Bucket
	if !bucketNamePattern.MatchString(name) || invalidBucketName.MatchString(name) ||
		(b.settings.IsVirtualHostedStyle && strings.Contains(name, ":")) {
		return clientParams{}, errors.New("invalid S3 bucket")
	}

	address, problem := b.settings.getValidatedEndpoint()
	if problem != nil {
		return clientParams{}, errors.New(problem.Detail)
	}

	accessKey, err := b.provider.fieldEncryptor.Decrypt(b.settings.AccessKey)
	if err != nil {
		return clientParams{}, fmt.Errorf("failed to decrypt S3 access key: %w", err)
	}

	secretKey, err := b.provider.fieldEncryptor.Decrypt(b.settings.SecretKey)
	if err != nil {
		return clientParams{}, fmt.Errorf("failed to decrypt S3 secret key: %w", err)
	}

	host := strings.ToLower(address.Hostname())
	isAWS := strings.HasPrefix(host, "s3") &&
		(strings.HasSuffix(host, ".amazonaws.com") || strings.HasSuffix(host, ".amazonaws.com.cn"))
	canUseVirtualHosting := isAWS || host == gcsHost || strings.HasSuffix(host, ".aliyuncs.com")
	hasPath := address.Path != "" && address.Path != "/"
	if hasPath || (address.Scheme == "https" && strings.Contains(name, ".")) {
		canUseVirtualHosting = false
	}

	return clientParams{
		endpoint:  *address,
		isDerived: b.settings.Endpoint == "",
		accessKey: accessKey,
		secretKey: secretKey,
		isVirtual: b.settings.IsVirtualHostedStyle || (canUseVirtualHosting && !strings.Contains(name, ":")),
		transport: b.provider.transports.get(b.settings.IsSkipTLSVerify),
	}, nil
}

func (s Settings) getValidatedEndpoint() (*url.URL, *apierror.FieldError) {
	if s.Endpoint == "" && s.Region != "" && !isValidAWSRegion(s.Region) {
		return nil, &apierror.FieldError{Field: "settings.s3Region", Detail: "invalid AWS region"}
	}

	address, err := s.parseEndpoint()
	if err != nil || !s.isValidEndpoint(address) {
		return nil, &apierror.FieldError{Field: "settings.s3Endpoint", Detail: "invalid S3 endpoint"}
	}

	return address, nil
}

var r2Endpoint = regexp.MustCompile(`^https://[a-fA-F0-9]{32}\.r2\.cloudflarestorage\.com(:443)?/?$`)

func IsR2Endpoint(endpoint string) bool { return r2Endpoint.MatchString(endpoint) }

var gatewayPath = regexp.MustCompile("^/[A-Za-z0-9._~/-]+$")

func (s Settings) isValidEndpoint(address *url.URL) bool {
	if address.Hostname() == "" || address.User != nil || (address.Scheme != "http" && address.Scheme != "https") ||
		strings.ContainsAny(s.Endpoint, "?#") || address.RawQuery != "" || address.Fragment != "" {
		return false
	}

	rawPath := address.EscapedPath()
	if rawPath == "" || rawPath == "/" {
		return true
	}

	// Check the original spelling so that normalization cannot hide empty or relative segments.
	base := strings.TrimSuffix(rawPath, "/")
	return s.Endpoint != "" && !s.IsVirtualHostedStyle && gatewayPath.MatchString(base) && path.Clean(base) == base
}

var bucketNamePattern = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._:-]{1,61}[A-Za-z0-9]$")

var invalidBucketName = regexp.MustCompile(`^(\d+\.){3}\d+$|\.\.|\.-|-\.`)

// The default resolver can switch a forced virtual host to path style for dotted buckets.
type bucketEndpoint struct {
	address   url.URL
	isVirtual bool
}

func (endpoint bucketEndpoint) ResolveEndpoint(
	ctx context.Context,
	params s3.EndpointParameters,
) (endpoints.Endpoint, error) {
	if endpoint.isVirtual {
		endpoint.address.Host = aws.ToString(params.Bucket) + "." + endpoint.address.Host
		// A nil bucket makes the SDK request an S3 Express session on the global host.
		params.Bucket = aws.String("")
		params.Endpoint = aws.String(endpoint.address.String())
	} else {
		params.ForcePathStyle = aws.Bool(true)
	}

	return s3.NewDefaultEndpointResolverV2().ResolveEndpoint(ctx, params)
}
