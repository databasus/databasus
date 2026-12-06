package users_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestSessionCookie(t *testing.T) {
	t.Parallel()

	t.Run("sets an http-only strict cookie for the api path for 400 days after a password sign-in", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		response := signIn(t, app, admin.Email, apptest.TestPassword)

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		sessionCookie := requireSessionCookie(t, response.HTTPResponse)
		assert.True(t, sessionCookie.HttpOnly)
		assert.Equal(t, http.SameSiteStrictMode, sessionCookie.SameSite)
		assert.Equal(t, "/api", sessionCookie.Path)
		assert.Equal(t, 34560000, sessionCookie.MaxAge)
		assert.False(t, sessionCookie.Secure)
		assert.NotContains(t, string(response.Body), sessionCookie.Value)
		assert.NotContains(t, string(response.Body), admin.Email)
		assert.NotContains(t, string(response.Body), "token")
	})

	t.Run("sets the cookie and keeps the token and the address out of the body for every completing step",
		func(t *testing.T) {
			t.Parallel()
			firstApp := apptest.New(t)
			firstEmail := apptest.NewTestEmail("first")
			firstSignedUp := signUp(t, firstApp, firstEmail, apptest.TestPassword, "First")
			app := apptest.New(t, apptest.WithGitHub(), apptest.WithGoogle())
			admin := app.CreateAdmin(t)
			memberEmail := apptest.NewTestEmail("member")
			gitHubEmail := apptest.NewTestEmail("github")
			googleEmail := apptest.NewTestEmail("google")

			signedUp := signUp(t, app, memberEmail, apptest.TestPassword, "Member")
			signedInWithGitHub := signInWithGitHub(t, app, app.GitHub.Authorize(apptest.NewGitHubAccount(gitHubEmail)))
			signedInWithGoogle := signInWithGoogle(t, app, app.Google.Authorize(apptest.NewGoogleAccount(googleEmail)))

			for _, completedStep := range []struct {
				name     string
				status   int
				response *http.Response
				body     []byte
				email    string
			}{
				{
					name: "first registration", status: firstSignedUp.StatusCode(), response: firstSignedUp.HTTPResponse,
					body: firstSignedUp.Body, email: firstEmail,
				},
				{
					name: "sign-up", status: signedUp.StatusCode(), response: signedUp.HTTPResponse,
					body: signedUp.Body, email: memberEmail,
				},
				{
					name: "GitHub", status: signedInWithGitHub.StatusCode(), response: signedInWithGitHub.HTTPResponse,
					body: signedInWithGitHub.Body, email: gitHubEmail,
				},
				{
					name: "Google", status: signedInWithGoogle.StatusCode(), response: signedInWithGoogle.HTTPResponse,
					body: signedInWithGoogle.Body, email: googleEmail,
				},
			} {
				require.Less(t, completedStep.status, http.StatusMultipleChoices, completedStep.name)
				sessionCookie := requireSessionCookie(t, completedStep.response)
				assert.True(t, sessionCookie.HttpOnly, completedStep.name)
				assert.NotContains(t, string(completedStep.body), sessionCookie.Value, completedStep.name)
				assert.NotContains(t, string(completedStep.body), completedStep.email, completedStep.name)
			}

			assert.Equal(t, http.StatusOK, getUser(t, admin.Client, admin.UserID).StatusCode())
		})

	t.Run("sets the cookie after an emailed code and sends none with the pending sign-in", func(t *testing.T) {
		t.Parallel()
		app, admin := newTwoFactorApp(t)

		pendingResponse := signIn(t, app, admin.Email, apptest.TestPassword)
		pending, err := pendingResponse.JSON200.AsSignInCodeRequired()
		require.NoError(t, err)
		verified := verifySignInCode(t, app, pending.PendingSignInId, readLatestMailedCode(t, app, admin.Email))

		_, hasPendingCookie := apiclient.GetSessionCookie(pendingResponse.HTTPResponse)
		assert.False(t, hasPendingCookie)
		require.Equal(t, http.StatusOK, verified.StatusCode(), string(verified.Body))
		sessionCookie := requireSessionCookie(t, verified.HTTPResponse)
		assert.True(t, sessionCookie.HttpOnly)
		assert.NotContains(t, string(verified.Body), admin.Email)
		assert.Equal(
			t,
			http.StatusOK,
			getUser(t, app.NewSessionClient(t, sessionCookie.Value), admin.UserID).StatusCode(),
		)
	})

	t.Run("sets the cookie after an app code and after a recovery code", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		connectedApp := app.ConnectAuthenticatorApp(t, admin)

		appCodeSignIn := startAppCodeSignIn(t, app, admin.Email)
		appCodeVerified := verifySignInCode(t, app, appCodeSignIn.PendingSignInId,
			app.GenerateAuthenticatorCode(t, connectedApp.Secret))
		recoveryCodeSignIn := startAppCodeSignIn(t, app, admin.Email)
		recoveryCodeVerified := verifySignInCode(t, app, recoveryCodeSignIn.PendingSignInId,
			connectedApp.RecoveryCodes[0])

		for _, verified := range []*apiclient.VerifySignInCodeResponse{appCodeVerified, recoveryCodeVerified} {
			require.Equal(t, http.StatusOK, verified.StatusCode(), string(verified.Body))
			sessionCookie := requireSessionCookie(t, verified.HTTPResponse)
			assert.NotContains(t, string(verified.Body), sessionCookie.Value)
			assert.Equal(t, http.StatusOK,
				getUser(t, app.NewSessionClient(t, sessionCookie.Value), admin.UserID).StatusCode())
		}
	})

	t.Run("sets the cookie and still answers the recovery codes after an app setup at sign-in", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		member := app.CreateNonAdminUser(t, admin)
		setTwoFactorRequirement(t, admin, apiclient.TwoFactorRequirementAUTHENTICATORAPP)
		setupRequired := requireAuthenticatorSetupRequired(t, signIn(t, app, member.Email, apptest.TestPassword))

		response := confirmSignInSetup(t, app, setupRequired.PendingSignInId,
			app.GenerateAuthenticatorCode(t, setupRequired.Secret))

		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
		assert.Len(t, response.JSON200.RecoveryCodes, 10)
		sessionCookie := requireSessionCookie(t, response.HTTPResponse)
		assert.True(t, sessionCookie.HttpOnly)
		assert.NotContains(t, string(response.Body), sessionCookie.Value)
		assert.NotContains(t, string(response.Body), member.Email)
	})

	t.Run("issues a different random token with each sign-in of the same user", func(t *testing.T) {
		t.Parallel()
		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		firstSignIn := requireCompletedSignIn(t, signIn(t, app, admin.Email, apptest.TestPassword))
		secondSignIn := requireCompletedSignIn(t, signIn(t, app, admin.Email, apptest.TestPassword))

		assert.NotEqual(t, firstSignIn.Token, secondSignIn.Token)

		for _, token := range []string{firstSignIn.Token, secondSignIn.Token} {
			decodedToken, err := base64.RawURLEncoding.DecodeString(token)
			require.NoError(t, err)
			assert.Len(t, decodedToken, 32)
			assert.NotContains(t, string(decodedToken), admin.UserID.String())
			assert.NotContains(t, token, admin.UserID.String())
			assert.False(t, isReadableText(decodedToken))
		}
	})

	t.Run("keeps only the digest of the token and neither the browser nor the address in the stored session",
		func(t *testing.T) {
			t.Parallel()
			app := apptest.New(t)
			admin := app.CreateAdmin(t)
			app.ExecuteSQL(t, "DELETE FROM users_sessions")
			userAgent := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) SyntheticRowCheck/7.3"
			clientAddress := "203.0.113.77"
			password := apptest.TestPassword

			response, err := app.NewClient(t).SignInWithResponse(t.Context(),
				apiclient.SignInRequest{Email: admin.Email, Password: &password, CloudflareTurnstileToken: nil},
				func(_ context.Context, request *http.Request) error {
					request.Header.Set("User-Agent", userAgent)
					request.Header.Set("X-Forwarded-For", clientAddress)

					return nil
				})
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
			sessionToken := apiclient.GetSessionToken(t, response.HTTPResponse)
			tokenDigest := sha256.Sum256([]byte(sessionToken))

			var storedSessionRows []string
			app.QuerySQL(t, &storedSessionRows,
				"SELECT row_to_json(s)::text FROM users_sessions s WHERE user_id = ?", admin.UserID)

			require.Len(t, storedSessionRows, 1)
			assert.Contains(t, storedSessionRows[0], hex.EncodeToString(tokenDigest[:]))
			assert.Contains(t, storedSessionRows[0], "WINDOWS")
			assert.NotContains(t, storedSessionRows[0], sessionToken)
			assert.NotContains(t, storedSessionRows[0], "SyntheticRowCheck")
			assert.NotContains(t, storedSessionRows[0], clientAddress)
			assert.NotContains(t, storedSessionRows[0], "127.0.0.1")
		})
}

func TestSecureSessionCookie(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name     string
		headers  map[string]string
		isSecure bool
	}{
		{
			name:    "marks the cookie Secure when the proxy reports https",
			headers: map[string]string{"X-Forwarded-Proto": "https"}, isSecure: true,
		},
		{
			name:     "marks the cookie Secure when the page was served over https",
			headers:  map[string]string{"Origin": "https://backups.example.com", "Sec-Fetch-Site": "same-origin"},
			isSecure: true,
		},
		{
			name:     "leaves the cookie without Secure when a page on the local network uses plain http",
			headers:  map[string]string{"Origin": "http://192.168.1.20:4005", "Sec-Fetch-Site": "same-origin"},
			isSecure: false,
		},
		{
			name:    "leaves the cookie without Secure when the request names no scheme",
			headers: map[string]string{}, isSecure: false,
		},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()
			app := apptest.New(t)
			admin := app.CreateAdmin(t)
			password := apptest.TestPassword

			response, err := app.NewClient(t).SignInWithResponse(t.Context(),
				apiclient.SignInRequest{Email: admin.Email, Password: &password, CloudflareTurnstileToken: nil},
				func(_ context.Context, request *http.Request) error {
					for name, value := range scenario.headers {
						request.Header.Set(name, value)
					}

					return nil
				})
			require.NoError(t, err)

			require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
			assert.Equal(t, scenario.isSecure, requireSessionCookie(t, response.HTTPResponse).Secure)
		})
	}
}

func requireSessionCookie(t *testing.T, response *http.Response) *http.Cookie {
	t.Helper()

	sessionCookie, isSet := apiclient.GetSessionCookie(response)
	require.True(t, isSet, "the response sets no session cookie")
	require.NotEmpty(t, sessionCookie.Value)

	return sessionCookie
}

// A random token does not read as text.
func isReadableText(decoded []byte) bool {
	return strings.IndexFunc(string(decoded), func(character rune) bool {
		return !unicode.IsPrint(character)
	}) == -1
}
