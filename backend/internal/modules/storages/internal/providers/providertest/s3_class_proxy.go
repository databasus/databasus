package providertest

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/minio/minio-go/v7/pkg/signer"
	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
)

type S3Write struct {
	Operation string
	Path      string
	Header    http.Header
}

type S3ClassProxy struct {
	URL string

	mutex  sync.Mutex
	writes []S3Write
}

func StartS3ClassProxy(t *testing.T, targetURL string, isRejectWrites bool) *S3ClassProxy {
	t.Helper()

	target, err := url.Parse(targetURL)
	require.NoError(t, err)

	forwarder := httputil.NewSingleHostReverseProxy(target)
	proxy := &S3ClassProxy{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		var operation string
		switch {
		case r.Method == http.MethodPut && query.Has("partNumber"):
			operation = "UploadPart"
		case r.Method == http.MethodPut:
			operation = "PutObject"
		case r.Method == http.MethodPost && query.Has("uploads"):
			operation = "CreateMultipartUpload"
		case r.Method == http.MethodPost && query.Has("uploadId"):
			operation = "CompleteMultipartUpload"
		}
		if operation != "" {
			proxy.mutex.Lock()
			proxy.writes = append(
				proxy.writes,
				S3Write{Operation: operation, Path: r.URL.Path, Header: r.Header.Clone()},
			)
			proxy.mutex.Unlock()

			if operation == "CompleteMultipartUpload" && len(r.Header.Values("X-Amz-Storage-Class")) > 0 {
				w.Header().Set("Content-Type", "application/xml")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write(
					[]byte(
						`<Error><Code>InvalidArgument</Code><Message>The specified header is not valid in this context</Message></Error>`,
					),
				)
				return
			}
			if isRejectWrites {
				w.Header().Set("Content-Type", "application/xml")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write(
					[]byte(
						`<Error><Code>InvalidStorageClass</Code><Message>The storage class is not supported</Message></Error>`,
					),
				)
				return
			}
		}

		// MinIO does not support Glacier.
		if r.Header.Get("X-Amz-Storage-Class") == "GLACIER_IR" {
			r.Header.Del("X-Amz-Storage-Class")
			r.Header.Del("Authorization")
			if strings.HasPrefix(r.Header.Get("X-Amz-Content-Sha256"), "STREAMING-") {
				body, readErr := io.ReadAll(httputil.NewChunkedReader(r.Body))
				if readErr != nil {
					t.Error(readErr)
					w.WriteHeader(400)
					return
				}
				r.Body = io.NopCloser(bytes.NewReader(body))
				r.ContentLength = int64(len(body))
				r.Header.Del("Content-Length")
				r.Header.Del("Content-Encoding")
				r.Header.Del("X-Amz-Decoded-Content-Length")
				r.Header.Set("X-Amz-Content-Sha256", fmt.Sprintf("%x", sha256.Sum256(body)))
			}
			r = signer.SignV4(*r, containers.MinioRootUser, containers.MinioRootPassword, "", containers.MinioRegion)
		}
		forwarder.ServeHTTP(w, r)
	}))

	t.Cleanup(server.Close)
	proxy.URL = server.URL

	return proxy
}

func (p *S3ClassProxy) GetWrites() []S3Write {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	return slices.Clone(p.writes)
}
