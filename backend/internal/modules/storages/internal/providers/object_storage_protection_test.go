package providers_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
	"databasus-backend/internal/modules/storages/internal/providers/s3"
)

func TestMinIOObjectStorageProtection(t *testing.T) {
	t.Parallel()

	t.Run("retains the original version with explicit compliance", func(t *testing.T) {
		t.Parallel()

		target := startMinioObjectStorageTarget(t, containers.MinioRootPassword)
		target.settings.Bucket += "-locked"
		target.isVersioned = true
		options := minio.MakeBucketOptions{Region: containers.MinioRegion, ObjectLocking: true}
		require.NoError(t, target.rawClient.MakeBucket(t.Context(), target.settings.Bucket, options))

		checkObjectStorageProtection(t, target)
	})
}

func TestCloudObjectStorageProtection(t *testing.T) {
	t.Parallel()

	for _, service := range []string{"R2", "B2", "AWS"} {
		t.Run("preserves the backup when deletion is locked on "+service, func(t *testing.T) {
			t.Parallel()

			checkObjectStorageProtection(t, newManagedObjectStorageTarget(t, providertest.RequireCloud(t, service)))
		})
	}
}

func checkObjectStorageProtection(t *testing.T, target objectStorageTarget) {
	t.Helper()

	if !target.isR2 {
		target.settings.ObjectLockDays = new(1)
	}

	ctx := t.Context()
	run := startObjectStorageRun(t, target)
	run.prefix = "databasus_locked/" + uuid.NewString() + "/"
	access := getFileAccess(target.getLocation(run.prefix), smallFileName)
	access.HasRequestedLock = !target.isR2
	content := generateObjectStorageContent(singleObjectFileSize)
	minimum := time.Now().UTC().AddDate(0, 0, 1)

	saveObjectStorageFile(t, run, smallFileName, content)

	inventory := run.inspect(ctx, t)
	key := run.prefix + smallFileName

	version := inventory.requireSingleObject(t, key)

	refusal := s3.ErrBucketLock

	if target.isVersioned {
		inspection, cancel := context.WithTimeout(ctx, 2*time.Minute)

		mode, until, err := target.rawClient.GetObjectRetention(inspection, target.settings.Bucket, key, version)
		cancel()

		require.True(
			t,
			err == nil && mode != nil && *mode == minio.Compliance && until != nil && !until.Before(minimum),
			"unverified COMPLIANCE retention for %s",
			key,
		)

		refusal = s3.ErrActiveRetention
	}

	switch {
	case target.isR2:
		require.NoError(t, target.provider.CheckDeletion(ctx, access))
	case target.service == "":
		require.ErrorIs(t, target.provider.CheckDeletion(ctx, access), refusal)
	default:
		testwait.Until(t, "the cloud preflight confirms active retention", func(ctx context.Context) error {
			err := target.provider.CheckDeletion(ctx, access)
			require.Error(t, err, "preflight allowed deletion of locked object %s", key)

			if errors.Is(err, refusal) {
				return nil
			}

			return err
		})
	}

	deletion := target.provider.DeleteFile(ctx, access)

	require.ErrorIs(t, deletion, refusal, "missing lock refusal for %s", key)

	remaining := run.inspect(ctx, t)

	require.Equal(t, version, remaining.requireSingleObject(t, key))

	verifyReadBack(t, run, smallFileName, content)

	client := minio.Core{Client: target.rawClient}
	options := minio.GetObjectOptions{VersionID: version}
	inspection, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	body, info, _, err := client.GetObject(inspection, target.settings.Bucket, key, options)
	if err != nil {
		t.Fatalf("independent read failed for %s", key)
	}
	defer func() { _ = body.Close() }()

	stored, err := io.ReadAll(io.LimitReader(body, int64(len(content)+1)))
	if err != nil {
		t.Fatalf("incomplete independent read of %s", key)
	}

	require.Equal(t, version, info.VersionID)
	require.True(t, bytes.Equal(content, stored), "wrong bytes for %s (read %d of %d)", key, len(stored), len(content))

	run.hasBlockedRemoval = !t.Failed()
}
