package users_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	"databasus-backend/internal/lib/testwait"
)

func TestSignInRacingPasswordChange(t *testing.T) {
	t.Parallel()

	t.Run("refuses a sign-in whose password was replaced before its session was issued", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		sessionCountBefore := countUserSessions(t, app, admin.UserID)

		passwordChange := app.BeginSQLTransaction(t)
		passwordChange.ExecuteSQL(t,
			"UPDATE users SET password_version = gen_random_uuid() WHERE id = ?", admin.UserID)

		password := apptest.TestPassword
		signInAnswers := make(chan *apiclient.SignInResponse, 1)
		signInErrors := make(chan error, 1)

		go func() {
			response, err := app.NewClient(t).SignInWithResponse(context.WithoutCancel(t.Context()),
				apiclient.SignInRequest{Email: admin.Email, Password: &password, CloudflareTurnstileToken: nil})
			signInAnswers <- response
			signInErrors <- err
		}()

		testwait.Until(t, "the sign-in waits for the uncommitted password change", func(context.Context) error {
			var waitingCount int
			app.QuerySQL(t, &waitingCount, `SELECT count(*) FROM pg_stat_activity
				WHERE datname = current_database() AND wait_event_type = 'Lock'`)
			if waitingCount == 0 {
				return fmt.Errorf("no query waits for a lock")
			}

			return nil
		})

		passwordChange.Commit(t)

		response := <-signInAnswers
		require.NoError(t, <-signInErrors)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
			apiclient.ProblemCodePasswordIncorrect)
		assert.Equal(t, sessionCountBefore, countUserSessions(t, app, admin.UserID))
	})
}

func countUserSessions(t *testing.T, app *apptest.App, userID apiclient.UserId) int {
	t.Helper()

	var sessionCount int
	app.QuerySQL(t, &sessionCount, "SELECT count(*) FROM users_sessions WHERE user_id = ?", userID)

	return sessionCount
}
