package storages_test

import (
	"strings"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/modules/storages"
)

func TestStorageFileCleanupMinio(t *testing.T) {
	t.Parallel()
	const firstChunk = "backup.part000001"
	const lastChunk = "backup.part000002"

	t.Run("removes all versions after a hold on one chunk is released", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		bucket := startMinioBucket(t)
		name := bucket.name + "-locked"
		ctx := t.Context()
		require.NoError(
			t,
			bucket.client.MakeBucket(
				ctx,
				name,
				minio.MakeBucketOptions{Region: containers.MinioRegion, ObjectLocking: true},
			),
		)
		storage := createStorage(t, tm.owner, apiclient.StorageCreate{
			WorkspaceId: tm.workspace.Id, Name: "Locked backups",
			Settings: newS3Settings(t, apiclient.S3StorageSettings{
				S3Bucket: name, S3Endpoint: &bucket.endpointURL, S3Region: new(containers.MinioRegion),
				S3AccessKey: new(containers.MinioRootUser), S3SecretKey: new(containers.MinioRootPassword),
			}),
		})

		put := func(key string) string {
			version, err := bucket.client.PutObject(
				ctx,
				name,
				key,
				strings.NewReader("backup"),
				6,
				minio.PutObjectOptions{},
			)
			require.NoError(t, err)
			return version.VersionID
		}
		versions := func() []string {
			var ids []string
			for version := range bucket.client.ListObjects(ctx, name, minio.ListObjectsOptions{WithVersions: true, Recursive: true}) {
				require.NoError(t, version.Err)
				ids = append(ids, version.VersionID)
			}
			return ids
		}

		tm.app.PublishStorageFile(
			t,
			storages.StoredFileReference{StorageID: storage.Id, FileName: "backup"},
			strings.NewReader("file"),
		)
		initial := versions()
		first := put(firstChunk)
		last := put(lastChunk)
		neighbor := put("backup-other")
		setHold := func(status minio.LegalHoldStatus) {
			require.NoError(
				t,
				bucket.client.PutObjectLegalHold(
					ctx,
					name,
					lastChunk,
					minio.PutObjectLegalHoldOptions{VersionID: last, Status: &status},
				),
			)
		}

		setHold(minio.LegalHoldEnabled)

		tm.app.RequestStorageFileDeletions(
			t,
			storages.FileDeletionRequest{
				References: []storages.StoredFileReference{{StorageID: storage.Id, FileName: "backup"}},
			},
		)
		tm.app.RunJobPass(t, "storage_file_deletion")
		require.ElementsMatch(t, append(initial, first, last, neighbor), versions())
		require.Equal(t, 1, countPendingDeletions(t, tm.app, storage.Id))

		setHold(minio.LegalHoldDisabled)
		tm.app.RestartModules(t)
		tm.app.Clock.Advance(time.Hour)
		tm.app.RunJobPass(t, "storage_file_deletion")
		require.Equal(t, []string{neighbor}, versions())
		require.Zero(t, countPendingDeletions(t, tm.app, storage.Id))
	})
}
