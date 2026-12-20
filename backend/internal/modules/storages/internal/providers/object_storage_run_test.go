package providers_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/go-retryablehttp"
	"github.com/minio/minio-go/v7"

	"databasus-backend/internal/lib/testreport"
	"databasus-backend/internal/modules/storages/internal/providers/s3"
)

type objectStorageRun struct {
	hasBlockedRemoval bool
	target            objectStorageTarget
	prefix            string
	final             *runInventory
}

func startObjectStorageRun(reporter testreport.Reporter, target objectStorageTarget) *objectStorageRun {
	reporter.Helper()

	run := &objectStorageRun{target: target, prefix: "databasus_e2e_" + uuid.NewString() + "/"}
	reporter.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(reporter.Context()), 2*time.Minute)
		defer cancel()

		run.cleanup(ctx, reporter)
	})

	return run
}

func (r *objectStorageRun) inspect(ctx context.Context, reporter testreport.Reporter) runInventory {
	reporter.Helper()

	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	r.checkHistory(ctx, reporter)

	inventory, err := r.getInventory(ctx)
	if err != nil {
		reporter.Fatalf(
			"inventory under %s in %s failed",
			r.prefix,
			r.target.describe(),
		)
	}

	return inventory
}

func (r *objectStorageRun) checkCancellation(ctx context.Context, reporter testreport.Reporter) {
	reporter.Helper()

	inventory := r.inspect(ctx, reporter)
	r.final = &inventory

	inventory.requireEmpty(reporter, "cancelling a save", r.target)
}

func (inventory runInventory) requireEmpty(reporter testreport.Reporter, stage string, target objectStorageTarget) {
	reporter.Helper()

	if len(inventory.objects)+len(inventory.uploads) > 0 {
		reporter.Fatalf("after %s, %v remains in %s", stage, inventory.getEntries(), target.describe())
	}
}

func (r *objectStorageRun) cleanup(ctx context.Context, reporter testreport.Reporter) {
	reporter.Helper()

	if r.hasBlockedRemoval {
		return
	}

	target := r.target
	if r.final == nil || target.isR2 {
		inventory := r.inspect(ctx, reporter)
		r.final = &inventory
	}

	if len(r.final.objects)+len(r.final.uploads) == 0 {
		return
	}

	bucket := target.settings.Bucket
	client := minio.Core{Client: target.cleanupClient}
	for _, upload := range r.final.uploads {
		if err := client.AbortMultipartUpload(ctx, bucket, upload.Key, upload.UploadID); err != nil {
			reporter.Errorf("could not abort upload of %s in %s", upload.Key, target.describe())
		}
	}

	hasFailed := false
	for _, isMarker := range []bool{false, true} {
		for _, object := range r.final.objects {
			if object.IsDeleteMarker != isMarker || isMarker && hasFailed {
				continue
			}

			if target.isVersioned && !isMarker {
				access := getFileAccess(target.getLocation(r.prefix), strings.TrimPrefix(object.Key, r.prefix))
				access.HasRequestedLock = target.settings.ObjectLockDays != nil

				if err := target.provider.CheckDeletion(ctx, access); err != nil {
					hasFailed = true
					reporter.Errorf("cannot confirm eligibility of %s in %s", object.Key, target.describe())
					continue
				}
			}

			options := minio.RemoveObjectOptions{VersionID: object.VersionID}
			if err := client.RemoveObject(ctx, bucket, object.Key, options); err != nil {
				hasFailed = true
				reporter.Errorf("could not remove %s in %s", object.Key, target.describe())
			}
		}
	}

	r.inspect(ctx, reporter).requireEmpty(reporter, "teardown", target)
}

func (r *objectStorageRun) checkHistory(ctx context.Context, reporter testreport.Reporter) {
	reporter.Helper()

	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	target := r.target
	if !target.isR2 && (target.service != "" && target.service != "SUPABASE" || target.isVersioned) {
		versioning, err := target.rawClient.GetBucketVersioning(ctx, target.settings.Bucket)
		if err != nil || target.isVersioned != versioning.Enabled() || versioning.Suspended() {
			r.hasBlockedRemoval = true
			reporter.Fatalf("unconfirmed versioning under %s in %s, stopping cleanup", r.prefix, target.describe())
		}
	}

	if target.isR2 && (r.hasBlockedRemoval || !r.hasUnsupportedQuery(ctx, url.Values{"versioning": {""}}) ||
		!r.hasUnsupportedQuery(ctx, url.Values{"versions": {""}, "prefix": {r.prefix}})) {
		r.hasBlockedRemoval = true
		reporter.Fatalf("R2 versioning or history is unconfirmed under %s, stopping cleanup", r.prefix)
	}
}

// Use a different signer and reject even an empty successful version listing.
func (r *objectStorageRun) hasUnsupportedQuery(ctx context.Context, query url.Values) bool {
	signed, err := r.target.rawClient.Presign(ctx, http.MethodGet, r.target.settings.Bucket, "", time.Minute, query)
	if err != nil {
		return false
	}

	request, err := retryablehttp.NewRequestWithContext(ctx, http.MethodGet, signed.String(), nil)
	if err != nil {
		return false
	}

	response, err := newInspectionClient().Do(request)
	if err != nil {
		return false
	}
	defer func() { _ = response.Body.Close() }()

	return query.Has("versioning") && response.StatusCode == 400 && s3.HasS3Error(response, "InvalidArgument") ||
		query.Has("versions") && response.StatusCode == 501 && s3.HasS3Error(response, "NotImplemented")
}
