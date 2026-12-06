package users_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestAccessMark(t *testing.T) {
	t.Parallel()

	t.Run("returns 401 unauthenticated without running a signed-in operation when no token is sent",
		func(t *testing.T) {
			t.Parallel()

			app := apptest.New(t)
			admin := app.CreateAdmin(t)

			response := getUser(t, app.NewClient(t), admin.UserID)

			requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
				apiclient.ProblemCodeUnauthenticated)
		})

	t.Run("returns 401 unauthenticated when the token is not a session token", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		response := getUser(t, app.NewSessionClient(t, "not-a-token"), admin.UserID)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)
	})

	t.Run("runs a public operation when no token is sent", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)

		response, err := app.NewClient(t).GetSignInOptionsWithResponse(t.Context())

		require.NoError(t, err)
		require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))
	})

	t.Run("returns 401 when a live session token comes in the authorization header", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		for _, authorization := range []string{"Bearer " + admin.Token, admin.Token} {
			request, err := http.NewRequestWithContext(t.Context(), http.MethodGet,
				app.URL+"/api/v1/users/"+admin.UserID.String(), nil)
			require.NoError(t, err)
			request.Header.Set("Authorization", authorization)

			response, err := http.DefaultClient.Do(request)
			require.NoError(t, err)
			body, err := io.ReadAll(response.Body)
			_ = response.Body.Close()
			require.NoError(t, err)

			requireProblem(t, response.StatusCode, body, http.StatusUnauthorized, apiclient.ProblemCodeUnauthenticated)
		}

		require.Equal(t, http.StatusOK, getUser(t, admin.Client, admin.UserID).StatusCode())
	})

	t.Run("returns 401 when the cookie holds a token that names no session", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)

		response := getUser(t, app.NewSessionClient(t, "dGhpcy10b2tlbi1uYW1lcy1uby1zZXNzaW9uLWF0LWFsbA"), admin.UserID)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusUnauthorized,
			apiclient.ProblemCodeUnauthenticated)
	})
}

func TestPasswordPathsWithoutSession(t *testing.T) {
	t.Parallel()

	t.Run("returns 404 when an anonymous caller asks to read or set a password of a user", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		app.CreateAdmin(t)

		readStatus, _ := sendRawRequest(t, app, http.MethodGet, "/users/admin/has-password", "")
		setStatus, _ := sendRawRequest(t, app, http.MethodPost, "/users/admin/set-password",
			`{"password":"adminpassword123"}`)

		require.Equal(t, http.StatusNotFound, readStatus)
		require.Equal(t, http.StatusNotFound, setStatus)
	})
}
