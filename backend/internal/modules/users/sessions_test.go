package users_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

const (
	macOSUserAgent   = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15"
	iPhoneUserAgent  = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1"
	iPadUserAgent    = "Mozilla/5.0 (iPad; CPU OS 18_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Mobile/15E148 Safari/604.1"
	androidUserAgent = "Mozilla/5.0 (Linux; Android 15; Pixel 9) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36"
	windowsUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	linuxUserAgent   = "Mozilla/5.0 (X11; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0"
)

func TestSignOut(t *testing.T) {
	t.Parallel()

	t.Run("ends the current session and deletes its cookie while another browser stays signed in", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		otherBrowser := requireCompletedSignIn(t, signIn(t, app, admin.Email, apptest.TestPassword))

		response, err := admin.Client.SignOutWithResponse(t.Context())
		require.NoError(t, err)

		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		requireSessionCookieDeleted(t, response.HTTPResponse)
		signedOutRead := getUser(t, admin.Client, admin.UserID)
		requireProblem(t, signedOutRead.StatusCode(), signedOutRead.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)
		assert.Equal(t, http.StatusOK,
			getUser(t, app.NewSessionClient(t, otherBrowser.Token), admin.UserID).StatusCode())
	})

	t.Run("returns 401 unauthenticated without a session", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		app.CreateAdmin(t)

		response, err := app.NewClient(t).SignOutWithResponse(t.Context())
		require.NoError(t, err)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)
	})
}

func TestSignOutEverywhere(t *testing.T) {
	t.Parallel()

	t.Run("ends browser sessions without revoking the personal token", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		second := app.NewSessionClient(t, signInWithUserAgent(t, app, admin.Email, "Linux"))
		token := apiclient.CreateAPIToken(t, admin.Client).JSON201
		client := apiclient.New(t, app.URL, apiclient.WithBearer(token.Token))

		devices := requireSessionPage(t, client, nil, nil)

		require.Len(t, devices.Items, 2)

		for _, device := range devices.Items {
			require.False(t, device.IsCurrent)
		}

		current, err := client.SignOutWithResponse(t.Context())
		require.NoError(t, err)

		requireProblem(t, current.StatusCode(), current.Body, 401, apiclient.ProblemCodeUnauthenticated)

		require.Equal(t, 200, getUser(t, admin.Client, admin.UserID).StatusCode())
		require.Equal(t, 200, getUser(t, second, admin.UserID).StatusCode())

		all, err := client.SignOutEverywhereWithResponse(t.Context())
		require.NoError(t, err)

		require.Equal(t, 204, all.StatusCode())

		require.Equal(t, 401, getUser(t, admin.Client, admin.UserID).StatusCode())
		require.Equal(t, 401, getUser(t, second, admin.UserID).StatusCode())

		app.Clock.Advance(365 * 24 * time.Hour)

		require.Empty(t, requireSessionPage(t, client, nil, nil).Items)
	})

	t.Run("ends every session of the user and keeps the sessions of other users", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		member := app.CreateNonAdminUser(t, admin)
		otherBrowser := requireCompletedSignIn(t, signIn(t, app, admin.Email, apptest.TestPassword))

		response, err := admin.Client.SignOutEverywhereWithResponse(t.Context())
		require.NoError(t, err)

		require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
		requireSessionCookieDeleted(t, response.HTTPResponse)

		for _, signedOutClient := range []*apiclient.ClientWithResponses{
			admin.Client, app.NewSessionClient(t, otherBrowser.Token),
		} {
			signedOutRead := getUser(t, signedOutClient, admin.UserID)
			requireProblem(t, signedOutRead.StatusCode(), signedOutRead.Body, http.StatusUnauthorized,
				apiclient.ProblemCodeUnauthenticated)
		}

		assert.Equal(t, http.StatusOK, getUser(t, member.Client, member.UserID).StatusCode())
		requireCompletedSignIn(t, signIn(t, app, admin.Email, apptest.TestPassword))
	})

	t.Run("returns 401 unauthenticated without a session", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		app.CreateAdmin(t)

		response, err := app.NewClient(t).SignOutEverywhereWithResponse(t.Context())
		require.NoError(t, err)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)
	})
}

func TestListSessions(t *testing.T) {
	t.Parallel()

	t.Run("lists only the user's own active sessions with the current one marked", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		app.CreateNonAdminUser(t, admin)
		signedOutToken := signInWithUserAgent(t, app, admin.Email, windowsUserAgent)
		signOut(t, app.NewSessionClient(t, signedOutToken))
		app.Clock.Advance(10 * time.Minute)
		phoneToken := signInWithUserAgent(t, app, admin.Email, iPhoneUserAgent)

		listedSessions := requireSessionPage(t, app.NewSessionClient(t, phoneToken), nil, nil)

		require.Len(t, listedSessions.Items, 2)
		assert.Nil(t, listedSessions.NextCursor)
		assert.Equal(t, apiclient.SessionDeviceIPHONE, listedSessions.Items[0].Device)
		assert.True(t, listedSessions.Items[0].IsCurrent)
		assert.Equal(t, apiclient.SessionDeviceOTHER, listedSessions.Items[1].Device)
		assert.False(t, listedSessions.Items[1].IsCurrent)
		assert.True(t, listedSessions.Items[0].LastUsedAt.After(listedSessions.Items[1].LastUsedAt))
		assert.True(t, listedSessions.Items[1].CreatedAt.Equal(listedSessions.Items[1].LastUsedAt))
	})

	t.Run("pages three sessions newest first with a limit of 2", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		app.Clock.Advance(10 * time.Minute)
		signInWithUserAgent(t, app, admin.Email, androidUserAgent)
		app.Clock.Advance(10 * time.Minute)
		newestToken := signInWithUserAgent(t, app, admin.Email, linuxUserAgent)
		newestClient := app.NewSessionClient(t, newestToken)

		firstPage := requireSessionPage(t, newestClient, new(2), nil)
		require.NotNil(t, firstPage.NextCursor)
		secondPage := requireSessionPage(t, newestClient, new(2), firstPage.NextCursor)

		require.Len(t, firstPage.Items, 2)
		assert.Equal(t, apiclient.SessionDeviceLINUX, firstPage.Items[0].Device)
		assert.Equal(t, apiclient.SessionDeviceANDROID, firstPage.Items[1].Device)
		require.Len(t, secondPage.Items, 1)
		assert.Equal(t, apiclient.SessionDeviceOTHER, secondPage.Items[0].Device)
		assert.Nil(t, secondPage.NextCursor)
	})

	t.Run("returns 400 invalid_input when the cursor does not come from the list", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		response, err := admin.Client.ListSessionsWithResponse(t.Context(),
			&apiclient.ListSessionsParams{Limit: nil, After: new("not-a-cursor")})
		require.NoError(t, err)

		require.Equal(t, http.StatusBadRequest, response.StatusCode(), string(response.Body))
	})

	t.Run("returns 401 unauthenticated without a session", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		app.CreateAdmin(t)

		response, err := app.NewClient(t).ListSessionsWithResponse(t.Context(), &apiclient.ListSessionsParams{})
		require.NoError(t, err)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)
	})

	for _, browser := range []struct {
		name      string
		userAgent string
		device    apiclient.SessionDevice
	}{
		{name: "an iPhone", userAgent: iPhoneUserAgent, device: apiclient.SessionDeviceIPHONE},
		{name: "an iPad", userAgent: iPadUserAgent, device: apiclient.SessionDeviceIPAD},
		{name: "an Android phone", userAgent: androidUserAgent, device: apiclient.SessionDeviceANDROID},
		{name: "a Windows computer", userAgent: windowsUserAgent, device: apiclient.SessionDeviceWINDOWS},
		{name: "a Mac", userAgent: macOSUserAgent, device: apiclient.SessionDeviceMACOS},
		{name: "a Linux computer", userAgent: linuxUserAgent, device: apiclient.SessionDeviceLINUX},
		{name: "a client that names no system", userAgent: "curl/8.11.0", device: apiclient.SessionDeviceOTHER},
	} {
		t.Run("lists the device the session signed in from with "+browser.name, func(t *testing.T) {
			t.Parallel()
			app := apptest.New(t)
			admin := app.CreateAdmin(t)
			app.Clock.Advance(10 * time.Minute)
			browserToken := signInWithUserAgent(t, app, admin.Email, browser.userAgent)

			listedSessions := requireSessionPage(t, app.NewSessionClient(t, browserToken), nil, nil)

			require.Len(t, listedSessions.Items, 2)
			assert.True(t, listedSessions.Items[0].IsCurrent)
			assert.Equal(t, browser.device, listedSessions.Items[0].Device)
		})
	}
}

func signInWithUserAgent(t *testing.T, app *apptest.App, email, userAgent string) string {
	t.Helper()

	password := apptest.TestPassword
	response, err := app.NewClient(t).SignInWithResponse(t.Context(),
		apiclient.SignInRequest{Email: email, Password: &password, CloudflareTurnstileToken: nil},
		func(_ context.Context, request *http.Request) error {
			request.Header.Set("User-Agent", userAgent)

			return nil
		})
	require.NoError(t, err)

	return requireCompletedSignIn(t, response).Token
}

func signOut(t *testing.T, client *apiclient.ClientWithResponses) {
	t.Helper()

	response, err := client.SignOutWithResponse(t.Context())
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, response.StatusCode(), string(response.Body))
}

func requireSessionPage(
	t *testing.T,
	client *apiclient.ClientWithResponses,
	limit *int,
	after *string,
) apiclient.SessionPage {
	t.Helper()

	response, err := client.ListSessionsWithResponse(
		t.Context(),
		&apiclient.ListSessionsParams{Limit: limit, After: after},
	)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	return *response.JSON200
}

func requireSessionCookieDeleted(t *testing.T, response *http.Response) {
	t.Helper()

	deletion, isSet := apiclient.GetSessionCookie(response)
	require.True(t, isSet, "the response does not delete the session cookie")
	assert.Empty(t, deletion.Value)
	assert.Negative(t, deletion.MaxAge)
	assert.Equal(t, "/api", deletion.Path)
}
