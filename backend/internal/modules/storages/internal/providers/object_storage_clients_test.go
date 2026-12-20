package providers_test

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/hashicorp/go-retryablehttp"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/minio/minio-go/v7/pkg/signer"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/storages/internal/providers/providertest"
	"databasus-backend/internal/modules/storages/internal/providers/s3"
)

func stopInspectionRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func newInspectionClient() *retryablehttp.Client {
	client := retryablehttp.NewClient()
	client.Logger = nil
	client.HTTPClient = &http.Client{Timeout: 15 * time.Second, CheckRedirect: stopInspectionRedirect}
	client.RetryMax = 2
	client.RetryWaitMin = 250 * time.Millisecond
	client.RetryWaitMax = 500 * time.Millisecond
	client.Backoff = retryablehttp.LinearJitterBackoff
	client.CheckRetry = func(ctx context.Context, response *http.Response, err error) (bool, error) {
		shouldRetry, reason := retryablehttp.DefaultRetryPolicy(ctx, response, err)

		if err != nil || shouldRetry || reason != nil {
			return shouldRetry, reason
		}

		// MinIO can otherwise substitute a default region after AccessDenied.
		if response.StatusCode != http.StatusOK &&
			(response.Request.URL.Query().Has("location") || response.StatusCode != 400 && response.StatusCode != 501) {
			return response.StatusCode == http.StatusRequestTimeout, errors.New("inspection refused")
		}

		_, err = bufferInspection(response)

		return err != nil && ctx.Err() == nil, err
	}

	return client
}

func newCloudClients(t *testing.T, settings providertest.Cloud) (*minio.Client, *minio.Client) {
	t.Helper()

	endpointURL, err := url.Parse(settings.Endpoint)
	require.NoError(t, err, "parse storage endpoint")

	transport, err := minio.DefaultTransport(endpointURL.Scheme == "https")
	require.NoError(t, err)
	t.Cleanup(transport.CloseIdleConnections)

	httpClient := &http.Client{Transport: transport, Timeout: 30 * time.Second, CheckRedirect: stopInspectionRedirect}
	basePath := strings.TrimSuffix(endpointURL.Path, "/")
	options := minio.Options{
		Transport:    storageGateway{transport: httpClient, cloud: settings, basePath: basePath},
		MaxRetries:   3,
		Creds:        credentials.NewStaticV4(settings.AccessKey, settings.SecretKey, ""),
		Secure:       endpointURL.Scheme != "http",
		Region:       settings.Region,
		BucketLookup: minio.BucketLookupPath,
	}

	if settings.Service == "R2" {
		options.Region = "auto"
	}

	if options.Region == "" {
		lookup := regionLookup{host: endpointURL.Host, bucket: settings.Bucket, options: options}
		options.Region, err = getCloudRegion(t.Context(), lookup)
		require.True(t, err == nil && options.Region != "", "region discovery failed for %s", settings.Service)
	}

	rawClient, err := minio.New(endpointURL.Host, &options)
	require.NoError(t, err)

	options.MaxRetries = 1
	cleanup, err := minio.New(endpointURL.Host, &options)
	require.NoError(t, err)

	return rawClient, cleanup
}

type regionLookup struct {
	host, bucket string
	options      minio.Options
}

func getCloudRegion(ctx context.Context, lookup regionLookup) (string, error) {
	lookup.options.MaxRetries = 1
	lookup.options.Transport = &retryablehttp.RoundTripper{Client: newInspectionClient()}

	client, err := minio.New(lookup.host, &lookup.options)
	if err != nil {
		return "", err
	}

	return client.GetBucketLocation(ctx, lookup.bucket)
}

// Read the original denial before the gateway redacts error bodies and MinIO infers a code.
func (target objectStorageTarget) isPolicyDenied(ctx context.Context, object minio.ObjectInfo, policy string) bool {
	query := url.Values{policy: {""}}
	key := object.Key

	if policy == "object-lock" {
		key = ""
	} else {
		query.Set("versionId", object.VersionID)
	}

	signed, err := target.rawClient.Presign(ctx, http.MethodGet, target.settings.Bucket, key, time.Minute, query)
	if err != nil {
		return false
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, signed.String(), nil)
	if err != nil {
		return false
	}

	client := http.Client{Timeout: 15 * time.Second, CheckRedirect: stopInspectionRedirect}
	response, err := client.Do(request)
	if err != nil {
		return false
	}
	defer func() { _ = response.Body.Close() }()

	return response.StatusCode == http.StatusForbidden && s3.HasS3Error(response, "AccessDenied")
}

type storageGateway struct {
	transport *http.Client
	cloud     providertest.Cloud
	basePath  string
}

func (g storageGateway) RoundTrip(request *http.Request) (*http.Response, error) {
	if g.basePath != "" {
		request = request.Clone(request.Context())
		request.URL.Path = g.basePath + request.URL.Path
		request.URL.RawPath = ""
		request.Header.Del("Authorization")
		request = signer.SignV4(*request, g.cloud.AccessKey, g.cloud.SecretKey, "", g.cloud.Region)
	}

	response, err := g.transport.Do(request)

	if err == nil && (response.StatusCode == 401 || response.StatusCode == 403) {
		_ = response.Body.Close()
		response.Body = http.NoBody
	}

	// MinIO reads error bodies before checking whether the status permits a retry.
	if err != nil || request.Method != http.MethodGet ||
		!slices.Contains([]int{200, 408, 429, 499, 500, 502, 503, 504, 520}, response.StatusCode) {
		return response, err
	}

	body, err := bufferInspection(response)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != http.StatusOK {
		return response, nil
	}

	query := request.URL.Query()

	if query.Has("versioning") && !isValidVersioningConfiguration(body) ||
		query.Has("list-type") && !g.isValidPage(body, query, "ListBucketResult") ||
		query.Has("versions") && !g.isValidPage(body, query, "ListVersionsResult") ||
		query.Has("uploads") && !g.isValidPage(body, query, "ListMultipartUploadsResult") {
		// A transport error would make the SDK retry a failed inventory assertion.
		response.Body = io.NopCloser(iotest.ErrReader(errors.New("invalid S3 inspection response")))
	}

	return response, nil
}

func bufferInspection(response *http.Response) ([]byte, error) {
	const limit = 16 << 20

	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	_ = response.Body.Close()

	if len(body) > limit {
		response.Body = io.NopCloser(iotest.ErrReader(errors.New("oversized inspection response")))
		return nil, nil
	}

	response.Body = io.NopCloser(bytes.NewReader(body))

	return body, err
}

func isValidVersioningConfiguration(body []byte) bool {
	var configuration struct {
		XMLName xml.Name `xml:"VersioningConfiguration"`
		Status  []string
		Other   []struct{} `xml:",any"`
		Text    string     `xml:",chardata"`
	}

	return xml.Unmarshal(body, &configuration) == nil && len(configuration.Other) == 0 &&
		strings.TrimSpace(configuration.Text) == "" &&
		(len(configuration.Status) == 0 || len(configuration.Status) == 1 && configuration.Status[0] == "Enabled")
}

func (g storageGateway) isValidPage(body []byte, query url.Values, root string) bool {
	var page struct {
		XMLName                              xml.Name
		EncodingType, IsTruncated            string
		NextContinuationToken, NextKeyMarker string
		NextVersionID                        string `xml:"NextVersionIdMarker"`
		NextUploadID                         string `xml:"NextUploadIdMarker"`
		Prefix                               *string
		Upload                               []struct {
			Key string
			ID  string `xml:"UploadId"`
		}
	}

	if xml.Unmarshal(body, &page) != nil || page.XMLName.Local != root ||
		(page.IsTruncated != "true" && page.IsTruncated != "false") ||
		(page.EncodingType != "" && page.EncodingType != "url") {
		return false
	}

	prefix := query.Get("prefix")

	switch {
	case page.Prefix == nil:
		if prefix != "" && (!query.Has("uploads") || g.cloud.Service != "NEON") {
			return false
		}
	case page.EncodingType == "url":
		decoded, err := url.QueryUnescape(*page.Prefix)
		if err != nil || decoded != prefix {
			return false
		}
	case *page.Prefix != prefix:
		return false
	}

	if page.IsTruncated == "false" {
		if strings.HasPrefix(g.cloud.Service, "AWS") && query.Has("uploads") && len(page.Upload) > 0 &&
			page.NextKeyMarker != "" {
			last := page.Upload[len(page.Upload)-1]
			return page.NextKeyMarker == last.Key && page.NextUploadID == last.ID &&
				page.NextVersionID+page.NextContinuationToken == ""
		}

		return page.NextContinuationToken+page.NextKeyMarker+page.NextVersionID+page.NextUploadID == ""
	}

	if query.Has("list-type") {
		return page.NextKeyMarker+page.NextVersionID+page.NextUploadID == "" && page.NextContinuationToken != "" &&
			page.NextContinuationToken != query.Get("continuation-token")
	}

	return page.NextKeyMarker != "" && page.NextContinuationToken == "" &&
		(query.Has("versions") && page.NextUploadID == "" && page.NextVersionID != "" ||
			query.Has("uploads") && page.NextVersionID == "" && page.NextUploadID != "")
}
