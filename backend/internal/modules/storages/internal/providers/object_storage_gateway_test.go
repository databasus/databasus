package providers_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/testreport"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

func startGateway(t *testing.T, service string, handler http.HandlerFunc) providertest.Cloud {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	cloud := providertest.Cloud{
		Service:   service,
		Endpoint:  server.URL,
		Region:    "us-east-1",
		Bucket:    "test-bucket",
		AccessKey: "access",
		SecretKey: "secret",
	}

	switch service {
	case "UPCLOUD":
		cloud.Region = ""
	case "SUPABASE":
		cloud.Endpoint += "/storage/v1/s3"
	}

	return cloud
}

func TestObjectStorageGateway(t *testing.T) {
	t.Parallel()

	t.Run("shares the UpCloud region after a lost response and an interrupted body", func(t *testing.T) {
		t.Parallel()

		var requests atomic.Int32
		cloud := startGateway(t, "UPCLOUD", func(w http.ResponseWriter, r *http.Request) {
			assert.True(t, r.URL.Query().Has("location"))

			switch requests.Add(1) {
			case 1:
				panic(http.ErrAbortHandler)
			case 2:
				w.Header().Set("Content-Length", "100")
				_, _ = io.WriteString(w, "<LocationConstraint>")
				return
			}

			_, _ = io.WriteString(w, "<LocationConstraint>fi-hel1</LocationConstraint>")
		})

		raw, cleanup := newCloudClients(t, cloud)

		for _, client := range []*minio.Client{raw, cleanup} {
			region, err := client.GetBucketLocation(t.Context(), cloud.Bucket)

			require.NoError(t, err)
			require.Equal(t, "fi-hel1", region)
		}

		require.EqualValues(t, 3, requests.Load())
	})

	t.Run("rejects a default region when UpCloud denies location access", func(t *testing.T) {
		t.Parallel()

		var requests atomic.Int32
		cloud := startGateway(t, "UPCLOUD", func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			assert.True(t, r.URL.Query().Has("location"))

			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, "<Error><Code>AccessDenied</Code></Error>")
		})

		lookup := regionLookup{host: strings.TrimPrefix(cloud.Endpoint, "http://"), bucket: cloud.Bucket}

		_, err := getCloudRegion(t.Context(), lookup)

		require.Error(t, err)
		require.EqualValues(t, 1, requests.Load())
	})

	t.Run("retries throttled R2 reads without replaying unsupported queries", func(t *testing.T) {
		t.Parallel()

		var requests atomic.Int32
		cloud := startGateway(t, "R2", func(w http.ResponseWriter, _ *http.Request) {
			if requests.Add(1) == 1 {
				w.WriteHeader(429)
				return
			}

			w.WriteHeader(501)
			_, _ = io.WriteString(w, "<Error><Code>NotImplemented</Code></Error>")
		})

		run := objectStorageRun{target: newManagedObjectStorageTarget(t, cloud)}

		require.True(t, run.hasUnsupportedQuery(t.Context(), url.Values{"versions": {""}}))
		require.EqualValues(t, 2, requests.Load())
	})

	t.Run("counts an upload when AWS repeats its markers on the final page", func(t *testing.T) {
		t.Parallel()

		cloud := startGateway(t, "AWS", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, `<ListMultipartUploadsResult><Prefix>run/</Prefix><IsTruncated>false</IsTruncated>
  <Upload><Key>run/file</Key><UploadId>id</UploadId></Upload>
  <NextKeyMarker>run/file</NextKeyMarker><NextUploadIdMarker>id</NextUploadIdMarker></ListMultipartUploadsResult>`)
		})

		target := newManagedObjectStorageTarget(t, cloud)

		uploads, err := listIncompleteUploadsUnder(t.Context(), target, "run/")

		require.NoError(t, err)
		require.Len(t, uploads, 1)
		require.Equal(t, "id", uploads[0].UploadID)
	})
}

func requireFailedCycle(t *testing.T, target objectStorageTarget) string {
	t.Helper()

	recorder := testreport.NewRecorder(t)

	recorder.RunWithCleanups(func(reporter testreport.Reporter) {
		runObjectStorageFileCycle(reporter, startObjectStorageRun(reporter, target))
	})

	failures := strings.Join(recorder.GetFailures(), " ")

	require.NotEmpty(t, failures)
	require.NotContains(t, failures, "secret")
	require.NotContains(t, failures, "private-response")

	return failures
}

func TestObjectStorageGatewayRefusals(t *testing.T) {
	t.Parallel()

	const denial = "<Error><Code>AccessDenied</Code></Error>"

	for _, refusal := range []struct {
		name, body, header string
		status             int
		isDenied           bool
	}{
		{"confirms denial when the response is consistent", denial, "AccessDenied", 403, true},
		{"rejects denial when the body is empty", "", "", 403, false},
		{"rejects denial when the body is truncated", "<Error>", "", 403, false},
		{"rejects denial with duplicate codes", "<Error><Code>AccessDenied</Code><Code>AccessDenied</Code></Error>", "", 403, false},
		{"rejects denial with conflicting headers", denial, "SlowDown", 403, false},
		{"rejects denial when the error code differs", "<Error><Code>InvalidAccessKeyId</Code></Error>", "", 403, false},
		{"rejects denial with an unexpected status", denial, "", 401, false},
	} {
		t.Run(refusal.name, func(t *testing.T) {
			t.Parallel()

			cloud := startGateway(t, "B2_RESTRICTED", func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/test-bucket/file", r.URL.Path)
				assert.True(t, r.URL.Query().Has("retention"))
				assert.Equal(t, "exact", r.URL.Query().Get("versionId"))

				if refusal.header != "" {
					w.Header().Set("X-Amz-Error-Code", refusal.header)
				}

				w.WriteHeader(refusal.status)
				_, _ = io.WriteString(w, refusal.body)
			})
			rawClient, _ := newCloudClients(t, cloud)
			target := objectStorageTarget{rawClient: rawClient}
			target.settings.Bucket = cloud.Bucket
			object := minio.ObjectInfo{Key: "file", VersionID: "exact"}

			assert.Equal(t, refusal.isDenied, target.isPolicyDenied(t.Context(), object, "retention"))
		})
	}

	t.Run("preserves the version after failed compliance inspection", func(t *testing.T) {
		t.Parallel()

		remote := &providertest.S3Bucket{
			Versioning:  "Enabled",
			Versions:    []providertest.S3Object{{Key: "run/file", ID: "exact"}},
			DeniedReads: []string{"object-lock", "retention", "legal-hold"},
			Before: func(r *http.Request) int {
				assert.Equal(t, http.MethodGet, r.Method)
				return 0
			},
		}
		cloud := providertest.Cloud{
			Service:   "B2",
			Endpoint:  remote.Start(t).URL,
			Bucket:    "backups",
			Region:    "us-east-1",
			AccessKey: "access",
			SecretKey: "secret",
		}
		target := newManagedObjectStorageTarget(t, cloud)
		target.settings.ObjectLockDays = new(1)
		recorder := testreport.NewRecorder(t)

		recorder.RunWithCleanups(func(reporter testreport.Reporter) {
			run := startObjectStorageRun(reporter, target)
			run.prefix = "run/"
		})

		remote.WaitForRequests()

		require.Contains(t, strings.Join(recorder.GetFailures(), " "), "cannot confirm eligibility")
		require.Positive(t, remote.Requests["legal-hold"]+remote.Requests["retention"])
		require.Empty(t, remote.Deleted)
	})

	const versioning = "<VersioningConfiguration><Status>%s</Status></VersioningConfiguration>"
	const listing = "<%s><Prefix>%s</Prefix><IsTruncated>false</IsTruncated></%s>"

	for _, scenario := range []struct{ name, service, reply string }{
		{"blocks writes and cleanup when plain AWS versioning is enabled", "AWS plain", "Enabled"},
		{"blocks writes and cleanup when plain AWS versioning is suspended", "AWS plain", "Suspended"},
		{"blocks writes and cleanup when AWS denies the versioning request", "AWS plain", "denied"},
		{"blocks writes and cleanup when GCS denies the versioning request", "GCS", "denied"},
		{"blocks writes and cleanup when Supabase returns an ordinary listing for versions", "SUPABASE", "Enabled"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			var versioningRequests atomic.Int32
			var hasCheckedHistory, hasListedAfterHistory atomic.Bool
			cloud := startGateway(t, scenario.service, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)

				query := r.URL.Query()

				if scenario.service == "SUPABASE" {
					assert.Equal(t, "/storage/v1/s3/test-bucket", strings.TrimSuffix(r.URL.Path, "/"))
				}

				if query.Has("versioning") {
					versioningRequests.Add(1)

					if scenario.reply == "denied" {
						w.WriteHeader(403)
						_, _ = io.WriteString(w, "<Error><Message>private-response secret</Message></Error>")
						return
					}

					_, _ = fmt.Fprintf(w, versioning, scenario.reply)
					return
				}

				if hasCheckedHistory.Load() && (query.Has("list-type") || query.Has("uploads")) {
					hasListedAfterHistory.Store(true)
				}

				root := "ListBucketResult"

				switch {
				case query.Has("versions"):
					hasCheckedHistory.Store(true)
				case query.Has("uploads"):
					root = "ListMultipartUploadsResult"
				}

				_, _ = fmt.Fprintf(w, listing, root, query.Get("prefix"), root)
			})

			target := newManagedObjectStorageTarget(t, cloud)

			failures := requireFailedCycle(t, target)

			require.Positive(t, versioningRequests.Load())

			if scenario.reply == "denied" {
				require.EqualValues(t, 1, versioningRequests.Load())
			}

			if scenario.service == "SUPABASE" {
				require.Contains(t, failures, "preflight")
				require.False(t, hasListedAfterHistory.Load(), "cleanup started after failed preflight")
				require.True(t, hasCheckedHistory.Swap(false))

				target.isVersioned = true
				run := objectStorageRun{target: target, prefix: "run/"}

				_, err := run.getInventory(t.Context())

				require.True(t, hasCheckedHistory.Load())
				require.Error(t, err)
			}
		})
	}
}

func TestObjectStorageGatewayInventory(t *testing.T) {
	t.Parallel()

	const listing = "<ListBucketResult>%s<Prefix>%s</Prefix><Contents><Key>%s</Key></Contents><IsTruncated>false</IsTruncated></ListBucketResult>"

	for _, scenario := range []struct {
		name, prefix, key string
		attempts          int32
		interruptions     []int
		canList           bool
	}{
		{"recovers after interrupted 429 and 503 responses", "run%2F", "run%2F%252F", 3, []int{429, 503}, true},
		{"recovers after throttling", "run%2F", "run%2F%252F", 2, nil, true},
		{"keeps escapes without encoding", "run/", "run/%2F", 1, nil, true},
		{"rejects a different prefix after decoding", "run%252F", "run%2F%252F", 1, nil, false},
		{"rejects a foreign key after decoding", "run%2F", "run%252Ffile", 1, nil, false},
		{"stops after three refusals", "", "", 3, nil, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			var requests atomic.Int32
			cloud := startGateway(t, "SUPABASE", func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/storage/v1/s3/test-bucket", strings.TrimSuffix(r.URL.Path, "/"))

				if r.URL.Query().Has("uploads") {
					_, _ = io.WriteString(
						w,
						"<ListMultipartUploadsResult><Prefix>run/</Prefix><IsTruncated>false</IsTruncated></ListMultipartUploadsResult>",
					)
					return
				}

				attempt := requests.Add(1)

				if int(attempt) <= len(scenario.interruptions) {
					w.Header().Set("Content-Length", "100")
					w.WriteHeader(scenario.interruptions[attempt-1])
					return
				}

				if attempt < scenario.attempts || scenario.prefix == "" {
					w.WriteHeader(503)
					return
				}

				encoding := "<EncodingType>url</EncodingType>"

				if scenario.prefix == "run/" {
					encoding = ""
				}

				_, _ = fmt.Fprintf(w, listing, encoding, scenario.prefix, scenario.key)
			})

			run := objectStorageRun{target: newManagedObjectStorageTarget(t, cloud), prefix: "run/"}

			inventory, err := run.getInventory(t.Context())

			require.Equal(t, scenario.canList, err == nil)
			require.Equal(t, scenario.attempts, requests.Load())

			if scenario.canList {
				require.Empty(t, inventory.requireSingleObject(t, "run/%2F"))
			}
		})
	}
}

func TestObjectStorageGatewayFailsWhenUnreachable(t *testing.T) {
	t.Parallel()

	cloud := startGateway(t, "AWS plain", func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) })
	target := newManagedObjectStorageTarget(t, cloud)

	failures := requireFailedCycle(t, target)

	require.Contains(t, failures, cloud.Service)
	require.Contains(t, failures, "versioning")
}

func TestObjectStorageGatewayRetryPolicy(t *testing.T) {
	t.Parallel()

	t.Run("stops versioning reads when the context is cancelled", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		var requests atomic.Int32
		cloud := startGateway(t, "AWS plain", func(w http.ResponseWriter, _ *http.Request) {
			requests.Add(1)
			cancel()
			w.WriteHeader(503)
		})

		client, _ := newCloudClients(t, cloud)

		_, err := client.GetBucketVersioning(ctx, cloud.Bucket)

		require.Error(t, err)
		require.EqualValues(t, 1, requests.Load())
	})

	t.Run("does not replay a delete when its result is uncertain", func(t *testing.T) {
		t.Parallel()

		var requests atomic.Int32
		cloud := startGateway(t, "AWS plain", func(w http.ResponseWriter, _ *http.Request) {
			requests.Add(1)
			w.WriteHeader(503)
		})

		_, cleanup := newCloudClients(t, cloud)

		err := cleanup.RemoveObject(t.Context(), cloud.Bucket, "run/file", minio.RemoveObjectOptions{})

		require.Error(t, err)
		require.EqualValues(t, 1, requests.Load())
	})
}
