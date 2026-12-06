package e2e_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
)

// anonymousRegistryAuth is the base64 form of the empty credential set "{}"; the daemon wants the
// header even for a registry without authentication.
const anonymousRegistryAuth = "e30="

// prepareRepublishedVerificationImage reproduces a host that holds a stale copy of a republished
// tag: the registry serves publishedImage under the pinned tag of major, while the host's tag points
// to staleImage. A push sends a local reference, so the published image is pushed first and the
// stale image is tagged over the same reference afterwards. The stale image then loses its own tag,
// as a copy pulled by an earlier agent has only the pinned one, so the refresh can remove it. It
// returns the repository and the stale image's ID.
func prepareRepublishedVerificationImage(
	t *testing.T,
	engine *client.Client,
	publishedImage string,
	staleImage string,
	major string,
) (string, string) {
	t.Helper()

	repository := containers.StartImageRegistry(t) + "/verification-postgres"
	reference := repository + ":" + getPinnedPostgresVersion(t, major)

	tagImage(t, engine, publishedImage, reference)
	pushImage(t, engine, reference)
	tagImage(t, engine, staleImage, reference)

	staleImageID := getImageID(t, engine, staleImage)
	require.Equal(t, staleImageID, getImageID(t, engine, reference))
	require.NotEqual(t, getImageID(t, engine, publishedImage), getImageID(t, engine, reference))

	_, err := engine.ImageRemove(t.Context(), staleImage, client.ImageRemoveOptions{Force: false})
	require.NoError(t, err)
	removeImageOnCleanup(t, engine, staleImageID)

	return repository, staleImageID
}

func pushImage(t *testing.T, engine *client.Client, reference string) {
	t.Helper()

	push, err := engine.ImagePush(t.Context(), reference, client.ImagePushOptions{RegistryAuth: anonymousRegistryAuth})
	require.NoError(t, err)
	require.NoError(t, push.Wait(t.Context()))
}

func getImageID(t *testing.T, engine *client.Client, image string) string {
	t.Helper()

	inspected, err := engine.ImageInspect(t.Context(), image)
	require.NoError(t, err)

	return inspected.ID
}

// buildImageWithoutVectorchord builds an image of its own on top of the official base of major, so
// the stale copy the agent replaces and removes is never an image other runs on the daemon share.
func buildImageWithoutVectorchord(t *testing.T, engine *client.Client, major string) string {
	t.Helper()

	contextDirectory := t.TempDir()
	recipe := "FROM " + containers.GetPinnedImage(
		t,
		"postgres:"+major,
	) + "\nLABEL databasus.test.stale-image=" + uuid.NewString() + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(contextDirectory, "Dockerfile"), []byte(recipe), 0o600))

	image := newVerificationImageRepository() + ":stale"
	build := exec.CommandContext(t.Context(), "docker", "buildx", "build", "--load", "--tag", image, contextDirectory)
	output, err := build.CombinedOutput()
	require.NoError(t, err, string(output))
	removeImageOnCleanup(t, engine, image)

	return image
}
