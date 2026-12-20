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

	const (
		awsEndpoint    = "https://s3.us-east-1.amazonaws.com"
		b2TestEndpoint = "https://s3.us-east-005.backblazeb2.com"
		b2UnsetPolicy  = "<Error><Code>ObjectLockConfigurationNotFoundError</Code></Error>"
	)

	type policyCase struct {
		name, endpoint, body    string
		status                  int
		isUnverified, canDelete bool
	}

	checkPolicy := func(t *testing.T, scenario policyCase) {
		t.Helper()

		version := providertest.S3Object{Key: "backup", ID: "immutable"}
		bucket := &providertest.S3Bucket{
			Versioning:    "Enabled",
			HasObjectLock: true,
			Versions:      []providertest.S3Object{version},
		}
		bucket.Respond = func(w http.ResponseWriter, r *http.Request) bool {
			assert.True(t, scenario.canDelete || r.Method != http.MethodDelete)

			query := r.URL.Query()

			if !query.Has("legal-hold") && !query.Has("retention") {
				return false
			}

			assert.Equal(t, version.ID, query.Get("versionId"))

			if query.Has("retention") && len(bucket.Retention) > 0 {
				return false
			}

			writeXMLResponse(w, scenario.status, scenario.body)
			return true
		}

		target := newVerifiedTestBucket(t, bucket)
		target.settings.Endpoint = scenario.endpoint
		target.settings.IsSkipTLSVerify = scenario.isUnverified
		target.provider.transports.skippingCheck = target.provider.transports.verifying
		access := target.access(version.Key)

		if !scenario.canDelete {
			require.Error(t, target.provider.CheckDeletion(t.Context(), access))
			require.Error(t, target.provider.DeleteFile(t.Context(), access))
			bucket.WaitForRequests()

			require.Positive(t, bucket.Requests["legal-hold"])
			require.Empty(t, bucket.Deleted)
			require.Equal(t, []providertest.S3Object{version}, bucket.Versions)
			return
		}

		bucket.Retention[version.ID] = time.Now().Add(time.Hour)

		require.ErrorIs(t, target.provider.CheckDeletion(t.Context(), access), ErrActiveRetention)
		require.ErrorIs(t, target.provider.DeleteFile(t.Context(), access), ErrActiveRetention)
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
	}

	for _, scenario := range []policyCase{
		{"allows removal after AWS retention ends", awsEndpoint, unsetPolicyError, 404, false, true},
		{"allows removal after B2 retention ends", b2TestEndpoint, b2UnsetPolicy, 404, false, true},
		{"keeps the version when AWS returns the B2 code", awsEndpoint, b2UnsetPolicy, 404, false, false},
		{"keeps the version when B2 returns HTTP 400", b2TestEndpoint, b2UnsetPolicy, 400, false, false},
		{"keeps the version without B2 certificate verification", b2TestEndpoint, b2UnsetPolicy, 404, true, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			checkPolicy(t, scenario)
		})
	}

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
