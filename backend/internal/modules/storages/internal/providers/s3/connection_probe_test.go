package s3

import (
	"cmp"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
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

	for _, failure := range []string{"timeout", "unconfirmed timeout", "replacement", "refusal", "missing version ID"} {
		t.Run("rejects the second file after "+failure, func(t *testing.T) {
			t.Parallel()

			var aborts, deletions atomic.Int32
			var firstKey string
			var owner string
			var mutex sync.Mutex
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.True(t, strings.HasPrefix(r.URL.Path, "/gateway/test-bucket"))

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
					if strings.HasSuffix(failure, "timeout") {
						<-r.Context().Done()
						return
					}
					w.Header().Set("ETag", `"part"`)
				case r.Method == http.MethodPost:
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
				case r.Method == http.MethodGet:
					mutex.Lock()
					if firstKey == r.URL.Path && failure != "unconfirmed timeout" {
						w.Header().Set("X-Amz-Version-Id", "first")
					}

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
			target.settings.Endpoint += "/gateway"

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

			if failure == "unconfirmed timeout" {
				assert.Zero(t, deletions.Load())
			} else {
				assert.EqualValues(t, 1, deletions.Load())
			}

			switch failure {
			case "timeout", "unconfirmed timeout":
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

func TestTestConnection(t *testing.T) {
	t.Parallel()

	for _, scenario := range []probeScenario{
		{"succeeds when the delete of the probe is denied", "immutable", "Enabled", true, true},
		{"rejects a replaced unversioned probe", "", "", false, false},
		{"rejects a replaced null probe", "null", "Suspended", false, false},
		{"preserves replacements after unversioned readback", "", "", true, false},
		{"preserves replacements after suspended readback", "null", "Suspended", true, false},
		{"keeps probes when a version ID is missing", "", "Enabled", false, false},
		{"targets the written probe when versioned", "probe-version", "Enabled", true, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			exchange := newProbeExchange()
			server := httptest.NewServer(exchange.handler(t, scenario))
			t.Cleanup(server.Close)
			target := newStubBucket(t, server)
			target.settings.Prefix = "team/nested"

			var probes sync.WaitGroup
			for range 2 {
				probes.Go(func() {
					err := target.provider.TestConnection(t.Context(), target.location())
					if !scenario.canIdentify {
						assert.Error(t, err)
						return
					}

					assert.NoError(t, err)
				})
			}

			probes.Wait()

			exchange.check(t, scenario)
		})
	}

	for _, failure := range []struct {
		name    string
		stub    s3ProbeStub
		message string
	}{
		{"names the missing bucket when the bucket does not exist", s3ProbeStub{putErrorCode: s3ErrCodeNoSuchBucket}, "does not exist"},
		{"reports a denied write when credentials lack write access", s3ProbeStub{putErrorCode: s3ErrCodeAccessDenied}, "cannot write to"},
		{"reports a denied read when credentials lack read access", s3ProbeStub{getErrorCode: s3ErrCodeAccessDenied}, "cannot read back from"},
		{"reports the mismatch when the read returns different content", s3ProbeStub{servedContent: "X" + connectionTestObjectContent[1:]}, "different content"},
	} {
		t.Run(failure.name, func(t *testing.T) {
			t.Parallel()

			target := newStubBucket(t, startS3ProbeServer(t, failure.stub))

			err := target.provider.TestConnection(t.Context(), target.location())

			require.ErrorContains(t, err, failure.message)
		})
	}
}

type probeScenario struct {
	name, version, status       string
	canIdentify, isDeleteDenied bool
}

type probeRecord struct {
	originalOwner      string
	currentOwner       string
	hasAttemptedDelete bool
	isRemoved          bool
}

type probeExchange struct {
	mutex       sync.Mutex
	records     map[string]*probeRecord
	bothWritten chan struct{}
}

func newProbeExchange() *probeExchange {
	return &probeExchange{records: make(map[string]*probeRecord), bothWritten: make(chan struct{})}
}

func (exchange *probeExchange) handler(t *testing.T, scenario probeScenario) http.HandlerFunc {
	t.Helper()

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && !r.URL.Query().Has("versioning") {
			select {
			case <-exchange.bothWritten:
			case <-r.Context().Done():
				return
			}
		}

		exchange.mutex.Lock()
		defer exchange.mutex.Unlock()

		key := r.URL.Path
		if r.URL.Query().Has("versioning") {
			status := ""
			if scenario.status != "" {
				status = "<Status>" + scenario.status + "</Status>"
			}
			writeXMLResponse(w, 200, "<VersioningConfiguration>"+status+"</VersioningConfiguration>")
			return
		}

		id, hasPrefix := strings.CutPrefix(key, "/"+testBucketName+"/team/nested/connection-test-")
		assert.True(t, hasPrefix, "unexpected probe path %s", key)
		assert.NoError(t, uuid.Validate(id))

		if r.URL.Query().Has("partNumber") {
			w.Header().Set("ETag", `"part"`)
			return
		}

		if r.Method == http.MethodPost && r.URL.Query().Has("uploadId") {
			w.Header().Set("X-Amz-Version-Id", scenario.version)
			writeXMLResponse(
				w,
				200,
				"<CompleteMultipartUploadResult><Bucket>test-bucket</Bucket><ETag>probe</ETag></CompleteMultipartUploadResult>",
			)
			return
		}

		switch r.Method {
		case http.MethodPut, http.MethodPost:
			owner := r.Header.Get("X-Amz-Meta-Probe-Owner")
			assert.NotEmpty(t, owner)

			if !assert.NotContains(t, exchange.records, key) {
				return
			}

			assert.Empty(t, r.Header.Get("X-Amz-Object-Lock-Mode"))

			for _, record := range exchange.records {
				assert.NotEqual(t, record.originalOwner, owner)
			}

			exchange.records[key] = &probeRecord{originalOwner: owner, currentOwner: owner}
			if len(exchange.records) == 2 {
				close(exchange.bothWritten)
			}

			if r.Method == http.MethodPost {
				writeXMLResponse(
					w,
					200,
					"<InitiateMultipartUploadResult><UploadId>test</UploadId></InitiateMultipartUploadResult>",
				)
				return
			}

			w.Header().Set("ETag", `"probe"`)
			if scenario.version != "" {
				w.Header().Set("X-Amz-Version-Id", scenario.version)
			}
		case http.MethodGet, http.MethodDelete:
			record := exchange.records[key]
			if !assert.NotNil(t, record) {
				return
			}

			assert.False(t, record.isRemoved)
			assert.Equal(t, scenario.version, r.URL.Query().Get("versionId"))

			if r.Method == http.MethodDelete {
				assert.True(t, scenario.canIdentify)
				record.hasAttemptedDelete = true
				w.Header().Set("X-Amz-Meta-Probe-Owner", record.currentOwner)
				if scenario.isDeleteDenied {
					writeS3ErrorResponse(w, s3ErrCodeAccessDenied)
					return
				}

				record.isRemoved = true
				w.WriteHeader(http.StatusNoContent)
				return
			}

			assert.False(t, !scenario.canIdentify && scenario.status == "Enabled")

			owner := record.currentOwner
			for otherKey, other := range exchange.records {
				if otherKey != key {
					record.currentOwner = other.originalOwner
					break
				}
			}

			if !scenario.canIdentify {
				owner = record.currentOwner
			}

			if scenario.version != "" {
				w.Header().Set("X-Amz-Version-Id", scenario.version)
			}

			w.Header().Set("X-Amz-Meta-Probe-Owner", owner)
			w.Header().Set("Content-Length", strconv.Itoa(len(connectionTestObjectContent)))
			w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
			_, _ = io.WriteString(w, connectionTestObjectContent)
		}
	}
}

func (exchange *probeExchange) check(t *testing.T, scenario probeScenario) {
	t.Helper()

	exchange.mutex.Lock()
	defer exchange.mutex.Unlock()

	probeCount := 2
	if scenario.canIdentify {
		probeCount = 4
	}

	assert.Len(t, exchange.records, probeCount)

	shouldDelete := scenario.canIdentify && scenario.version != "" && scenario.version != "null"
	for key, record := range exchange.records {
		if scenario.canIdentify {
			assert.NotEqual(t, record.originalOwner, record.currentOwner, key)
		}

		assert.Equal(t, shouldDelete, record.hasAttemptedDelete, key)
		assert.Equal(t, shouldDelete && !scenario.isDeleteDenied, record.isRemoved, key)
	}
}

// A real MinIO container cannot express these branches: its root credentials ignore bucket
// policies, so a denied write, read or delete is not reproducible against it.
type s3ProbeStub struct {
	putErrorCode  string
	getErrorCode  string
	servedContent string
}

func startS3ProbeServer(t *testing.T, stub s3ProbeStub) *httptest.Server {
	t.Helper()

	bucket := &providertest.S3Bucket{ReadContent: cmp.Or(stub.servedContent, connectionTestObjectContent)}

	bucket.Commit = func(w http.ResponseWriter, key string) {
		bucket.Versions = append(bucket.Versions, providertest.S3Object{Key: key, ID: "original"})
		w.Header().Set("X-Amz-Version-Id", "original")
	}

	bucket.Respond = func(w http.ResponseWriter, r *http.Request) bool {
		switch {
		case r.Method == "PUT" && stub.putErrorCode != "":
			writeS3ErrorResponse(w, stub.putErrorCode)
		case r.Method == "GET" && stub.getErrorCode != "":
			writeS3ErrorResponse(w, stub.getErrorCode)
		case r.Method == "DELETE":
			t.Error("unexpected probe removal")
		default:
			return false
		}

		return true
	}

	return bucket.Start(t)
}

func writeS3ErrorResponse(w http.ResponseWriter, code string) {
	status := http.StatusForbidden
	if code == s3ErrCodeNoSuchBucket {
		status = http.StatusNotFound
	}

	writeXMLResponse(w, status, fmt.Sprintf("<Error><Code>%s</Code><Message>%s</Message></Error>", code, code))
}

func TestTestConnectionReadback(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		first, second, history string
		canConnect             bool
		reads                  int
		removal                string
	}{
		{"absent", "unsupported", "", true, 3, ""},
		{"unsupported", "absent", "Unversioned", true, 3, ""},
		{"missing write", "exact", "", true, 2, "second"},
		{"absent", "exact", "", true, 2, "second"},
		{"exact", "unsupported", "", true, 3, "first"},
		{"unsupported", "exact", "", true, 3, "second"},
		{"exact", "absent", "", true, 2, "first"},
		{"absent", "wrong", "", false, 2, ""},
		{"unsupported", "denied", "", false, 3, ""},
		{"exact", "absent", "Enabled", false, 2, "first"},
		{"exact", "unsupported", "Enabled", false, 2, "first"},
		{"absent", "exact", "Suspended", false, 1, ""},
		{"unsupported", "exact", "Suspended", false, 1, ""},
		{"absent", "exact", "protected", false, 1, ""},
		{"unsupported", "exact", "protected", false, 1, ""},
		{"wrong", "exact", "protected", false, 1, ""},
		{"empty", "exact", "", false, 1, ""},
		{"duplicate", "exact", "", false, 1, ""},
		{"wrong", "exact", "", false, 1, ""},
		{"no owner", "exact", "", false, 1, ""},
		{"duplicate owner", "exact", "", false, 1, ""},
		{"wrong owner", "exact", "", false, 1, ""},
		{"fallback owner", "exact", "", false, 2, ""},
		{"fallback content", "exact", "", false, 2, ""},
		{"timeout", "exact", "", false, 1, ""},
		{"other status", "exact", "", false, 1, ""},
		{"exact", "unsupported", "protected", false, 2, "first"},
		{"malformed", "exact", "", false, 1, ""},
		{"other code", "exact", "", false, 1, ""},
	} {
		outcome := "rejects connection"
		if scenario.canConnect {
			outcome = "accepts connection"
		}

		history := cmp.Or(scenario.history, "unknown")
		name := outcome + " with " + scenario.first + " then " + scenario.second + " and " + history + " history"
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			bucket := &providertest.S3Bucket{Versioning: scenario.history, HasObjectLock: true}
			target := newStubBucket(t, bucket.Start(t))
			if scenario.history == "protected" {
				target.settings.ObjectLockDays = new(30)
			}

			keys := make(map[string]string)
			var owner, version, mode, removal string
			var reads int

			bucket.Commit = func(w http.ResponseWriter, key string) {
				assert.Less(t, len(keys), 2)

				version, mode = "first", scenario.first
				if len(keys) == 1 {
					version, mode = "second", scenario.second
				}

				keys[version] = key

				if mode != "missing write" {
					w.Header().Set("X-Amz-Version-Id", version)
				}

				bucket.Retention[version] = time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
			}

			bucket.Respond = func(w http.ResponseWriter, r *http.Request) bool {
				query := r.URL.Query()
				if value := r.Header.Get("X-Amz-Meta-Probe-Owner"); value != "" {
					owner = value
				}

				if r.Method == "DELETE" {
					assert.Empty(t, removal)
					removal = query.Get("versionId")
					assert.NotEmpty(t, removal)
					assert.Equal(t, "/"+testBucketName+"/"+keys[removal], r.URL.Path)

					w.WriteHeader(204)
					return true
				}

				if r.Method != "GET" || query.Has("retention") || query.Has("versioning") || query.Has("object-lock") {
					return false
				}

				reads++

				if query.Has("versionId") {
					assert.Equal(t, version, query.Get("versionId"))
				} else {
					assert.Contains(
						t,
						[]string{"unsupported", "missing write", "fallback owner", "fallback content"},
						mode,
					)
				}

				w.Header().Set("X-Amz-Meta-Probe-Owner", owner)
				w.Header().Set("X-Amz-Version-Id", version)

				content := connectionTestObjectContent

				switch mode {
				case "unsupported", "fallback owner", "fallback content":
					if query.Has("versionId") {
						writeXMLResponse(w, 501, "<Error><Code>NotImplemented</Code></Error>")
						return true
					}

					if mode == "fallback owner" {
						w.Header().Set("X-Amz-Meta-Probe-Owner", "different")
					}

					if mode == "fallback content" {
						content = "corrupt"
					}
				case "timeout":
					<-r.Context().Done()
					return true
				case "other status":
					writeXMLResponse(w, 400, "<Error><Code>NotImplemented</Code></Error>")
					return true
				case "malformed":
					writeXMLResponse(w, 501, "<Error><Code>NotImplemented</Code>")
					return true
				case "other code":
					writeXMLResponse(w, 501, "<Error><Code>Other</Code></Error>")
					return true
				case "denied":
					w.WriteHeader(403)
					return true
				case "absent", "missing write":
					w.Header().Del("X-Amz-Version-Id")
				case "wrong":
					w.Header().Set("X-Amz-Version-Id", "different")
				case "empty":
					w.Header().Set("X-Amz-Version-Id", "")
				case "duplicate":
					w.Header().Add("X-Amz-Version-Id", version)
				case "no owner":
					w.Header().Del("X-Amz-Meta-Probe-Owner")
				case "duplicate owner":
					w.Header().Add("X-Amz-Meta-Probe-Owner", owner)
				case "wrong owner":
					w.Header().Set("X-Amz-Meta-Probe-Owner", "different")
				}

				_, _ = io.WriteString(w, content)
				return true
			}

			err := target.provider.TestConnection(t.Context(), target.location())
			bucket.WaitForRequests()

			switch {
			case scenario.canConnect:
				require.NoError(t, err)
			case scenario.history == "protected":
				require.ErrorIs(t, err, providers.ErrObjectLock)
			default:
				require.Error(t, err)
			}

			if !scenario.canConnect && scenario.second == "unsupported" {
				var failure *providers.MultipartProbeError
				require.ErrorAs(t, err, &failure)
				assert.Equal(t, "NotImplemented", failure.Diagnostic)
			}

			assert.Equal(t, scenario.reads, reads)
			assert.Equal(t, scenario.removal, removal)
		})
	}
}
