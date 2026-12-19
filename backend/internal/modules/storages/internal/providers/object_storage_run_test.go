package providers_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"

	"databasus-backend/internal/lib/testreport"
	"databasus-backend/internal/modules/storages/internal/providers/s3"
)

const (
	objectPrefixMarker = "databasus_e2e_"
	// abandonedPrefixAge leaves a younger marked prefix alone, because another run may still use it.
	abandonedPrefixAge   = time.Hour
	objectCleanupTimeout = 2 * time.Minute
)

// objectPrefixPattern reads the creation time from a run's key prefix: the marker, the Unix time and
// a random part unique to the run.
var objectPrefixPattern = regexp.MustCompile(`^databasus_e2e_(\d+)_[0-9a-f]+/`)

// objectStorageRun owns one key prefix of a shared bucket. Concurrent runs never touch each other's
// prefixes, and a later run can sweep what a killed run left behind.
type objectStorageRun struct {
	hasBlockedRemoval bool
	target            objectStorageTarget
	prefix            string
}

// startObjectStorageRun registers the cleanup before the run writes anything, so the cleanup also
// runs after a failed test.
func startObjectStorageRun(
	reporter testreport.Reporter,
	target objectStorageTarget,
	startedAt time.Time,
) *objectStorageRun {
	reporter.Helper()

	randomPart := make([]byte, 6)
	_, _ = rand.Read(randomPart)

	run := &objectStorageRun{
		target: target,
		prefix: fmt.Sprintf("%s%d_%s/", objectPrefixMarker, startedAt.Unix(), hex.EncodeToString(randomPart)),
	}

	reporter.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(reporter.Context()), objectCleanupTimeout)
		defer cancel()

		run.checkHistory(ctx, reporter)

		for _, failure := range removeEverythingUnder(ctx, target, run.prefix) {
			reporter.Errorf("cleanup of run %s: %s", run.prefix, failure)
		}

		if target.isR2 {
			run.reportLeftovers(ctx, reporter, "teardown")
		}
	})

	return run
}

// reportLeftovers fails naming every object and incomplete upload left under the run's prefix after
// stage.
func (r *objectStorageRun) reportLeftovers(ctx context.Context, reporter testreport.Reporter, stage string) {
	reporter.Helper()

	leftovers, err := findLeftovers(ctx, r.target, r.prefix)
	if err != nil {
		reporter.Errorf("could not list what %s left in %s: %s",
			stage, r.target.describe(), r.target.redactor.redact(err.Error()))

		return
	}

	for _, leftover := range leftovers {
		reporter.Errorf("after %s, %s remains in %s", stage, leftover, r.target.describe())
	}
}

// sweepAbandonedObjectStoragePrefixes removes the marked prefixes older than abandonedPrefixAge,
// which a run killed before its cleanup left behind. It never touches a key outside a marked prefix.
// A failed removal is only logged, because another run's sweep may be removing the same object.
func sweepAbandonedObjectStoragePrefixes(reporter testreport.Reporter, target objectStorageTarget, now time.Time) {
	reporter.Helper()

	ctx := reporter.Context()
	abandonedPrefixes := map[string]struct{}{}

	for object := range target.rawClient.ListObjects(ctx, target.settings.Bucket, minio.ListObjectsOptions{
		Prefix:    objectPrefixMarker,
		Recursive: true,
	}) {
		if object.Err != nil {
			reporter.Logf("sweep could not list %s: %s", target.describe(), target.redactor.redact(object.Err.Error()))

			return
		}

		if prefix, isAbandoned := getAbandonedPrefix(object.Key, now); isAbandoned {
			abandonedPrefixes[prefix] = struct{}{}
		}
	}

	uploads, err := listIncompleteUploadsUnder(ctx, target, objectPrefixMarker)
	if err != nil {
		reporter.Logf("sweep could not list uploads of %s: %s", target.describe(), target.redactor.redact(err.Error()))

		return
	}

	for _, upload := range uploads {
		if prefix, isAbandoned := getAbandonedPrefix(upload.Key, now); isAbandoned {
			abandonedPrefixes[prefix] = struct{}{}
		}
	}

	for prefix := range abandonedPrefixes {
		for _, failure := range removeEverythingUnder(ctx, target, prefix) {
			reporter.Logf("sweep: %s", failure)
		}
	}
}

func getAbandonedPrefix(key string, now time.Time) (string, bool) {
	match := objectPrefixPattern.FindStringSubmatch(key)
	if match == nil {
		return "", false
	}

	createdAtUnix, err := strconv.ParseInt(match[1], 10, 64)
	if err != nil {
		return "", false
	}

	return match[0], now.Sub(time.Unix(createdAtUnix, 0)) > abandonedPrefixAge
}

// removeEverythingUnder removes every object and aborts every incomplete upload under prefix, and
// names each one it could not remove.
func removeEverythingUnder(ctx context.Context, target objectStorageTarget, prefix string) []string {
	bucket := target.settings.Bucket

	var failures []string

	report := func(operation string, err error) {
		message := target.redactor.redact(err.Error())
		failures = append(failures, fmt.Sprintf("could not %s in %s: %s", operation, target.describe(), message))
	}

	options := minio.ListObjectsOptions{Prefix: prefix, Recursive: true}
	for object := range target.rawClient.ListObjectsIter(ctx, bucket, options) {
		if object.Err != nil {
			report("list objects under "+prefix, object.Err)
			break
		}

		if !strings.HasPrefix(object.Key, prefix) {
			failures = append(failures, "object outside "+prefix)
			continue
		}

		if err := target.rawClient.RemoveObject(ctx, bucket, object.Key, minio.RemoveObjectOptions{}); err != nil {
			report("remove object "+object.Key, err)
		}
	}

	coreClient := &minio.Core{Client: target.rawClient}
	uploads, err := listIncompleteUploadsUnder(ctx, target, prefix)
	if err != nil {
		report("list uploads under "+prefix, err)
	}

	for _, upload := range uploads {
		if err := coreClient.AbortMultipartUpload(ctx, bucket, upload.Key, upload.UploadID); err != nil {
			report("abort upload "+upload.UploadID+" of "+upload.Key, err)
		}
	}

	return failures
}

func findLeftovers(ctx context.Context, target objectStorageTarget, prefix string) ([]string, error) {
	var leftovers []string

	for object := range target.rawClient.ListObjects(ctx, target.settings.Bucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	}) {
		if object.Err != nil {
			return nil, object.Err
		}

		leftovers = append(leftovers, "object "+object.Key)
	}

	uploads, err := listIncompleteUploadsUnder(ctx, target, prefix)
	if err != nil {
		return nil, err
	}

	for _, upload := range uploads {
		leftovers = append(leftovers, fmt.Sprintf("incomplete upload %s of %s", upload.UploadID, upload.Key))
	}

	return leftovers, nil
}

// listIncompleteUploadsUnder lists every incomplete upload of the bucket and keeps those under prefix,
// because MinIO answers a listing by prefix only for an exact object key.
func listIncompleteUploadsUnder(
	ctx context.Context,
	target objectStorageTarget,
	prefix string,
) ([]minio.ObjectMultipartInfo, error) {
	var uploads []minio.ObjectMultipartInfo

	for upload := range target.rawClient.ListIncompleteUploads(ctx, target.settings.Bucket, "", true) {
		if upload.Err != nil {
			return nil, upload.Err
		}

		if strings.HasPrefix(upload.Key, prefix) {
			uploads = append(uploads, upload)
		}
	}

	return uploads, nil
}

func (r *objectStorageRun) checkHistory(ctx context.Context, reporter testreport.Reporter) {
	reporter.Helper()

	if r.target.isR2 && (r.hasBlockedRemoval || !r.hasUnsupportedQuery(ctx, url.Values{"versioning": {""}}) ||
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

	request := http.Request{Method: http.MethodGet, URL: signed, Header: http.Header{}}
	response, err := http.DefaultTransport.RoundTrip(request.WithContext(ctx))
	if err != nil {
		return false
	}
	defer func() { _ = response.Body.Close() }()

	return query.Has("versioning") && response.StatusCode == 400 && s3.HasR2Error(response, "InvalidArgument") ||
		query.Has("versions") && response.StatusCode == 501 && s3.HasR2Error(response, "NotImplemented")
}
