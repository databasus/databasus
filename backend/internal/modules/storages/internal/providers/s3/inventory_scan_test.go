package s3

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

const unsetPolicyError = "<Error><Code>NoSuchObjectLockConfiguration</Code></Error>"

func TestCheckDeletion(t *testing.T) {
	t.Parallel()

	t.Run("allows removal when both policies are unset after active retention", func(t *testing.T) {
		t.Parallel()

		version := providertest.S3Object{Key: "backup", ID: "immutable"}
		bucket := &providertest.S3Bucket{
			Versioning:    "Enabled",
			HasObjectLock: true,
			Versions:      []providertest.S3Object{version},
		}
		bucket.Respond = func(w http.ResponseWriter, r *http.Request) bool {
			query := r.URL.Query()
			if !query.Has("legal-hold") && !query.Has("retention") {
				return false
			}

			assert.Equal(t, version.ID, query.Get("versionId"))

			if query.Has("retention") && len(bucket.Retention) > 0 {
				return false
			}

			writeXMLResponse(w, 404, unsetPolicyError)
			return true
		}

		target := newStubBucket(t, bucket.Start(t))
		access := target.access(version.Key)
		bucket.Retention[version.ID] = time.Now().Add(time.Hour)

		require.Error(t, target.provider.CheckDeletion(t.Context(), access))
		bucket.WaitForRequests()

		require.Positive(t, bucket.Requests["retention"])

		clear(bucket.Retention)
		clear(bucket.Requests)

		require.NoError(t, target.provider.CheckDeletion(t.Context(), access))
		bucket.WaitForRequests()

		require.Positive(t, bucket.Requests["legal-hold"])
		require.Positive(t, bucket.Requests["retention"])
		require.Empty(t, bucket.Deleted)
		require.Empty(t, bucket.Aborted)

		clear(bucket.Requests)

		require.NoError(t, target.provider.DeleteFile(t.Context(), access))
		bucket.WaitForRequests()

		require.Positive(t, bucket.Requests["legal-hold"])
		require.Positive(t, bucket.Requests["retention"])
		require.Equal(t, []providertest.S3Object{version}, bucket.Deleted)
		require.Empty(t, bucket.Versions)
		require.Empty(t, bucket.Markers)
	})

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

			err := target.provider.CheckDeletion(t.Context(), target.access("backup"))

			require.Error(t, err)
			bucket.WaitForRequests()
			require.Equal(t, 2, bucket.Requests["versioning"])
			require.Zero(t, bucket.Requests["delete"])
			require.Empty(t, bucket.Deleted)
			require.Empty(t, bucket.Aborted)
		})
	}

	t.Run("preserves the version and unfinished upload before and after releasing a hold", func(t *testing.T) {
		t.Parallel()

		version := providertest.S3Object{Key: "backup", ID: "hidden"}
		upload := providertest.S3Object{Key: "backup.part000001", ID: "unfinished"}
		bucket := &providertest.S3Bucket{
			Versioning: "Enabled", HasObjectLock: true, Held: version.ID,
			Versions: []providertest.S3Object{version},
			Uploads:  []providertest.S3Object{upload},
		}
		target := newStubBucket(t, bucket.Start(t))
		access := target.access("backup")

		checkUntouched := func() {
			t.Helper()
			bucket.WaitForRequests()

			require.Equal(t, []providertest.S3Object{version}, bucket.Versions)
			require.Equal(t, []providertest.S3Object{upload}, bucket.Uploads)
			require.Zero(t, bucket.Requests["delete"])
			require.Empty(t, bucket.Deleted)
			require.Empty(t, bucket.Aborted)
		}

		err := target.provider.CheckDeletion(t.Context(), access)

		require.Error(t, err)
		checkUntouched()
		require.Positive(t, bucket.Requests["legal-hold"])

		bucket.Held = ""

		err = target.provider.CheckDeletion(t.Context(), access)

		require.NoError(t, err)
		checkUntouched()
	})
}
