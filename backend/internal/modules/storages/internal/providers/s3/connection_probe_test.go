package s3

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/modules/storages/internal/providers"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

func TestTestConnectionReplay(t *testing.T) {
	t.Parallel()
	for _, method := range []string{"ordinary", "multipart"} {
		t.Run("leaves one version per write when the reply is lost on "+method, func(t *testing.T) {
			t.Parallel()
			address := providertest.GetAddress(containers.StartMinio(t))
			client := newRawClient(t, address)
			ctx := t.Context()
			require.NoError(
				t,
				client.MakeBucket(
					ctx,
					testBucketName,
					minio.MakeBucketOptions{Region: containers.MinioRegion, ObjectLocking: true},
				),
			)
			require.NoError(
				t,
				client.SetObjectLockConfig(ctx, testBucketName, new(minio.Compliance), new(uint(1)), new(minio.Days)),
			)
			target, err := url.Parse("http://" + address)
			require.NoError(t, err)
			proxy := httputil.NewSingleHostReverseProxy(target)
			var commits, aborts, initiations atomic.Int32
			var mutex sync.Mutex
			var uncertainKey string
			var reads, deletes []string
			proxy.ModifyResponse = func(response *http.Response) error {
				mutex.Lock()
				defer mutex.Unlock()
				request := response.Request
				query := request.URL.Query()
				switch {
				case request.Method == "DELETE" && query.Has("uploadId"):
					aborts.Add(1)
				case request.Method == "DELETE":
					deletes = append(deletes, request.URL.Path)
				case request.Method == "GET" || request.Method == "HEAD":
					reads = append(reads, request.URL.Path)
				case request.Method == "POST" && query.Has("uploads"):
					initiations.Add(1)
				case request.Method == "POST" && query.Has("uploadId"),
					request.Method == "PUT" && !query.Has("partNumber"):
					assert.Equal(t, http.StatusOK, response.StatusCode)
					commits.Add(1)
					if method == "ordinary" || request.Method == "POST" {
						uncertainKey = request.URL.Path
						_ = response.Body.Close()
						panic(http.ErrAbortHandler)
					}
				}
				return nil
			}
			server := httptest.NewServer(proxy)
			t.Cleanup(server.Close)
			bucket := newStubBucket(t, server)

			require.Error(t, bucket.provider.TestConnection(ctx, bucket.location()))
			count := 0
			for object := range client.ListObjects(ctx, testBucketName, minio.ListObjectsOptions{WithVersions: true, Recursive: true}) {
				require.NoError(t, object.Err)
				require.False(t, object.IsDeleteMarker)
				count++
			}
			mutex.Lock()
			defer mutex.Unlock()
			require.NotEmpty(t, uncertainKey)
			require.NotContains(t, reads, uncertainKey)
			require.NotContains(t, deletes, uncertainKey)
			if method == "ordinary" {
				require.Empty(t, deletes)
				require.Equal(t, 1, count)
				require.Zero(t, initiations.Load())
				require.Zero(t, aborts.Load())
			} else {
				require.Equal(t, 2, count)
				require.EqualValues(t, 1, initiations.Load())
				require.EqualValues(t, 1, aborts.Load())
			}
			require.EqualValues(t, count, commits.Load())
		})
	}
}

func TestTestConnectionMultipartFailure(t *testing.T) {
	t.Parallel()
	for _, failure := range []string{"timeout", "replacement", "refusal", "missing version ID"} {
		t.Run("rejects the second file after "+failure, func(t *testing.T) {
			t.Parallel()
			var aborts, deletions atomic.Int32
			var firstKey string
			var owner string
			var mutex sync.Mutex
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				switch {
				case query.Has("versioning"):
					if failure == "missing version ID" {
						writeXMLResponse(
							w,
							200,
							"<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>",
						)
						return
					}
					writeXMLResponse(w, 200, "<VersioningConfiguration/>")
				case query.Has("uploads"):
					writeXMLResponse(
						w,
						200,
						"<InitiateMultipartUploadResult><UploadId>second</UploadId></InitiateMultipartUploadResult>",
					)
				case r.Method == "DELETE" && !query.Has("uploadId"):
					mutex.Lock()
					assert.Equal(t, firstKey, r.URL.Path)
					assert.Equal(t, "first", query.Get("versionId"))
					mutex.Unlock()
					deletions.Add(1)
					w.WriteHeader(204)
				case r.Method == "DELETE":
					assert.Equal(t, "second", query.Get("uploadId"))
					aborts.Add(1)
					w.WriteHeader(204)
				case query.Has("partNumber"):
					_, _ = io.Copy(io.Discard, r.Body)
					if failure == "timeout" {
						<-r.Context().Done()
						return
					}
					w.Header().Set("ETag", `"part"`)
				case r.Method == "POST":
					if failure == "refusal" {
						writeXMLResponse(
							w,
							400,
							"<Error><Code>InvalidArgument</Code><Message>The specified header is not valid in this context</Message></Error>",
						)
						return
					}
					writeXMLResponse(
						w,
						200,
						"<CompleteMultipartUploadResult><Bucket>test-bucket</Bucket><ETag>probe</ETag></CompleteMultipartUploadResult>",
					)
				case r.Method == "PUT":
					mutex.Lock()
					w.Header().Set("X-Amz-Version-Id", "first")
					firstKey = r.URL.Path
					owner = r.Header.Get("X-Amz-Meta-Probe-Owner")
					mutex.Unlock()
					w.Header().Set("ETag", `"probe"`)
				case r.Method == "GET":
					mutex.Lock()
					if failure == "missing version ID" {
						assert.Equal(t, firstKey, r.URL.Path)
						assert.Equal(t, "first", query.Get("versionId"))
					}
					w.Header().Set("X-Amz-Meta-Probe-Owner", owner)
					mutex.Unlock()
					w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
					_, _ = io.WriteString(w, connectionTestObjectContent)
				}
			}))
			t.Cleanup(server.Close)
			target := newStubBucket(t, server)

			err := target.provider.TestConnection(t.Context(), target.location())

			var failureDetail *providers.MultipartProbeError
			require.ErrorAs(t, err, &failureDetail)
			if failure == "missing version ID" {
				assert.Equal(t, "READ_BACK", failureDetail.Stage)
				assert.Contains(t, failureDetail.Diagnostic, "version ID")
				assert.Zero(t, deletions.Load())
				assert.Zero(t, aborts.Load())
				return
			}

			assert.EqualValues(t, 1, deletions.Load())
			switch failure {
			case "timeout":
				assert.Equal(t, "UPLOAD_PART", failureDetail.Stage)
				assert.Contains(t, failureDetail.Diagnostic, "timed out")
				assert.EqualValues(t, 1, aborts.Load())
			case "replacement":
				assert.Equal(t, "READ_BACK", failureDetail.Stage)
				assert.Contains(t, failureDetail.Diagnostic, "ownership")
				assert.Zero(t, aborts.Load())
			case "refusal":
				assert.Equal(t, "COMPLETE", failureDetail.Stage)
				assert.Contains(t, failureDetail.Diagnostic, "The specified header is not valid in this context")
				assert.EqualValues(t, 1, aborts.Load())
			}
		})
	}
}
