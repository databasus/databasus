package s3

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/iotest"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/clock"
	test_utils "databasus-backend/internal/lib/httpclienttest"
	io_utils "databasus-backend/internal/lib/iox"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/modules/storages/internal/providers"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

// testInnerPartSize is the S3 minimum non-final part size (5 MiB). Combined with a tiny per-object
// part count it forces object rollover on a few tens of MiB instead of the production 4800 MiB.
const testInnerPartSize = 5 * 1024 * 1024

const testBucketName = "test-bucket"

func TestOpenFile(t *testing.T) {
	t.Run("returns the content of a file stored as one object without a manifest", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)
		persistedBytes := generateBytes(4096)

		fileName := uuid.NewString()
		putRawObject(t, rawClient, testedBucket.settings.Bucket, fileName, persistedBytes)

		reassembledBytes := readWholeFile(t, testedBucket, fileName)

		assert.Equal(t, persistedBytes, reassembledBytes)
	})

	t.Run("fails the read when a part of a chunked file is missing", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)
		persistedBytes := generateBytes(23 * 1024 * 1024)

		fileName := uuid.NewString()
		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), bytes.NewReader(persistedBytes)),
		)

		require.NoError(
			t,
			rawClient.RemoveObject(
				t.Context(),
				testedBucket.settings.Bucket,
				fileName+".part000002",
				minio.RemoveObjectOptions{},
			),
		)

		reader, err := testedBucket.provider.OpenFile(t.Context(), testedBucket.access(fileName))
		require.NoError(t, err)
		defer func() { _ = reader.Close() }()

		_, err = io.ReadAll(reader)
		assert.Error(t, err, "a missing chunk must surface as a read error, never a silently truncated stream")
	})

	t.Run("returns a checksum error when a part of a chunked file is corrupted", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)
		persistedBytes := generateBytes(23 * 1024 * 1024)

		fileName := uuid.NewString()
		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), bytes.NewReader(persistedBytes)),
		)

		// Overwrite a committed 10 MiB part with same-length but different bytes: the size still matches
		// the manifest, so only the per-part sha256 can catch the corruption.
		corruptedSameSize := bytes.Repeat([]byte{0xAB}, 10*1024*1024)
		putRawObject(t, rawClient, testedBucket.settings.Bucket, fileName+".part000002", corruptedSameSize)

		reader, err := testedBucket.provider.OpenFile(t.Context(), testedBucket.access(fileName))
		require.NoError(t, err)
		defer func() { _ = reader.Close() }()

		_, err = io.ReadAll(reader)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "checksum mismatch")
	})

	t.Run("returns a size error when a part of a chunked file is truncated", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)
		persistedBytes := generateBytes(23 * 1024 * 1024)

		fileName := uuid.NewString()
		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), bytes.NewReader(persistedBytes)),
		)

		// Replace a committed 10 MiB part with a shorter object: the manifest expects 10 MiB, so the
		// length check must reject it before its bytes reach the restore.
		putRawObject(t, rawClient, testedBucket.settings.Bucket, fileName+".part000002", generateBytes(4*1024*1024))

		reader, err := testedBucket.provider.OpenFile(t.Context(), testedBucket.access(fileName))
		require.NoError(t, err)
		defer func() { _ = reader.Close() }()

		_, err = io.ReadAll(reader)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "size mismatch")
	})

	t.Run("fails when the manifest cannot be parsed", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)
		persistedBytes := generateBytes(23 * 1024 * 1024)

		fileName := uuid.NewString()
		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), bytes.NewReader(persistedBytes)),
		)

		// A manifest that exists but cannot be parsed must fail loudly, not fall through to the
		// single-object path and silently read nothing.
		putRawObject(
			t,
			rawClient,
			testedBucket.settings.Bucket,
			fileName+manifestSuffix,
			[]byte("not a valid manifest{"),
		)

		_, err := testedBucket.provider.OpenFile(t.Context(), testedBucket.access(fileName))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "manifest")
	})
}

func TestCheckDeletion(t *testing.T) {
	t.Parallel()
	for _, scenario := range []struct {
		name    string
		mode    string
		hasFile bool
	}{
		{"blocks removal when versioning starts after an empty listing", "Enabled", false},
		{"blocks removal when versioning starts after a nonempty listing", "Enabled", true},
		{"blocks removal when versioning is unknown after an empty listing", "", false},
		{"blocks removal when versioning is unknown after a nonempty listing", "", true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			bucket := &providertest.S3Bucket{Versioning: "Unversioned"}
			if scenario.hasFile {
				bucket.Versions = []providertest.S3Object{{Key: "backup", ID: "null"}}
			}
			bucket.Before = func(r *http.Request) int {
				if r.URL.Query().Has("list-type") {
					bucket.Versioning = scenario.mode
				}
				return 0
			}
			target := newStubBucket(t, bucket.Start(t))
			require.Error(t, target.provider.CheckDeletion(t.Context(), target.access("backup")))
			bucket.WaitForRequests()
			require.Equal(t, 2, bucket.Requests["versioning"])

			bucket.Versioning = "Enabled"
			bucket.HasObjectLock = true
			bucket.Held = "hidden"
			bucket.Versions = []providertest.S3Object{{Key: "backup", ID: "hidden"}}
			require.Error(t, target.provider.CheckDeletion(t.Context(), target.access("backup")))
			bucket.WaitForRequests()
			require.Positive(t, bucket.Requests["legal-hold"])
			bucket.Held = ""
			require.NoError(t, target.provider.CheckDeletion(t.Context(), target.access("backup")))
			bucket.WaitForRequests()
			require.Zero(t, bucket.Requests["delete"])
			require.Empty(t, bucket.Deleted)
		})
	}
}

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
		t.Run("removes all owned keys without batch support for "+owned[0].Key, func(t *testing.T) {
			t.Parallel()
			neighbor := providertest.S3Object{Key: "backup2"}
			bucket := &providertest.S3Bucket{
				Versioning: "Unversioned", HasInternalIDs: true,
				Versions: append(slices.Clone(owned), neighbor),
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
	for _, listing := range []struct {
		name, service, uploadFields string
		canDelete                   bool
	}{
		{"accepts a missing multipart prefix from Neon", "Neon", "", true},
		{"rejects a conflicting multipart prefix from Neon", "Neon", "<Prefix>another</Prefix>", false},
		{"rejects a foreign upload from Neon", "Neon", "<Upload><Key>another</Key><UploadId>id</UploadId></Upload>", false},
		{"requires a multipart prefix from Garage", "Garage", "", false},
		{"removes the file without version operations on Garage", "Garage", "<Prefix>backup</Prefix>", true},
		{"keeps cleanup pending on an unidentified endpoint", "unidentified endpoint", "<Prefix>backup</Prefix>", false},
	} {
		t.Run(listing.name, func(t *testing.T) {
			t.Parallel()
			service := listing.service
			var removed atomic.Bool
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				if service == "unidentified endpoint" && query.Has("versions") {
					writeXMLResponse(w, 501, "<Error><Code>NotImplemented</Code></Error>")
					return
				}
				assert.False(t, query.Has("versions"))
				switch {
				case query.Has("versioning"):
					if service == "Garage" {
						w.Header().Set("Server", "Garage/2.4.0")
						writeXMLResponse(w, 501, "<Error><Code>NotImplemented</Code></Error>")
						return
					}
					writeXMLResponse(w, 501, "<Error><Code>NotImplemented</Code></Error>")
				case query.Has("uploads"):
					writeXMLResponse(
						w,
						200,
						"<ListMultipartUploadsResult>"+listing.uploadFields+"<IsTruncated>false</IsTruncated></ListMultipartUploadsResult>",
					)
				case query.Has("list-type"):
					contents := "<Contents><Key>backup</Key></Contents>"
					if removed.Load() {
						contents = ""
					}
					writeXMLResponse(
						w,
						200,
						"<ListBucketResult><Prefix>backup</Prefix><IsTruncated>false</IsTruncated>"+contents+"</ListBucketResult>",
					)
				case r.Method == http.MethodDelete:
					assert.False(t, query.Has("versionId"))
					removed.Store(true)
					w.WriteHeader(204)
				default:
					w.WriteHeader(400)
				}
			}))
			t.Cleanup(server.Close)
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
			if service == "Neon" {
				target.settings.Endpoint = "https://br-example.storage.c-9.us-east-2.aws.neon.tech"
			}
			err := target.provider.DeleteFile(t.Context(), target.access("backup"))
			if !listing.canDelete {
				require.Error(t, err)
				assert.False(t, removed.Load())
				return
			}
			require.NoError(t, err)
			assert.True(t, removed.Load())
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
		client, target := setupChunkedBucket(t)
		bucketName := target.settings.Bucket
		key := uuid.NewString()
		putRawObject(t, client, bucketName, key, []byte("original"))
		require.NoError(t, client.EnableVersioning(t.Context(), bucketName))
		putRawObject(t, client, bucketName, key, []byte("replacement"))
		require.NoError(t, client.RemoveObject(t.Context(), bucketName, key, minio.RemoveObjectOptions{}))

		require.NoError(t, target.provider.DeleteFile(t.Context(), target.access(key)))

		for version := range client.ListObjects(t.Context(), bucketName, minio.ListObjectsOptions{Prefix: key, WithVersions: true, Recursive: true}) {
			require.NoError(t, version.Err)
			t.Errorf("residual version %s for %s", version.VersionID, version.Key)
		}
	})

	t.Run("removes a file stored as one object without a manifest", func(t *testing.T) {
		t.Parallel()
		rawClient, testedBucket := setupChunkedBucket(t)

		fileName := uuid.NewString()
		putRawObject(t, rawClient, testedBucket.settings.Bucket, fileName, generateBytes(4096))

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))

		assert.Empty(t, listObjectKeys(t, rawClient, testedBucket.settings.Bucket, fileName))

		_, err := testedBucket.provider.OpenFile(t.Context(), testedBucket.access(fileName))
		assert.Error(t, err)
	})

	t.Run("removes every part and the manifest of a chunked file", func(t *testing.T) {
		t.Parallel()
		rawClient, testedBucket := setupChunkedBucket(t)
		persistedBytes := generateBytes(23 * 1024 * 1024)

		fileName := uuid.NewString()
		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), bytes.NewReader(persistedBytes)),
		)
		require.NotEmpty(t, listObjectKeys(t, rawClient, testedBucket.settings.Bucket, fileName))

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))

		assert.Empty(t, listObjectKeys(t, rawClient, testedBucket.settings.Bucket, fileName))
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
		testedBucket, client, bucketName := startS3CleanupTarget(t)
		fileName := "orphan-chunks"

		for index := 1; index <= 3; index++ {
			putObject(t, client, bucketName, fmt.Sprintf("%s.part%06d", fileName, index), "chunk")
		}

		require.NoError(t, deleteThroughProvider(t, testedBucket, fileName))

		for index := 1; index <= 3; index++ {
			key := fmt.Sprintf("%s.part%06d", fileName, index)
			assert.False(t, objectExists(t, client, bucketName, key), "chunk %s survived cleanup", key)
		}
	})

	t.Run("leaves a file alone when its name only starts with the deleted one", func(t *testing.T) {
		t.Parallel()
		testedBucket, client, bucketName := startS3CleanupTarget(t)

		putObject(t, client, bucketName, "backup-1", "one")
		putObject(t, client, bucketName, "backup-1.part000001", "one chunk")
		putObject(t, client, bucketName, "backup-10", "ten")
		putObject(t, client, bucketName, "backup-10.part000001", "ten chunk")
		putObject(t, client, bucketName, "backup-1.manifest", "manifest")
		putObject(t, client, bucketName, "backup-1.parts", `{"parts":[{"key":"backup-10"}]}`)
		putObject(t, client, bucketName, "backup-1.metadata", "legacy")

		require.NoError(t, deleteThroughProvider(t, testedBucket, "backup-1"))

		assert.False(t, objectExists(t, client, bucketName, "backup-1"))
		assert.False(t, objectExists(t, client, bucketName, "backup-1.part000001"))
		assert.True(t, objectExists(t, client, bucketName, "backup-1.metadata"))
		assert.False(t, objectExists(t, client, bucketName, "backup-1.parts"))
		assert.True(t, objectExists(t, client, bucketName, "backup-10"), "a similarly named object must survive")
		assert.True(t, objectExists(t, client, bucketName, "backup-10.part000001"))
		assert.True(t, objectExists(t, client, bucketName, "backup-1.manifest"), "a manifest is its own logical file")
	})

	t.Run("aborts the multipart upload when the upload was interrupted", func(t *testing.T) {
		t.Parallel()
		testedBucket, client, bucketName := startS3CleanupTarget(t)
		fileName := "interrupted-upload"

		coreClient := minio.Core{Client: client}

		uploadID, err := coreClient.NewMultipartUpload(t.Context(), bucketName, fileName, minio.PutObjectOptions{})
		require.NoError(t, err)

		_, err = coreClient.PutObjectPart(
			t.Context(), bucketName, fileName, uploadID, 1,
			bytes.NewReader(make([]byte, 5*1024*1024)), 5*1024*1024, minio.PutObjectPartOptions{},
		)
		require.NoError(t, err)

		require.True(t, hasIncompleteUpload(t, client, bucketName, fileName))

		require.NoError(t, deleteThroughProvider(t, testedBucket, fileName))

		assert.False(t, hasIncompleteUpload(t, client, bucketName, fileName),
			"an interrupted upload keeps consuming storage until it is aborted")
	})

	t.Run("succeeds when called twice", func(t *testing.T) {
		t.Parallel()
		testedBucket, client, bucketName := startS3CleanupTarget(t)
		fileName := "twice"

		putObject(t, client, bucketName, fileName, "payload")

		require.NoError(t, deleteThroughProvider(t, testedBucket, fileName))
		assert.NoError(t, deleteThroughProvider(t, testedBucket, fileName))
	})

	t.Run("removes the parts and the manifest of a published chunked file", func(t *testing.T) {
		t.Parallel()
		testedBucket, client, bucketName := startS3CleanupTarget(t)
		fileName := "chunked-" + uuid.New().String()

		payload := strings.Repeat("x", 6*1024*1024)
		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), strings.NewReader(payload)),
		)

		require.NoError(t, deleteThroughProvider(t, testedBucket, fileName))

		assert.False(t, objectExists(t, client, bucketName, fileName))
		assert.False(t, objectExists(t, client, bucketName, fileName+".parts"))
		assert.False(t, objectExists(t, client, bucketName, fileName+".part000001"))
	})
}

func TestSaveFile(t *testing.T) {
	t.Run("selects a single object through five GiB when the encrypted size is known", func(t *testing.T) {
		for _, size := range []int64{16 << 20, 16<<20 + 1, 100 << 20, 4800<<20 + 1, 5 << 30} {
			require.True(t, (partLayout{}).fitsPreparedObject(&size))
		}

		require.False(t, (partLayout{}).fitsPreparedObject(new(int64(5<<30+1))))
		require.False(t, (partLayout{}).fitsPreparedObject(nil))
	})

	t.Run("rejects an interrupted stream after one full block", func(t *testing.T) {
		client, target := setupChunkedBucket(t)
		name := uuid.NewString()
		source := io.MultiReader(
			bytes.NewReader(generateBytes(testInnerPartSize)),
			iotest.ErrReader(io.ErrUnexpectedEOF),
		)

		err := target.provider.SaveFile(t.Context(), target.access(name), source)

		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		require.Empty(t, listObjectKeys(t, client, target.settings.Bucket, name))
	})

	t.Run("rejects unexpected EOF before the declared size", func(t *testing.T) {
		client, target := setupChunkedBucket(t)

		for _, size := range []int{32, testInnerPartSize + 37} {
			name := uuid.NewString()
			access := target.access(name)
			access.PreparedSizeBytes = new(int64(size + 1))
			source := io.MultiReader(bytes.NewReader(generateBytes(size)), iotest.ErrReader(io.ErrUnexpectedEOF))

			require.ErrorIs(t, target.provider.SaveFile(t.Context(), access, source), errPreparedSize)
			require.Empty(t, listObjectKeys(t, client, target.settings.Bucket, name))
		}
	})

	t.Run("splits oversized prepared archives and records exact spans", func(t *testing.T) {
		client, target := setupChunkedBucket(t)
		limit := 2 * testInnerPartSize
		target.provider.partLayout.maxPreparedSize = int64(limit)
		content := generateBytes(limit + 2)

		for _, offset := range []int{-1, 1} {
			name := uuid.NewString() + ".dbbackup"
			access := target.access(name)
			access.PreparedSizeBytes = new(int64(len(content) + offset))

			err := target.provider.SaveFile(t.Context(), access, bytes.NewReader(content))

			require.ErrorIs(t, err, errPreparedSize)
			require.Empty(t, listObjectKeys(t, client, target.settings.Bucket, name))
		}

		name := uuid.NewString() + ".dbbackup"
		access := target.access(name)
		access.PreparedSizeBytes = new(int64(len(content)))

		require.NoError(t, target.provider.SaveFile(t.Context(), access, bytes.NewReader(content)))

		first, second := name+".part000001", name+".part000002"
		require.ElementsMatch(
			t,
			[]string{first, second, name + ".parts"},
			listObjectKeys(t, client, target.settings.Bucket, name),
		)

		manifest, found, err := (&bucket{settings: target.settings}).readManifest(t.Context(), client, name)
		require.NoError(t, err)
		require.True(t, found)
		require.Equal(t, int64(len(content)), manifest.TotalSize)
		require.Equal(
			t,
			objectSpansOf(map[string][]byte{first: content[:limit], second: content[limit:]}, first, second),
			manifest.Parts,
		)

		require.Equal(t, content, readWholeFile(t, target, name))
	})

	t.Run("stores one prepared object across normal rollover and rejects length mismatches", func(t *testing.T) {
		client, target := setupChunkedBucket(t)
		content := generateBytes(3 * testInnerPartSize)

		for _, offset := range []int64{-1, 1, 0} {
			name := uuid.NewString() + ".dbbackup"
			access := target.access(name)
			access.PreparedSizeBytes = new(int64(len(content)) + offset)
			if offset == 0 {
				target.provider.partLayout.maxPreparedSize = int64(len(content))
			}

			err := target.provider.SaveFile(t.Context(), access, bytes.NewReader(content))
			keys := listObjectKeys(t, client, target.settings.Bucket, name)

			if offset != 0 {
				require.Error(t, err)
				require.Empty(t, keys)
				continue
			}

			require.NoError(t, err)
			require.Equal(t, []string{name}, keys)
			require.Equal(t, content, readWholeFile(t, target, name))

			require.NoError(t, target.provider.DeleteFile(t.Context(), access))
			require.Empty(t, listObjectKeys(t, client, target.settings.Bucket, name))
		}
	})

	t.Run("writes one object without a manifest when the stream fits one part", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)
		persistedBytes := generateBytes(1024)

		fileName := uuid.NewString()
		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), bytes.NewReader(persistedBytes)),
		)

		assert.ElementsMatch(
			t,
			[]string{fileName},
			listObjectKeys(t, rawClient, testedBucket.settings.Bucket, fileName),
		)

		reassembledBytes := readWholeFile(t, testedBucket, fileName)
		assert.Equal(t, persistedBytes, reassembledBytes)
	})

	t.Run("writes one object without a manifest when the stream is exactly one part", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)
		persistedBytes := generateBytes(testInnerPartSize)

		fileName := uuid.NewString()
		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), bytes.NewReader(persistedBytes)),
		)

		assert.ElementsMatch(
			t,
			[]string{fileName},
			listObjectKeys(t, rawClient, testedBucket.settings.Bucket, fileName),
		)

		reassembledBytes := readWholeFile(t, testedBucket, fileName)
		assert.Equal(t, persistedBytes, reassembledBytes)
	})

	t.Run("splits the file into objects and reads it back when the stream exceeds one object", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)

		// 23 MiB with 5 MiB parts and 2 parts/object: object1 = parts 1-2, object2 = parts 3-4,
		// object3 = the trailing 3 MiB part, exercising multi-object rollover and a sub-part final chunk.
		persistedBytes := generateBytes(23 * 1024 * 1024)

		fileName := uuid.NewString()
		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), bytes.NewReader(persistedBytes)),
		)

		assert.ElementsMatch(t, []string{
			fileName + ".part000001",
			fileName + ".part000002",
			fileName + ".part000003",
			fileName + manifestSuffix,
		}, listObjectKeys(t, rawClient, testedBucket.settings.Bucket, fileName))

		reassembledBytes := readWholeFile(t, testedBucket, fileName)
		assert.Equal(t, persistedBytes, reassembledBytes)
	})

	t.Run("removes all versions and aborts the upload when cancellation follows a committed chunk", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)

		ctx, cancel := context.WithCancel(t.Context())

		require.NoError(t, rawClient.EnableVersioning(t.Context(), testedBucket.settings.Bucket))
		fileName := uuid.NewString()
		bucketName := testedBucket.settings.Bucket
		// With 10 MiB objects, cancellation at 17 MiB leaves one committed chunk and a second upload in progress.
		source := &cancelAfterReader{
			data:     generateBytes(30 * 1024 * 1024),
			cancelAt: 17 * 1024 * 1024,
			cancel: func() {
				defer cancel()
				var committed []string
				for version := range rawClient.ListObjects(t.Context(), bucketName, minio.ListObjectsOptions{Prefix: fileName, WithVersions: true, Recursive: true}) {
					require.NoError(t, version.Err)
					assert.NotEmpty(t, version.VersionID)
					assert.False(t, version.IsDeleteMarker)
					committed = append(committed, version.Key)
				}
				assert.Equal(t, []string{fileName + ".part000001"}, committed)
				require.True(t, hasIncompleteUpload(t, rawClient, bucketName, fileName+".part000002"))
			},
		}

		err := testedBucket.provider.SaveFile(ctx, testedBucket.access(fileName), source)
		require.ErrorIs(t, err, context.Canceled)
		require.ErrorIs(t, ctx.Err(), context.Canceled)

		for version := range rawClient.ListObjects(t.Context(), testedBucket.settings.Bucket, minio.ListObjectsOptions{Prefix: fileName, WithVersions: true, Recursive: true}) {
			require.NoError(t, version.Err)
			t.Errorf("residual version %s for %s", version.VersionID, version.Key)
		}
		require.False(t, hasIncompleteUpload(t, rawClient, bucketName, fileName+".part000002"))
		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))
	})

	t.Run("writes, reads and deletes a chunked file under the prefix", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)
		testedBucket.settings.Prefix = "team-a/nested"

		persistedBytes := generateBytes(23 * 1024 * 1024)
		fileName := uuid.NewString()

		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), bytes.NewReader(persistedBytes)),
		)

		// Parts and manifest land under the prefix, and the manifest must reference the prefixed keys so
		// read and delete reconstruct them correctly.
		assert.ElementsMatch(t, []string{
			"team-a/nested/" + fileName + ".part000001",
			"team-a/nested/" + fileName + ".part000002",
			"team-a/nested/" + fileName + ".part000003",
			"team-a/nested/" + fileName + manifestSuffix,
		}, listObjectKeys(t, rawClient, testedBucket.settings.Bucket, "team-a/"))

		reassembledBytes := readWholeFile(t, testedBucket, fileName)
		assert.Equal(t, persistedBytes, reassembledBytes)

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))
		assert.Empty(t, listObjectKeys(t, rawClient, testedBucket.settings.Bucket, "team-a/"))
	})

	t.Run("keeps every object within 5 GiB with the production layout", func(t *testing.T) {
		const smallestCommonObjectCap = 5 * 1024 * 1024 * 1024

		productionLayout := New(
			Deps{MaxPartsPerObject: 0, Clock: clock.NewSystem(), Repositories: Repositories{}, FieldEncryptor: nil},
		).partLayout

		largestObjectSize := productionLayout.innerPartSize * productionLayout.maxPartsPerObject
		assert.LessOrEqual(t, largestObjectSize, smallestCommonObjectCap)
	})

	t.Run("reads and deletes a file whose objects are larger than the current layout writes", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)
		testedBucket.provider.partLayout = partLayout{innerPartSize: testInnerPartSize, maxPartsPerObject: 3}

		persistedBytes := generateBytes(23 * 1024 * 1024)
		fileName := uuid.NewString()

		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), bytes.NewReader(persistedBytes)),
		)

		testedBucket.provider.partLayout = partLayout{innerPartSize: testInnerPartSize, maxPartsPerObject: 2}

		reassembledBytes := readWholeFile(t, testedBucket, fileName)
		assert.Equal(t, persistedBytes, reassembledBytes)

		require.NoError(t, testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName)))
		assert.Empty(t, listObjectKeys(t, rawClient, testedBucket.settings.Bucket, fileName))
	})

	t.Run("writes one empty object without a manifest when the stream is empty", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)

		fileName := uuid.NewString()
		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), bytes.NewReader(nil)),
		)

		assert.ElementsMatch(
			t,
			[]string{fileName},
			listObjectKeys(t, rawClient, testedBucket.settings.Bucket, fileName),
		)

		assert.Empty(t, readWholeFile(t, testedBucket, fileName))
	})

	t.Run("writes no trailing empty object when the stream fills the objects exactly", func(t *testing.T) {
		rawClient, testedBucket := setupChunkedBucket(t)

		// 20 MiB is exactly two 10 MiB objects (5 MiB part x 2). The boundary must not commit an empty
		// trailing object: the bucket holds two parts plus the manifest, not three.
		persistedBytes := generateBytes(20 * 1024 * 1024)
		fileName := uuid.NewString()

		require.NoError(
			t,
			testedBucket.provider.SaveFile(t.Context(), testedBucket.access(fileName), bytes.NewReader(persistedBytes)),
		)

		assert.ElementsMatch(t, []string{
			fileName + ".part000001",
			fileName + ".part000002",
			fileName + manifestSuffix,
		}, listObjectKeys(t, rawClient, testedBucket.settings.Bucket, fileName))

		reassembledBytes := readWholeFile(t, testedBucket, fileName)
		assert.Equal(t, persistedBytes, reassembledBytes)
	})

	// Pins issue #903: B2 answered one part with 503 for longer than minio-go retries, and the whole
	// backup failed.
	t.Run("saves the file when a piece is refused for longer than the client library retries", func(t *testing.T) {
		rawClient, minioBucket := setupChunkedBucket(t)
		refusalCount := minio.MaxRetry + 5
		refusedBucket, proxy := newRefusedBucket(t, minioBucket, providertest.RefusingProxySpec{
			IsRefusable:  isPartUpload,
			RefusalCount: refusalCount,
			Status:       http.StatusServiceUnavailable,
			ContentType:  "application/xml",
			Body:         s3ErrorBody("ServiceUnavailable"),
		})

		// 12 MiB with 5 MiB parts and 2 parts/object: three parts, all refusals land on the first one.
		persistedBytes := generateBytes(12 * 1024 * 1024)
		fileName := uuid.NewString()

		require.NoError(
			t,
			refusedBucket.provider.SaveFile(
				t.Context(),
				refusedBucket.access(fileName),
				bytes.NewReader(persistedBytes),
			),
		)

		assert.Equal(t, refusalCount+3, proxy.GetRefusableCount())
		assert.ElementsMatch(t, []string{
			fileName + ".part000001",
			fileName + ".part000002",
			fileName + manifestSuffix,
		}, listObjectKeys(t, rawClient, minioBucket.settings.Bucket, fileName))
		assert.Equal(t, persistedBytes, readWholeFile(t, minioBucket, fileName))
	})

	t.Run("saves a file that fits one piece when its write is refused for a while", func(t *testing.T) {
		rawClient, minioBucket := setupChunkedBucket(t)
		fileName := uuid.NewString()
		refusedBucket, proxy := newRefusedBucket(t, minioBucket, uncheckedRefusal(isObjectWrite(fileName), 3))

		persistedBytes := generateBytes(1024)

		require.NoError(
			t,
			refusedBucket.provider.SaveFile(
				t.Context(),
				refusedBucket.access(fileName),
				bytes.NewReader(persistedBytes),
			),
		)

		assert.Equal(t, 4, proxy.GetRefusableCount())
		assert.Equal(t, []string{fileName}, listObjectKeys(t, rawClient, minioBucket.settings.Bucket, fileName))
		assert.Equal(t, persistedBytes, readWholeFile(t, minioBucket, fileName))
	})

	t.Run(
		"saves a chunked file when the start of its multipart objects and its manifest are refused",
		func(t *testing.T) {
			rawClient, minioBucket := setupChunkedBucket(t)
			fileName := uuid.NewString()
			isMultipartStartOrManifest := func(r *http.Request) bool {
				isMultipartStart := r.Method == http.MethodPost && r.URL.Query().Has("uploads")

				return isMultipartStart || isObjectWrite(fileName+manifestSuffix)(r)
			}
			refusedBucket, proxy := newRefusedBucket(t, minioBucket, uncheckedRefusal(isMultipartStartOrManifest, 5))

			persistedBytes := generateBytes(12 * 1024 * 1024)

			require.NoError(
				t,
				refusedBucket.provider.SaveFile(
					t.Context(),
					refusedBucket.access(fileName),
					bytes.NewReader(persistedBytes),
				),
			)

			// Two multipart starts and one manifest write, after five refusals among them.
			assert.Equal(t, 5+3, proxy.GetRefusableCount())
			assert.ElementsMatch(t, []string{
				fileName + ".part000001",
				fileName + ".part000002",
				fileName + manifestSuffix,
			}, listObjectKeys(t, rawClient, minioBucket.settings.Bucket, fileName))
			assert.Equal(t, persistedBytes, readWholeFile(t, minioBucket, fileName))
		},
	)

	t.Run("returns an error after one request when a piece upload is denied", func(t *testing.T) {
		rawClient, minioBucket := setupChunkedBucket(t)
		refusedBucket, proxy := newRefusedBucket(t, minioBucket, providertest.RefusingProxySpec{
			IsRefusable:  isPartUpload,
			RefusalCount: 100,
			Status:       http.StatusForbidden,
			ContentType:  "application/xml",
			Body:         s3ErrorBody(s3ErrCodeAccessDenied),
		})

		fileName := uuid.NewString()
		err := refusedBucket.provider.SaveFile(
			t.Context(),
			refusedBucket.access(fileName),
			bytes.NewReader(generateBytes(12*1024*1024)),
		)

		require.Error(t, err)
		accessError, isAccessError := errors.AsType[minio.ErrorResponse](err)
		require.True(t, isAccessError)
		assert.Equal(t, s3ErrCodeAccessDenied, accessError.Code)
		assert.Equal(t, 1, proxy.GetRefusableCount())
		assert.Empty(t, listObjectKeys(t, rawClient, minioBucket.settings.Bucket, fileName))
	})

	t.Run("returns an error naming the piece and the attempts when refusals outlast the budget", func(t *testing.T) {
		rawClient, minioBucket := setupChunkedBucket(t)
		refusedBucket, proxy := newRefusedBucket(t, minioBucket, uncheckedRefusal(isPartUpload, 1000))
		refusedBucket.provider.uploadRetry.MaxAttemptsWithoutProgress = 3

		fileName := uuid.NewString()
		err := refusedBucket.provider.SaveFile(
			t.Context(),
			refusedBucket.access(fileName),
			bytes.NewReader(generateBytes(12*1024*1024)),
		)

		require.ErrorIs(t, err, io_utils.ErrRetryBudgetExhausted)
		assert.Contains(t, err.Error(), fmt.Sprintf("part 1 of %s.part000001 failed after 4 attempts", fileName))
		assert.Equal(t, 4, proxy.GetRefusableCount())
		assert.Empty(t, listObjectKeys(t, rawClient, minioBucket.settings.Bucket, fileName))
		assert.False(t, hasIncompleteUpload(t, rawClient, minioBucket.settings.Bucket, fileName+".part000001"))
	})

	t.Run("saves the file when every piece is refused and the refusals together exceed the budget", func(t *testing.T) {
		rawClient, minioBucket := setupChunkedBucket(t)
		refusalsPerPiece := &refusalsPerPiece{refusalsLeftByPiece: map[string]int{}, refusalsPerPiece: 4}
		refusedBucket, proxy := newRefusedBucket(t, minioBucket, uncheckedRefusal(refusalsPerPiece.isRefusable, 1000))

		persistedBytes := generateBytes(12 * 1024 * 1024)
		fileName := uuid.NewString()

		require.NoError(
			t,
			refusedBucket.provider.SaveFile(
				t.Context(),
				refusedBucket.access(fileName),
				bytes.NewReader(persistedBytes),
			),
		)

		// Twelve refusals in total, more than one request may spend, spread four per piece.
		assert.Equal(t, 12, proxy.GetRefusableCount())
		assert.Len(t, listObjectKeys(t, rawClient, minioBucket.settings.Bucket, fileName), 3)
		assert.Equal(t, persistedBytes, readWholeFile(t, minioBucket, fileName))
	})

	t.Run("logs every repeat of a refused piece without the storage credentials", func(t *testing.T) {
		_, minioBucket := setupChunkedBucket(t)
		refusedBucket, _ := newRefusedBucket(t, minioBucket, uncheckedRefusal(isPartUpload, 2))

		var logOutput bytes.Buffer
		fileName := uuid.NewString()
		fileAccess := refusedBucket.access(fileName)
		fileAccess.Logger = slog.New(slog.NewJSONHandler(&logOutput, nil))

		require.NoError(
			t,
			refusedBucket.provider.SaveFile(t.Context(), fileAccess, bytes.NewReader(generateBytes(12*1024*1024))),
		)

		var warnings []map[string]any
		for line := range strings.Lines(logOutput.String()) {
			var record map[string]any
			require.NoError(t, json.Unmarshal([]byte(line), &record))

			if record["level"] == "WARN" {
				warnings = append(warnings, record)
			}
		}

		require.Len(t, warnings, 2)

		for index, warning := range warnings {
			assert.Equal(t, "storage request refused, retrying", warning["msg"])
			assert.Equal(t, "put_object_part", warning["request"])
			assert.Equal(t, fileName+".part000001", warning["object_key"])
			assert.InDelta(t, 1, warning["part_number"], 0)
			assert.InDelta(t, index+1, warning["attempt"], 0)
			assert.InDelta(t, 10, warning["max_attempts"], 0)
		}

		assert.NotContains(t, logOutput.String(), containers.MinioRootUser)
		assert.NotContains(t, logOutput.String(), containers.MinioRootPassword)
		assert.NotContains(t, logOutput.String(), "AWS4-HMAC-SHA256")
		assert.NotContains(t, logOutput.String(), "Signature=")
	})

	t.Run("returns without waiting out the delay when cancelled before a repeat", func(t *testing.T) {
		rawClient, minioBucket := setupChunkedBucket(t)
		refusedBucket, _ := newRefusedBucket(t, minioBucket, uncheckedRefusal(isPartUpload, 1000))
		refusedBucket.provider.uploadRetry.BaseDelay = time.Hour

		uploadCtx, cancel := context.WithCancel(t.Context())
		defer cancel()

		fileName := uuid.NewString()
		fileAccess := refusedBucket.access(fileName)
		fileAccess.Logger = slog.New(&cancelOnWarningHandler{cancel: cancel})

		uploadStart := time.Now()
		err := refusedBucket.provider.SaveFile(uploadCtx, fileAccess, bytes.NewReader(generateBytes(12*1024*1024)))

		require.ErrorIs(t, err, context.Canceled)
		assert.Less(t, time.Since(uploadStart), time.Minute)
		assert.Empty(t, listObjectKeys(t, rawClient, minioBucket.settings.Bucket, fileName))
	})
}

func TestTestConnection(t *testing.T) {
	t.Parallel()
	for _, scenario := range []struct {
		name, version, status      string
		canIdentify, refusesDelete bool
	}{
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
			var mutex sync.Mutex
			written := map[string]bool{}
			owners := map[string]string{}
			originalOwners := map[string]bool{}
			bothWritten := make(chan struct{})
			replacements := map[string]string{}
			attempted := map[string]bool{}
			remaining := map[string]bool{}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" && !r.URL.Query().Has("versioning") {
					select {
					case <-bothWritten:
					case <-r.Context().Done():
						return
					}
				}
				mutex.Lock()
				defer mutex.Unlock()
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
				if r.Method == "POST" && r.URL.Query().Has("uploadId") {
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
					assert.False(t, written[key])
					written[key] = true
					owners[key] = r.Header.Get("X-Amz-Meta-Probe-Owner")
					assert.NotEmpty(t, owners[key])
					originalOwners[owners[key]] = true
					if len(owners) == 2 {
						close(bothWritten)
					}
					assert.Empty(t, r.Header.Get("X-Amz-Object-Lock-Mode"))
					remaining[key] = true
					if r.Method == "POST" {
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
				case http.MethodGet:
					assert.False(t, !scenario.canIdentify && scenario.status == "Enabled")
					assert.Equal(t, scenario.version, r.URL.Query().Get("versionId"))
					assert.True(t, remaining[key])
					for otherOwner := range originalOwners {
						if otherOwner != owners[key] {
							replacements[key] = otherOwner
						}
					}
					if scenario.canIdentify {
						w.Header().Set("X-Amz-Meta-Probe-Owner", owners[key])
					} else {
						w.Header().Set("X-Amz-Meta-Probe-Owner", replacements[key])
					}
					w.Header().Set("Content-Length", strconv.Itoa(len(connectionTestObjectContent)))
					w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
					_, _ = io.WriteString(w, connectionTestObjectContent)
					owners[key] = replacements[key]
				case http.MethodDelete:
					assert.True(t, scenario.canIdentify)
					assert.True(t, remaining[key])
					w.Header().Set("X-Amz-Meta-Probe-Owner", owners[key])
					assert.Equal(t, scenario.version, r.URL.Query().Get("versionId"))
					attempted[key] = true
					if scenario.refusesDelete {
						writeS3ErrorResponse(w, s3ErrCodeAccessDenied)
						return
					}
					delete(remaining, key)
					w.WriteHeader(204)
				}
			}))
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

			mutex.Lock()
			defer mutex.Unlock()
			probeCount := 2
			if scenario.canIdentify {
				probeCount = 4
			}
			assert.Len(t, written, probeCount)
			assert.Len(t, originalOwners, probeCount)
			if scenario.canIdentify {
				assert.Equal(t, replacements, owners)
			}
			if scenario.version == "" || scenario.version == "null" {
				assert.Empty(t, attempted)
				assert.Len(t, remaining, probeCount)
				return
			}
			if scenario.canIdentify {
				assert.Equal(t, written, attempted)
			}
			if scenario.canIdentify && !scenario.refusesDelete {
				assert.Empty(t, remaining)
			} else {
				assert.Len(t, remaining, probeCount)
			}
		})
	}

	t.Run("names the missing bucket when the bucket does not exist", func(t *testing.T) {
		t.Parallel()

		testedBucket := newStubBucket(t, startS3ProbeServer(t, s3ProbeStub{putErrorCode: s3ErrCodeNoSuchBucket}))

		err := testedBucket.provider.TestConnection(t.Context(), testedBucket.location())

		require.Error(t, err)
		assert.Contains(t, err.Error(), "does not exist")
	})

	t.Run("reports the denied write when the credentials cannot write", func(t *testing.T) {
		t.Parallel()

		testedBucket := newStubBucket(t, startS3ProbeServer(t, s3ProbeStub{putErrorCode: s3ErrCodeAccessDenied}))

		err := testedBucket.provider.TestConnection(t.Context(), testedBucket.location())

		require.Error(t, err)
		assert.Contains(t, err.Error(), "cannot write to")
	})

	t.Run("reports the denied read when the credentials cannot read back", func(t *testing.T) {
		t.Parallel()

		testedBucket := newStubBucket(t, startS3ProbeServer(t, s3ProbeStub{getErrorCode: s3ErrCodeAccessDenied}))

		err := testedBucket.provider.TestConnection(t.Context(), testedBucket.location())

		require.Error(t, err)
		assert.Contains(t, err.Error(), "cannot read back from")
	})

	t.Run("reports the mismatch when the read returns different content", func(t *testing.T) {
		t.Parallel()

		testedBucket := newStubBucket(t, startS3ProbeServer(t, s3ProbeStub{servedContent: "corrupted"}))

		err := testedBucket.provider.TestConnection(t.Context(), testedBucket.location())

		require.Error(t, err)
		assert.Contains(t, err.Error(), "different content")
	})
}

func setupChunkedBucket(t *testing.T) (*minio.Client, *testBucket) {
	t.Helper()

	endpoint := containers.StartMinio(t)
	address := providertest.GetAddress(endpoint)
	rawClient := newRawClient(t, address)
	createTestBucket(t, rawClient)

	testedBucket := newTestBucket(t, Settings{
		Bucket:   testBucketName,
		Region:   containers.MinioRegion,
		Endpoint: "http://" + address,
	})
	testedBucket.provider.partLayout = partLayout{innerPartSize: testInnerPartSize, maxPartsPerObject: 2}

	return rawClient, testedBucket
}

// newRefusedBucket reaches minioBucket through a proxy that answers the requests refusal matches,
// with retry delays shrunk so a test does not wait out the production backoff.
func newRefusedBucket(
	t *testing.T,
	minioBucket *testBucket,
	refusal providertest.RefusingProxySpec,
) (*testBucket, *providertest.RefusingProxy) {
	t.Helper()

	refusal.TargetURL = minioBucket.settings.Endpoint
	proxy := providertest.StartRefusingProxy(t, refusal)

	refusedBucket := newTestBucket(t, Settings{
		Bucket:   minioBucket.settings.Bucket,
		Region:   minioBucket.settings.Region,
		Endpoint: proxy.URL,
	})
	refusedBucket.provider.partLayout = minioBucket.provider.partLayout
	refusedBucket.provider.uploadRetry = io_utils.TransferRetryPolicySpec{
		MaxAttemptsWithoutProgress: 0,
		BaseDelay:                  time.Millisecond,
	}

	return refusedBucket, proxy
}

// uncheckedRefusal answers 507, a server error minio-go does not retry itself, so every refusal
// reaches the upload's own repeats at once and the test does not wait out the library's pauses.
func uncheckedRefusal(isRefusable func(r *http.Request) bool, refusalCount int) providertest.RefusingProxySpec {
	return providertest.RefusingProxySpec{
		TargetURL:    "",
		IsRefusable:  isRefusable,
		RefusalCount: refusalCount,
		Status:       http.StatusInsufficientStorage,
		ContentType:  "application/xml",
		Body:         s3ErrorBody("InsufficientStorage"),
	}
}

func s3ErrorBody(code string) string {
	return fmt.Sprintf(
		`<?xml version="1.0" encoding="UTF-8"?><Error><Code>%s</Code><Message>%s</Message></Error>`,
		code,
		code,
	)
}

func isPartUpload(r *http.Request) bool {
	return r.Method == http.MethodPut && r.URL.Query().Has("partNumber")
}

func isObjectWrite(fileName string) func(r *http.Request) bool {
	return func(r *http.Request) bool {
		return r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, "/"+fileName)
	}
}

// refusalsPerPiece refuses every piece of an upload a fixed number of times, so the refusals of a
// whole upload exceed what any single request may spend.
type refusalsPerPiece struct {
	mutex               sync.Mutex
	refusalsLeftByPiece map[string]int
	refusalsPerPiece    int
}

func (p *refusalsPerPiece) isRefusable(r *http.Request) bool {
	if !isPartUpload(r) {
		return false
	}

	pieceKey := r.URL.Path + "#" + r.URL.Query().Get("partNumber")

	p.mutex.Lock()
	defer p.mutex.Unlock()

	refusalsLeft, isKnownPiece := p.refusalsLeftByPiece[pieceKey]
	if !isKnownPiece {
		refusalsLeft = p.refusalsPerPiece
	}

	if refusalsLeft == 0 {
		return false
	}

	p.refusalsLeftByPiece[pieceKey] = refusalsLeft - 1

	return true
}

// cancelOnWarningHandler cancels the upload as soon as it logs a refused request, which is the
// moment right before it waits to repeat it.
type cancelOnWarningHandler struct {
	cancel context.CancelFunc
}

func (h *cancelOnWarningHandler) Enabled(context.Context, slog.Level) bool { return true }

func (h *cancelOnWarningHandler) Handle(_ context.Context, record slog.Record) error {
	if record.Level == slog.LevelWarn {
		h.cancel()
	}

	return nil
}

func (h *cancelOnWarningHandler) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h *cancelOnWarningHandler) WithGroup(string) slog.Handler { return h }

func newStubBucket(t *testing.T, server *httptest.Server) *testBucket {
	t.Helper()

	return newTestBucket(t, Settings{Bucket: testBucketName, Region: containers.MinioRegion, Endpoint: server.URL})
}

// testBucket is a provider with the settings of one storage, holding encrypted keys as a repository
// returns them.
type testBucket struct {
	provider  *Provider
	settings  Settings
	storageID uuid.UUID
}

func newTestBucket(t *testing.T, settings Settings) *testBucket {
	t.Helper()

	fieldEncryptor := providertest.NewFieldEncryptor(t)
	settings.AccessKey = providertest.Encrypt(t, fieldEncryptor, containers.MinioRootUser)
	settings.SecretKey = providertest.Encrypt(t, fieldEncryptor, containers.MinioRootPassword)

	return &testBucket{
		provider: New(
			Deps{
				MaxPartsPerObject: 0,
				Clock:             clock.NewSystem(),
				Repositories:      Repositories{settings: nil},
				FieldEncryptor:    fieldEncryptor,
			},
		),
		settings:  settings,
		storageID: uuid.New(),
	}
}

func (b *testBucket) location() providers.Location {
	return providers.Location{StorageID: b.storageID, Settings: b.settings}
}

func (b *testBucket) access(fileName string) providers.FileAccess {
	return providers.FileAccess{Location: b.location(), FileName: fileName, Logger: providertest.NewDiscardLogger()}
}

func newRawClient(t *testing.T, address string) *minio.Client {
	t.Helper()

	rawClient, err := minio.New(address, &minio.Options{
		Creds:  credentials.NewStaticV4(containers.MinioRootUser, containers.MinioRootPassword, ""),
		Secure: false,
		Region: containers.MinioRegion,
	})
	require.NoError(t, err, "failed to create raw minio client")

	return rawClient
}

func createTestBucket(t *testing.T, rawClient *minio.Client) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	require.NoError(
		t,
		rawClient.MakeBucket(ctx, testBucketName, minio.MakeBucketOptions{Region: containers.MinioRegion}),
	)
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

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			if stub.putErrorCode != "" {
				writeS3ErrorResponse(w, stub.putErrorCode)
				return
			}

			w.Header().Set("ETag", `"probe"`)
		case http.MethodGet:
			if r.URL.Query().Has("versioning") {
				writeXMLResponse(w, 200, "<VersioningConfiguration/>")
				return
			}
			if stub.getErrorCode != "" {
				writeS3ErrorResponse(w, stub.getErrorCode)
				return
			}

			content := stub.servedContent
			if content == "" {
				content = connectionTestObjectContent
			}

			w.Header().Set("Content-Length", strconv.Itoa(len(content)))
			w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
			_, _ = w.Write([]byte(content))
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(server.Close)

	return server
}

func writeXMLResponse(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>` + body))
}

func writeS3ErrorResponse(w http.ResponseWriter, code string) {
	statusByCode := map[string]int{
		s3ErrCodeNoSuchBucket: http.StatusNotFound,
		s3ErrCodeAccessDenied: http.StatusForbidden,
	}

	status, isKnownCode := statusByCode[code]
	if !isKnownCode {
		status = http.StatusForbidden
	}

	writeXMLResponse(w, status, fmt.Sprintf("<Error><Code>%s</Code><Message>%s</Message></Error>", code, code))
}

func putRawObject(t *testing.T, client *minio.Client, bucketName, key string, data []byte) {
	t.Helper()

	_, err := client.PutObject(
		t.Context(),
		bucketName,
		key,
		bytes.NewReader(data),
		int64(len(data)),
		minio.PutObjectOptions{},
	)
	require.NoError(t, err, "failed to write raw object %s", key)
}

func readWholeFile(t *testing.T, testedBucket *testBucket, fileName string) []byte {
	t.Helper()

	reader, err := testedBucket.provider.OpenFile(t.Context(), testedBucket.access(fileName))
	require.NoError(t, err)
	defer func() { _ = reader.Close() }()

	content, err := io.ReadAll(reader)
	require.NoError(t, err)

	return content
}

func listObjectKeys(t *testing.T, client *minio.Client, bucketName, prefix string) []string {
	t.Helper()

	var keys []string
	for object := range client.ListObjects(t.Context(), bucketName, minio.ListObjectsOptions{Prefix: prefix, Recursive: true}) {
		require.NoError(t, object.Err)
		keys = append(keys, object.Key)
	}

	return keys
}

// generateBytes returns deterministic, position-dependent bytes so a round trip can be compared
// exactly without holding a second random source.
func generateBytes(size int) []byte {
	data := make([]byte, size)
	for i := range data {
		data[i] = byte(i*7 + 13)
	}

	return data
}

// cancelAfterReader serves data and cancels its context once cancelAt bytes have been read, to
// simulate a backup cancelled partway through a chunked upload.
type cancelAfterReader struct {
	data     []byte
	pos      int
	cancelAt int
	cancel   context.CancelFunc
}

func (r *cancelAfterReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}

	n := copy(p, r.data[r.pos:])
	r.pos += n

	if r.cancel != nil && r.pos >= r.cancelAt {
		r.cancel()
		r.cancel = nil
	}

	return n, nil
}

func TestTransport(t *testing.T) {
	t.Parallel()

	t.Run("takes the proxy from the environment", func(t *testing.T) {
		t.Parallel()

		transport := buildTestS3Transport(t, false)

		require.NotNil(t, transport.Proxy)
		assert.Equal(t,
			reflect.ValueOf(http.ProxyFromEnvironment).Pointer(),
			reflect.ValueOf(transport.Proxy).Pointer(),
		)
	})

	t.Run("follows the setting that skips the TLS check", func(t *testing.T) {
		t.Parallel()

		assert.False(t, buildTestS3Transport(t, false).TLSClientConfig.InsecureSkipVerify)
		assert.True(t, buildTestS3Transport(t, true).TLSClientConfig.InsecureSkipVerify)
	})

	t.Run("tunnels through the proxy and rejects an untrusted certificate when the check is on", func(t *testing.T) {
		t.Parallel()

		exchange := test_utils.SendThroughTunnelProxy(t, buildTestS3Transport(t, false), "AWS4-HMAC-SHA256 signature")

		test_utils.AssertProxyReceivedOnlyTunnelRequest(t, exchange)
		test_utils.AssertCertificateRejected(t, exchange)
	})

	t.Run("sends the credentials only to the endpoint when the check is skipped", func(t *testing.T) {
		t.Parallel()

		exchange := test_utils.SendThroughTunnelProxy(t, buildTestS3Transport(t, true), "AWS4-HMAC-SHA256 signature")

		require.NoError(t, exchange.Err)
		test_utils.AssertProxyReceivedOnlyTunnelRequest(t, exchange)
		require.Len(t, exchange.EndpointRequests, 1)
		assert.Equal(t, "AWS4-HMAC-SHA256 signature", exchange.EndpointRequests[0].Header.Get("Authorization"))
	})
}

func buildTestS3Transport(t *testing.T, isSkipTLSVerify bool) *http.Transport {
	t.Helper()

	testedBucket := newTestBucket(t, Settings{
		Bucket:          testBucketName,
		Region:          "us-east-1",
		Endpoint:        "https://s3.example.com",
		IsSkipTLSVerify: isSkipTLSVerify,
	})

	params, err := (&bucket{provider: testedBucket.provider, settings: testedBucket.settings}).getClientParams()
	require.NoError(t, err)

	return params.transport
}

func startS3CleanupTarget(t *testing.T) (*testBucket, *minio.Client, string) {
	t.Helper()

	address := providertest.GetAddress(containers.StartMinio(t))
	rawClient := newRawClient(t, address)
	createTestBucket(t, rawClient)

	testedBucket := newTestBucket(t, Settings{
		Bucket:   testBucketName,
		Region:   containers.MinioRegion,
		Endpoint: "http://" + address,
	})

	return testedBucket, rawClient, testBucketName
}

func objectExists(t *testing.T, client *minio.Client, bucketName, key string) bool {
	t.Helper()

	_, err := client.StatObject(t.Context(), bucketName, key, minio.StatObjectOptions{})

	return err == nil
}

func putObject(t *testing.T, client *minio.Client, bucketName, key, body string) {
	t.Helper()

	_, err := client.PutObject(
		t.Context(), bucketName, key, strings.NewReader(body), int64(len(body)), minio.PutObjectOptions{},
	)
	require.NoError(t, err)
}

func deleteThroughProvider(t *testing.T, testedBucket *testBucket, fileName string) error {
	t.Helper()

	return testedBucket.provider.DeleteFile(t.Context(), testedBucket.access(fileName))
}

func hasIncompleteUpload(t *testing.T, client *minio.Client, bucketName, key string) bool {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	for upload := range client.ListIncompleteUploads(ctx, bucketName, key, true) {
		require.NoError(t, upload.Err)

		if upload.Key == key {
			return true
		}
	}

	return false
}
