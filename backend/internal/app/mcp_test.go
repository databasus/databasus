package app_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	contract "databasus-backend/api"
	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
)

func TestRemoteMCP(t *testing.T) {
	t.Parallel()

	t.Run("preserves field errors and request IDs when token creation fails or succeeds", func(t *testing.T) {
		t.Parallel()

		var logs bytes.Buffer
		app := apptest.New(t, apptest.WithLogSink(slog.NewJSONHandler(&logs, nil)))
		admin := app.CreateAdmin(t)
		member := app.CreateNonAdminUser(t, admin)
		first := apiclient.CreateAPIToken(t, member.Client).JSON201
		client := app.ConnectMCP(t, first.Token)

		input := apiclient.CreateApiTokenJSONRequestBody{Name: ""}
		operation := apptest.MCPArguments{"operationId": "createApiToken", "body": &input}

		invalid, err := member.Client.CreateApiTokenWithResponse(t.Context(), input)
		require.NoError(t, err)

		logs.Reset()

		failed := client.Invoke(t, "api_write", operation)

		require.Equal(t, 400, failed.Status)
		require.JSONEq(t, string(invalid.Body), string(failed.Body))
		failedID := requireMCPTrace(t, client, logs.String())

		logs.Reset()
		input.Name = "second"

		created := client.Invoke(t, "api_write", operation)

		second := created.GetIssuedToken(t)

		if bytes.Contains(created.Raw, []byte(first.Token)) {
			t.Fatal("the tool disclosed the connection token")
		}

		require.NotEqual(t, failedID, requireMCPTrace(t, client, logs.String()))
		require.Equal(t, 1, strings.Count(logs.String(), `"message":"API token created"`))
		require.Contains(t, logs.String(), `"author_user_id":"`+member.UserID.String()+`"`)
		require.False(t, strings.Contains(logs.String(), first.Token) || strings.Contains(logs.String(), second))

		deleted := client.Invoke(t, "api_write", apptest.MCPArguments{
			"operationId": "deleteApiToken", "path": apptest.MCPArguments{"apiTokenId": first.Id},
		})

		require.Equal(t, 204, deleted.Status)
		require.Empty(t, deleted.Body)

		_, err = client.Discover(t.Context(), nil)
		require.Error(t, err)
		require.Equal(t, 401, client.StatusCode)

		issued := app.ConnectMCP(t, second)

		profile := issued.Invoke(t, "api_read", apptest.MCPArguments{
			"operationId": "getUser", "path": apptest.MCPArguments{"userId": member.UserID},
		})

		require.Equal(t, 200, profile.Status)
		require.Contains(t, string(profile.Body), member.UserID.String())
	})

	t.Run("skips API dispatch when calls are invalid or transfer files", func(t *testing.T) {
		t.Parallel()

		var logs bytes.Buffer
		app := apptest.New(t, apptest.WithLogSink(slog.NewJSONHandler(&logs, nil)))
		admin := app.CreateAdmin(t)
		token := apiclient.CreateAPIToken(t, admin.Client).JSON201
		client := app.ConnectMCP(t, token.Token)
		path := apptest.MCPArguments{"apiTokenId": token.Id}

		reject := func(tool string, args apptest.MCPArguments) {
			t.Helper()
			reply, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: args})
			require.NoError(t, err)
			require.True(t, reply.IsError)
		}

		logs.Reset()

		reject("describe_operation", apptest.MCPArguments{"operationId": "recordHeartbeat"})
		reject("describe_operation", apptest.MCPArguments{"operationId": "unknown"})
		reject("api_read", apptest.MCPArguments{"operationId": "unknown"})
		reject("api_read", apptest.MCPArguments{"operationId": "deleteApiToken", "path": path})
		reject("api_write", apptest.MCPArguments{"operationId": "listApiTokens"})

		headers := map[string]string{"Authorization": "Bearer invalid"}
		destination := "https://other.invalid"
		traversal := apptest.MCPArguments{"apiTokenId": "../sessions"}

		reject("api_write", apptest.MCPArguments{"operationId": "deleteApiToken", "path": traversal})
		reject("api_write", apptest.MCPArguments{"operationId": "deleteApiToken", "path": path, "query": path})
		reject("api_write", apptest.MCPArguments{"operationId": "deleteApiToken", "path": path, "headers": headers})
		reject("api_write", apptest.MCPArguments{"operationId": "deleteApiToken", "path": path, "url": destination})

		upload := client.Invoke(t, "api_write", apptest.MCPArguments{"operationId": "createInstanceRecovery"})
		script := client.Invoke(t, "api_read", apptest.MCPArguments{"operationId": "getRecoveryScript"})

		for _, field := range []string{"POST", "/api/v1/instance-recoveries", "Bearer", "multipart/form-data", "archive", "masterKey"} {
			require.Contains(t, string(upload.Raw), field)
		}
		require.NotContains(t, string(upload.Raw), `"status":`)

		require.JSONEq(t, `{"download":"/api/v1/physical-recovery-scripts"}`, string(script.Raw))
		require.Contains(t, logs.String(), `"path":"/mcp"`)
		require.NotContains(t, logs.String(), `"path":"/api/`)
	})

	t.Run("returns only installed user operations when searching and describing the API", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		client := app.CreateAdmin(t).ConnectMCPWithNewToken(t)
		document, err := openapi3.NewLoader().LoadFromData(contract.OpenAPI)
		require.NoError(t, err)

		type match struct{ OperationID, Method, Path, Summary string }
		byTag := map[string][]match{}
		for path, item := range document.Paths.Map() {
			for method, op := range item.Operations() {
				for _, tag := range op.Tags {
					byTag[tag] = append(byTag[tag], match{op.OperationID, method, path, op.Summary})
				}
			}
		}

		for tag, operations := range byTag {
			reply := client.Invoke(t, "search_api", apptest.MCPArguments{"tag": tag})
			var matches []match
			require.NoError(t, json.Unmarshal(reply.Raw, &matches))
			require.ElementsMatch(t, operations, matches)
		}

		search := client.Invoke(t, "search_api", apptest.MCPArguments{"query": "logical backups"})

		require.Contains(t, string(search.Raw), `"listLogicalBackups"`)
		require.NotContains(t, string(search.Raw), `"createStorage"`)

		for path, method := range map[string]string{
			"/storages": "POST",
			"/backup-configs/{databaseId}/storage-removal-impacts": "GET",
		} {
			source := document.Paths.Value(path)
			operation := source.GetOperation(method)

			reply := client.Invoke(t, "describe_operation", apptest.MCPArguments{"operationId": operation.OperationID})

			fragment, err := openapi3.NewLoader().LoadFromData(reply.Raw)
			require.NoError(t, err)

			item := fragment.Paths.Value(path)
			require.Equal(t, 1, fragment.Paths.Len())
			require.Equal(t, source.Parameters, item.Parameters)
			require.Equal(t, map[string]*openapi3.Operation{method: operation}, item.Operations())
			require.Equal(t, document.Security, fragment.Security)
			require.NotContains(t, fragment.Components.Schemas, "DatabaseCreate")
			require.NoError(t, fragment.Validate(t.Context()))
		}
	})

	t.Run("serves instructions and tools only when the account is active", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		member := app.CreateNonAdminUser(t, admin)
		client := member.ConnectMCPWithNewToken(t)

		require.Equal(t, "2026-07-28", client.InitializeResult().ProtocolVersion)
		require.Equal(t, string(contract.Skill), client.InitializeResult().Instructions)
		require.Empty(t, client.Header.Values("Set-Cookie"))
		require.Empty(t, client.Header.Get("Mcp-Session-Id"))
		require.Contains(t, client.Header.Get("Cache-Control"), "no-store")

		signIn := client.Invoke(t, "api_write", apptest.MCPArguments{
			"operationId": "signIn",
			"body":        apiclient.SignInRequest{Email: member.Email, Password: new(apptest.TestPassword)},
		})

		require.Equal(t, 200, signIn.Status)
		require.Contains(t, string(signIn.Body), `"outcome":"COMPLETED"`)

		signOut := client.Invoke(t, "api_write", apptest.MCPArguments{"operationId": "signOut"})

		require.Equal(t, 401, signOut.Status)
		require.Contains(t, string(signOut.Body), "unauthenticated")

		tools, err := client.ListTools(t.Context(), nil)
		require.NoError(t, err)

		var names []string
		for _, tool := range tools.Tools {
			names = append(names, tool.Name)

			require.Equal(t, tool.Name != "api_write", tool.Annotations.ReadOnlyHint)

			if tool.Name == "api_write" {
				require.True(t, *tool.Annotations.DestructiveHint)
			}
		}

		require.ElementsMatch(t, []string{"search_api", "describe_operation", "api_read", "api_write"}, names)

		_, err = admin.Client.DeactivateUserWithResponse(t.Context(), member.UserID)
		require.NoError(t, err)

		_, err = client.ListTools(t.Context(), nil)
		require.Error(t, err)
		require.Equal(t, 401, client.StatusCode)
	})

	t.Run("rejects foreign origins before checking credentials", func(t *testing.T) {
		t.Parallel()

		app := apptest.New(t)
		admin := app.CreateAdmin(t)
		bearer := "Bearer " + apiclient.CreateAPIToken(t, admin.Client).JSON201.Token
		cookie := "databasus_session=" + admin.Token
		agent := app.CreateVerificationAgent(t, admin)

		for _, attempt := range []struct {
			headers http.Header
			status  int
		}{
			{http.Header{}, 401},
			{http.Header{"Cookie": {cookie}}, 401},
			{http.Header{"Authorization": {"Bearer invalid"}}, 401},
			{http.Header{"Authorization": {"Bearer " + agent.Token}}, 401},
			{http.Header{"Authorization": {"Bearer " + admin.Token}}, 401},
			{http.Header{"Authorization": {bearer}, "Cookie": {cookie}}, 400},
			{http.Header{"Origin": {"https://foreign.example"}, "Authorization": {bearer}, "Cookie": {cookie}}, 403},
			{http.Header{"Origin": {app.URL + "/path"}}, 403},
			{http.Header{"Origin": {"null"}}, 403},
		} {
			request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, app.URL+"/mcp", nil)
			require.NoError(t, err)
			request.Header = attempt.headers
			request.Header.Set("Sec-Fetch-Site", "same-origin")

			response, err := http.DefaultClient.Do(request)
			require.NoError(t, err)
			require.NoError(t, response.Body.Close())

			require.Equal(t, attempt.status, response.StatusCode)
			require.Empty(t, response.Cookies())
		}
	})
}

func requireMCPTrace(t *testing.T, client *apptest.MCPClient, logs string) string {
	t.Helper()

	id := client.Header.Get("X-Request-Id")
	require.NotEmpty(t, id)
	require.NotEqual(t, "client-chosen", id)
	require.Equal(t, 2, strings.Count(logs, "request served"))

	for line := range strings.Lines(logs) {
		require.Equal(t, 1, strings.Count(line, `"request_id":`))
		require.Contains(t, line, `"request_id":"`+id+`"`)
	}

	return id
}
