package storages_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

func TestS3StorageClassConnection(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name           string
		storageClass   *apiclient.S3StorageClass
		isRejectWrites bool
	}{
		{name: "uses the bucket default without an explicit class", storageClass: nil},
		{name: "uses the bucket default with an empty class", storageClass: new("")},
		{name: "reports provider rejection without replacing COLD", storageClass: new("COLD"), isRejectWrites: true},
		{name: "reports provider rejection without replacing DEEP_ARCHIVE", storageClass: new("DEEP_ARCHIVE"), isRejectWrites: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			bucket := startMinioBucket(t)
			proxy := providertest.StartS3ClassProxy(t, bucket.endpointURL, scenario.isRejectWrites)
			storage := createStorage(t, tm.owner, apiclient.StorageCreate{
				WorkspaceId: tm.workspace.Id,
				Name:        "Offsite",
				Settings: newS3Settings(t, apiclient.S3StorageSettings{
					S3Bucket:       bucket.name,
					S3Region:       new(containers.MinioRegion),
					S3Endpoint:     new(proxy.URL),
					S3AccessKey:    new(containers.MinioRootUser),
					S3SecretKey:    new(containers.MinioRootPassword),
					S3StorageClass: scenario.storageClass,
				}),
			})

			connection := testSavedStorage(t, tm.owner, storage.Id)

			assert.Equal(t, !scenario.isRejectWrites, connection.IsConnected)
			require.Nil(t, connection.MultipartStage)
			if scenario.isRejectWrites {
				require.NotNil(t, connection.Error)
				assert.Contains(t, *connection.Error, "The storage class is not supported")
			} else {
				assert.Nil(t, connection.Error)

				for object := range bucket.client.ListObjects(t.Context(), bucket.name, minio.ListObjectsOptions{Recursive: true}) {
					t.Errorf("unexpected object: %v", object.Err)
				}
			}

			writes := proxy.GetWrites()
			if scenario.isRejectWrites {
				require.Len(t, writes, 1, "a nonretryable rejection must not send another class")
			} else {
				require.Len(t, writes, 4)
			}

			savedSettings, err := getStorage(t, tm.owner, storage.Id).Settings.AsS3StorageSettings()
			require.NoError(t, err)

			if scenario.storageClass == nil || *scenario.storageClass == "" {
				assert.NotContains(t, writes[0].Header, "X-Amz-Storage-Class")
				assert.Nil(t, savedSettings.S3StorageClass)
			} else {
				assert.Equal(t, *scenario.storageClass, writes[0].Header.Get("X-Amz-Storage-Class"))
				require.NotNil(t, savedSettings.S3StorageClass)
				assert.Equal(t, *scenario.storageClass, *savedSettings.S3StorageClass)
			}
		})
	}
}

func TestS3MultipartProbe(t *testing.T) {
	t.Parallel()
	for _, scenario := range []struct {
		name, stage                string
		isProtected, isLockFailure bool
		code, message, diagnostic  string
		status                     int
	}{
		{name: "denied deletion", diagnostic: "permission to delete test files was denied. Check the storage permissions before testing again"},
		{name: "listing outage", diagnostic: "could not list test files. Check the storage before testing again"},
		{"initiation", "INITIATE", false, false, "SlowDown", "Try again later", "SlowDown: Try again later", 503},
		{"part", "UPLOAD_PART", false, false, "SlowDown", "Try again later", "SlowDown: Try again later", 503},
		{"invalid part", "COMPLETE", false, false, "InvalidPart", "Authorization: Bearer HeaderValue", "InvalidPart", 400},
		{"completion", "COMPLETE", false, false, "InvalidArgument", "Authorization: Bearer HeaderValue https://example.com/?X-Amz-Signature=SignedValue", "InvalidArgument", 400},
		{"read", "READ_BACK", false, false, "AccessDenied", "Missing GetObjectVersion permission", "AccessDenied: Missing GetObjectVersion permission", 403},
		{name: "missing upload ID", stage: "INITIATE", isProtected: true, diagnostic: "S3 did not return a multipart upload ID"},
		{"internal error", "INITIATE", true, false, "InternalError", "Unexpected service error", "InternalError: Unexpected service error", 500},
		{"unavailable", "INITIATE", true, false, "ServiceUnavailable", "Service temporarily unavailable", "ServiceUnavailable: Service temporarily unavailable", 503},
		{"unsupported multipart", "INITIATE", true, false, "NotImplemented", "Multipart uploads are unsupported", "NotImplemented: Multipart uploads are unsupported", 501},
		{"denied multipart", "INITIATE", true, false, "AccessDenied", "Multipart uploads denied by bucket policy", "AccessDenied: Multipart uploads denied by bucket policy", 403},
		{"ordinary read with signed URL", "", false, false, "InvalidArgument", "Authorization: Bearer HeaderValue https://example.com/?X-Amz-Signature=SignedValue", "failed to read test file from S3: InvalidArgument", 400},
		{"ordinary read with keys", "", false, false, "ProbeAccess123", "Denied ProbeSecret456", "failed to read test file from S3: S3 returned HTTP 400", 400},
		{"ordinary read with safe explanation", "", false, false, "InvalidRequest", "Read unavailable", "failed to read test file from S3: InvalidRequest: Read unavailable", 400},
		{"denied retention", "INITIATE", true, true, "AccessDenied", "Missing PutObjectRetention permission", "AccessDenied: Missing PutObjectRetention permission", 403},
		{"signature in code", "INITIATE", false, false, "SignedValue", "Signature SignedValue", "S3 returned HTTP 400", 400},
		{"signed retention refusal", "INITIATE", true, true, "AccessDenied", "Missing PutObjectRetention permission https://example.com/?X-Amz-Signature=SignedValue", "AccessDenied", 403},
		{"echoed access key", "INITIATE", false, false, "ProbeAccess123", "Denied ProbeSecret456", "S3 returned HTTP 400", 400},
		{"echoed secret", "INITIATE", false, false, "ProbeSecret456", "Denied ProbeAccess123", "S3 returned HTTP 400", 400},
		{name: "changed content", stage: "READ_BACK"},
		{name: "short retention", stage: "READ_BACK", isProtected: true, isLockFailure: true},
		{name: "new default", stage: "INITIATE", isProtected: true, isLockFailure: true},
	} {
		t.Run("reports the probe failure with "+scenario.name, func(t *testing.T) {
			t.Parallel()
			logs, err := os.CreateTemp(t.TempDir(), "probe")
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, logs.Close()) })
			tm := newTeam(t, apptest.WithLogSink(slog.NewTextHandler(logs, nil)))
			bucket := &providertest.S3Bucket{HasObjectLock: true, ReadContent: "databasus connection test"}
			service := bucket.Start(t)
			bucket.Commit = func(w http.ResponseWriter, key string) {
				bucket.Versions = append(bucket.Versions, providertest.S3Object{Key: key, ID: key})
				w.Header().Set("X-Amz-Version-Id", key)

				if scenario.name != "denied deletion" && scenario.name != "listing outage" &&
					(scenario.name != "short retention" || len(bucket.Versions)%2 == 1) {
					bucket.Retention[key] = tm.app.Clock.Now().AddDate(1, 0, 0)
				}
			}
			var currentKey string
			var aborts, initiations, parts atomic.Int32
			var mutex sync.Mutex
			proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.True(t, strings.HasPrefix(r.URL.Path, "/storage/v1/s3/backups"))
				r.URL.Path = strings.TrimPrefix(r.URL.Path, "/storage/v1/s3")

				mutex.Lock()
				defer mutex.Unlock()
				query := r.URL.Query()
				if r.Method == "PUT" && !query.Has("partNumber") {
					currentKey = ""
				}

				if query.Has("versions") && scenario.name == "listing outage" {
					assert.Empty(t, bucket.Versions)
					w.WriteHeader(503)
					_, _ = io.WriteString(w, "ProbeSecret456")
					return
				}

				if query.Has("uploads") {
					initiations.Add(1)
					currentKey = r.URL.Path
					if scenario.name == "missing upload ID" {
						w.Header().Set("Content-Type", "application/xml")
						_, _ = io.WriteString(w, "<InitiateMultipartUploadResult/>")
						return
					}
				}
				if query.Has("partNumber") {
					parts.Add(1)
				}

				if r.Method == "DELETE" && scenario.name != "listing outage" {
					if scenario.name == "changed content" {
						assert.NotEqual(t, currentKey, r.URL.Path)
					}

					if query.Has("uploadId") {
						assert.Equal(t, currentKey, r.URL.Path)
						assert.Equal(t, strings.TrimPrefix(currentKey, "/backups/"), query.Get("uploadId"))
						aborts.Add(1)
					}

					w.WriteHeader(403)
					_, _ = io.WriteString(w, "ProbeSecret456")
					return
				}

				if scenario.name == "new default" && query.Has("object-lock") && len(bucket.Versions)%2 == 1 {
					_, _ = io.WriteString(
						w,
						"<ObjectLockConfiguration><ObjectLockEnabled>Enabled</ObjectLockEnabled><Rule/></ObjectLockConfiguration>",
					)
					return
				}

				if scenario.name == "changed content" && r.Method == "GET" && r.URL.Path == currentKey {
					original := bucket.ReadContent
					bucket.ReadContent = "changed"
					defer func() { bucket.ReadContent = original }()
				}

				if scenario.status != 0 &&
					((scenario.stage == "" && r.Method == "GET" && query.Has("versionId") && !query.Has("retention")) ||
						(scenario.stage == "INITIATE" && query.Has("uploads")) ||
						(scenario.stage == "UPLOAD_PART" && query.Has("partNumber")) ||
						(scenario.stage == "COMPLETE" && r.Method == "POST" && query.Has("uploadId")) ||
						(scenario.stage == "READ_BACK" && r.Method == "GET" && r.URL.Path == currentKey && !query.Has("retention"))) {
					w.Header().Set("Content-Type", "application/xml")
					w.WriteHeader(scenario.status)
					_, _ = io.WriteString(
						w,
						"<Error><Code>"+scenario.code+"</Code><Message>"+scenario.message+"</Message></Error>",
					)
					return
				}
				service.Config.Handler.ServeHTTP(w, r)
			}))
			t.Cleanup(proxy.Close)
			settings := apiclient.S3StorageSettings{
				S3Bucket:    "backups",
				S3Endpoint:  new(proxy.URL + "/storage/v1/s3"),
				S3Region:    new("us-east-1"),
				S3AccessKey: new("ProbeAccess123"),
				S3SecretKey: new("ProbeSecret456"),
			}
			if scenario.isProtected {
				settings.ObjectLockDays = new(30)
			}
			draft := newS3Settings(t, settings)
			storage := createStorage(
				t,
				tm.owner,
				apiclient.StorageCreate{WorkspaceId: tm.workspace.Id, Name: "test", Settings: draft},
			)
			settings.S3AccessKey, settings.S3SecretKey = nil, nil
			for _, isSaved := range []bool{true, false} {
				storedKeys := getStoredS3Keys(t, tm.app, storage.Id)
				require.Len(t, storedKeys, 1)
				initiations.Store(0)
				parts.Store(0)
				aborts.Store(0)
				mutex.Lock()
				bucket.Versions = nil
				currentKey = ""
				mutex.Unlock()
				var result apiclient.StorageTestResult
				if isSaved {
					result = testSavedStorage(t, tm.owner, storage.Id)
				} else {
					result = testUnsavedSettings(
						t,
						tm.owner,
						apiclient.StorageSettingsTest{
							WorkspaceId: tm.workspace.Id,
							StorageId:   &storage.Id,
							Settings:    newS3Settings(t, settings),
						},
					)
				}
				require.False(t, result.IsConnected)

				if scenario.stage == "" {
					require.Nil(t, result.MultipartStage)
				} else {
					require.NotNil(t, result.MultipartStage)
					assert.Equal(t, scenario.stage, string(*result.MultipartStage))
				}
				require.NotNil(t, result.Error)
				logContent, readErr := os.ReadFile(logs.Name())
				require.NoError(t, readErr)
				for _, sensitive := range []string{"ProbeAccess123", "ProbeSecret456", "Authorization", "HeaderValue", "https://example.com/", "X-Amz-Signature", "SignedValue"} {
					if strings.Contains(*result.Error, sensitive) || strings.Contains(string(logContent), sensitive) {
						t.Fatal("S3 probe exposed sensitive provider text")
					}
				}
				require.Equal(t, storedKeys, getStoredS3Keys(t, tm.app, storage.Id))
				if scenario.diagnostic != "" {
					assert.Equal(t, scenario.diagnostic, *result.Error)
				}
				if scenario.isLockFailure {
					require.NotNil(t, result.FailureCode)
					assert.Equal(t, "OBJECT_LOCK_VERIFICATION_FAILED", string(*result.FailureCode))
				} else {
					require.Nil(t, result.FailureCode)
				}

				isFirstRead := strings.HasPrefix(scenario.name, "ordinary read")
				if isFirstRead || scenario.name == "new default" {
					require.Zero(t, initiations.Load())
				} else {
					require.EqualValues(t, 1, initiations.Load())
				}

				if isFirstRead || scenario.stage == "INITIATE" {
					require.Zero(t, parts.Load())
				} else {
					require.EqualValues(t, 1, parts.Load())
				}
				if scenario.stage == "UPLOAD_PART" || scenario.stage == "COMPLETE" {
					require.EqualValues(t, 1, aborts.Load())
				} else {
					require.Zero(t, aborts.Load())
				}
			}
			require.Equal(t, storage, getStorage(t, tm.owner, storage.Id))
		})
	}
}
