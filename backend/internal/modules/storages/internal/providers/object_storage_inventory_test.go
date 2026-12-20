package providers_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"
)

type runInventory struct {
	objects []minio.ObjectInfo
	uploads []minio.ObjectMultipartInfo
}

func (inventory runInventory) getEntries() []string {
	var entries []string
	for _, object := range inventory.objects {
		label := "object "
		if object.IsDeleteMarker {
			label = "marker " + object.VersionID + " "
		} else if object.VersionID != "" && !object.IsLatest {
			label = "older version " + object.VersionID + " "
		}

		entries = append(entries, label+object.Key)
	}

	for _, upload := range inventory.uploads {
		entries = append(entries, fmt.Sprintf("incomplete upload %s of %s", upload.UploadID, upload.Key))
	}

	return entries
}

func (r *objectStorageRun) getInventory(ctx context.Context) (runInventory, error) {
	var inventory runInventory
	target := r.target
	options := minio.ListObjectsOptions{Prefix: r.prefix, Recursive: true, WithVersions: target.isVersioned}

	for object := range target.rawClient.ListObjectsIter(ctx, target.settings.Bucket, options) {
		if object.Err != nil {
			return inventory, object.Err
		}

		if !strings.HasPrefix(object.Key, r.prefix) ||
			target.isVersioned && (object.VersionID == "" || object.VersionID == "null") {
			r.hasBlockedRemoval = true
			return inventory, errors.New("invalid S3 object identity")
		}

		inventory.objects = append(inventory.objects, object)
	}

	var err error
	inventory.uploads, err = listIncompleteUploadsUnder(ctx, target, r.prefix)

	return inventory, err
}

// MinIO matches only exact keys on multipart listings. Neon may omit the prefix.
func listIncompleteUploadsUnder(
	ctx context.Context,
	target objectStorageTarget,
	prefix string,
) ([]minio.ObjectMultipartInfo, error) {
	filter := prefix
	if target.service == "" {
		filter = ""
	}

	var uploads []minio.ObjectMultipartInfo
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	for upload := range target.rawClient.ListIncompleteUploads(ctx, target.settings.Bucket, filter, true) {
		if upload.Err != nil {
			return nil, upload.Err
		}

		if strings.HasPrefix(upload.Key, prefix) && upload.UploadID != "" {
			uploads = append(uploads, upload)
		} else if strings.HasPrefix(upload.Key, prefix) || filter != "" && target.service != "NEON" {
			return nil, errors.New("invalid S3 upload identity")
		}
	}

	return uploads, ctx.Err()
}

func (inventory runInventory) requireSingleObject(t *testing.T, key string) string {
	t.Helper()

	require.Empty(t, inventory.uploads)
	require.Len(t, inventory.objects, 1)

	object := inventory.objects[0]

	require.Equal(t, key, object.Key)
	require.False(t, object.IsDeleteMarker)
	require.True(t, object.VersionID == "" || object.IsLatest)

	return object.VersionID
}
