package providers_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testreport"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

func TestCloudObjectStorage(t *testing.T) {
	t.Parallel()

	for _, service := range []string{"NEON", "R2", "SUPABASE", "B2", "B2_RESTRICTED", "UPCLOUD", "GCS", "AWS", "AWS plain"} {
		t.Run("leaves no backups or uploads after cancellation on "+service, func(t *testing.T) {
			t.Parallel()

			cloud := providertest.RequireCloud(t, strings.TrimSuffix(service, " plain"))
			if service == "AWS plain" {
				cloud.Bucket = cloud.PlainBucket
				cloud.Service = service
			}

			target := newManagedObjectStorageTarget(t, cloud)

			runObjectStorageFileCycle(t, startObjectStorageRun(t, target))
		})
	}
}

func TestNeonObjectStorageCycleOnContainer(t *testing.T) {
	t.Parallel()

	const refusedSecretKey = "refused-secret-key"
	refused := startMinioObjectStorageTarget(t, refusedSecretKey)

	newTarget := func(t *testing.T, bucket string) objectStorageTarget {
		t.Helper()

		options := minio.MakeBucketOptions{Region: containers.MinioRegion}
		require.NoError(t, refused.rawClient.MakeBucket(t.Context(), bucket, options))

		return newObjectStorageTarget(t, providertest.Cloud{
			Endpoint: refused.settings.Endpoint, Region: containers.MinioRegion, Bucket: bucket,
			AccessKey: containers.MinioRootUser, SecretKey: containers.MinioRootPassword,
		}, refused.rawClient)
	}

	t.Run("passes both runs and leaves nothing when two runs share a bucket", func(t *testing.T) {
		t.Parallel()

		target := newTarget(t, "overlap")
		abandonedPrefix := fmt.Sprintf("databasus_e2e_%d_aa11/", time.Now().Add(-2*time.Hour).Unix())
		putRawObject(t, target, abandonedPrefix+"file", []byte("abandoned"))
		uploadID := startRawMultipartUpload(t, target, abandonedPrefix+"upload")

		recorders := []*testreport.Recorder{testreport.NewRecorder(t), testreport.NewRecorder(t)}
		runs := make([]*objectStorageRun, len(recorders))

		var waitGroup sync.WaitGroup

		for runIndex, recorder := range recorders {
			waitGroup.Go(func() {
				recorder.RunWithCleanups(func(reporter testreport.Reporter) {
					shared := target
					if runIndex == 1 {
						shared.settings.Region = ""
					}

					runs[runIndex] = startObjectStorageRun(reporter, shared)
					runObjectStorageFileCycle(reporter, runs[runIndex])
				})
			})
		}

		waitGroup.Wait()

		require.NotEqual(t, runs[0].prefix, runs[1].prefix)

		for _, recorder := range recorders {
			assert.Empty(t, recorder.GetFailures())
		}

		abandoned := &objectStorageRun{target: target, prefix: abandonedPrefix}

		verifyReadBack(t, abandoned, "file", []byte("abandoned"))

		inventory := abandoned.inspect(t.Context(), t)

		require.Len(t, inventory.uploads, 1)
		require.Equal(t, uploadID, inventory.uploads[0].UploadID)
		require.Equal(t, abandonedPrefix+"upload", inventory.uploads[0].Key)
	})

	t.Run("fails naming each object and upload left under the prefix", func(t *testing.T) {
		t.Parallel()

		target := newTarget(t, "leftovers")

		var hasDeniedHistory atomic.Bool
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodGet, r.Method)
			assert.True(t, r.URL.Query().Has("versioning"))
			assert.False(t, hasDeniedHistory.Swap(true), "unexpected request after history denial")

			w.WriteHeader(http.StatusForbidden)
		}))
		t.Cleanup(proxy.Close)

		inspector := target.withRawClientThrough(t, strings.TrimPrefix(proxy.URL, "http://"))
		inspector.isR2 = true
		inspector.cleanupClient = target.cleanupClient
		recorder := testreport.NewRecorder(t)
		var run *objectStorageRun
		var strayUploadID string

		recorder.RunWithCleanups(func(reporter testreport.Reporter) {
			run = startObjectStorageRun(reporter, target)
			putRawObject(reporter, target, run.prefix+"stray-object", []byte("stray"))
			strayUploadID = startRawMultipartUpload(t, target, run.prefix+"stray-upload")

			reporter.Cleanup(func() {
				run.target = inspector
				run.checkHistory(t.Context(), reporter)
			})

			run.checkCancellation(t.Context(), reporter)
		})

		failures := strings.Join(recorder.GetFailures(), "\n")
		assert.Contains(t, failures, run.prefix+"stray-object")
		assert.Contains(t, failures, strayUploadID)
		assert.Contains(t, failures, run.prefix+"stray-upload")
		assert.Contains(t, failures, "stopping cleanup")
		assert.True(t, hasDeniedHistory.Load())

		run.target = target
		leftovers, err := run.getInventory(t.Context())
		require.NoError(t, err)

		require.Len(t, leftovers.objects, 1)
		require.Equal(t, run.prefix+"stray-object", leftovers.objects[0].Key)
		require.Len(t, leftovers.uploads, 1)
		require.Equal(t, strayUploadID, leftovers.uploads[0].UploadID)
		require.Equal(t, run.prefix+"stray-upload", leftovers.uploads[0].Key)
	})

	t.Run("fails naming the endpoint and bucket without either key when the secret key is refused", func(t *testing.T) {
		t.Parallel()

		target := refused
		target.service = "NEON"
		recorder := testreport.NewRecorder(t)

		recorder.RunWithCleanups(func(reporter testreport.Reporter) {
			run := startObjectStorageRun(reporter, target)
			runObjectStorageFileCycle(reporter, run)
		})

		failures := strings.Join(recorder.GetFailures(), "\n")
		require.NotEmpty(t, failures)
		assert.Contains(t, failures, target.settings.Endpoint)
		assert.Contains(t, failures, target.settings.Bucket)
		assert.NotContains(t, failures, refusedSecretKey)
		assert.NotContains(t, failures, containers.MinioRootUser)

		logLines := strings.Join(recorder.GetLogLines(), "\n")
		assert.NotContains(t, logLines, refusedSecretKey)
		assert.NotContains(t, logLines, containers.MinioRootUser)
	})

	t.Run("fails naming the key when cleanup cannot remove it", func(t *testing.T) {
		t.Parallel()

		target := newTarget(t, "refused-delete")
		refusingTarget := target.withRawClientThrough(t, startRemovalRefusingProxy(t, target))
		recorder := testreport.NewRecorder(t)

		var run *objectStorageRun

		recorder.RunWithCleanups(func(reporter testreport.Reporter) {
			run = startObjectStorageRun(reporter, refusingTarget)
			putRawObject(reporter, target, run.prefix+"kept-object", []byte("kept"))
			startRawMultipartUpload(t, target, run.prefix+"upload")
			reporter.Fatalf("interrupted")
		})

		inventory := run.inspect(t.Context(), t)

		inventory.requireSingleObject(t, run.prefix+"kept-object")

		failures := strings.Join(recorder.GetFailures(), "\n")
		assert.Contains(t, failures, "interrupted")
		assert.Contains(t, failures, run.prefix+"kept-object")
	})
}

// putRawObject takes a reporter, so a body that a recorder runs on a goroutine of its own reports a
// failed write through the recorder instead of failing the test off its goroutine.
func putRawObject(reporter testreport.Reporter, target objectStorageTarget, key string, content []byte) string {
	reporter.Helper()

	stored, err := target.rawClient.PutObject(reporter.Context(), target.settings.Bucket, key,
		bytes.NewReader(content), int64(len(content)), minio.PutObjectOptions{})
	if err != nil {
		reporter.Fatalf("could not put %s into %s", key, target.describe())
	}

	return stored.VersionID
}

func startRawMultipartUpload(t *testing.T, target objectStorageTarget, key string) string {
	t.Helper()

	coreClient := &minio.Core{Client: target.rawClient}

	uploadID, err := coreClient.NewMultipartUpload(t.Context(), target.settings.Bucket, key, minio.PutObjectOptions{})
	require.NoError(t, err)

	return uploadID
}

func startRemovalRefusingProxy(t *testing.T, target objectStorageTarget) string {
	t.Helper()

	return startAccessDeniedProxy(t, target, func(r *http.Request) bool {
		assert.False(t, r.Method == http.MethodPost && r.URL.Query().Has("delete"))

		return r.Method == http.MethodDelete && !r.URL.Query().Has("uploadId")
	})
}

func startAccessDeniedProxy(t *testing.T, target objectStorageTarget, isRefusable func(r *http.Request) bool) string {
	t.Helper()

	proxy := providertest.StartRefusingProxy(t, providertest.RefusingProxySpec{
		TargetURL:    target.settings.Endpoint,
		IsRefusable:  isRefusable,
		RefusalCount: 1_000_000,
		Status:       http.StatusForbidden,
		ContentType:  "application/xml",
		Body: `<?xml version="1.0" encoding="UTF-8"?>` +
			`<Error><Code>AccessDenied</Code><Message>Access Denied.</Message></Error>`,
	})

	return strings.TrimPrefix(proxy.URL, "http://")
}

func TestNeonObjectStorageCycleOnContainerHistory(t *testing.T) {
	t.Parallel()

	shared := startMinioObjectStorageTarget(t, containers.MinioRootPassword)
	shared.isVersioned = true

	for scenario, count := range map[string]int{
		"lone marker": 1, "hidden version": 2, "leftover probe": 1, "duplicate content": 4,
	} {
		t.Run("stops before deletion with "+scenario, func(t *testing.T) {
			t.Parallel()

			target := shared
			bucket := strings.ReplaceAll(scenario, " ", "-")
			target.settings.Bucket = bucket
			client := target.rawClient
			ctx := t.Context()

			require.NoError(t, client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{Region: containers.MinioRegion}))
			require.NoError(t, client.EnableVersioning(ctx, bucket))

			run := &objectStorageRun{target: target, prefix: "run/"}
			key := run.prefix + smallFileName
			switch scenario {
			case "duplicate content":
				var hasCopied atomic.Bool
				copyOnRead := func(r *http.Request) bool {
					if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/"+key) && !hasCopied.Swap(true) {
						dst := minio.CopyDestOptions{Bucket: bucket, Object: key, ReplaceMetadata: true}
						src := minio.CopySrcOptions{Bucket: bucket, Object: key}

						_, err := client.CopyObject(ctx, dst, src)

						assert.NoError(t, err)
					}

					return false
				}

				run.target.settings.Endpoint = "http://" + startAccessDeniedProxy(t, target, copyOnRead)
			case "leftover probe":
				key = run.prefix + "probe/connection-test-leftover/single"
				putRawObject(t, target, key, []byte("probe"))
			default:
				version := putRawObject(t, target, key, []byte("original"))
				require.NoError(t, client.RemoveObject(ctx, bucket, key, minio.RemoveObjectOptions{}))

				if scenario == "lone marker" {
					options := minio.RemoveObjectOptions{VersionID: version}
					require.NoError(t, client.RemoveObject(ctx, bucket, key, options))
				}
			}

			recorder := testreport.NewRecorder(t)

			recorder.RunWithCleanups(func(reporter testreport.Reporter) {
				runObjectStorageFileCycle(reporter, run)
			})

			failures := strings.Join(recorder.GetFailures(), "\n")

			require.Contains(t, failures, key)

			inventory := run.inspect(ctx, t)

			require.Len(t, inventory.objects, count)

			if scenario == "duplicate content" {
				require.Contains(t, failures, "older version")
			}
		})
	}
}
