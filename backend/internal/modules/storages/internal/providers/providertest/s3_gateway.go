package providertest

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
)

type S3Gateway struct {
	Endpoint   string
	HasResumed atomic.Bool
	Requests   atomic.Int32
}

type gatewayObject struct{ Key string }

type gatewayListing struct {
	Prefix      string
	IsTruncated bool
	Contents    []gatewayObject
}

// MinIO verifies the signed path unchanged by treating its first segment as the physical bucket.
func StartS3Gateway(t *testing.T, client *minio.Client, bucket string) *S3Gateway {
	t.Helper()

	proxy := httputil.NewSingleHostReverseProxy(client.EndpointURL())
	gateway := &S3Gateway{}
	proxy.ModifyResponse = gateway.interruptFirstChunk

	path := "/" + bucket + "/v1/s3"
	root := path + "/backups"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gateway.Requests.Add(1)
		assert.NotEmpty(t, r.Header.Get("Authorization"))

		query := r.URL.Query()
		if query.Has("versioning") {
			assert.Equal(t, root, strings.TrimSuffix(r.URL.Path, "/"))
			_, _ = w.Write([]byte("<VersioningConfiguration/>"))
			return
		}

		if r.Method == http.MethodGet && (query.Has("list-type") || query.Has("uploads")) {
			assert.Equal(t, root, strings.TrimSuffix(r.URL.Path, "/"))
			listing := gatewayListing{Prefix: query.Get("prefix")}
			if query.Has("uploads") {
				writeResult(w, "ListMultipartUploadsResult", listing)
				return
			}

			const folder = "v1/s3/backups/"
			options := minio.ListObjectsOptions{Prefix: folder + listing.Prefix, Recursive: true}
			for object := range client.ListObjects(r.Context(), bucket, options) {
				assert.NoError(t, object.Err)
				key := strings.TrimPrefix(object.Key, folder)
				listing.Contents = append(listing.Contents, gatewayObject{Key: key})
			}

			writeResult(w, "ListBucketResult", listing)
			return
		}

		assert.True(t, strings.HasPrefix(r.URL.Path, root+"/"))
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)

	gateway.Endpoint = server.URL + path

	return gateway
}

func (g *S3Gateway) interruptFirstChunk(response *http.Response) error {
	request := response.Request
	if request.Method != http.MethodGet || !strings.HasSuffix(request.URL.Path, ".part000001") {
		return nil
	}

	if request.Header.Get("Range") != "" {
		g.HasResumed.Store(true)
		return nil
	}

	response.Body = http.MaxBytesReader(nil, response.Body, 4096)

	return nil
}
