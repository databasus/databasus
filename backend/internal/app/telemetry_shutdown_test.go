package app

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/engines/clienttools"
	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/lib/testdb"
	"databasus-backend/internal/lib/testwait"
)

func TestTelemetryShutdown(t *testing.T) {
	t.Run("cancels delivery and starts no further sends when the application stops", func(t *testing.T) {
		started := make(chan struct{}, 1)
		canceled := make(chan struct{}, 1)
		release := make(chan struct{})
		var attempts atomic.Int64
		receiver := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
			_, _ = io.Copy(io.Discard, request.Body)
			attempts.Add(1)
			started <- struct{}{}
			select {
			case <-request.Context().Done():
				canceled <- struct{}{}
			case <-release:
			}
		}))
		t.Cleanup(receiver.Close)
		defer close(release)

		environment := newTestEnvironment(t, testdb.Open(t))
		manualClock := clock.NewManual(time.Now().UTC())
		environment.Clock = manualClock
		environment.Config.IsDisableAnonymousTelemetry = false
		environment.Config.TelemetryInstancePath = filepath.Join(t.TempDir(), "instance.json")
		environment.ExternalEndpoints.TelemetryReceiverURL = receiver.URL
		application, err := New(t.Context(), environment)
		require.NoError(t, err)
		t.Cleanup(application.Close)
		application.clientToolsChecker = clienttools.NewChecker(nil)
		require.NoError(t, application.RunJobPass(t.Context(), "telemetry_ping"))
		manualClock.Advance(time.Minute)

		serveContext, stop := context.WithCancel(t.Context())
		serveErrors := make(chan error, 1)
		serveDone := make(chan struct{})
		go func() {
			_, err := application.Serve(serveContext, "127.0.0.1:0")
			serveErrors <- err
			close(serveDone)
		}()
		t.Cleanup(func() {
			stop()
			select {
			case <-serveDone:
			case <-time.After(testwait.DefaultLimit):
				t.Error("application did not finish shutdown")
			}
		})
		select {
		case <-started:
		case <-time.After(testwait.DefaultLimit):
			t.Fatal("telemetry delivery did not start")
		}
		stop()

		select {
		case err := <-serveErrors:
			require.NoError(t, err)
		case <-time.After(testwait.DefaultLimit):
			t.Fatal("application did not stop during telemetry delivery")
		}

		waitContext, cancelWait := context.WithTimeout(t.Context(), testwait.DefaultLimit)
		defer cancelWait()
		require.NoError(t, application.runner.Wait(waitContext))
		select {
		case <-canceled:
		case <-time.After(time.Second):
			t.Fatal("receiver did not observe delivery cancellation")
		}

		hasTelemetrySnapshot := false
		for _, job := range application.runner.GetSnapshots() {
			if job.Name == "telemetry_ping" {
				hasTelemetrySnapshot = true
				assert.False(t, job.IsRunning)
				assert.Equal(t, background.PassCanceled, job.LastOutcome)
				require.ErrorIs(t, job.LastError, context.Canceled)
			}
		}
		assert.True(t, hasTelemetrySnapshot)
		manualClock.Advance(48 * time.Hour)
		assert.Zero(t, application.backgroundGroup.GetRunningCount())
		assert.Equal(t, int64(1), attempts.Load())
	})
}

func TestDesktopTelemetry(t *testing.T) {
	for _, scenario := range []struct {
		name, file, process  string
		isDisabled, isServer bool
	}{
		{"sends to the receiver without an opt-out", "", "", false, false},
		{"keeps other jobs running with the process opt-out", "", "true", true, false},
		{"leaves the identifier untouched with the profile opt-out", "true", "false", true, false},
		{"keeps reports off when the profile setting is invalid", "invalid", "", true, false},
		{"leaves the server identifier untouched with the process opt-out", "", "true", true, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			profile := t.TempDir()
			t.Setenv("IS_DISABLE_ANONYMOUS_TELEMETRY", scenario.process)
			if scenario.file != "" {
				optOut := []byte("IS_DISABLE_ANONYMOUS_TELEMETRY=" + scenario.file)
				require.NoError(t, os.WriteFile(filepath.Join(profile, ".env"), optOut, 0o600))
			}
			var environment *Environment
			if scenario.isServer {
				environment = newTestEnvironment(t, testdb.Open(t))
				environment.Config.TelemetryInstancePath = filepath.Join(profile, "instance.json")
			} else {
				environment = loadTestDesktop(t, profile)
			}
			var records bytes.Buffer
			environment.Logging = logging.NewWithSinks(slog.NewJSONHandler(&records, nil))

			var requests atomic.Int64
			receiver := httptest.NewServer(
				http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) { requests.Add(1) }),
			)
			t.Cleanup(receiver.Close)
			environment.ExternalEndpoints.TelemetryReceiverURL = receiver.URL
			manual := clock.NewManual(time.Now().UTC())
			environment.Clock = manual
			application, err := New(t.Context(), environment)
			require.NoError(t, err)
			t.Cleanup(application.Close)
			if scenario.isDisabled {
				require.NoError(
					t,
					application.db.Exec("ALTER TABLE instancebackups_configs RENAME TO inaccessible_settings").Error,
				)
				require.NoError(t, application.db.Exec("ALTER TABLE storages RENAME TO inaccessible_storages").Error)
			}
			application.clientToolsChecker = clienttools.NewChecker(nil)
			require.NoError(t, application.RunJobPass(t.Context(), "telemetry_ping"))
			manual.Advance(time.Minute)
			require.NoError(t, application.RunJobPass(t.Context(), "telemetry_ping"))
			require.NoError(t, application.RunJobPass(t.Context(), "audit_events_cleanup"))
			response, err := newHealthClient(t, application).GetInstanceHealthWithResponse(t.Context())
			require.NoError(t, err)
			require.NotNil(t, response.JSON200, string(response.Body))
			if !scenario.isDisabled {
				require.Positive(t, requests.Load())
				return
			}
			require.Zero(t, requests.Load())
			require.NoFileExists(t, environment.Config.TelemetryInstancePath)
			identity := environment.Config.TelemetryInstancePath
			require.NoError(
				t,
				os.WriteFile(identity, []byte(`{"instanceID":"existing","installedAt":"2025-01-01"}`), 0o600),
			)
			requireUntouched := checkIdentityAccess(t, identity)
			manual.Advance(48 * time.Hour)
			require.NoError(t, application.RunJobPass(t.Context(), "telemetry_ping"))
			requireUntouched()
			require.NotContains(t, records.String(), "failed to read telemetry instance file")
			require.Zero(t, requests.Load())
		})
	}
}
