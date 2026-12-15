package users_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/httpserver"
)

func TestSignIn(t *testing.T) {
	t.Parallel()

	t.Run("returns a session whose token reads the user when the password is correct", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		signedIn := requireCompletedSignIn(t, signIn(t, app, admin.Email, apptest.TestPassword))

		assert.Equal(t, admin.UserID, signedIn.UserID)

		readUser := getUser(t, app.NewSessionClient(t, signedIn.Token), admin.UserID)
		require.Equal(t, http.StatusOK, readUser.StatusCode(), string(readUser.Body))
	})

	t.Run("identifies the cause when the address is unknown or the password is wrong",
		func(t *testing.T) {
			t.Parallel()

			app := apptest.New(t)
			admin := app.CreateAdmin(t)

			unknownAddressResponse := signIn(t, app, apptest.NewTestEmail("unknown"), apptest.TestPassword)
			wrongPasswordResponse := signIn(t, app, admin.Email, "wrong-password-123")

			requireProblem(t, unknownAddressResponse.StatusCode(), unknownAddressResponse.Body,
				http.StatusUnauthorized, apiclient.ProblemCodeEmailNotFound)
			requireProblem(t, wrongPasswordResponse.StatusCode(), wrongPasswordResponse.Body,
				http.StatusUnauthorized, apiclient.ProblemCodePasswordIncorrect)
		})

	t.Run("logs the client IP in each warning when password sign-in is refused", func(t *testing.T) {
		t.Parallel()

		var logs bytes.Buffer
		app := apptest.New(t, apptest.WithLogSink(slog.NewJSONHandler(&logs, nil)))
		admin := app.CreateAdmin(t)
		member := app.CreateNonAdminUser(t, admin)
		requireDeactivated(t, admin, member.UserID)
		passwordless := createPasswordlessAccount(t, app, passwordlessSignInScenario{})

		for _, attempt := range []struct {
			email    string
			password string
			clientIP string
			message  string
			status   int
		}{
			{admin.Email, "wrong-password-123", "2001:db8::1", "sign-in refused: incorrect password", http.StatusUnauthorized},
			{apptest.NewTestEmail("unknown"), apptest.TestPassword, "192.0.2.1", "sign-in refused", http.StatusUnauthorized},
			{passwordless.Email, apptest.TestPassword, "2001:db8::2", "sign-in refused", http.StatusUnauthorized},
			{member.Email, apptest.TestPassword, "192.0.2.2", "sign-in refused: the user is deactivated", http.StatusForbidden},
		} {
			response, err := app.NewClient(t).SignInWithResponse(t.Context(), apiclient.SignInRequest{
				Email: attempt.email, Password: &attempt.password, CloudflareTurnstileToken: nil,
			}, func(_ context.Context, request *http.Request) error {
				request.Header.Set("X-Forwarded-For", attempt.clientIP)

				return nil
			})
			require.NoError(t, err)
			require.Equal(t, attempt.status, response.StatusCode())

			requestID := response.HTTPResponse.Header.Get(httpserver.RequestIDHeader)
			require.NotEmpty(t, requestID)
			decoder := json.NewDecoder(&logs)
			var warningIPs []string
			for decoder.More() {
				var record struct {
					Level     string `json:"level"`
					Message   string `json:"msg"`
					RequestID string `json:"request_id"`
					ClientIP  string `json:"client_ip"`
				}
				require.NoError(t, decoder.Decode(&record))
				if record.RequestID == requestID && record.Level == "WARN" && record.Message == attempt.message {
					warningIPs = append(warningIPs, record.ClientIP)
				}
			}

			assert.Equal(t, []string{attempt.clientIP}, warningIPs, attempt.message)
		}
	})

	t.Run("mentions neither admin nor the user count when the address is mistyped on a single-user instance",
		func(t *testing.T) {
			t.Parallel()

			app := apptest.New(t)
			app.CreateAdmin(t)

			response := signIn(t, app, apptest.NewTestEmail("mistyped"), apptest.TestPassword)

			requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
				apiclient.ProblemCodeEmailNotFound)
			assert.NotContains(t, response.ApplicationproblemJSON401.Detail, "admin")
			assert.NotContains(t, response.ApplicationproblemJSON401.Detail, "1")
		})

	t.Run("returns 429 rate_limited after ten attempts for one address within a minute", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		for attempt := range 10 {
			response := signIn(t, app, admin.Email, "wrong-password-"+strconv.Itoa(attempt))
			require.Equal(t, http.StatusUnauthorized, response.StatusCode(), string(response.Body))
		}

		refusedResponse := signIn(t, app, admin.Email, apptest.TestPassword)

		requireProblem(t, refusedResponse.StatusCode(), refusedResponse.Body, http.StatusTooManyRequests,
			apiclient.ProblemCodeRateLimited)

		app.Clock.Advance(time.Minute)
		requireCompletedSignIn(t, signIn(t, app, admin.Email, apptest.TestPassword))
	})

	t.Run("signs in with the placeholder address admin when an upgraded instance still holds it",
		func(t *testing.T) {
			t.Parallel()

			app := apptest.New(t)
			admin := app.CreateAdmin(t)
			app.ExecuteSQL(t, "UPDATE users SET email = 'admin' WHERE id = ?", admin.UserID)

			completedSignIn := requireCompletedSignIn(t, signIn(t, app, "admin", apptest.TestPassword))

			assert.Equal(t, admin.UserID, completedSignIn.UserID)
		})
}
