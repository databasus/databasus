package app

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	contract "databasus-backend/api"
	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/config"
	"databasus-backend/internal/lib/httpserver"
	"databasus-backend/internal/lib/testdb"
	"databasus-backend/internal/lib/testfiles"
	"databasus-backend/internal/lib/testwait"
	"databasus-backend/internal/modules/notifiers"
)

func loadTestDesktop(t *testing.T, profile string) *Environment {
	t.Helper()
	settings := []byte(`{"postgresPort":5438,"backendPort":4105,"postgresPassword":"test"}`)
	require.NoError(t, os.WriteFile(filepath.Join(profile, "desktop.json"), settings, 0o600))
	spec := config.LoadSpec{DesktopProfile: profile, IsDatabaseRequired: true}
	environment, err := LoadEnvironment(t.Context(), spec)
	require.NoError(t, err)
	logging := environment.Logging
	t.Cleanup(func() { _ = logging.Shutdown(context.WithoutCancel(t.Context())) })
	environment.Config.DatabaseDsn = testdb.Open(t)
	return environment
}

func TestServe(t *testing.T) {
	for _, scenario := range []struct {
		name         string
		isUnreadable bool
	}{
		{"logs the unreadable folder and starts when listing temporary files fails", true},
		{"continues the startup sweep when an earlier removal fails", false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			folder := t.TempDir()
			blocked := filepath.Join(folder, "a")
			require.NoError(t, os.Mkdir(blocked, 0o700))
			old := filepath.Join(blocked, "archive")
			other := filepath.Join(folder, "z")
			require.NoError(t, os.WriteFile(old, nil, 0o600))
			require.NoError(t, os.WriteFile(other, nil, 0o600))
			var restore func()
			if scenario.isUnreadable {
				restore = testfiles.RefuseRead(t, folder)
			} else {
				restore = testfiles.RefuseRemoval(t, old)
			}
			first := newTestApp(t)
			first.environment.Config.TempFolder = folder
			var logs bytes.Buffer
			address, stop, finished := serveWithLogs(t, first, &logs)
			restore()
			if scenario.isUnreadable {
				assert.FileExists(t, other)
			} else {
				assert.NoFileExists(t, other)
			}
			requireStatus(t, "http://"+address+"/api/v1/system/version", http.StatusOK)
			assert.FileExists(t, old)
			stop()
			require.NoError(t, <-finished)
			var cleanupError string
			records := json.NewDecoder(&logs)
			for records.More() {
				var record struct {
					Message string `json:"msg"`
					Error   string `json:"error"`
				}
				require.NoError(t, records.Decode(&record))
				if record.Message == "failed to clean temp folder" {
					cleanupError = record.Error
				}
			}
			assert.Contains(t, cleanupError, folder)
			next := newTestApp(t)
			next.environment.Config.TempFolder = folder
			_, stop, finished = serveTestApp(t, next)
			assert.NoFileExists(t, old)
			assert.NoFileExists(t, other)
			stop()
			require.NoError(t, <-finished)
		})
	}
	t.Run("reports a failed cleanup and still starts serving", func(t *testing.T) {
		profile := t.TempDir()
		data := filepath.Join(profile, "databasus-data")
		require.NoError(t, os.Mkdir(data, 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(data, "temp"), nil, 0o600))
		t.Setenv("IS_DISABLE_ANONYMOUS_TELEMETRY", "true")
		environment := loadTestDesktop(t, profile)
		application, err := New(t.Context(), environment)
		require.NoError(t, err)
		t.Cleanup(application.Close)

		var output bytes.Buffer
		address, stop, errors := serveWithLogs(t, application, &output)
		requireStatus(t, "http://"+address+"/api/v1/system/version", http.StatusOK)
		stop()
		require.NoError(t, <-errors)

		require.Contains(t, output.String(), "failed to clean temp folder")
	})

	t.Run("answers requests until its context ends and then stops every loop in time", func(t *testing.T) {
		testApp := newTestApp(t)
		address, stopServing, serveErrors := serveTestApp(t, testApp)

		requireStatus(t, "http://"+address+"/api/v1/system/version", http.StatusOK)
		requireStatus(t, "http://"+address+"/api/v1/no-such-route", http.StatusNotFound)

		stopServing()
		stoppedAt := time.Now()

		select {
		case err := <-serveErrors:
			require.NoError(t, err)
		case <-time.After(10 * time.Second):
			t.Fatal("Serve did not return after its context ended")
		}

		assert.Less(t, time.Since(stoppedAt), 8*time.Second)
		assert.Zero(t, testApp.backgroundGroup.GetRunningCount())
	})

	t.Run("returns after the running job pass ends when its context ends", func(t *testing.T) {
		testApp := newTestApp(t)
		var isPassStarted, isPassFinished atomic.Bool
		testApp.runner = background.NewRunner(
			background.RunnerDeps{Logger: testApp.logger, Clock: testApp.environment.Clock},
			background.Job{
				Name:     "slow_cleanup",
				Interval: time.Hour,
				Run: func(ctx context.Context, _ time.Time) error {
					isPassStarted.Store(true)
					<-ctx.Done()
					<-time.After(200 * time.Millisecond)
					isPassFinished.Store(true)

					return nil
				},
			},
		)
		serveCtx, stopServing := context.WithCancel(t.Context())
		serveErrors := make(chan error, 1)

		go func() {
			_, err := testApp.Serve(serveCtx, "127.0.0.1:0")
			serveErrors <- err
		}()

		testwait.Until(t, "the job pass to start", func(context.Context) error {
			if !isPassStarted.Load() {
				return errors.New("the pass has not started")
			}

			return nil
		})

		stopServing()

		require.NoError(t, <-serveErrors)
		assert.True(t, isPassFinished.Load())
	})

	t.Run("lets a delivery in progress finish and record its outcome before it returns", func(t *testing.T) {
		testApp := newTestApp(t)
		var deliveredRequestCount atomic.Int64
		slowWebhook := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
			<-time.After(2 * time.Second)
			deliveredRequestCount.Add(1)
			writer.WriteHeader(http.StatusOK)
		}))
		t.Cleanup(slowWebhook.Close)
		notifierID := insertWebhookNotifier(t, testApp, slowWebhook.URL)
		address, stopServing, serveErrors := serveTestApp(t, testApp)

		requireStatus(t, "http://"+address+"/api/v1/system/version", http.StatusOK)
		testApp.Notify(t.Context(), []uuid.UUID{notifierID}, notifiers.Notification{
			Category: notifiers.CategoryBackupFailed,
			Heading:  "Backup failed",
			Message:  "The disk of the storage is full",
		})
		stopServing()

		require.NoError(t, <-serveErrors)
		assert.Equal(t, int64(1), deliveredRequestCount.Load())
		var lastSendError sql.NullString
		require.NoError(t, testApp.db.Raw("SELECT last_send_error FROM notifiers WHERE id = ?", notifierID).
			Row().Scan(&lastSendError))
		assert.False(t, lastSendError.Valid, lastSendError.String)
	})

	t.Run("returns an error before any loop starts when the port is busy", func(t *testing.T) {
		testApp := newTestApp(t)

		var listenConfig net.ListenConfig
		busyListener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
		require.NoError(t, err)
		t.Cleanup(func() { _ = busyListener.Close() })

		_, err = testApp.Serve(t.Context(), busyListener.Addr().String())

		require.Error(t, err)
		assert.Nil(t, testApp.backgroundGroup)
	})
}

func TestRouter(t *testing.T) {
	// newTestApp sets process environment variables.
	for _, envMode := range []config.EnvMode{config.EnvModeProduction, config.EnvModeDevelopment} {
		t.Run("serves only the user contract with "+string(envMode)+" mode enabled", func(t *testing.T) {
			testApp := newTestApp(t)
			testApp.environment.Config.EnvMode = envMode
			handler, err := testApp.NewHandler()
			require.NoError(t, err)

			getOKWithoutCookies := func(path string) *httptest.ResponseRecorder {
				response := httptest.NewRecorder()

				handler.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

				require.Equal(t, http.StatusOK, response.Code, path)
				assert.Empty(t, response.Header().Values("Set-Cookie"), path)

				return response
			}

			page := getOKWithoutCookies("/api/docs")

			assert.Equal(t, "text/html; charset=utf-8", page.Header().Get("Content-Type"))
			assert.Contains(t, page.Body.String(), "/api/docs/openapi.yaml")
			assert.Contains(t, page.Body.String(), "/api/docs/scalar.js")
			assert.Contains(t, page.Header().Get("Content-Security-Policy"), "default-src 'self'")

			script := getOKWithoutCookies("/api/docs/scalar.js")

			assert.Equal(t, "text/javascript; charset=utf-8", script.Header().Get("Content-Type"))

			document := getOKWithoutCookies("/api/docs/openapi.yaml")

			assert.Equal(t, "application/yaml", document.Header().Get("Content-Type"))
			assert.Equal(t, contract.OpenAPI, document.Body.Bytes())

			skill := getOKWithoutCookies("/SKILL.MD")

			assert.Equal(t, "text/markdown; charset=utf-8", skill.Header().Get("Content-Type"))
			assert.Equal(t, contract.Skill, skill.Body.Bytes())
			assert.Contains(t, skill.Body.String(), "DATABASUS_INSTALLATION_SOURCE: ai")
			assert.Contains(t, skill.Body.String(), "X-Databasus-Client: ai")

			for _, scenario := range []struct {
				path                string
				hasMixedCredentials bool
				status              int
				code                string
			}{
				{"/SKILL.MD", true, http.StatusBadRequest, "invalid_request"},
				{"/api/docs", true, http.StatusBadRequest, "invalid_request"},
				{"/api/docs/openapi.yaml", true, http.StatusBadRequest, "invalid_request"},
				{"/api/docs/scalar.js", true, http.StatusBadRequest, "invalid_request"},
				{"/api/docs/agent.yaml", false, http.StatusNotFound, "not_found"},
				{"/api/v1/docs/swagger/index.html", false, http.StatusNotFound, "not_found"},
				{"/api/v1/docs/swagger/doc.json", false, http.StatusNotFound, "not_found"},
			} {
				request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, scenario.path, nil)

				if scenario.hasMixedCredentials {
					request.Header.Set("Cookie", "databasus_session=invalid")
					request.Header.Set("Authorization", "Bearer invalid")
				}

				response := httptest.NewRecorder()

				handler.ServeHTTP(response, request)

				assert.Equal(t, scenario.status, response.Code, scenario.path)
				assert.Equal(t, "application/problem+json", response.Header().Get("Content-Type"), scenario.path)

				var problemBody struct {
					Code string `json:"code"`
				}
				require.NoError(t, json.Unmarshal(response.Body.Bytes(), &problemBody), scenario.path)
				assert.Equal(t, scenario.code, problemBody.Code, scenario.path)
			}
		})
	}
}

func TestNewRouter(t *testing.T) {
	t.Run("lets a handler read the client ip through the context it receives", func(t *testing.T) {
		testApp := newTestApp(t)
		router, err := testApp.newRouter()
		require.NoError(t, err)
		clientIPByRequest := make(chan string, 1)
		router.GET("/api/v1/probe", func(ginContext *gin.Context) {
			var handlerContext context.Context = ginContext

			clientIPByRequest <- httpserver.GetClientIP(handlerContext)
			ginContext.Status(http.StatusNoContent)
		})

		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/probe", nil)
		request.RemoteAddr = "203.0.113.7:51234"

		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)

		require.Equal(t, http.StatusNoContent, response.Code)
		assert.Equal(t, "203.0.113.7", <-clientIPByRequest)
	})
}

// insertWebhookNotifier writes a workspace and a webhook notifier whose previous delivery failed into
// the tables, because the server test has no API client to create them with.
func insertWebhookNotifier(t *testing.T, testApp *App, webhookURL string) uuid.UUID {
	t.Helper()

	workspaceID := uuid.New()
	notifierID := uuid.New()

	require.NoError(t, testApp.db.Exec("INSERT INTO workspaces (id, name) VALUES (?, ?)",
		workspaceID, "Shutdown workspace").Error)
	require.NoError(t, testApp.db.Exec(
		"INSERT INTO notifiers (id, workspace_id, name, type, last_send_error) VALUES (?, ?, ?, 'WEBHOOK', ?)",
		notifierID, workspaceID, "Slow webhook", "the previous delivery failed",
	).Error)
	require.NoError(t, testApp.db.Exec(
		"INSERT INTO notifiers_webhook (notifier_id, webhook_url, webhook_method) VALUES (?, ?, 'POST')",
		notifierID, webhookURL,
	).Error)

	return notifierID
}

// requireStatus waits until the server answers, since Serve opens its port in the test's goroutine.
func requireStatus(t *testing.T, url string, expectedStatus int) {
	t.Helper()

	var answeredStatus int

	testwait.Until(t, "GET "+url+" to answer", func(ctx context.Context) error {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}

		response, err := http.DefaultClient.Do(request)
		if err != nil {
			return err
		}

		_ = response.Body.Close()
		answeredStatus = response.StatusCode

		return nil
	})

	require.Equal(t, expectedStatus, answeredStatus, url)
}
