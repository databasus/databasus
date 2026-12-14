package container

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeImageHost answers like Docker with a registry: EnsureImage keeps a local image as it is and
// pulls a missing one, and PullImage moves the local tag to the registry's image unless the
// registry lacks it. Image IDs show which image a tag points to.
type fakeImageHost struct {
	localImages       map[string]string
	registryImages    map[string]string
	unavailableImages []string
	taggedImageIDs    []string
	uninspectable     []string

	ensuredImages   []string
	pulledImages    []string
	removedImageIDs []string
}

func (f *fakeImageHost) EnsureImage(ctx context.Context, imageReference string) error {
	f.ensuredImages = append(f.ensuredImages, imageReference)

	if _, isLocal := f.localImages[imageReference]; isLocal {
		return nil
	}

	return f.PullImage(ctx, imageReference)
}

func (f *fakeImageHost) PullImage(_ context.Context, imageReference string) error {
	f.pulledImages = append(f.pulledImages, imageReference)

	if slices.Contains(f.unavailableImages, imageReference) {
		return errors.New("manifest unknown")
	}

	if f.localImages == nil {
		f.localImages = map[string]string{}
	}

	publishedImageID, isPublished := f.registryImages[imageReference]
	if !isPublished {
		publishedImageID = "published " + imageReference
	}

	f.localImages[imageReference] = publishedImageID

	return nil
}

func (f *fakeImageHost) GetImageID(_ context.Context, imageReference string) (string, bool, error) {
	if slices.Contains(f.uninspectable, imageReference) {
		return "", false, errors.New("inspect timed out")
	}

	imageID, isLocal := f.localImages[imageReference]

	return imageID, isLocal, nil
}

func (f *fakeImageHost) RemoveUntaggedImage(_ context.Context, imageID string) error {
	if slices.Contains(f.taggedImageIDs, imageID) {
		return ErrImageStillTagged
	}

	f.removedImageIDs = append(f.removedImageIDs, imageID)

	return nil
}

func TestEnsureJobImage(t *testing.T) {
	t.Parallel()

	ensure := func(t *testing.T, host *fakeImageHost, repository string, spawn SpawnRequest) (string, error) {
		t.Helper()

		return ensureWithRefresh(
			t,
			host,
			newVerificationImageRefresh(host, slog.New(slog.DiscardHandler)),
			repository,
			spawn,
		)
	}

	t.Run(
		"requests the pinned version when the host holds images of the major and an older version",
		func(t *testing.T) {
			t.Parallel()
			host := &fakeImageHost{localImages: map[string]string{
				"databasus/verification-postgres:18":   "image 18.6",
				"databasus/verification-postgres:18.6": "image 18.6",
			}}

			restoreImage, err := ensure(t, host, "databasus/verification-postgres", SpawnRequest{PgMajor: "18"})

			require.NoError(t, err)
			assert.Equal(t, "databasus/verification-postgres:18.7", restoreImage)
			assert.Equal(t, []string{"databasus/verification-postgres:18.7"}, host.ensuredImages)
			assert.Equal(t, []string{"databasus/verification-postgres:18.7"}, host.pulledImages)
		},
	)

	t.Run("requests the pinned version from a configured repository", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{}

		restoreImage, err := ensure(t, host, "example/pg", SpawnRequest{PgMajor: "17"})

		require.NoError(t, err)
		assert.Equal(t, "example/pg:17.12", restoreImage)
	})

	t.Run(
		"falls back to the official image of the same version when the bundled image is unavailable",
		func(t *testing.T) {
			t.Parallel()
			host := &fakeImageHost{unavailableImages: []string{"databasus/verification-postgres:18.7"}}

			restoreImage, err := ensure(t, host, "databasus/verification-postgres", SpawnRequest{PgMajor: "18"})

			require.NoError(t, err)
			assert.Equal(t, "postgres:18.7", restoreImage)
			assert.Equal(t, []string{"databasus/verification-postgres:18.7", "postgres:18.7"}, host.pulledImages)
			assert.Equal(t, []string{"postgres:18.7"}, host.ensuredImages)
		},
	)

	t.Run("falls back to the official image when a configured repository lacks the version tag", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{
			localImages:       map[string]string{"example/pg:18": "image 18"},
			unavailableImages: []string{"example/pg:18.7"},
		}

		restoreImage, err := ensure(t, host, "example/pg", SpawnRequest{PgMajor: "18"})

		require.NoError(t, err)
		assert.Equal(t, "postgres:18.7", restoreImage)
	})

	t.Run("fails without another image when the configured official repository lacks the version", func(t *testing.T) {
		t.Parallel()

		for _, officialRepository := range []string{"postgres", "library/postgres", "docker.io/library/postgres"} {
			host := &fakeImageHost{unavailableImages: []string{officialRepository + ":18.7"}}

			_, err := ensure(t, host, officialRepository, SpawnRequest{PgMajor: "18"})

			require.Error(t, err, officialRepository)
			assert.Equal(t, []string{officialRepository + ":18.7"}, host.ensuredImages, officialRepository)
			assert.Equal(t, []string{officialRepository + ":18.7"}, host.pulledImages, officialRepository)
		}
	})

	t.Run("uses the extension version image without fallback when the job uses TimescaleDB", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{unavailableImages: []string{"timescale/timescaledb:2.17.0-pg17"}}

		_, err := ensure(t, host, "databasus/verification-postgres", SpawnRequest{
			PgMajor:            "17",
			TimescaledbVersion: "2.17.0",
		})

		require.Error(t, err)
		assert.Equal(t, []string{"timescale/timescaledb:2.17.0-pg17"}, host.ensuredImages)
	})

	t.Run(
		"refreshes the image and removes the replaced one on first use when the host holds a copy",
		func(t *testing.T) {
			t.Parallel()
			host := &fakeImageHost{
				localImages:    map[string]string{"databasus/verification-postgres:18.7": "stale"},
				registryImages: map[string]string{"databasus/verification-postgres:18.7": "republished"},
			}

			restoreImage, err := ensure(t, host, "databasus/verification-postgres", SpawnRequest{PgMajor: "18"})

			require.NoError(t, err)
			assert.Equal(t, "databasus/verification-postgres:18.7", restoreImage)
			assert.Equal(t, []string{"databasus/verification-postgres:18.7"}, host.pulledImages)
			assert.Equal(t, "republished", host.localImages["databasus/verification-postgres:18.7"])
			assert.Equal(t, []string{"stale"}, host.removedImageIDs)
		},
	)

	t.Run("uses the local copy without another refresh on a later use in the same run", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{localImages: map[string]string{"databasus/verification-postgres:18.7": "stale"}}
		imageRefresh := newVerificationImageRefresh(host, slog.New(slog.DiscardHandler))

		for range 2 {
			_, err := ensureWithRefresh(
				t,
				host,
				imageRefresh,
				"databasus/verification-postgres",
				SpawnRequest{PgMajor: "18"},
			)
			require.NoError(t, err)
		}

		assert.Equal(t, []string{"databasus/verification-postgres:18.7"}, host.pulledImages)
	})

	t.Run("uses the local copy and logs one warning when the refresh fails", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{
			localImages:       map[string]string{"databasus/verification-postgres:18.7": "stale"},
			unavailableImages: []string{"databasus/verification-postgres:18.7"},
		}
		var logOutput bytes.Buffer
		imageRefresh := newVerificationImageRefresh(host, slog.New(slog.NewTextHandler(&logOutput, nil)))

		for range 2 {
			restoreImage, err := ensureWithRefresh(
				t, host, imageRefresh, "databasus/verification-postgres", SpawnRequest{PgMajor: "18"},
			)
			require.NoError(t, err)
			assert.Equal(t, "databasus/verification-postgres:18.7", restoreImage)
		}

		assert.Equal(t, []string{"databasus/verification-postgres:18.7"}, host.pulledImages)
		assert.Equal(t, 1, strings.Count(logOutput.String(), "level=WARN"))
		assert.Contains(t, logOutput.String(), "image=databasus/verification-postgres:18.7")
		assert.Contains(t, logOutput.String(), "manifest unknown")
	})

	t.Run("uses the local copy when neither the inspection nor the refresh succeeds", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{
			localImages:       map[string]string{"databasus/verification-postgres:18.7": "stale"},
			unavailableImages: []string{"databasus/verification-postgres:18.7"},
			uninspectable:     []string{"databasus/verification-postgres:18.7"},
		}

		restoreImage, err := ensure(t, host, "databasus/verification-postgres", SpawnRequest{PgMajor: "18"})

		require.NoError(t, err)
		assert.Equal(t, "databasus/verification-postgres:18.7", restoreImage)
		assert.Equal(t, []string{"databasus/verification-postgres:18.7"}, host.pulledImages)
	})

	t.Run("obtains the tag again on a later use when the refresh failed without a local copy", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{unavailableImages: []string{"databasus/verification-postgres:18.7"}}
		imageRefresh := newVerificationImageRefresh(host, slog.New(slog.DiscardHandler))

		for range 2 {
			restoreImage, err := ensureWithRefresh(
				t, host, imageRefresh, "databasus/verification-postgres", SpawnRequest{PgMajor: "18"},
			)
			require.NoError(t, err)
			assert.Equal(t, "postgres:18.7", restoreImage)
		}

		assert.Equal(t, []string{
			"databasus/verification-postgres:18.7", "postgres:18.7",
			"databasus/verification-postgres:18.7",
		}, host.pulledImages)
	})

	t.Run("keeps a replaced image that another tag points to and logs a warning", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{
			localImages:    map[string]string{"databasus/verification-postgres:18.7": "stale"},
			registryImages: map[string]string{"databasus/verification-postgres:18.7": "republished"},
			taggedImageIDs: []string{"stale"},
		}
		var logOutput bytes.Buffer
		imageRefresh := newVerificationImageRefresh(host, slog.New(slog.NewTextHandler(&logOutput, nil)))

		restoreImage, err := ensureWithRefresh(
			t, host, imageRefresh, "databasus/verification-postgres", SpawnRequest{PgMajor: "18"},
		)

		require.NoError(t, err)
		assert.Equal(t, "databasus/verification-postgres:18.7", restoreImage)
		assert.Empty(t, host.removedImageIDs)
		assert.Contains(t, logOutput.String(), "level=WARN")
		assert.Contains(t, logOutput.String(), "replaced_image_id=stale")
	})

	t.Run("removes nothing when the refreshed tag still points to the same image", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{
			localImages:    map[string]string{"databasus/verification-postgres:18.7": "current"},
			registryImages: map[string]string{"databasus/verification-postgres:18.7": "current"},
		}

		_, err := ensure(t, host, "databasus/verification-postgres", SpawnRequest{PgMajor: "18"})

		require.NoError(t, err)
		assert.Equal(t, []string{"databasus/verification-postgres:18.7"}, host.pulledImages)
		assert.Empty(t, host.removedImageIDs)
	})

	t.Run("does not refresh a local image of the configured official repository", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{localImages: map[string]string{"postgres:18.7": "official"}}

		restoreImage, err := ensure(t, host, "postgres", SpawnRequest{PgMajor: "18"})

		require.NoError(t, err)
		assert.Equal(t, "postgres:18.7", restoreImage)
		assert.Empty(t, host.pulledImages)
	})

	t.Run("does not refresh a local TimescaleDB image", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{localImages: map[string]string{"timescale/timescaledb:2.17.0-pg17": "timescale"}}

		_, err := ensure(t, host, "databasus/verification-postgres", SpawnRequest{
			PgMajor:            "17",
			TimescaledbVersion: "2.17.0",
		})

		require.NoError(t, err)
		assert.Empty(t, host.pulledImages)
	})

	t.Run("does not refresh a local official image it falls back to", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{
			localImages:       map[string]string{"postgres:18.7": "official"},
			unavailableImages: []string{"databasus/verification-postgres:18.7"},
		}

		restoreImage, err := ensure(t, host, "databasus/verification-postgres", SpawnRequest{PgMajor: "18"})

		require.NoError(t, err)
		assert.Equal(t, "postgres:18.7", restoreImage)
		assert.Equal(t, []string{"databasus/verification-postgres:18.7"}, host.pulledImages)
	})

	t.Run("fails before pulling when the major has no pinned version", func(t *testing.T) {
		t.Parallel()
		host := &fakeImageHost{}

		_, err := ensure(t, host, "databasus/verification-postgres", SpawnRequest{PgMajor: "16"})

		require.Error(t, err)
		assert.Empty(t, host.ensuredImages)
	})
}

func ensureWithRefresh(
	t *testing.T,
	host *fakeImageHost,
	imageRefresh *verificationImageRefresh,
	repository string,
	spawn SpawnRequest,
) (string, error) {
	t.Helper()

	return ensureJobImage(t.Context(), host, imageRefresh, jobImageRequest{
		spawn:           spawn,
		engineImageRepo: repository,
		pinnedVersions:  newTestPinnedVersions(t),
	}, slog.New(slog.DiscardHandler))
}
