package container

import (
	"context"
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/agent/containerexec"
)

// fakePhysicalImageHost answers like Docker with a registry: EnsureImage keeps a local image as it
// is, and PullImage replaces the local copy with the registry's, so zstd appears only when the
// registry's image has it.
type fakePhysicalImageHost struct {
	unavailableImages   []string
	localImagesWithZstd map[string]bool
	registryHasZstd     map[string]bool

	log               []string
	startedContainers []*fakeIdleContainer
}

type fakeIdleContainer struct {
	hasZstd      bool
	isTerminated bool
}

func (c *fakeIdleContainer) Exec(context.Context, []string, io.Reader, []string) (containerexec.Result, error) {
	if c.hasZstd {
		return containerexec.Result{ExitCode: 0, Stdout: "zstd v1.5.7"}, nil
	}

	return containerexec.Result{ExitCode: 127, Stderr: "exec: \"zstd\": executable file not found in $PATH"}, nil
}

func (c *fakeIdleContainer) Terminate(context.Context) error {
	c.isTerminated = true

	return nil
}

func (f *fakePhysicalImageHost) EnsureImage(ctx context.Context, image string) error {
	f.log = append(f.log, "ensure "+image)
	if _, isLocal := f.localImagesWithZstd[image]; isLocal {
		return nil
	}

	return f.PullImage(ctx, image)
}

func (f *fakePhysicalImageHost) PullImage(_ context.Context, image string) error {
	f.log = append(f.log, "pull "+image)
	if slices.Contains(f.unavailableImages, image) {
		return errors.New("manifest unknown")
	}

	if f.localImagesWithZstd == nil {
		f.localImagesWithZstd = map[string]bool{}
	}

	f.localImagesWithZstd[image] = f.registryHasZstd[image]

	return nil
}

func (f *fakePhysicalImageHost) StartIdleContainer(_ context.Context, image string) (*fakeIdleContainer, error) {
	f.log = append(f.log, "start "+image)
	idleContainer := &fakeIdleContainer{hasZstd: f.localImagesWithZstd[image]}
	f.startedContainers = append(f.startedContainers, idleContainer)

	return idleContainer, nil
}

func TestStartPhysicalContainer(t *testing.T) {
	t.Parallel()

	const image = "databasus/verification-postgres:17.12"

	physicalImage := func(t *testing.T, repository string) (string, error) {
		t.Helper()

		return physicalImageForJob(jobImageRequest{
			spawn:           SpawnRequest{PgMajor: "17", IsPhysical: true},
			engineImageRepo: repository,
			pinnedVersions:  newTestPinnedVersions(t),
		})
	}

	t.Run("starts without pulling again when the local image has zstd", func(t *testing.T) {
		t.Parallel()
		host := &fakePhysicalImageHost{localImagesWithZstd: map[string]bool{image: true}}

		startedContainer, err := startPhysicalContainer(t.Context(), host, image)

		require.NoError(t, err)
		assert.Equal(t, []string{"ensure " + image, "start " + image}, host.log)
		assert.False(t, startedContainer.isTerminated)
	})

	t.Run("pulls the image again and starts a new container when the local copy has no zstd", func(t *testing.T) {
		t.Parallel()
		host := &fakePhysicalImageHost{
			localImagesWithZstd: map[string]bool{image: false},
			registryHasZstd:     map[string]bool{image: true},
		}

		startedContainer, err := startPhysicalContainer(t.Context(), host, image)

		require.NoError(t, err)
		assert.Equal(t, []string{"ensure " + image, "start " + image, "pull " + image, "start " + image}, host.log)
		require.Len(t, host.startedContainers, 2)
		assert.True(t, host.startedContainers[0].isTerminated)
		assert.Same(t, host.startedContainers[1], startedContainer)
		assert.False(t, startedContainer.isTerminated)
	})

	t.Run("fails naming the image and zstd when the pulled image has no zstd either", func(t *testing.T) {
		t.Parallel()
		host := &fakePhysicalImageHost{
			localImagesWithZstd: map[string]bool{image: false},
			registryHasZstd:     map[string]bool{image: false},
		}

		_, err := startPhysicalContainer(t.Context(), host, image)

		require.Error(t, err)
		assert.Contains(t, err.Error(), image)
		assert.Contains(t, err.Error(), "has no zstd")
		assert.Equal(t, []string{"ensure " + image, "start " + image, "pull " + image, "start " + image}, host.log)
		for _, startedContainer := range host.startedContainers {
			assert.True(t, startedContainer.isTerminated)
		}
	})

	t.Run("fails naming the image without trying the official image when the image is unavailable",
		func(t *testing.T) {
			t.Parallel()
			host := &fakePhysicalImageHost{unavailableImages: []string{image}}

			_, err := startPhysicalContainer(t.Context(), host, image)

			require.Error(t, err)
			assert.Contains(t, err.Error(), image+" is unavailable")
			assert.Equal(t, []string{"ensure " + image, "pull " + image}, host.log)
		})

	t.Run("refuses the official image naming it and the missing zstd when that repository is configured",
		func(t *testing.T) {
			t.Parallel()

			for _, officialRepository := range []string{"postgres", "library/postgres", "docker.io/library/postgres"} {
				_, err := physicalImage(t, officialRepository)

				require.Error(t, err, officialRepository)
				assert.Contains(t, err.Error(), officialRepository+":17.12", officialRepository)
				assert.Contains(t, err.Error(), "no zstd", officialRepository)
			}
		})

	t.Run("names the pinned version of the configured repository for a physical restore", func(t *testing.T) {
		t.Parallel()

		restoreImage, err := physicalImage(t, "databasus/verification-postgres")

		require.NoError(t, err)
		assert.Equal(t, image, restoreImage)
	})
}
