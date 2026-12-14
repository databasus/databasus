//go:build linux

package containers

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
)

// fixtureImage is a locally built image whose Dockerfile under testdata/<Fixture> takes the pinned
// PostgreSQL base image as its POSTGRES_IMAGE build argument.
type fixtureImage struct {
	Fixture       string
	Repository    string
	PostgresImage string
}

// buildFixtureImage builds the image once at a time across every test process on the machine.
// Parallel tests and their child processes share one tag, and concurrent builds of that tag fail with
// AlreadyExists while a cold build can run for minutes. The kernel releases the flock when a holder
// dies, so a killed child cannot leave it held.
func buildFixtureImage(t *testing.T, spec fixtureImage) string {
	t.Helper()

	lock := lockFixtureImage(t, spec)
	defer func() { require.NoError(t, lock.Close()) }()
	tag := restoreTargetTag(spec.PostgresImage)
	baseImage := GetPinnedImage(t, spec.PostgresImage)
	provider, err := testcontainers.NewDockerProvider()
	require.NoError(t, err)
	defer func() { _ = provider.Close() }()

	buildStartedAt := time.Now()
	image, err := provider.BuildImage(t.Context(), &testcontainers.ContainerRequest{
		Context:   getFixtureDirectory(t, spec.Fixture),
		Repo:      spec.Repository,
		Tag:       tag,
		KeepImage: true,
		BuildArgs: map[string]*string{"POSTGRES_IMAGE": &baseImage},
	})
	require.NoError(t, err, "build %s image %s", spec.Fixture, tag)
	t.Logf("%s image %s built after %s", spec.Fixture, image, time.Since(buildStartedAt))

	return image
}

func lockFixtureImage(t *testing.T, spec fixtureImage) *os.File {
	t.Helper()
	cacheDirectory, err := os.UserCacheDir()
	require.NoError(t, err)
	lockDirectory := filepath.Join(cacheDirectory, "databasus-tests")
	require.NoError(t, os.MkdirAll(lockDirectory, 0o700))
	tag := restoreTargetTag(spec.PostgresImage)
	lockFile, err := os.OpenFile(
		filepath.Join(lockDirectory, spec.Repository+"-"+tag+".lock"),
		os.O_CREATE|os.O_RDWR,
		0o600,
	)
	require.NoError(t, err)

	waitStartedAt := time.Now()
	if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX); err != nil {
		_ = lockFile.Close()
		t.Fatal(err)
	}
	t.Logf("%s image %s lock acquired after %s", spec.Fixture, tag, time.Since(waitStartedAt))

	return lockFile
}
