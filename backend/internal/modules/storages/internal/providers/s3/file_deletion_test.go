package s3

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

func TestDeleteFile(t *testing.T) {
	t.Parallel()

	t.Run("defers deletion when the claim is almost expired", func(t *testing.T) {
		t.Parallel()

		bucket := &providertest.S3Bucket{
			Versioning: "Unversioned", Versions: []providertest.S3Object{{Key: "backup"}},
		}

		target := newStubBucket(t, bucket.Start(t))
		ctx, cancel := context.WithTimeout(t.Context(), 900*time.Millisecond)
		defer cancel()

		err := target.provider.DeleteFile(ctx, target.access("backup"))

		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.NoError(t, ctx.Err())
		require.Positive(t, bucket.Requests["list-type"])
		require.Positive(t, bucket.Requests["uploads"])
		require.Empty(t, bucket.Deleted)

		require.NoError(t, target.provider.DeleteFile(t.Context(), target.access("backup")))
		require.Empty(t, bucket.Versions)
	})

	for _, owned := range [][]providertest.S3Object{
		{{Key: "backup"}},
		{{Key: "backup.parts"}, {Key: "backup.part000001"}, {Key: "backup.part000002"}},
	} {
		t.Run("deletes only owned keys individually with "+owned[0].Key, func(t *testing.T) {
			t.Parallel()

			neighbor := providertest.S3Object{Key: "backup2"}
			bucket := &providertest.S3Bucket{
				Versioning: "Unversioned",
				Versions:   append(slices.Clone(owned), neighbor),
			}

			target := newStubBucket(t, bucket.Start(t))

			require.NoError(t, target.provider.DeleteFile(t.Context(), target.access("backup")))

			require.ElementsMatch(t, owned, bucket.Deleted)
			require.Equal(t, []providertest.S3Object{neighbor}, bucket.Versions)
			require.Zero(t, bucket.Requests["delete"])
			require.Zero(t, bucket.Requests["versions"])
		})
	}

	t.Run("removes all pages of versions and markers for one key", func(t *testing.T) {
		t.Parallel()

		bucket := &providertest.S3Bucket{
			Versioning: "Enabled",
			PageSize:   1,
			Versions: []providertest.S3Object{
				{Key: "backup", ID: "new"},
				{Key: "backup", ID: "old"},
				{Key: "backup", ID: "null"},
			},
			Markers: []providertest.S3Object{{Key: "backup", ID: "hidden"}, {Key: "backup", ID: "older-marker"}},
		}

		owned := slices.Concat(bucket.Versions, bucket.Markers)
		hasVerifiedAbsence := false
		bucket.Before = func(r *http.Request) int {
			if r.URL.Query().Has("versions") && len(bucket.Versions)+len(bucket.Markers) == 0 {
				hasVerifiedAbsence = true
			}

			return 0
		}

		target := newStubBucket(t, bucket.Start(t))
		require.NoError(t, target.provider.DeleteFile(t.Context(), target.access("backup")))
		require.ElementsMatch(t, owned, bucket.Deleted)
		require.True(t, hasVerifiedAbsence)
	})

	for _, signal := range []string{"silent", "DeleteMarker", "DeleteMarkerVersionId", "malformed", "conflicting"} {
		t.Run("switches to version deletion after ordinary deletion with "+signal, func(t *testing.T) {
			t.Parallel()

			foreign := providertest.S3Object{Key: "backup2", ID: "foreign"}
			neighbor := providertest.S3Object{Key: "backup.metadata", ID: "neighbor"}
			bucket := &providertest.S3Bucket{Versioning: "Unversioned", PageSize: 999, MarkerSignal: signal}
			for index := 1; index <= 1001; index++ {
				bucket.Versions = append(
					bucket.Versions,
					providertest.S3Object{Key: fmt.Sprintf("backup.part%06d", index), ID: "null"},
				)
			}

			bucket.Versions = append(bucket.Versions, foreign)
			bucket.Markers = []providertest.S3Object{neighbor, {Key: "backup", ID: "old"}}
			if signal == "silent" {
				bucket.AfterDelete = func() { bucket.Versioning = "Enabled" }
			}

			target := newStubBucket(t, bucket.Start(t))
			remove := func() error { return target.provider.DeleteFile(t.Context(), target.access("backup")) }
			if signal == "silent" {
				require.Error(t, remove())
			}

			require.NoError(t, remove())

			ordinary := 0
			for _, object := range bucket.Deleted {
				if object.ID == "" {
					ordinary++
				}
			}

			require.Equal(t, 1, ordinary, "a second key-only delete could hide more data")
			require.Equal(t, []providertest.S3Object{foreign}, bucket.Versions)
			require.Equal(t, []providertest.S3Object{neighbor}, bucket.Markers)
		})
	}

	const foreignUpload = "<Upload><Key>another</Key><UploadId>neighbor</UploadId></Upload>"

	for _, listing := range []struct {
		name, service, uploadFields string
		canDelete                   bool
	}{
		{"removes ordinary objects when R2 rejects the signing parameter", "R2", "<Prefix>backup</Prefix>", true},
		{"confirms absence after R2 recovers from a temporary refusal", "R2 temporary", "<Prefix>backup</Prefix>", true},
		{"reports a refused deletion when R2 returns HTTP 403", "R2 forbidden", "<Prefix>backup</Prefix>", true},
		{"resumes partial removal after a bucket lock on R2", "R2 locked", "<Prefix>backup</Prefix>", true},
		{"requires version discovery after an ambiguous conflict on R2", "R2 conflict", "<Prefix>backup</Prefix>", true},
		{"rejects deletion when R2 names another parameter", "R2 x-id", "<Prefix>backup</Prefix>", false},
		{"requires version evidence after clearing protection on R2", "R2 protected", "<Prefix>backup</Prefix>", false},
		{"rejects R2 evidence without TLS verification", "R2 unverified", "<Prefix>backup</Prefix>", false},
		{"rejects deletion when R2 denies inspection", "R2 denied", "<Prefix>backup</Prefix>", false},
		{"rejects deletion when R2 returns malformed evidence", "R2 malformed", "<Prefix>backup</Prefix>", false},
		{"accepts a missing multipart prefix from Neon", "Neon", "", true},
		{"rejects a conflicting multipart prefix from Neon", "Neon", "<Prefix>another</Prefix>", false},
		{"keeps a neighboring upload when Neon paginates without a prefix", "Neon concurrent", "", true},
		{"rejects a foreign upload with a scoped Neon listing", "Neon", "<Prefix>backup</Prefix>" + foreignUpload, false},
		{"rejects a Neon upload without a key", "Neon", "<Upload><UploadId>id</UploadId></Upload>", false},
		{"rejects a foreign Neon upload without an ID", "Neon", "<Upload><Key>another</Key></Upload>", false},
		{"rejects a Neon continuation without a key", "Neon incomplete", "<NextUploadIdMarker>neighbor</NextUploadIdMarker>", false},
		{"requires a multipart prefix with a Neon gateway", "Neon gateway unversioned", "", false},
		{"requires a multipart prefix from Garage", "Garage", "", false},
		{"removes the file without version operations on Garage", "Garage", "<Prefix>backup</Prefix>", true},
		{"keeps cleanup pending with a gateway on a Neon host", "Neon gateway", "<Prefix>backup</Prefix>", false},
		{"keeps cleanup pending on an unidentified endpoint", "unidentified endpoint", "<Prefix>backup</Prefix>", false},
	} {
		t.Run(listing.name, func(t *testing.T) {
			t.Parallel()

			service := listing.service
			isR2 := strings.HasPrefix(service, "R2")
			conflict := map[string]string{"R2 locked": "ObjectLockedByBucketPolicy", "R2 conflict": "Conflict"}[service]
			neighbor := providertest.S3Object{Key: "backup-neighbor"}
			bucket := &providertest.S3Bucket{Versions: []providertest.S3Object{{Key: "backup"}, neighbor}}
			if conflict != "" {
				bucket.Versions = append(bucket.Versions, providertest.S3Object{Key: "backup.parts"})
			}

			hasConcurrentUpload := service == "Neon concurrent"
			hasScannedAfterRemoval := false
			neighborUpload := providertest.S3Object{Key: "another", ID: "neighbor"}
			if hasConcurrentUpload {
				bucket.Uploads = []providertest.S3Object{neighborUpload, {Key: "backup.part000001", ID: "owned"}}
			}

			hasRefused := false
			bucket.Respond = func(w http.ResponseWriter, r *http.Request) bool {
				query := r.URL.Query()
				switch {
				case query.Has("versions"):
					canList := service == "R2 conflict" || service == "unidentified endpoint" ||
						service == "Neon gateway"
					assert.True(t, canList || isR2 && !listing.canDelete)

					writeXMLResponse(w, 501, "<Error><Code>NotImplemented</Code></Error>")
				case query.Has("versioning") && isR2:
					assert.Equal(t, service != "R2 unverified", r.Header.Get("Cache-Control") == "no-cache")
					assert.Equal(t, service != "R2 unverified", query.Has("X-Amz-Signature"))
					assert.False(t, query.Has("x-id"))

					switch {
					case service == "R2 temporary" && len(bucket.Deleted) > 0 && !hasRefused:
						hasRefused = true
						w.WriteHeader(503)
					case service == "R2 denied":
						w.WriteHeader(403)
					default:
						parameter := map[string]string{"R2 x-id": "x-id", "R2 malformed": "X-Amz-Algorithm</Message><Message>"}[service]
						message := cmp.Or(parameter, "X-Amz-Algorithm")
						body := "<Error><Code>InvalidArgument</Code><Message>" + message + "</Message></Error>"
						writeXMLResponse(w, 400, body)
					}
				case query.Has("versioning") && (hasConcurrentUpload || service == "Neon gateway unversioned"):
					writeXMLResponse(w, 200, "<VersioningConfiguration/>")
				case query.Has("versioning"):
					if service == "Garage" {
						w.Header().Set("Server", "Garage/2.4.0")
					}
					writeXMLResponse(w, 501, "<Error><Code>NotImplemented</Code></Error>")
				case query.Has("uploads"):
					assert.Equal(t, "backup", query.Get("prefix"))

					fields := listing.uploadFields
					isTruncated := false
					switch {
					case hasConcurrentUpload && !query.Has("key-marker"):
						fields = foreignUpload + "<NextKeyMarker>another</NextKeyMarker><NextUploadIdMarker>neighbor</NextUploadIdMarker>"
						isTruncated = true
					case hasConcurrentUpload:
						assert.Equal(t, neighborUpload.Key, query.Get("key-marker"))
						assert.Equal(t, neighborUpload.ID, query.Get("upload-id-marker"))

						if len(bucket.Uploads) > 1 {
							fields = "<Upload><Key>backup.part000001</Key><UploadId>owned</UploadId></Upload>"
						} else if len(bucket.Deleted) > 0 {
							hasScannedAfterRemoval = true
						}
					case service == "Neon incomplete" && query.Has("upload-id-marker"):
						fields = ""
					case service == "Neon incomplete":
						isTruncated = true
					}

					body := fmt.Sprintf(
						"<ListMultipartUploadsResult>%s<IsTruncated>%t</IsTruncated></ListMultipartUploadsResult>",
						fields,
						isTruncated,
					)
					writeXMLResponse(w, 200, body)
				case r.Method == http.MethodDelete && service == "R2 forbidden":
					writeXMLResponse(w, 403, "<Error><Code>ObjectLockedByBucketPolicy</Code></Error>")
				case r.Method == http.MethodDelete && conflict != "" && len(bucket.Deleted) == 1 && !hasRefused:
					hasRefused = true
					writeXMLResponse(w, 409, "<Error><Code>"+conflict+"</Code></Error>")
				default:
					return false
				}
				return true
			}

			target := newVerifiedTestBucket(t, bucket)

			if isR2 {
				target.settings.Endpoint = "https://0123456789abcdef0123456789abcdef.r2.cloudflarestorage.com"
				target.provider.transports.skippingCheck = target.provider.transports.verifying
				target.settings.IsSkipTLSVerify = service == "R2 unverified"

				if service == "R2" {
					target.settings.ObjectLockDays = new(7)
				}
			}

			if strings.HasPrefix(service, "Neon") {
				target.settings.Endpoint = "https://br-example.storage.c-9.us-east-2.aws.neon.tech"
			}

			if strings.HasPrefix(service, "Neon gateway") {
				target.settings.Endpoint += "/gateway"
			}

			access := target.access("backup")
			access.HasRequestedLock = service == "R2 protected"

			preflightErr := target.provider.CheckDeletion(t.Context(), access)
			bucket.WaitForRequests()

			assert.Equal(t, listing.canDelete, preflightErr == nil)
			require.Empty(t, bucket.Deleted)
			require.Empty(t, bucket.Aborted)

			if hasConcurrentUpload {
				require.Positive(t, bucket.Requests["upload-id-marker"])
				clear(bucket.Requests)
			}

			access.Checkpoint = new(savedCleanup)

			err := target.provider.DeleteFile(t.Context(), access)
			bucket.WaitForRequests()

			assert.Equal(t, service == "R2 locked", errors.Is(err, ErrBucketLock))

			if service == "R2 forbidden" {
				require.ErrorIs(t, err, errDeleteRefused)
				require.Empty(t, bucket.Deleted)
				return
			}

			if service == "Neon gateway unversioned" {
				require.GreaterOrEqual(t, bucket.Requests["uploads"], 2)
			}

			if !listing.canDelete {
				require.Empty(t, bucket.Aborted)
				require.Error(t, err)
				require.Empty(t, bucket.Deleted)
				return
			}

			if conflict != "" || service == "R2 temporary" {
				require.Error(t, err)
				require.True(t, hasRefused)
				require.Len(t, bucket.Deleted, 1)
				if service == "R2 locked" {
					require.ErrorIs(t, err, errDeleteRefused)
				}

				err = target.provider.DeleteFile(t.Context(), access)
				bucket.WaitForRequests()

				if service == "R2 conflict" {
					require.Error(t, err)
					require.Len(t, bucket.Deleted, 1)
					return
				}
			}

			require.NoError(t, err)
			require.Equal(t, []providertest.S3Object{neighbor}, bucket.Versions)

			if hasConcurrentUpload {
				require.Equal(t, []string{"owned"}, bucket.Aborted)
				require.Equal(t, []providertest.S3Object{neighborUpload}, bucket.Uploads)
				require.True(t, hasScannedAfterRemoval)
			}
		})
	}

	for _, failure := range []struct {
		name  string
		apply func(*providertest.S3Bucket)
	}{
		{"a refusal", func(bucket *providertest.S3Bucket) {
			bucket.DenyDelete = func(obj providertest.S3Object) bool { return obj.ID == "null" }
		}},
		{"a successful response with residual data", func(bucket *providertest.S3Bucket) { bucket.KeepVersion = "null" }},
	} {
		t.Run("keeps surviving data hidden after "+failure.name, func(t *testing.T) {
			t.Parallel()

			survivor := providertest.S3Object{Key: "backup", ID: "null"}
			marker := providertest.S3Object{Key: "backup", ID: "hidden"}
			bucket := &providertest.S3Bucket{
				Versioning: "Suspended",
				Versions:   []providertest.S3Object{survivor, {Key: "backup", ID: "old"}},
				Markers:    []providertest.S3Object{marker},
			}

			failure.apply(bucket)
			hasConfirmedAbsence := false
			bucket.Before = func(r *http.Request) int {
				if r.URL.Query().Has("versions") && len(bucket.Versions) == 0 {
					hasConfirmedAbsence = true
				}

				if r.URL.Query().Has("delete") && len(bucket.Versions) == 0 {
					assert.True(t, hasConfirmedAbsence)
				}

				return 0
			}

			server := bucket.Start(t)
			target := newStubBucket(t, server)
			remove := func() error { return target.provider.DeleteFile(t.Context(), target.access("backup")) }

			require.Error(t, remove())
			require.Equal(t, []providertest.S3Object{survivor}, bucket.Versions)
			require.Equal(t, []providertest.S3Object{marker}, bucket.Markers)
			require.NotContains(t, bucket.Deleted, marker)
			request, err := http.NewRequestWithContext(
				t.Context(),
				http.MethodGet,
				server.URL+"/"+testBucketName+"/backup",
				nil,
			)
			require.NoError(t, err)
			response, err := server.Client().Do(request)
			require.NoError(t, err)
			require.NoError(t, response.Body.Close())
			require.Equal(t, http.StatusNotFound, response.StatusCode)

			bucket.KeepVersion = ""
			bucket.DenyDelete = nil
			require.NoError(t, remove())
			require.Empty(t, bucket.Versions)
			require.Empty(t, bucket.Markers)
		})
	}

	for _, scenario := range []string{"trailing garbage", "leading garbage", "ignored query", "denied lookup", "unsupported inspection", "malformed listing", "versioning changes"} {
		t.Run("keeps cleanup pending with "+scenario, func(t *testing.T) {
			t.Parallel()

			var deletes atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				switch {
				case query.Has("delete") || r.Method == http.MethodDelete:
					deletes.Add(1)
					w.WriteHeader(204)
				case query.Has("uploads"):
					writeXMLResponse(
						w,
						200,
						"<ListMultipartUploadsResult><Prefix>backup</Prefix><IsTruncated>false</IsTruncated></ListMultipartUploadsResult>",
					)
				case scenario == "versioning changes" && query.Has("versioning"):
					if deletes.Load() == 0 {
						writeXMLResponse(w, 200, "<VersioningConfiguration/>")
					} else {
						writeXMLResponse(
							w,
							200,
							"<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>",
						)
					}
				case scenario == "trailing garbage" && query.Has("versioning"):
					writeXMLResponse(w, 200, "<VersioningConfiguration/>garbage")
				case scenario == "leading garbage" && query.Has("versioning"):
					writeXMLResponse(w, 200, "garbage<VersioningConfiguration/>")
				case scenario == "denied lookup":
					w.WriteHeader(403)
				case scenario == "unsupported inspection":
					writeXMLResponse(w, 501, "<Error><Code>NotImplemented</Code></Error>")
				case scenario == "malformed listing":
					writeXMLResponse(w, 200, "<ListVersionsResult><Prefix>backup</Prefix></ListVersionsResult>")
				default:
					entries := ""
					if deletes.Load() == 0 {
						entries = "<Contents><Key>backup</Key></Contents>"
					}
					writeXMLResponse(
						w,
						200,
						"<ListBucketResult><Prefix>backup</Prefix><IsTruncated>false</IsTruncated>"+entries+"</ListBucketResult>",
					)
				}
			}))
			t.Cleanup(server.Close)
			target := newStubBucket(t, server)
			require.Error(t, target.provider.DeleteFile(t.Context(), target.access("backup")))
			if scenario == "versioning changes" {
				assert.Equal(t, int32(1), deletes.Load())
			} else {
				assert.Zero(t, deletes.Load())
			}
		})
	}

	t.Run("removes hidden versions and markers when versioning is enabled", func(t *testing.T) {
		t.Parallel()

		client, target := startMinioBucket(t, 2)

		key := uuid.NewString()
		client.putRawObject(t, key, []byte("original"))
		require.NoError(t, client.EnableVersioning(t.Context(), testBucketName))
		client.putRawObject(t, key, []byte("replacement"))
		require.NoError(t, client.RemoveObject(t.Context(), testBucketName, key, minio.RemoveObjectOptions{}))

		require.NoError(t, target.provider.DeleteFile(t.Context(), target.access(key)))

		for version := range client.ListObjects(t.Context(), testBucketName, minio.ListObjectsOptions{Prefix: key, WithVersions: true, Recursive: true}) {
			require.NoError(t, version.Err)
			t.Errorf("residual version %s for %s", version.VersionID, version.Key)
		}
	})

	// Issue #827: Garage before v2.4.0 answers a batch delete of an absent key with NoSuchKey, which
	// kept every deletion pending forever.
	t.Run("succeeds when the server reports the keys as missing", func(t *testing.T) {
		t.Parallel()

		bucket := &providertest.S3Bucket{
			Versioning: "Enabled", Versions: []providertest.S3Object{{Key: "backup", ID: "v1"}},
			MissingVersion: "v1",
		}

		testedBucket := newStubBucket(t, bucket.Start(t))

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access("backup")))

		require.Empty(t, bucket.Versions)
		require.GreaterOrEqual(t, bucket.Requests["versions"], 2)
	})

	t.Run("names the key when the server denies its deletion", func(t *testing.T) {
		t.Parallel()

		bucket := &providertest.S3Bucket{
			Versioning: "Enabled", Versions: []providertest.S3Object{{Key: "backup", ID: "v1"}},
			DenyDelete: func(providertest.S3Object) bool { return true },
		}

		testedBucket := newStubBucket(t, bucket.Start(t))

		err := testedBucket.provider.DeleteFile(t.Context(), testedBucket.access("backup"))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "object backup")
		assert.Contains(t, err.Error(), s3ErrCodeAccessDenied)
	})

	t.Run("removes the parts when they have no manifest", func(t *testing.T) {
		t.Parallel()

		client, testedBucket := startMinioBucket(t, 0)
		fileName := "orphan-chunks"

		for index := 1; index <= 3; index++ {
			client.putRawObject(t, fmt.Sprintf("%s.part%06d", fileName, index), []byte("chunk"))
		}

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))

		assert.Empty(t, client.listObjectKeys(t, fileName))
	})

	t.Run("leaves a file alone when its name only starts with the deleted one", func(t *testing.T) {
		t.Parallel()

		client, testedBucket := startMinioBucket(t, 0)

		client.putRawObject(t, "backup-1", []byte("one"))
		client.putRawObject(t, "backup-1.part000001", []byte("one chunk"))
		client.putRawObject(t, "backup-10", []byte("ten"))
		client.putRawObject(t, "backup-10.part000001", []byte("ten chunk"))
		client.putRawObject(t, "backup-1.manifest", []byte("manifest"))
		client.putRawObject(t, "backup-1.parts", []byte(`{"parts":[{"key":"backup-10"}]}`))
		client.putRawObject(t, "backup-1.metadata", []byte("legacy"))

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access("backup-1")))

		assert.ElementsMatch(t, []string{
			"backup-1.metadata", "backup-10", "backup-10.part000001", "backup-1.manifest",
		}, client.listObjectKeys(t, "backup-1"))
	})

	t.Run("aborts the multipart upload when the upload was interrupted", func(t *testing.T) {
		t.Parallel()

		client, testedBucket := startMinioBucket(t, 0)
		fileName := "interrupted-upload"

		coreClient := minio.Core{Client: client.Client}

		uploadID, err := coreClient.NewMultipartUpload(t.Context(), testBucketName, fileName, minio.PutObjectOptions{})
		require.NoError(t, err)

		_, err = coreClient.PutObjectPart(
			t.Context(), testBucketName, fileName, uploadID, 1,
			bytes.NewReader(make([]byte, 5*1024*1024)), 5*1024*1024, minio.PutObjectPartOptions{},
		)
		require.NoError(t, err)

		require.True(t, client.hasIncompleteUpload(t, fileName))

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))

		assert.False(t, client.hasIncompleteUpload(t, fileName),
			"an interrupted upload keeps consuming storage until it is aborted")
	})

	t.Run("succeeds twice when removing a single object saved with the default layout", func(t *testing.T) {
		t.Parallel()

		client, testedBucket := startMinioBucket(t, 0)
		fileName := uuid.NewString()

		testedBucket.saveFile(t, fileName, generateBytes(6<<20))
		require.Equal(t, []string{fileName}, client.listObjectKeys(t, fileName))

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))

		assert.Empty(t, client.listObjectKeys(t, fileName))

		assert.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))
	})
}

type savedCleanup []byte

func (progress *savedCleanup) Load(context.Context) ([]byte, bool, error) {
	return *progress, *progress != nil, nil
}

func (progress *savedCleanup) Save(_ context.Context, payload []byte) error {
	*progress = payload
	return nil
}

func TestResumeLegacyDeletion(t *testing.T) {
	t.Parallel()

	remote := &providertest.S3Bucket{
		Versioning: "Enabled",
		Versions:   []providertest.S3Object{{Key: "backup", ID: "old"}},
	}
	server := remote.Start(t)
	target := newStubBucket(t, server)
	fingerprint := sha256.Sum256([]byte(server.URL + "\x00test-bucket\x00backup\x00false"))
	progress, err := json.Marshal(
		map[string]any{"destination": fingerprint, "is_deleting": true, "requires_versions": true},
	)
	require.NoError(t, err)
	access := target.access("backup")
	access.Checkpoint = (*savedCleanup)(&progress)

	require.NoError(t, target.provider.DeleteFile(t.Context(), access))
	require.Empty(t, remote.Versions)
}

func TestDeleteFileRequiresEveryVersionResult(t *testing.T) {
	t.Parallel()

	for _, scenario := range []string{"missing", "duplicate", "unexpected", "partial"} {
		t.Run("leaves deletion unconfirmed when the batch result is "+scenario, func(t *testing.T) {
			t.Parallel()

			remote := &providertest.S3Bucket{
				Versioning: "Enabled",
				Versions:   []providertest.S3Object{{Key: "backup", ID: "old"}, {Key: "backup", ID: "new"}},
			}
			remote.Respond = func(w http.ResponseWriter, r *http.Request) bool {
				if !r.URL.Query().Has("delete") || len(remote.Versions) == 1 {
					return false
				}

				remote.Versions = remote.Versions[1:]

				const deleted = "<Deleted><Key>backup</Key><VersionId>old</VersionId></Deleted>"
				reply := deleted
				switch scenario {
				case "partial":
					reply += "<Error><Key>backup</Key><VersionId>new</VersionId><Code>EchoedSecret</Code></Error>"
				case "duplicate":
					reply += deleted
				case "unexpected":
					reply += "<Deleted><Key>backup</Key><VersionId>other</VersionId></Deleted>"
				}

				writeXMLResponse(w, 200, "<DeleteResult>"+reply+"</DeleteResult>")
				return true
			}

			target := newStubBucket(t, remote.Start(t))

			access := target.access("backup")
			access.Checkpoint = new(savedCleanup)

			err := target.provider.DeleteFile(t.Context(), access)

			require.Error(t, err)
			require.False(t, sensitiveText.MatchString(err.Error()))
			require.ErrorContains(t, err, "S3 deletion")

			require.Equal(t, []providertest.S3Object{{Key: "backup", ID: "new"}}, remote.Versions)

			require.NoError(t, target.provider.DeleteFile(t.Context(), access))
			remote.WaitForRequests()

			assert.Empty(t, remote.Versions)
		})
	}
}

func TestDeleteFileRequiresProtectionEvidence(t *testing.T) {
	t.Parallel()

	const absent = "ObjectLockConfigurationNotFoundError"
	for _, scenario := range []struct {
		name, query, header, body string
		status                    int
	}{
		{"the header contradicts the bucket policy", "object-lock", "AccessDenied", "<Error><Code>" + absent + "</Code></Error>", 404},
		{"the document contradicts the header", "object-lock", absent, "<Error><Code>AccessDenied</Code></Error>", 404},
		{"the document is incomplete", "object-lock", absent, "<Error>", 404},
		{"the hold header contradicts the policy", "legal-hold", "AccessDenied", unsetPolicyError, 400},
		{"the missing hold conflicts with a header", "legal-hold", "AccessDenied", unsetPolicyError, 404},
		{"the endpoint is not B2", "legal-hold", "", "<Error><Code>ObjectLockConfigurationNotFoundError</Code></Error>", 404},
		{"the hold error is incomplete", "legal-hold", "", "<Error><Code>NoSuchObjectLockConfiguration</Code>", 404},
		{"the hold lookup reports a missing key", "legal-hold", "", "<Error><Code>NoSuchKey</Code></Error>", 404},
		{"the hold status conflicts with an error header", "legal-hold", "AccessDenied", "<LegalHold><Status>OFF</Status></LegalHold>", 200},
		{"the hold response lists objects", "legal-hold", "", "<ListBucketResult/>", 200},
		{"the denial is empty", "legal-hold", "", "", 403},
		{"the denial conflicts with a header", "retention", "SlowDown", "<Error><Code>AccessDenied</Code></Error>", 403},
		{"the status conflicts with the code", "retention", "", "<Error><Code>AccessDenied</Code></Error>", 501},
		{"the denial contains duplicate codes", "retention", "", "<Error><Code>AccessDenied</Code><Code>AccessDenied</Code></Error>", 403},
		{"the requested retention lookup is denied", "retention", "AccessDenied", "<Error><Code>AccessDenied</Code></Error>", 403},
		{"the version listing returns file bytes", "versions", "", "backup bytes", 200},
	} {
		t.Run("keeps the version when "+scenario.name, func(t *testing.T) {
			t.Parallel()

			remote := &providertest.S3Bucket{
				Versioning: "Enabled", HasObjectLock: true, Held: "old",
				Versions: []providertest.S3Object{{Key: "backup", ID: "old"}},
			}

			if scenario.query == "retention" {
				remote.Held = ""
			}

			remote.Respond = func(w http.ResponseWriter, r *http.Request) bool {
				if !r.URL.Query().Has(scenario.query) {
					return false
				}

				if scenario.header != "" {
					w.Header().Set("X-Amz-Error-Code", scenario.header)
				}

				writeXMLResponse(w, scenario.status, scenario.body)
				return true
			}

			target := newStubBucket(t, remote.Start(t))
			access := target.access("backup")
			access.HasRequestedLock = scenario.status == 403 && scenario.header == "AccessDenied"

			preflightErr := target.provider.CheckDeletion(t.Context(), access)

			require.Error(t, preflightErr)
			require.NotErrorIs(t, preflightErr, ErrActiveRetention)

			err := target.provider.DeleteFile(t.Context(), access)

			remote.WaitForRequests()

			require.Error(t, err)
			require.NotErrorIs(t, err, ErrActiveRetention)
			assert.Positive(t, remote.Requests[scenario.query])
			assert.Equal(t, []providertest.S3Object{{Key: "backup", ID: "old"}}, remote.Versions)
			assert.Zero(t, remote.Requests["delete"])
			assert.Empty(t, remote.Deleted)
			assert.Empty(t, remote.Aborted)

			if scenario.query == "object-lock" {
				assert.Positive(t, remote.Requests["legal-hold"])
			}
		})
	}
}

func newVerifiedTestBucket(t *testing.T, bucket *providertest.S3Bucket) *testBucket {
	t.Helper()

	bucket.IsTLS = true
	server := bucket.Start(t)
	target := newStubBucket(t, server)

	serverTransport, hasTransport := server.Client().Transport.(*http.Transport)
	require.True(t, hasTransport)

	transport := serverTransport.Clone()
	transport.TLSClientConfig.ServerName = "example.com"
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}

	target.provider.transports.verifying = transport
	t.Cleanup(transport.CloseIdleConnections)

	return target
}
