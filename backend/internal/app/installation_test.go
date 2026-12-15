package app

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"

	contract "databasus-backend/api"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/testdb"
)

func TestInstallationType(t *testing.T) {
	architecture := map[string]string{"amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	const invalid = "marker-only.invalid"
	databaseDsn := testdb.Open(t)
	for _, scenario := range []struct {
		marker, mode, method string
	}{{invalid, "server", "docker"}, {"helm", "server", "helm"}, {"", "desktop", "dev"}} {
		t.Run(scenario.method, func(t *testing.T) {
			t.Setenv("DATABASUS_INSTALLATION_METHOD", scenario.marker)
			path := filepath.Join(t.TempDir(), "startup.log")
			output, err := os.Create(path)
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, output.Close()) })
			stdout, stderr := os.Stdout, os.Stderr
			os.Stdout, os.Stderr = output, output
			defer func() { os.Stdout, os.Stderr = stdout, stderr }()
			var environment *Environment
			if scenario.mode == "desktop" {
				environment = loadTestDesktop(t, t.TempDir())
			} else {
				environment = newTestEnvironment(t, databaseDsn)
			}
			environment.Config.IsDisableAnonymousTelemetry = scenario.mode == "desktop"
			manual := clock.NewManual(time.Now().UTC())
			environment.Clock = manual
			reports := make(chan []byte, 1)
			receiver := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				body, err := io.ReadAll(request.Body)
				if err != nil {
					writer.WriteHeader(http.StatusBadRequest)
					return
				}
				reports <- body
				writer.WriteHeader(http.StatusAccepted)
			}))
			t.Cleanup(receiver.Close)
			environment.ExternalEndpoints.TelemetryReceiverURL = receiver.URL

			application, err := New(t.Context(), environment)
			require.NoError(t, err)
			t.Cleanup(application.Close)
			require.NoError(t, application.RunJobPass(t.Context(), "telemetry_ping"))
			manual.Advance(time.Minute)
			require.NoError(t, application.RunJobPass(t.Context(), "telemetry_ping"))
			installationType := scenario.mode + "-" + architecture + "-" + scenario.method
			if environment.Config.IsDisableAnonymousTelemetry {
				require.Empty(t, reports)
			} else {
				require.Len(t, reports, 1)
				body := <-reports
				require.NotContains(t, string(body), invalid)
				var report map[string]any
				require.NoError(t, json.Unmarshal(body, &report))
				require.Equal(t, installationType, report["installationType"])
				require.Equal(t, runtime.GOOS, report["os"])
				require.Equal(t, runtime.GOARCH, report["arch"])
			}

			handler, err := application.NewHandler()
			require.NoError(t, err)
			server := httptest.NewServer(handler)
			t.Cleanup(server.Close)

			client := apiclient.New(t, server.URL)
			options, err := client.GetSignInOptionsWithResponse(t.Context())
			require.NoError(t, err)
			require.NotNil(t, options.JSON200, string(options.Body))
			require.Equal(t, installationType, options.JSON200.InstallationType)
			publicFields, err := json.Marshal(
				map[string]any{
					"installationType":   installationType,
					"hasAnyUser":         options.JSON200.HasAnyUser,
					"isRegistrationOpen": options.JSON200.IsRegistrationOpen,
				},
			)
			require.NoError(t, err)
			require.JSONEq(t, string(publicFields), string(options.Body))
			const email = "installation@example.com"
			if !options.JSON200.HasAnyUser {
				signUp(t, client, email)
			}
			session := signInConsoleSession(t, server.URL, email)
			settings, err := session.client.GetInstanceSettingsWithResponse(t.Context())
			require.NoError(t, err)
			require.NotNil(t, settings.JSON200, string(settings.Body))
			require.Equal(t, installationType, settings.JSON200.InstallationType)
			diagnostics, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Contains(t, string(diagnostics), "environment variables loaded")
			for _, output := range []string{string(options.Body), string(settings.Body), string(diagnostics)} {
				require.NotContains(t, output, invalid)
			}
		})
	}
}

func TestInstallationTypeContract(t *testing.T) {
	t.Parallel()
	document, err := openapi3.NewLoader().LoadFromData(contract.OpenAPI)
	require.NoError(t, err)

	for _, response := range []string{"SignInOptions", "InstanceSettings"} {
		t.Run("accepts supported package labels and rejects arm64 pacman in "+response, func(t *testing.T) {
			t.Parallel()
			schema := document.Components.Schemas[response].Value.Properties["installationType"].Value
			for _, label := range []string{
				"desktop-x64-windows", "desktop-x64-pacman",
				"desktop-x64-deb", "desktop-arm64-deb",
				"desktop-x64-rpm", "desktop-arm64-rpm",
			} {
				require.NoError(t, schema.VisitJSON(label), label)
			}
			require.Error(t, schema.VisitJSON("desktop-arm64-pacman"))
		})
	}
}
