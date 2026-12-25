package users_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestPersonalAPITokens(t *testing.T) {
	t.Parallel()

	t.Run("keeps other tokens valid when the owner deletes one", func(t *testing.T) {
		t.Parallel()

		var logs bytes.Buffer
		app := apptest.New(t, apptest.WithLogSink(slog.NewJSONHandler(&logs, nil)))
		admin := app.CreateAdmin(t)
		member := app.CreateNonAdminUser(t, admin)

		invalid, err := member.Client.CreateApiTokenWithResponse(
			t.Context(),
			apiclient.CreateApiTokenJSONRequestBody{Name: "  "},
		)
		require.NoError(t, err)

		requireProblem(
			t,
			invalid.StatusCode(),
			invalid.Body,
			http.StatusBadRequest,
			apiclient.ProblemCodeInvalidRequest,
		)

		first := apiclient.CreateAPIToken(t, member.Client)

		require.Equal(t, "no-store", first.HTTPResponse.Header.Get("Cache-Control"))

		token := first.JSON201
		require.True(t, strings.HasPrefix(token.Token, "dbs_"))

		digest := fmt.Sprintf("%x", sha256.Sum256([]byte(token.Token)))
		var stored string
		app.QuerySQL(t, &stored, "SELECT token_sha256 FROM users_api_tokens WHERE id = ?", token.Id)

		if stored != digest {
			t.Fatal("the stored digest does not match the issued token")
		}

		app.Clock.Advance(time.Second)
		bearer := apiclient.New(t, app.URL, apiclient.WithBearer(token.Token))

		second := apiclient.CreateAPIToken(t, bearer).JSON201

		limit := new(1)

		page, err := member.Client.ListApiTokensWithResponse(
			t.Context(),
			&apiclient.ListApiTokensParams{Limit: limit, After: nil},
		)
		require.NoError(t, err)

		require.Equal(t, 200, page.StatusCode())
		require.Len(t, page.JSON200.Items, 1)
		require.Equal(t, second.Id, page.JSON200.Items[0].Id)
		require.NotNil(t, page.JSON200.NextCursor)

		last, err := member.Client.ListApiTokensWithResponse(
			t.Context(),
			&apiclient.ListApiTokensParams{Limit: limit, After: page.JSON200.NextCursor},
		)
		require.NoError(t, err)

		require.Equal(t, 200, last.StatusCode())
		require.Len(t, last.JSON200.Items, 1)
		require.Equal(t, token.Id, last.JSON200.Items[0].Id)
		require.Equal(t, token.Name, last.JSON200.Items[0].Name)
		require.Nil(t, last.JSON200.NextCursor)
		require.False(t, bytes.Contains(last.Body, []byte(token.Token)) || bytes.Contains(last.Body, []byte(digest)))

		foreign, err := admin.Client.ListApiTokensWithResponse(t.Context(), nil)
		require.NoError(t, err)

		require.Equal(t, 200, foreign.StatusCode())
		require.Empty(t, foreign.JSON200.Items)

		refused, err := admin.Client.DeleteApiTokenWithResponse(t.Context(), token.Id)
		require.NoError(t, err)

		requireProblem(t, refused.StatusCode(), refused.Body, 404, apiclient.ProblemCodeNotFound)

		deleted, err := member.Client.DeleteApiTokenWithResponse(t.Context(), token.Id)
		require.NoError(t, err)

		require.Equal(t, 204, deleted.StatusCode())

		var count int
		app.QuerySQL(t, &count, "SELECT count(*) FROM users_api_tokens WHERE id = ?", token.Id)

		require.Zero(t, count)

		require.Equal(t, 401, getUser(t, bearer, member.UserID).StatusCode())

		other := apiclient.New(t, app.URL, apiclient.WithBearer(second.Token))

		require.Equal(t, 200, getUser(t, other, member.UserID).StatusCode())

		remaining, err := member.Client.ListApiTokensWithResponse(t.Context(), nil)
		require.NoError(t, err)

		require.Equal(t, 200, remaining.StatusCode())
		require.Len(t, remaining.JSON200.Items, 1)
		require.Equal(t, second.Id, remaining.JSON200.Items[0].Id)

		var actions []string
		for _, event := range apptest.ListAllAuditEvents(t, admin, apiclient.ListAuditEventsParams{AuthorUserId: &member.UserID}) {
			if strings.Contains(event.Message, token.Token) {
				t.Fatal("the audit event disclosed the token")
			}

			if strings.HasPrefix(event.Message, "API token ") {
				actions = append(actions, event.Message)
			}
		}

		require.ElementsMatch(t, []string{"API token created", "API token created", "API token deleted"}, actions)

		if strings.Contains(logs.String(), token.Token) {
			t.Fatal("the log disclosed the token")
		}
	})

	t.Run("rejects mixed credentials before public and protected operations", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		token := apiclient.CreateAPIToken(t, admin.Client).JSON201
		app.Clock.Advance(6 * time.Minute)

		for _, pair := range []struct{ cookie, bearer string }{{admin.Token, token.Token}, {admin.Token, "invalid"}, {"invalid", token.Token}} {
			client := apiclient.New(
				t,
				app.URL,
				apiclient.WithSessionCookie(pair.cookie),
				apiclient.WithBearer(pair.bearer),
			)

			public, err := client.GetSignInOptionsWithResponse(t.Context())
			require.NoError(t, err)

			requireProblem(t, public.StatusCode(), public.Body, 400, apiclient.ProblemCodeInvalidRequest)
			require.Empty(t, public.HTTPResponse.Cookies())

			deletion, err := client.DeleteApiTokenWithResponse(t.Context(), token.Id)
			require.NoError(t, err)

			requireProblem(t, deletion.StatusCode(), deletion.Body, 400, apiclient.ProblemCodeInvalidRequest)
			require.Empty(t, deletion.HTTPResponse.Cookies())
		}

		addBasic := func(_ context.Context, request *http.Request) error {
			request.Header.Add("Authorization", "Basic invalid")

			return nil
		}
		client := apiclient.New(t, app.URL, apiclient.WithBearer(token.Token))

		ambiguous, err := client.DeleteApiTokenWithResponse(t.Context(), token.Id, addBasic)
		require.NoError(t, err)

		requireProblem(t, ambiguous.StatusCode(), ambiguous.Body, 401, apiclient.ProblemCodeUnauthenticated)

		conflict, err := admin.Client.DeleteApiTokenWithResponse(t.Context(), token.Id, addBasic,
			func(_ context.Context, request *http.Request) error {
				request.Header.Add("Authorization", "Bearer "+token.Token)

				return nil
			})
		require.NoError(t, err)

		requireProblem(t, conflict.StatusCode(), conflict.Body, 400, apiclient.ProblemCodeInvalidRequest)
		require.Empty(t, conflict.HTTPResponse.Cookies())

		renewal := getUser(t, admin.Client, admin.UserID)

		require.Equal(t, http.StatusOK, renewal.StatusCode())
		requireSessionCookie(t, renewal.HTTPResponse)

		account := getUser(t, client, admin.UserID)

		require.Equal(t, 200, account.StatusCode())
		require.Empty(t, account.HTTPResponse.Cookies())

		require.Equal(t, 401, getUser(t, app.NewSessionClient(t, token.Token), admin.UserID).StatusCode())
	})

	t.Run("deletes all tokens when the account is deleted", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		member := app.CreateNonAdminUser(t, app.CreateAdmin(t))
		first := apiclient.CreateAPIToken(t, member.Client).JSON201
		second := apiclient.CreateAPIToken(t, member.Client).JSON201

		app.ExecuteSQL(t, "DELETE FROM users WHERE id = ?", member.UserID)

		var count int
		app.QuerySQL(t, &count, "SELECT count(*) FROM users_api_tokens WHERE user_id = ?", member.UserID)

		require.Zero(t, count)

		for _, secret := range []string{first.Token, second.Token} {
			client := apiclient.New(t, app.URL, apiclient.WithBearer(secret))

			require.Equal(t, 401, getUser(t, client, member.UserID).StatusCode())
		}
	})
}
