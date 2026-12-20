package storages_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/modules/storages"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
	"databasus-backend/migrations"
)

func TestS3Compliance(t *testing.T) {
	t.Parallel()
	t.Run("retains the deadline after replacement and restart", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		bucket := startMinioBucket(t)
		ctx := t.Context()
		name := bucket.name + "-protected"
		require.NoError(
			t,
			bucket.client.MakeBucket(
				ctx,
				name,
				minio.MakeBucketOptions{Region: containers.MinioRegion, ObjectLocking: true},
			),
		)
		settings := apiclient.S3StorageSettings{
			S3Bucket:       name,
			S3Endpoint:     &bucket.endpointURL,
			S3Region:       new(containers.MinioRegion),
			S3AccessKey:    new(containers.MinioRootUser),
			S3SecretKey:    new(containers.MinioRootPassword),
			ObjectLockDays: new(30),
		}
		storage := createStorage(
			t,
			tm.owner,
			apiclient.StorageCreate{
				WorkspaceId: tm.workspace.Id,
				Name:        "Protected",
				Settings:    newS3Settings(t, settings),
			},
		)
		require.NotNil(t, storage.ProbeRevision)
		saved, err := storage.Settings.AsS3StorageSettings()
		require.NoError(t, err)
		require.Equal(t, new(30), saved.ObjectLockDays)
		require.Nil(t, saved.S3SecretKey)
		missing, err := tm.owner.Client.TestStorageWithResponse(ctx, storage.Id, nil)
		require.NoError(t, err)
		require.Equal(t, http.StatusBadRequest, missing.StatusCode(), string(missing.Body))
		probe := testSavedStorage(t, tm.owner, storage.Id)
		require.True(t, probe.IsConnected, probe.Error)

		file := storages.StoredFileReference{StorageID: storage.Id, FileName: "archive"}
		tm.app.PublishStorageFile(t, file, strings.NewReader(strings.Repeat("x", 17*1024*1024)))
		var deadline time.Time
		tm.app.QuerySQL(
			t,
			&deadline,
			"SELECT protected_until FROM storages_file_destinations WHERE storage_id=?",
			storage.Id,
		)
		require.False(t, deadline.IsZero())

		require.NoError(
			t,
			bucket.client.SetObjectLockConfig(ctx, name, new(minio.Compliance), new(uint(90)), new(minio.Days)),
		)
		blocked := testSavedStorage(t, tm.owner, storage.Id)
		require.False(t, blocked.IsConnected)
		require.NotNil(t, blocked.FailureCode)

		saved.ObjectLockDays = nil
		updated := updateStorage(
			t,
			tm.owner,
			storage.Id,
			apiclient.StorageUpdate{Name: storage.Name, Settings: newS3Settings(t, saved)},
		)
		require.Equal(t, http.StatusOK, updated.StatusCode(), string(updated.Body))
		stale, err := tm.owner.Client.TestStorageWithResponse(
			ctx,
			storage.Id,
			&apiclient.TestStorageParams{ProbeRevision: storage.ProbeRevision},
		)
		require.NoError(t, err)
		require.Equal(t, http.StatusConflict, stale.StatusCode())
		require.Contains(t, string(stale.Body), "storage_test_changed")
		tm.app.RestartModules(t)
		var retained time.Time
		tm.app.QuerySQL(
			t,
			&retained,
			"SELECT protected_until FROM storages_file_destinations WHERE storage_id=?",
			storage.Id,
		)
		require.Equal(t, deadline, retained)
		require.True(t, testSavedStorage(t, tm.owner, storage.Id).IsConnected)

		versions := 0
		for object := range bucket.client.ListObjects(ctx, name, minio.ListObjectsOptions{Prefix: "connection-test-", Recursive: true, WithVersions: true}) {
			require.NoError(t, object.Err)
			require.False(t, object.IsDeleteMarker)
			require.NotEmpty(t, object.VersionID)
			versions++
		}

		require.Equal(t, 4, versions)

		file.FileName = "ordinary"
		tm.app.PublishStorageFile(t, file, strings.NewReader("ordinary"))
		var hasDeadline bool
		tm.app.QuerySQL(
			t,
			&hasDeadline,
			"SELECT protected_until IS NOT NULL FROM storages_file_destinations WHERE storage_id=? AND file_name=?",
			storage.Id,
			file.FileName,
		)
		require.False(t, hasDeadline)
	})
	t.Run("refuses both probes when the bucket lacks object lock", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		bucket := startMinioBucket(t)
		settings := newS3Settings(
			t,
			apiclient.S3StorageSettings{
				S3Bucket:       bucket.name,
				S3Endpoint:     &bucket.endpointURL,
				S3Region:       new(containers.MinioRegion),
				S3AccessKey:    new(containers.MinioRootUser),
				S3SecretKey:    new(containers.MinioRootPassword),
				ObjectLockDays: new(30),
			},
		)
		storage := createStorage(
			t,
			tm.owner,
			apiclient.StorageCreate{WorkspaceId: tm.workspace.Id, Name: "Unavailable", Settings: settings},
		)
		for _, probe := range []apiclient.StorageTestResult{testSavedStorage(t, tm.owner, storage.Id), testUnsavedSettings(t, tm.owner, apiclient.StorageSettingsTest{WorkspaceId: tm.workspace.Id, Settings: settings})} {
			require.False(t, probe.IsConnected)
			require.NotNil(t, probe.FailureCode)
			require.Equal(t, "OBJECT_LOCK_VERIFICATION_FAILED", string(*probe.FailureCode))
		}
	})
}

func TestStorageFileCleanupDestination(t *testing.T) {
	t.Parallel()

	t.Run("retains the original binding when the address changes during deletion", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		original := &providertest.S3Bucket{Versioning: "Enabled"}
		replacement := &providertest.S3Bucket{Versioning: "Enabled", Versions: []s3Object{{Key: "backup", ID: "other"}}}
		endpoint := original.Start(t).URL
		other := replacement.Start(t).URL
		file := storages.StoredFileReference{StorageID: createCleanupStorage(t, tm, endpoint), FileName: "backup"}
		tm.app.PublishStorageFile(t, file, strings.NewReader("payload"))
		original.Versions = []s3Object{{Key: "backup", ID: "written"}}
		tm.app.RequestStorageFileDeletions(
			t,
			storages.FileDeletionRequest{References: []storages.StoredFileReference{file}},
		)
		saved := getStorage(t, tm.owner, file.StorageID)
		settings, err := saved.Settings.AsS3StorageSettings()
		require.NoError(t, err)
		settings.S3AccessKey = new("access")
		settings.S3SecretKey = new("secret")
		settings.S3Endpoint = &other
		change := apiclient.StorageUpdate{Name: saved.Name, Settings: newS3Settings(t, settings)}
		original.AfterDelete = func() {
			response, updateErr := tm.owner.Client.UpdateStorageWithResponse(t.Context(), file.StorageID, change)
			if assert.NoError(t, updateErr) {
				assert.Equal(t, 200, response.StatusCode())
			}
		}
		worker := cleanupWorker{S3Bucket: original, app: tm.app, file: file}
		worker.run(t)
		require.Empty(t, original.Versions)
		require.Len(t, original.Deleted, 1)
		require.True(t, worker.pending(t))
		var recorded string
		tm.app.QuerySQL(
			t,
			&recorded,
			"SELECT endpoint FROM storages_file_destinations WHERE storage_id=? AND file_name=?",
			file.StorageID,
			file.FileName,
		)
		require.Equal(t, endpoint, recorded)
		worker.restart(t)
		require.True(t, worker.pending(t))
		require.Zero(t, replacement.RequestCount.Load())
		require.Len(t, replacement.Versions, 1)
		settings.S3Endpoint = &endpoint
		restored := updateStorage(
			t,
			tm.owner,
			file.StorageID,
			apiclient.StorageUpdate{Name: saved.Name, Settings: newS3Settings(t, settings)},
		)
		require.Equal(t, 200, restored.StatusCode())
		worker.finish(t)
		worker.requireRemoved(t)
		require.Zero(t, replacement.RequestCount.Load())
	})

	for _, change := range []string{"bucket", "scheme", "region", "port", "matching keys"} {
		t.Run("keeps the original destination after changing the "+change, func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			original := &providertest.S3Bucket{Versioning: "Enabled"}
			replacement := &providertest.S3Bucket{Versioning: "Enabled"}
			endpoint := original.Start(t).URL
			other := replacement.Start(t).URL
			file := storages.StoredFileReference{StorageID: createCleanupStorage(t, tm, endpoint), FileName: "backup"}
			tm.app.PublishStorageFile(t, file, strings.NewReader("payload"))
			connections := original.Connections.Load()
			requests := original.RequestCount.Load()
			original.Versions = []s3Object{{Key: "backup", ID: "written"}}
			tm.app.RequestStorageFileDeletions(
				t,
				storages.FileDeletionRequest{References: []storages.StoredFileReference{file}},
			)
			saved := getStorage(t, tm.owner, file.StorageID)
			settings, err := saved.Settings.AsS3StorageSettings()
			require.NoError(t, err)
			settings.S3AccessKey = new("rotated")
			settings.S3SecretKey = new("rotated-secret")
			switch change {
			case "bucket":
				settings.S3Bucket = "other"
			case "region":
				settings.S3Region = new("eu-west-1")
			case "scheme":
				settings.S3Endpoint = new(strings.Replace(endpoint, "http:", "https:", 1))
			case "matching keys":
				replacement.Versions = []s3Object{{Key: "backup", ID: "other"}}
				settings.S3Endpoint = &other
			default:
				settings.S3Endpoint = &other
			}
			replace := func() {
				response := updateStorage(
					t,
					tm.owner,
					file.StorageID,
					apiclient.StorageUpdate{Name: saved.Name, Settings: newS3Settings(t, settings)},
				)
				require.Equal(t, 200, response.StatusCode(), string(response.Body))
			}
			replace()
			worker := cleanupWorker{S3Bucket: original, app: tm.app, file: file}
			worker.restart(t)
			worker.requireProtected(t)
			require.Zero(t, replacement.Connections.Load())
			require.Equal(t, connections, original.Connections.Load())
			require.Equal(t, requests, original.RequestCount.Load())
			require.Empty(t, replacement.Requests)
			require.Empty(t, original.Requests)
			require.Empty(t, replacement.Deleted)
			settings.S3Region = new("us-east-1")
			settings.S3Endpoint = &endpoint
			settings.S3Bucket = "backups"
			original.Before = func(r *http.Request) int {
				if !strings.Contains(r.Header.Get("Authorization"), "Credential=rotated/") &&
					!strings.HasPrefix(r.URL.Query().Get("X-Amz-Credential"), "rotated/") {
					t.Error("expected rotated credentials")
					return 403
				}
				return 0
			}
			replace()
			worker.finish(t)
			worker.requireRemoved(t)
		})
	}
}

func TestS3SettingsRevisions(t *testing.T) {
	t.Parallel()
	t.Run("requires fresh settings after every protection change", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		bucket := &providertest.S3Bucket{HasObjectLock: true}
		storageID := createCleanupStorage(t, tm, bucket.Start(t).URL)
		saved := getStorage(t, tm.owner, storageID)
		settings, err := saved.Settings.AsS3StorageSettings()
		require.NoError(t, err)
		checkMissing := func() {
			missing, requestErr := tm.owner.Client.TestStorageWithResponse(t.Context(), storageID, nil)
			require.NoError(t, requestErr)
			require.Equal(t, 400, missing.StatusCode())
			problem := missing.ApplicationproblemJSON400
			require.NotNil(t, problem)
			require.Equal(t, "invalid_request", string(problem.Code))
			require.NotNil(t, problem.Errors)
			require.Len(t, *problem.Errors, 1)
			require.Equal(t, "probeRevision", (*problem.Errors)[0].Field)
			require.Zero(t, bucket.RequestCount.Load())
		}
		checkMissing()
		for _, invalid := range []string{`"objectLockDays":null`, `"objectLockDays":1.5`, `"objectLockMode":"GOVERNANCE"`, `"objectLockDays":0`, `"objectLockDays":-1`, `"objectLockDays":5000000`} {
			raw := fmt.Sprintf(
				`{"type":"S3","s3Bucket":"backups","s3Endpoint":%q,"s3Region":"us-east-1","s3AccessKey":"access","s3SecretKey":"secret","isVirtualHostedStyle":false,"isSkipTlsVerify":false,%s}`,
				*settings.S3Endpoint,
				invalid,
			)
			update, requestErr := tm.owner.Client.UpdateStorageWithBodyWithResponse(
				t.Context(),
				storageID,
				"application/json",
				strings.NewReader(`{"name":"Backups","settings":`+raw+`}`),
			)
			require.NoError(t, requestErr)
			create, requestErr := tm.owner.Client.CreateStorageWithBodyWithResponse(
				t.Context(),
				"application/json",
				strings.NewReader(
					fmt.Sprintf(`{"workspaceId":"%s","name":"Backups","settings":%s}`, tm.workspace.Id, raw),
				),
			)
			require.NoError(t, requestErr)
			probe, requestErr := tm.owner.Client.TestStorageSettingsWithBodyWithResponse(
				t.Context(),
				"application/json",
				strings.NewReader(fmt.Sprintf(`{"workspaceId":"%s","settings":%s}`, tm.workspace.Id, raw)),
			)
			require.NoError(t, requestErr)
			for _, response := range []interface{ StatusCode() int }{update, create, probe} {
				require.Equal(t, 400, response.StatusCode(), invalid)
			}
			for _, body := range [][]byte{update.Body, create.Body, probe.Body} {
				require.Contains(t, string(body), "invalid_request")
			}
			require.Zero(t, bucket.RequestCount.Load())
		}
		settings.ObjectLockDays = nil
		for _, days := range []int{0, 7, 30} {
			if days == 0 {
				settings.S3Bucket = "different"
			} else {
				settings.ObjectLockDays = &days
			}
			updated := updateStorage(
				t,
				tm.owner,
				storageID,
				apiclient.StorageUpdate{Name: saved.Name, Settings: newS3Settings(t, settings)},
			)
			require.NotNil(t, updated.JSON200)
			response, err := tm.owner.Client.TestStorageWithResponse(
				t.Context(),
				storageID,
				&apiclient.TestStorageParams{ProbeRevision: saved.ProbeRevision},
			)
			require.NoError(t, err)
			require.Equal(t, 409, response.StatusCode())
			checkMissing()
			saved = *updated.JSON200
			bucket.ReadContent = "databasus connection test"
			var writes atomic.Int32
			bucket.Before = func(r *http.Request) int {
				if r.Method == http.MethodDelete {
					return 403
				}

				if (r.Method == http.MethodPut && !r.URL.Query().Has("partNumber")) || r.URL.Query().Has("uploads") {
					writes.Add(1)
					assert.True(t, strings.HasPrefix(r.URL.Path, "/different/"))
					mode := r.Header.Get("X-Amz-Object-Lock-Mode")
					date := r.Header.Get("X-Amz-Object-Lock-Retain-Until-Date")
					if days == 0 {
						assert.Empty(t, mode)
						assert.Empty(t, date)
					} else {
						assert.Equal(t, "COMPLIANCE", mode)
						deadline, parseErr := time.Parse(time.RFC3339, date)
						if parseErr != nil {
							t.Errorf("parse retention deadline: %v", parseErr)
							return http.StatusBadRequest
						}
						assert.WithinDuration(t, tm.app.Clock.Now().UTC().AddDate(0, 0, days), deadline, time.Second)
					}
				}
				return 0
			}
			bucket.Commit = func(w http.ResponseWriter, key string) {
				bucket.Versions = append(bucket.Versions, s3Object{Key: key, ID: key})
				bucket.Retention[key] = tm.app.Clock.Now().Add(90 * 24 * time.Hour)
				w.Header().Set("X-Amz-Version-Id", key)
			}
			fresh, probeErr := tm.owner.Client.TestStorageWithResponse(
				t.Context(),
				storageID,
				&apiclient.TestStorageParams{ProbeRevision: saved.ProbeRevision},
			)
			require.NoError(t, probeErr)
			require.NotNil(t, fresh.JSON200)
			require.True(t, fresh.JSON200.IsConnected, string(fresh.Body))
			require.EqualValues(t, 2, writes.Load())
			bucket.RequestCount.Store(0)
		}
	})
}

func TestTestStorageProtection(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"governance", "throttled", "slow down", "invalid class", "lost response", "missing ID", "null ID", "denied lookup", "ignored lock", "short retention", "newer version", "unreadable configuration", "short default", "equal default", "long default", "year default", "disabled lock", "governance default", "ordinary", "protected"} {
		t.Run("checks saved and draft probes with "+scenario, func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			var writes, reads, deletes atomic.Int32
			bucket := &providertest.S3Bucket{
				HasObjectLock: scenario != "disabled lock",
				ReadContent:   "databasus connection test",
			}
			server := bucket.Start(t)
			if strings.HasSuffix(scenario, "default") {
				period := map[string]string{
					"short default": "<Days>7</Days>", "equal default": "<Days>30</Days>",
					"long default": "<Days>90</Days>", "governance default": "<Days>90</Days>",
					"year default": "<Years>1</Years>",
				}[scenario]
				mode := "COMPLIANCE"
				if scenario == "governance default" {
					mode = "GOVERNANCE"
				}
				bucket.DefaultRule = "<Rule><DefaultRetention><Mode>" + mode + "</Mode>" + period + "</DefaultRetention></Rule>"
			}
			if scenario == "governance" {
				bucket.PolicyOverride = map[string]string{
					"retention": "<Mode>GOVERNANCE</Mode><RetainUntilDate>2099-01-01T00:00:00Z</RetainUntilDate>",
				}
			}
			versionsByPath := make(map[string]string)
			checkVersion := func(r *http.Request) {
				version := versionsByPath[r.URL.Path]
				assert.NotEmpty(t, version)
				assert.Equal(t, version, r.URL.Query().Get("versionId"))
			}
			bucket.Before = func(r *http.Request) int {
				query := r.URL.Query()
				switch {
				case query.Has("object-lock"):
					if scenario == "unreadable configuration" {
						return 403
					}
				case (r.Method == "PUT" && !query.Has("partNumber")) || query.Has("uploads"):
					writes.Add(1)
					if scenario == "ordinary" {
						assert.Empty(t, r.Header.Get("X-Amz-Object-Lock-Mode"))
					} else {
						assert.Equal(t, "COMPLIANCE", r.Header.Get("X-Amz-Object-Lock-Mode"))
					}
				case query.Has("retention"):
					checkVersion(r)
					if scenario == "denied lookup" {
						return 403
					}
				case r.Method == "GET" && !query.Has("prefix"):
					reads.Add(1)
					checkVersion(r)
				case r.Method == "DELETE":
					deletes.Add(1)
					checkVersion(r)
					delete(versionsByPath, r.URL.Path)
				}
				return 0
			}
			bucket.Commit = func(w http.ResponseWriter, key string) {
				switch scenario {
				case "throttled", "slow down":
					code, status := "Throttling", 429
					if scenario == "slow down" {
						code, status = "SlowDown", 503
					}
					w.WriteHeader(status)
					_, _ = io.WriteString(w, "<Error><Code>"+code+"</Code><Message>Too many writes</Message></Error>")
					return
				case "invalid class":
					w.WriteHeader(400)
					_, _ = io.WriteString(
						w,
						"<Error><Code>InvalidStorageClass</Code><Message>Unsupported storage class</Message></Error>",
					)
					return
				}
				committed := s3Object{Key: key, ID: "original"}
				if scenario == "ordinary" || scenario == "protected" {
					committed.ID = fmt.Sprintf("version-%d", len(bucket.Versions)+1)
				}
				assert.NotContains(t, versionsByPath, "/backups/"+key)
				versionsByPath["/backups/"+key] = committed.ID
				bucket.Versions = append(bucket.Versions, committed)
				deadline := tm.app.Clock.Now().AddDate(1, 0, 0)
				switch scenario {
				case "lost response":
					panic(http.ErrAbortHandler)
				case "missing ID":
					return
				case "null ID":
					w.Header().Set("X-Amz-Version-Id", "null")
					return
				case "newer version":
					bucket.Versions = append(bucket.Versions, s3Object{Key: key, ID: "newer"})
					bucket.Retention["newer"] = deadline
				case "short retention":
					bucket.Retention[committed.ID] = tm.app.Clock.Now().Add(time.Hour)
				case "ignored lock", "ordinary":
				default:
					bucket.Retention[committed.ID] = deadline
				}
				w.Header().Set("X-Amz-Version-Id", committed.ID)
			}
			settings := apiclient.S3StorageSettings{
				S3Bucket:       "backups",
				S3Endpoint:     &server.URL,
				S3Region:       new("us-east-1"),
				S3AccessKey:    new("access"),
				S3SecretKey:    new("secret"),
				ObjectLockDays: new(30),
			}
			if scenario == "ordinary" {
				settings.ObjectLockDays = nil
			}
			request := newS3Settings(t, settings)
			storage := createStorage(
				t,
				tm.owner,
				apiclient.StorageCreate{WorkspaceId: tm.workspace.Id, Name: "test", Settings: request},
			)
			for _, probe := range []apiclient.StorageTestResult{testSavedStorage(t, tm.owner, storage.Id), testUnsavedSettings(t, tm.owner, apiclient.StorageSettingsTest{WorkspaceId: tm.workspace.Id, Settings: request})} {
				if scenario == "throttled" || scenario == "slow down" {
					require.False(t, probe.IsConnected)
					require.Nil(t, probe.FailureCode)
					require.Contains(t, *probe.Error, "Too many writes")
					continue
				}
				if scenario == "invalid class" {
					require.False(t, probe.IsConnected)
					require.Nil(t, probe.FailureCode)
					require.Contains(t, *probe.Error, "Unsupported storage class")
					continue
				}
				if scenario == "ordinary" || scenario == "protected" {
					require.True(t, probe.IsConnected)
					require.Nil(t, probe.FailureCode)
				} else {
					require.False(t, probe.IsConnected)
					require.NotNil(t, probe.FailureCode)
					require.Equal(t, "OBJECT_LOCK_VERIFICATION_FAILED", string(*probe.FailureCode))
				}
			}
			bucket.WaitForRequests()
			if scenario == "newer version" {
				require.Len(t, bucket.Versions, 4)
				for _, index := range []int{0, 2} {
					require.Equal(t, "original", bucket.Versions[index].ID)
					require.Equal(t, s3Object{Key: bucket.Versions[index].Key, ID: "newer"}, bucket.Versions[index+1])
				}
				require.Zero(t, bucket.Retention["original"])
				require.NotZero(t, bucket.Retention["newer"])
				require.Equal(t, 2, bucket.Requests["retention"])
			}
			require.Equal(t, storage, getStorage(t, tm.owner, storage.Id))
			if scenario == "ordinary" {
				require.Empty(t, bucket.Requests["object-lock"])
				require.Empty(t, bucket.Versions)
				require.EqualValues(t, 4, deletes.Load())
			}
			switch {
			case strings.HasSuffix(scenario, "default") || scenario == "unreadable configuration" ||
				scenario == "disabled lock":
				require.Zero(t, writes.Load())
			case scenario == "ordinary" || scenario == "protected":
				require.EqualValues(t, 4, writes.Load())
			default:
				require.EqualValues(t, 2, writes.Load())
			}
			if scenario == "ordinary" || scenario == "protected" {
				require.EqualValues(t, 4, reads.Load())
				require.Equal(t, 4, bucket.Requests["retention"])

				if scenario == "protected" {
					require.Zero(t, deletes.Load())
					require.Zero(t, bucket.Requests["prefix"])
				}
			} else {
				require.Zero(t, reads.Load())
				require.Zero(t, deletes.Load())
			}
		})
	}
}

func TestStorageFileCleanupCompliance(t *testing.T) {
	t.Parallel()
	t.Run("keeps cleanup pending after clearing the minimum on R2", func(t *testing.T) {
		t.Parallel()

		cloud := providertest.RequireCloud(t, "R2")

		tm := newTeam(t)
		settings := apiclient.S3StorageSettings{
			S3Endpoint: &cloud.Endpoint, S3Bucket: cloud.Bucket,
			S3AccessKey: &cloud.AccessKey, S3SecretKey: &cloud.SecretKey,
			ObjectLockDays: new(1), S3Prefix: new("databasus_e2e_" + uuid.NewString()),
		}
		saved := apptest.CreateStorage(t, tm.owner, tm.workspace.Id, newS3Settings(t, settings))
		file := storages.StoredFileReference{StorageID: saved.Id, FileName: "backup"}

		require.Error(t, tm.app.WriteStorageFile(t.Context(), file, strings.NewReader("protected")))

		settings.ObjectLockDays = nil
		edit := apiclient.StorageUpdate{Name: saved.Name, Settings: newS3Settings(t, settings)}
		require.Equal(t, 200, updateStorage(t, tm.owner, saved.Id, edit).StatusCode())

		tm.app.RestartModules(t)
		tm.app.Clock.Advance(time.Hour)
		require.NoError(t, tm.app.RunJobPassWithContext(t.Context(), "storage_file_deletion"))

		const query = `SELECT last_error FROM storages_pending_file_deletions JOIN storages_file_destinations
            USING(storage_id,file_name) WHERE storage_id=? AND requires_lock AND protected_until IS NULL`
		var reason string
		tm.app.QuerySQL(t, &reason, query, saved.Id)
		require.Contains(t, reason, "S3 inspection unsupported")
	})

	for _, scenario := range []string{"lost response", "null ID", "missing ID", "third chunk failed", "lost chunk", "null chunk", "missing chunk", "lost manifest", "null manifest", "missing manifest", "default before manifest", "default before second chunk", "default before chunk retry", "published"} {
		t.Run("retains protected versions across restart after "+scenario, func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t, apptest.WithS3MaxPartsPerObject(1))
			bucket := &providertest.S3Bucket{Versioning: "Enabled", HasObjectLock: true}
			endpoint := bucket.Start(t).URL
			id := createCleanupStorage(t, tm, endpoint)
			worker := cleanupWorker{
				S3Bucket: bucket,
				app:      tm.app,
				file:     storages.StoredFileReference{StorageID: id, FileName: "backup"},
			}
			saved := getStorage(t, tm.owner, id)
			settings, err := saved.Settings.AsS3StorageSettings()
			require.NoError(t, err)
			settings.ObjectLockDays = new(30)
			response := updateStorage(
				t,
				tm.owner,
				id,
				apiclient.StorageUpdate{Name: saved.Name, Settings: newS3Settings(t, settings)},
			)
			require.Equal(t, 200, response.StatusCode(), string(response.Body))
			first := tm.app.Clock.Now().UTC().Truncate(time.Second).Add(90 * 24 * time.Hour)
			bucket.Commit = func(w http.ResponseWriter, key string) {
				version := fmt.Sprint(len(bucket.Versions) + 1)
				isTarget := version == "1"
				if strings.Contains(scenario, "manifest") {
					isTarget = strings.HasSuffix(key, ".parts")
				}
				if isTarget && strings.HasPrefix(scenario, "null") {
					version = "null"
				}
				bucket.Versions = append(bucket.Versions, s3Object{Key: key, ID: version})
				bucket.Retention[version] = first.Add(-time.Duration(len(bucket.Versions)-1) * 24 * time.Hour)
				if scenario == "third chunk failed" && version == "2" {
					bucket.Retention[version] = first.Add(24 * time.Hour)
				}
				if isTarget && strings.HasPrefix(scenario, "lost") {
					panic(http.ErrAbortHandler)
				}
				if (isTarget && strings.HasPrefix(scenario, "missing")) ||
					(scenario == "third chunk failed" && version == "3") {
					return
				}
				w.Header().Set("X-Amz-Version-Id", version)
			}
			var initiations, retryChecks atomic.Int32
			bucket.Before = func(r *http.Request) int {
				if scenario == "default before chunk retry" && initiations.Load() == 2 {
					assert.NotEqual(t, http.MethodPut, r.Method)
					if r.URL.Query().Has("object-lock") {
						retryChecks.Add(1)
					}
				}
				if scenario == "default before chunk retry" && r.Method == "POST" && r.URL.Query().Has("uploads") &&
					initiations.Add(1) == 2 {
					bucket.DefaultRule = "<Rule><DefaultRetention><Mode>COMPLIANCE</Mode><Days>90</Days></DefaultRetention></Rule>"
					return 429
				}
				if r.URL.Query().Has("object-lock") &&
					((scenario == "default before second chunk" && len(bucket.Versions) == 1) || (scenario == "default before manifest" && len(bucket.Versions) == 2)) {
					bucket.DefaultRule = "<Rule><DefaultRetention><Mode>COMPLIANCE</Mode><Days>90</Days></DefaultRetention></Rule>"
				}
				return 0
			}
			payload := "data"
			if scenario == "third chunk failed" {
				payload = strings.Repeat("x", 33*1024*1024)
			} else if strings.Contains(scenario, "chunk") || strings.Contains(scenario, "manifest") || scenario == "published" {
				payload = strings.Repeat("x", 17*1024*1024)
			}
			if scenario == "published" {
				tm.app.PublishStorageFile(t, worker.file, strings.NewReader(payload))
				require.Len(t, bucket.Versions, 3)
				tm.app.RequestStorageFileDeletions(
					t,
					storages.FileDeletionRequest{References: []storages.StoredFileReference{worker.file}},
				)
			} else {
				result := tm.app.WriteStorageFileWithReceipt(t.Context(), worker.file, strings.NewReader(payload))
				require.Error(t, result.Err)
				require.Zero(t, result.Receipt)
				bucket.WaitForRequests()
				switch scenario {
				case "third chunk failed", "lost manifest", "missing manifest", "null manifest":
					require.Len(t, bucket.Versions, 3)
				case "default before manifest":
					require.Len(t, bucket.Versions, 2)
				default:
					require.Len(t, bucket.Versions, 1)
				}
			}
			if scenario == "default before chunk retry" {
				require.EqualValues(t, 2, initiations.Load())
				require.Positive(t, retryChecks.Load())
			}
			bucket.Before = nil
			bucket.DefaultRule = ""

			worker.restart(t)
			worker.requireProtected(t)
			if len(bucket.Versions) > 1 || scenario == "default before second chunk" ||
				scenario == "default before chunk retry" {
				var deadline time.Time
				tm.app.QuerySQL(
					t,
					&deadline,
					"SELECT protected_until FROM storages_file_destinations WHERE storage_id=?",
					id,
				)
				if scenario == "third chunk failed" {
					first = first.Add(24 * time.Hour)
				}
				require.True(t, first.Equal(deadline))
			}
			clear(bucket.Retention)
			if scenario == "third chunk failed" {
				worker.restart(t)
				worker.requireProtected(t)
				require.Len(t, bucket.Versions, 3)
				require.Empty(t, bucket.Requests)
			}
			tm.app.Clock.Advance(100 * 24 * time.Hour)

			if scenario == "published" {
				settings.ObjectLockDays = nil
				edit := apiclient.StorageUpdate{Name: saved.Name, Settings: newS3Settings(t, settings)}

				require.Equal(t, 200, updateStorage(t, tm.owner, id, edit).StatusCode())

				bucket.DeniedReads = []string{"retention"}

				worker.restart(t)

				require.Positive(t, bucket.Requests["retention"])
				worker.requireProtected(t)
				require.Len(t, bucket.Versions, 3)

				bucket.DeniedReads = nil
			}

			worker.finish(t)
			worker.requireRemoved(t)
		})
	}
}

func TestStorageFileCleanupMigration(t *testing.T) {
	t.Parallel()
	for _, migrationBucket := range []string{"backups", "replacement", "unknown", ""} {
		t.Run("binds the existing request to "+migrationBucket+" before the worker starts", func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			bucket := &providertest.S3Bucket{
				Versioning: "Enabled",
				Versions:   []s3Object{{Key: "backup", ID: "matching"}},
			}
			endpoint := bucket.Start(t).URL
			id := createCleanupStorage(t, tm, endpoint)
			worker := cleanupWorker{
				S3Bucket: bucket,
				app:      tm.app,
				file:     storages.StoredFileReference{StorageID: id, FileName: "backup"},
			}
			migrate := func(isUp bool) {
				tm.app.RunOnDatabase(t, func(ctx context.Context, db *gorm.DB) error {
					sqlDB, err := db.DB()
					if err != nil {
						return err
					}
					provider, err := goose.NewProvider(
						goose.DialectPostgres,
						sqlDB,
						migrations.Files,
						goose.WithDisableGlobalRegistry(true),
					)
					if err != nil {
						return err
					}
					_, err = provider.ApplyVersion(ctx, 20261214110923, isUp)
					return err
				})
			}
			migrate(false)
			tm.app.ExecuteSQL(
				t,
				"INSERT INTO storages_pending_file_deletions(storage_id,file_name) VALUES (?,'backup')",
				id,
			)
			setBucket := func(name string) {
				tm.app.ExecuteSQL(t, "UPDATE storages_s3 SET s3_bucket=? WHERE storage_id=?", name, id)
			}
			setBucket(migrationBucket)
			if migrationBucket == "unknown" {
				tm.app.ExecuteSQL(t, "UPDATE storages_s3 SET s3_endpoint=? WHERE storage_id=?", "?region=x", id)
			}
			migrate(true)
			saved := getStorage(t, tm.owner, id)
			settings, err := saved.Settings.AsS3StorageSettings()
			require.NoError(t, err)
			settings.S3Endpoint = &endpoint
			settings.S3AccessKey = new("access")
			settings.S3SecretKey = new("secret")
			updateBucket := func(name string) {
				settings.S3Bucket = name
				response := updateStorage(
					t,
					tm.owner,
					id,
					apiclient.StorageUpdate{Name: saved.Name, Settings: newS3Settings(t, settings)},
				)
				require.Equal(t, 200, response.StatusCode(), string(response.Body))
			}
			updateBucket("third")
			worker.restart(t)
			worker.requireProtected(t)
			require.Zero(t, bucket.RequestCount.Load())
			require.Len(t, bucket.Versions, 1)
			if migrationBucket == "unknown" || migrationBucket == "" {
				return
			}
			updateBucket(migrationBucket)
			worker.finish(t)
			worker.requireRemoved(t)
		})
	}
}

func TestS3Publication(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"missing destination", "missing deadline", "wrong storage", "wrong file", "cleared minimum"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			bucket := &providertest.S3Bucket{Versioning: "Enabled", HasObjectLock: true}
			file := storages.StoredFileReference{
				StorageID: createCleanupStorage(t, tm, bucket.Start(t).URL),
				FileName:  "archive",
			}
			storage := getStorage(t, tm.owner, file.StorageID)
			settings, err := storage.Settings.AsS3StorageSettings()
			require.NoError(t, err)
			setDays := func(days *int) {
				settings.ObjectLockDays = days
				response := updateStorage(
					t,
					tm.owner,
					file.StorageID,
					apiclient.StorageUpdate{Name: storage.Name, Settings: newS3Settings(t, settings)},
				)
				require.Equal(t, 200, response.StatusCode())
			}
			setDays(new(30))
			deadline := tm.app.Clock.Now().UTC().Truncate(time.Second).Add(40 * 24 * time.Hour)
			bucket.Commit = func(w http.ResponseWriter, key string) {
				bucket.Versions = append(bucket.Versions, s3Object{Key: key, ID: key})
				bucket.Retention[key] = deadline
				w.Header().Set("X-Amz-Version-Id", key)
			}
			result := tm.app.WriteStorageFileWithReceipt(t.Context(), file, strings.NewReader("first"))
			require.NoError(t, result.Err)
			switch scenario {
			case "wrong storage":
				result.Receipt.Reference.StorageID = uuid.New()
			case "wrong file":
				result.Receipt.Reference.FileName = "other"
			case "missing destination":
				tm.app.ExecuteSQL(t, "DELETE FROM storages_file_destinations WHERE storage_id=?", file.StorageID)
			case "missing deadline":
				tm.app.ExecuteSQL(
					t,
					"UPDATE storages_file_destinations SET protected_until=NULL WHERE storage_id=?",
					file.StorageID,
				)
			default:
				require.NoError(t, tm.app.ConfirmStorageFile(t.Context(), result.Receipt))
				bucket.DefaultRule = "<Rule><DefaultRetention><Mode>COMPLIANCE</Mode><Days>90</Days></DefaultRetention></Rule>"
				var writes atomic.Int32
				bucket.Before = func(r *http.Request) int {
					if r.Method == "PUT" {
						writes.Add(1)
						assert.Empty(t, r.Header.Get("X-Amz-Object-Lock-Mode"))
						assert.Empty(t, r.Header.Get("X-Amz-Object-Lock-Retain-Until-Date"))
					}
					return 0
				}
				file.FileName = "blocked"
				failed := tm.app.WriteStorageFileWithReceipt(t.Context(), file, strings.NewReader("blocked"))
				require.Error(t, failed.Err)
				require.Zero(t, failed.Receipt)
				require.Zero(t, writes.Load())
				setDays(nil)

				protectionLookups := func() [3]int {
					bucket.WaitForRequests()
					return [3]int{
						bucket.Requests["object-lock"],
						bucket.Requests["retention"],
						bucket.Requests["legal-hold"],
					}
				}
				beforeWrite := protectionLookups()

				file.FileName = "ordinary"
				tm.app.PublishStorageFile(t, file, strings.NewReader("success"))

				require.EqualValues(t, 1, writes.Load())
				require.Equal(t, beforeWrite, protectionLookups())

				tm.app.RestartModules(t)
				var retained time.Time
				tm.app.QuerySQL(
					t,
					&retained,
					"SELECT protected_until FROM storages_file_destinations WHERE storage_id=? AND file_name='archive'",
					file.StorageID,
				)
				require.True(t, deadline.Equal(retained))
				return
			}
			require.Error(t, tm.app.ConfirmStorageFile(t.Context(), result.Receipt))
			require.Equal(t, 1, countPendingDeletions(t, tm.app, file.StorageID))
			if scenario == "missing destination" {
				worker := cleanupWorker{S3Bucket: bucket, app: tm.app, file: file}
				requests := bucket.RequestCount.Load()
				tm.app.Clock.Advance(50 * 24 * time.Hour)
				clear(bucket.Retention)
				for range 2 {
					worker.restart(t)
					worker.requireProtected(t)
					require.Equal(t, requests, bucket.RequestCount.Load())
					require.Equal(t, []s3Object{{Key: file.FileName, ID: file.FileName}}, bucket.Versions)
				}
			}
		})
	}
}

func TestStorageFileCleanupUnstartedManifest(t *testing.T) {
	t.Parallel()
	worker := newCleanupWorker(t)
	worker.Versioning = "Enabled"
	worker.Before = func(r *http.Request) int {
		if r.Method == "PUT" {
			return 403
		}
		return 0
	}
	failed := worker.app.WriteStorageFileWithReceipt(t.Context(), worker.file, strings.NewReader("physical archive"))
	require.Error(t, failed.Err)
	require.Zero(t, failed.Receipt)
	archive := worker.file
	archive.IsUnpublished = true
	manifest := archive
	manifest.FileName += ".manifest"
	generation := func() int {
		var generations []int
		worker.app.QuerySQL(
			t,
			&generations,
			"SELECT generation FROM storages_pending_file_deletions WHERE storage_id=? AND file_name=?",
			archive.StorageID,
			archive.FileName,
		)
		require.Len(t, generations, 1)
		return generations[0]
	}
	registered := generation()
	worker.app.RequestStorageFileDeletions(
		t,
		storages.FileDeletionRequest{References: []storages.StoredFileReference{archive, manifest}},
	)
	require.Equal(t, registered+1, generation())
	require.Equal(t, 1, countPendingDeletions(t, worker.app, archive.StorageID))
	worker.Before = nil
	worker.finish(t)
	worker.requireRemoved(t)
}
