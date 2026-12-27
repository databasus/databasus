package upgrade

import (
	"context"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	contract "databasus-backend/api"
	containers "databasus-backend/internal/lib/testcontainers"
)

func checkImageDefaults(t *testing.T) {
	t.Helper()
	t.Parallel()
	t.Run("without an architecture variable", func(t *testing.T) { t.Parallel(); checkInstallation(t, false) })
	t.Run("ignores an architecture override", func(t *testing.T) { t.Parallel(); checkInstallation(t, true) })
}

func checkInstallation(t *testing.T, hasOverride bool) {
	t.Helper()
	variables := []string{"IS_DISABLE_ANONYMOUS_TELEMETRY=true"}
	if hasOverride {
		variables = append(variables, "CONTAINER_ARCH=invalid")
	}
	_, image := getUpgradeImages(t)
	docker, err := newDockerHost()
	require.NoError(t, err)
	t.Cleanup(docker.Close)
	resources, err := newUpgradeResources()
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), cleanupTimeout)
		defer cancel()
		require.NoError(t, docker.removeResources(ctx, resources))
	})
	ctx := t.Context()
	require.NoError(t, docker.CreateNetwork(ctx, resources.networkName))
	require.NoError(t, docker.CreateVolume(ctx, resources.volumeName))
	name := resources.currentContainerName
	api, err := startInstance(
		t,
		docker,
		containers.RunSpec{
			Name:          name,
			Image:         image,
			Env:           variables,
			NetworkName:   resources.networkName,
			NetworkAlias:  name,
			Mount:         resources.volumeName + ":" + instanceDataPath,
			PublishedPort: instancePublishedPort,
		},
	)
	require.NoError(t, err)
	logs, err := docker.GetLogs(ctx, name)
	require.NoError(t, err)
	for _, message := range []string{"no .env file found", "level=INFO", "client tools verified", "db=postgresql", "version=17"} {
		require.Contains(t, logs, message)
	}
	file, err := docker.ReadFileFromContainer(ctx, name, "/databasus-data/databasus.log")
	require.NoError(t, err)
	require.Contains(t, string(file), `"level":"INFO"`)
	require.Contains(t, string(file), "client tools verified")

	document, err := docker.ReadFileFromContainer(ctx, name, "/app/openapi.yaml")
	require.NoError(t, err)

	require.Equal(t, contract.OpenAPI, document)

	runtimeFile, err := docker.ReadFileFromContainer(ctx, name, "/app/ui/build/runtime-config.js")
	require.NoError(t, err)
	require.NotContains(t, string(runtimeFile), "CONTAINER_ARCH")
	if !hasOverride {
		_, err := docker.Execute(ctx, name, []string{"sh", "-c", `test -z "${CONTAINER_ARCH+x}"`})
		require.NoError(t, err)
	}
	for _, setting := range []string{"GITHUB_CLIENT_ID: ''", "GOOGLE_CLIENT_ID: ''", "IS_EMAIL_CONFIGURED: 'false'", "CLOUDFLARE_TURNSTILE_SITE_KEY: ''"} {
		require.Contains(t, string(runtimeFile), setting)
	}
	require.NoError(
		t,
		api.post(
			ctx,
			"/users",
			map[string]string{"email": accountEmail, "password": accountPassword, "name": accountName},
			nil,
		),
	)
	var settings struct {
		InstallationType  string `json:"installationType"`
		IsEmailConfigured *bool  `json:"isEmailConfigured"`
	}
	require.NoError(t, api.get(ctx, "/instance-settings", &settings))
	require.NotNil(t, settings.IsEmailConfigured)
	require.False(t, *settings.IsEmailConfigured)
	architecture := map[string]string{"amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	require.Equal(t, "server-"+architecture+"-docker", settings.InstallationType)
	mode, err := docker.Execute(ctx, name, []string{"printenv", "DATABASUS_INSTALLATION"})
	require.NoError(t, err)
	require.Contains(t, mode, "docker")
	requireImageAdmins(t, docker, name)
}

func requireImageAdmins(t *testing.T, docker *dockerHost, name string) {
	t.Helper()
	admins, err := docker.Execute(t.Context(), name, []string{"databasus", "--list-admins"})
	require.NoError(t, err)
	require.Contains(t, admins, accountEmail)
}
