package apptest

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	apiclient "databasus-backend/internal/lib/apiclient"
)

type MCPArguments = map[string]any

type MCPReply struct {
	Raw    json.RawMessage `json:"-"`
	Status int
	Body   json.RawMessage
}

func (c *MCPClient) Invoke(t *testing.T, name string, arguments MCPArguments) MCPReply {
	t.Helper()

	reply, err := c.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	require.NoError(t, err)

	require.Len(t, reply.Content, 1)
	require.Contains(t, c.Header.Get("Cache-Control"), "no-store")
	require.Empty(t, c.Header.Values("Set-Cookie"))

	content, isText := reply.Content[0].(*mcp.TextContent)
	require.True(t, isText)

	response := MCPReply{Raw: json.RawMessage(content.Text)}
	if name == "api_read" || name == "api_write" {
		require.NoError(t, json.Unmarshal(response.Raw, &response))
	}

	require.Equal(t, response.Status >= 400, reply.IsError)

	return response
}

func (reply MCPReply) GetIssuedToken(t *testing.T) string {
	t.Helper()
	require.Equal(t, 201, reply.Status)

	var issued struct{ Token string }
	require.NoError(t, json.Unmarshal(reply.Body, &issued))
	require.NotEmpty(t, issued.Token)

	return issued.Token
}

func (reply MCPReply) RequireDownload(t *testing.T, response *http.Response) {
	t.Helper()
	require.Equal(t, http.StatusOK, response.StatusCode)

	var fields map[string]string
	require.NoError(t, json.Unmarshal(reply.Raw, &fields))

	require.True(t, len(fields) == 1 && fields["download"] == response.Request.URL.RequestURI(),
		"MCP must return only the relative HTTP download link")
}

func (s Session) ConnectMCPWithNewToken(t *testing.T) *MCPClient {
	t.Helper()
	return s.app.ConnectMCP(t, apiclient.CreateAPIToken(t, s.Client).JSON201.Token)
}

type MCPClient struct {
	*mcp.ClientSession
	*http.Response
	token string
}

func (a *App) ConnectMCP(t *testing.T, token string) *MCPClient {
	t.Helper()
	connection := &MCPClient{token: token}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)

	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{
		Endpoint: a.URL + "/mcp", HTTPClient: &http.Client{Transport: connection}, DisableStandaloneSSE: true,
	}, &mcp.ClientSessionOptions{ProtocolVersion: "2026-07-28"})
	require.NoError(t, err)

	t.Cleanup(func() { _ = session.Close() })
	connection.ClientSession = session

	return connection
}

func (c *MCPClient) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("X-Request-Id", "client-chosen")

	response, err := http.DefaultTransport.RoundTrip(request)
	if err == nil {
		c.Response = response
	}

	return response, err
}
