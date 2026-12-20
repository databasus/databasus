package s3

import (
	"cmp"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path"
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
			require.Empty(t, deletes)
			if method == "ordinary" {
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

	for _, failure := range []string{"timeout", "unconfirmed timeout", "refusal", "missing version ID"} {
		t.Run("rejects the second file after "+failure, func(t *testing.T) {
			t.Parallel()

			bucket := &providertest.S3Bucket{Versioning: "Enabled", ReadContent: connectionTestObjectContent}
			var first providertest.S3Object
			bucket.Commit = func(w http.ResponseWriter, key string) {
				if path.Base(key) == "single" {
					first = providertest.S3Object{Key: key, ID: "first"}
					w.Header().Set("X-Amz-Version-Id", first.ID)

					if failure == "unconfirmed timeout" {
						bucket.Versioning = "Unversioned"
						first.ID = ""
					}

					bucket.Versions = append(bucket.Versions, first)
				}
			}

			bucket.Respond = func(w http.ResponseWriter, r *http.Request) bool {
				assert.True(t, strings.HasPrefix(r.URL.Path, "/gateway/test-bucket"))
				r.URL.Path = strings.TrimPrefix(r.URL.Path, "/gateway")

				query := r.URL.Query()
				switch {
				case query.Has("retention"):
					w.WriteHeader(503)
				case query.Has("partNumber") && strings.HasSuffix(failure, "timeout"):
					_, _ = io.Copy(io.Discard, r.Body)
					<-r.Context().Done()
				case r.Method == "POST" && query.Has("uploadId") && failure == "refusal":
					writeXMLResponse(
						w,
						400,
						"<Error><Code>InvalidArgument</Code><Message>The specified header is not valid in this context</Message></Error>",
					)
				default:
					return false
				}

				return true
			}

			target := newStubBucket(t, bucket.Start(t))
			target.settings.Endpoint += "/gateway"

			err := target.provider.TestConnection(t.Context(), target.location())
			bucket.WaitForRequests()

			var failureDetail *providers.MultipartProbeError
			require.ErrorAs(t, err, &failureDetail)

			if failure == "missing version ID" {
				assert.Equal(t, "READ_BACK", failureDetail.Stage)
				assert.Contains(t, failureDetail.Diagnostic, "version ID")
				assert.Equal(t, 1, bucket.Requests["versionId"])
				assert.Empty(t, bucket.Deleted)
				assert.Empty(t, bucket.Aborted)
				return
			}

			assert.Equal(t, []string{path.Dir(first.Key) + "/multipart"}, bucket.Aborted)
			assert.Empty(t, bucket.Uploads)

			if failure == "unconfirmed timeout" {
				assert.Empty(t, bucket.Deleted)
			} else {
				assert.Equal(t, 1, bucket.Requests["retention"])
				assert.Equal(t, []providertest.S3Object{first}, bucket.Deleted)
			}

			switch failure {
			case "timeout", "unconfirmed timeout":
				assert.Equal(t, "UPLOAD_PART", failureDetail.Stage)
				assert.Contains(t, failureDetail.Diagnostic, "timed out")
			case "refusal":
				assert.Equal(t, "COMPLETE", failureDetail.Stage)
				assert.Contains(t, failureDetail.Diagnostic, "The specified header is not valid in this context")
			}
		})
	}
}

func TestTestConnection(t *testing.T) {
	t.Parallel()

	t.Run("isolates concurrent probes when versioning is disabled", func(t *testing.T) {
		t.Parallel()

		bothWritten := make(chan struct{})
		bucket := &providertest.S3Bucket{Versioning: "Unversioned", ReadContent: connectionTestObjectContent}
		bucket.WaitForReads = bothWritten

		var written, listed []providertest.S3Object
		bucket.Commit = func(_ http.ResponseWriter, key string) {
			obj := providertest.S3Object{Key: key}
			written = append(written, obj)
			bucket.Versions = append(bucket.Versions, obj)

			if len(written) == 2 {
				close(bothWritten)
			}
		}

		bucket.Before = func(r *http.Request) int {
			if prefix := r.URL.Query().Get("prefix"); prefix != "" {
				id := strings.TrimPrefix(path.Clean(prefix), "team/nested/connection-test-")
				assert.Equal(t, "team/nested/connection-test-"+id+"/", prefix)
				assert.NoError(t, uuid.Validate(id))

				single := providertest.S3Object{Key: prefix + "single"}
				assert.NotContains(t, listed, single)
				listed = append(listed, single, providertest.S3Object{Key: prefix + "multipart"})
			}

			return 0
		}

		target := newStubBucket(t, bucket.Start(t))
		target.settings.Prefix = "team/nested"

		var probes sync.WaitGroup
		check := func() { assert.NoError(t, target.provider.TestConnection(t.Context(), target.location())) }

		probes.Go(check)
		check()
		probes.Wait()
		bucket.WaitForRequests()

		require.Len(t, written, 4)
		assert.ElementsMatch(t, written, listed)
		assert.ElementsMatch(t, written, bucket.Deleted)
		assert.Empty(t, bucket.Versions)
		assert.Zero(t, bucket.Requests["retention"])
	})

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

func TestTestConnectionCleanup(t *testing.T) {
	t.Parallel()

	const policy = "<Mode>GOVERNANCE</Mode><RetainUntilDate>2099-01-01T00:00:00Z</RetainUntilDate>"
	for _, scenario := range []struct {
		name, locked, policy, keepVersion     string
		retentionStatus, listingStatus, pages int
		canConnect                            bool
	}{
		{name: "removes both versions when deletion is allowed", pages: 1, canConnect: true},
		{name: "accepts cleanup with inherited governance retention", locked: "both", policy: policy, canConnect: true},
		{name: "accepts cleanup with inherited compliance retention", locked: "both", canConnect: true},
		{name: "rejects cleanup with only the first version protected", locked: "single"},
		{name: "rejects cleanup with only the second version protected", locked: "multipart"},
		{name: "accepts cleanup with denied retention lookup", retentionStatus: 403, pages: 1, canConnect: true},
		{name: "accepts cleanup with unavailable retention lookup", retentionStatus: 503, pages: 1, canConnect: true},
		{name: "rejects a refused delete with expired retention", policy: strings.Replace(policy, "2099", "2000", 1)},
		{name: "rejects cleanup with a surviving version", keepVersion: "single", pages: 1},
		{name: "rejects cleanup with a throttled listing", listingStatus: 429, pages: 1},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			bucket := &providertest.S3Bucket{Versioning: "Enabled", ReadContent: connectionTestObjectContent}
			bucket.KeepVersion = scenario.keepVersion
			target := newStubBucket(t, bucket.Start(t))

			var removable []providertest.S3Object
			bucket.Commit = func(w http.ResponseWriter, key string) {
				obj := providertest.S3Object{Key: key, ID: path.Base(key)}
				w.Header().Set("X-Amz-Version-Id", obj.ID)
				bucket.Versions = append(bucket.Versions, obj)

				if scenario.locked == "both" || scenario.locked == obj.ID {
					bucket.Retention[obj.ID] = time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
				} else {
					removable = append(removable, obj)
				}
			}

			if scenario.policy != "" {
				bucket.DenyDelete = func(providertest.S3Object) bool { return true }
				bucket.PolicyOverride = map[string]string{"retention": scenario.policy}
			}

			bucket.Before = func(r *http.Request) int {
				query := r.URL.Query()
				switch {
				case query.Has("retention"):
					assert.Equal(t, path.Base(r.URL.Path), query.Get("versionId"))

					return scenario.retentionStatus
				case query.Has("versions"):
					return scenario.listingStatus
				}

				return 0
			}

			err := target.provider.TestConnection(t.Context(), target.location())
			bucket.WaitForRequests()

			assert.Equal(t, scenario.canConnect, err == nil, "%v", err)
			assert.ElementsMatch(t, removable, bucket.Deleted)
			assert.Equal(t, 2, bucket.Requests["retention"])
			assert.Equal(t, scenario.pages, bucket.Requests["versions"])
			assert.Zero(t, bucket.Requests["list-type"])
			assert.Equal(t, 1, bucket.Requests["uploads"])
			assert.Empty(t, bucket.Aborted)
		})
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
		{"absent", "unsupported", "", false, 3, ""},
		{"unsupported", "absent", "Unversioned", true, 3, "both keys"},
		{"absent", "absent", "DeleteMarker", false, 2, "first key"},
		{"absent", "absent", "DeleteMarkerVersionId", false, 2, "first key"},
		{"null", "null", "Suspended", false, 2, ""},
		{"missing write", "exact", "Enabled", false, 0, ""},
		{"absent", "absent", "Unversioned", false, 2, "surviving key"},
		{"absent", "absent", "Unversioned", false, 2, "truncated"},
		{"absent", "absent", "outage", false, 2, ""},
		{"exact", "absent", "Unversioned", false, 2, "first"},
		{"missing write", "exact", "", false, 2, "second"},
		{"absent", "exact", "Unversioned", false, 2, "second"},
		{"exact", "unsupported", "", false, 3, "first"},
		{"unsupported", "exact", "", false, 3, "second"},
		{"exact", "absent", "", false, 2, "first"},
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
		{"fallback content", "exact", "", false, 2, ""},
		{"timeout", "exact", "", false, 1, ""},
		{"other status", "exact", "", false, 1, ""},
		{"exact", "unsupported", "protected", false, 2, ""},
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

			if strings.HasPrefix(scenario.history, "DeleteMarker") {
				bucket.MarkerSignal = scenario.history
				bucket.Versioning = "Unversioned"
			}

			target := newStubBucket(t, bucket.Start(t))
			if scenario.history == "protected" {
				target.settings.ObjectLockDays = new(30)
			}

			keys := make(map[string]string)
			var version, mode string
			var reads int

			bucket.Commit = func(w http.ResponseWriter, key string) {
				assert.Less(t, len(keys), 2)

				version, mode = "first", scenario.first
				if len(keys) == 1 {
					version, mode = "second", scenario.second
				}

				if mode == "null" {
					version = "null"
				}

				keys[version] = key
				bucket.Versions = append(bucket.Versions, providertest.S3Object{Key: key, ID: version})

				if mode != "missing write" {
					w.Header().Set("X-Amz-Version-Id", version)
				}

				if scenario.history == "protected" {
					bucket.Retention[version] = time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
				}
			}

			bucket.Respond = func(w http.ResponseWriter, r *http.Request) bool {
				query := r.URL.Query()
				if query.Has("list-type") {
					assert.Len(t, bucket.Deleted, 2)

					switch scenario.removal {
					case "truncated":
						bucket.ListingOverride = map[string]string{
							"list-type": "<IsTruncated>true</IsTruncated><NextContinuationToken>more</NextContinuationToken>",
						}
					case "surviving key":
						bucket.Versions = []providertest.S3Object{{Key: keys["first"]}}
					}

					return false
				}

				if query.Has("versioning") && scenario.history == "outage" {
					w.WriteHeader(503)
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
						[]string{"unsupported", "missing write", "fallback content"},
						mode,
					)
				}

				w.Header().Set("X-Amz-Version-Id", version)

				content := connectionTestObjectContent

				switch mode {
				case "unsupported", "fallback content":
					if query.Has("versionId") {
						writeXMLResponse(w, 501, "<Error><Code>NotImplemented</Code></Error>")
						return true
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
				}

				_, _ = io.WriteString(w, content)
				return true
			}

			err := target.provider.TestConnection(t.Context(), target.location())
			bucket.WaitForRequests()

			switch {
			case scenario.canConnect:
				require.NoError(t, err)
			case scenario.first == "absent" && scenario.second == "unsupported":
				require.ErrorContains(t, err, "permission to verify bucket versioning")
			case scenario.history == "outage":
				require.ErrorContains(t, err, "could not verify bucket versioning")
			case scenario.history == "protected":
				require.ErrorIs(t, err, providers.ErrObjectLock)
			default:
				require.Error(t, err)
			}

			if scenario.history != "" && !scenario.canConnect && scenario.second == "unsupported" {
				var failure *providers.MultipartProbeError
				require.ErrorAs(t, err, &failure)
				assert.Equal(t, "NotImplemented", failure.Diagnostic)
			}

			var deletions []providertest.S3Object
			switch scenario.removal {
			case "both keys", "surviving key", "truncated":
				deletions = []providertest.S3Object{{Key: keys["first"]}, {Key: keys["second"]}}
				assert.Equal(t, 3, bucket.Requests["versioning"], "two readbacks and one cleanup check")
				assert.Equal(t, 1, bucket.Requests["list-type"])
				assert.Equal(t, 1, bucket.Requests["uploads"])
			case "first key":
				deletions = []providertest.S3Object{{Key: keys["first"]}}
				assert.Zero(t, bucket.Requests["prefix"])
			case "first", "second":
				deletions = []providertest.S3Object{{Key: keys[scenario.removal], ID: scenario.removal}}
				assert.Zero(t, bucket.Requests["prefix"])
			}

			assert.ElementsMatch(t, deletions, bucket.Deleted)
			assert.Equal(t, scenario.reads, reads)
		})
	}
}
