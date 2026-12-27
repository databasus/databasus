package app

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestCrossOriginRequests(t *testing.T) {
	for _, scenario := range []struct {
		name           string
		headers        map[string]string
		expectedStatus int
	}{
		{
			name:    "returns 403 permission_denied and keeps the session when another site sends a change",
			headers: map[string]string{"Sec-Fetch-Site": "cross-site", "Authorization": "Bearer invalid"}, expectedStatus: http.StatusForbidden,
		},
		{
			name:    "returns 403 permission_denied when a sibling subdomain sends a change",
			headers: map[string]string{"Sec-Fetch-Site": "same-site"}, expectedStatus: http.StatusForbidden,
		},
		{
			name:    "returns 403 permission_denied when the origin differs and the browser sends no fetch site",
			headers: map[string]string{"Origin": "https://elsewhere.example.com"}, expectedStatus: http.StatusForbidden,
		},
		{
			name:    "signs out when the application's own page sends the change",
			headers: map[string]string{"Sec-Fetch-Site": "same-origin"}, expectedStatus: http.StatusNoContent,
		},
		{
			name:    "signs out when the user started the request in the browser",
			headers: map[string]string{"Sec-Fetch-Site": "none"}, expectedStatus: http.StatusNoContent,
		},
		{
			name:    "signs out when the request carries neither header",
			headers: map[string]string{}, expectedStatus: http.StatusNoContent,
		},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			serverURL := newConsoleTestServer(t, newTestApp(t))
			sessionClient, userID := signUpCrossOriginUser(t, serverURL)

			response, err := sessionClient.SignOutWithResponse(t.Context(), withHeaders(scenario.headers))
			require.NoError(t, err)

			require.Equal(t, scenario.expectedStatus, response.StatusCode(), string(response.Body))
			readUser, err := sessionClient.GetUserWithResponse(t.Context(), userID)
			require.NoError(t, err)

			if scenario.expectedStatus == http.StatusForbidden {
				assert.Contains(t, string(response.Body), string(apiclient.ProblemCodePermissionDenied))
				assert.Equal(t, http.StatusOK, readUser.StatusCode(), string(readUser.Body))
			} else {
				assert.Equal(t, http.StatusUnauthorized, readUser.StatusCode(), string(readUser.Body))
			}
		})
	}

	t.Run("returns 403 permission_denied and sets no cookie when another site sends a sign-in", func(t *testing.T) {
		serverURL := newConsoleTestServer(t, newTestApp(t))
		email := newConsoleEmail()
		signUp(t, apiclient.New(t, serverURL), email)
		password := consolePassword

		response, err := apiclient.New(t, serverURL).SignInWithResponse(t.Context(),
			apiclient.SignInRequest{Email: email, Password: &password, CloudflareTurnstileToken: nil},
			withHeaders(map[string]string{"Sec-Fetch-Site": "cross-site"}))
		require.NoError(t, err)

		require.Equal(t, http.StatusForbidden, response.StatusCode(), string(response.Body))
		assert.Contains(t, string(response.Body), string(apiclient.ProblemCodePermissionDenied))
		_, hasSessionCookie := apiclient.GetSessionCookie(response.HTTPResponse)
		assert.False(t, hasSessionCookie)
	})

	t.Run("answers a read that another site sends", func(t *testing.T) {
		serverURL := newConsoleTestServer(t, newTestApp(t))
		sessionClient, userID := signUpCrossOriginUser(t, serverURL)

		readUser, err := sessionClient.GetUserWithResponse(t.Context(), userID,
			withHeaders(map[string]string{"Sec-Fetch-Site": "cross-site"}))
		require.NoError(t, err)

		assert.Equal(t, http.StatusOK, readUser.StatusCode(), string(readUser.Body))
	})
}

func signUpCrossOriginUser(t *testing.T, serverURL string) (*apiclient.ClientWithResponses, apiclient.UserId) {
	t.Helper()

	signedUp, err := requestSignUp(t.Context(), apiclient.New(t, serverURL), newConsoleEmail())
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, signedUp.StatusCode(), string(signedUp.Body))

	sessionClient := apiclient.New(t, serverURL,
		apiclient.WithSessionCookie(apiclient.GetSessionToken(t, signedUp.HTTPResponse)))

	return sessionClient, signedUp.JSON201.UserId
}

func withHeaders(headers map[string]string) apiclient.RequestEditorFn {
	return func(_ context.Context, request *http.Request) error {
		for name, value := range headers {
			request.Header.Set(name, value)
		}

		return nil
	}
}
