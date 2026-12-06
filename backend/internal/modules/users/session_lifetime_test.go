package users_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

const sessionLifetimeDay = 24 * time.Hour

func TestSessionLifetime(t *testing.T) {
	t.Parallel()

	t.Run("keeps a session nobody used for a year authorized", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		app.Clock.Advance(365 * sessionLifetimeDay)

		assert.Equal(t, http.StatusOK, getUser(t, admin.Client, admin.UserID).StatusCode())
	})

	t.Run("keeps a session used every month authorized past 90 days", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		for range 5 {
			app.Clock.Advance(30 * sessionLifetimeDay)
			require.Equal(t, http.StatusOK, getUser(t, admin.Client, admin.UserID).StatusCode())
		}
	})

	t.Run("records the use at most every 5 minutes", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		signedInAt := readSessionLastUse(t, app, admin)

		app.Clock.Advance(4 * time.Minute)
		require.Equal(t, http.StatusOK, getUser(t, admin.Client, admin.UserID).StatusCode())
		lastUseWithinInterval := readSessionLastUse(t, app, admin)
		app.Clock.Advance(2 * time.Minute)
		require.Equal(t, http.StatusOK, getUser(t, admin.Client, admin.UserID).StatusCode())
		lastUseAfterInterval := readSessionLastUse(t, app, admin)

		assert.True(t, signedInAt.Equal(lastUseWithinInterval), "%s != %s", signedInAt, lastUseWithinInterval)
		assert.True(t, lastUseAfterInterval.Equal(signedInAt.Add(6*time.Minute)),
			"%s != %s", lastUseAfterInterval, signedInAt.Add(6*time.Minute))
	})

	t.Run("renews the cookie for 400 days with the same token when the request records a use", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		signedIn := requireCompletedSignIn(t, signIn(t, app, admin.Email, apptest.TestPassword))

		app.Clock.Advance(6 * time.Minute)
		response := getUser(t, app.NewSessionClient(t, signedIn.Token), admin.UserID)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		renewedCookie := requireSessionCookie(t, response.HTTPResponse)
		assert.Equal(t, signedIn.Token, renewedCookie.Value)
		assert.Equal(t, 34560000, renewedCookie.MaxAge)
		assert.True(t, renewedCookie.HttpOnly)
		assert.Equal(t, http.SameSiteStrictMode, renewedCookie.SameSite)
		assert.Equal(t, "/api", renewedCookie.Path)
	})

	t.Run("sets no cookie when the use was recorded less than 5 minutes ago", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		app.Clock.Advance(4 * time.Minute)
		response := getUser(t, admin.Client, admin.UserID)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		_, isSet := apiclient.GetSessionCookie(response.HTTPResponse)
		assert.False(t, isSet)
	})

	t.Run("deletes the cookie when a sign-out records a use", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		app.Clock.Advance(6 * time.Minute)
		response, err := admin.Client.SignOutWithResponse(t.Context())
		require.NoError(t, err)

		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		deletedCookie, isSet := apiclient.GetSessionCookie(response.HTTPResponse)
		require.True(t, isSet)
		assert.Empty(t, deletedCookie.Value)
		assert.Negative(t, deletedCookie.MaxAge)
	})
}

// readSessionLastUse reads the stored last use, which no operation returns for a single session.
func readSessionLastUse(t *testing.T, app *apptest.App, session apptest.Session) time.Time {
	t.Helper()

	var lastUsedAt time.Time
	app.QuerySQL(t, &lastUsedAt, "SELECT last_used_at FROM users_sessions WHERE user_id = ?", session.UserID)

	return lastUsedAt
}
