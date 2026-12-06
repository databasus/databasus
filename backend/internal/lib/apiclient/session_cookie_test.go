package apiclient

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithSessionCookie(t *testing.T) {
	t.Parallel()

	t.Run("sends the token in the session cookie and no authorization header", func(t *testing.T) {
		t.Parallel()
		requestHeaders := make(chan http.Header, 1)
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			requestHeaders <- request.Header.Clone()

			writer.Header().Set("Content-Type", "application/json")
			_, _ = writer.Write([]byte(`{"version":"3.26.0"}`))
		}))
		t.Cleanup(server.Close)

		client := New(t, server.URL, WithSessionCookie("session-token"))

		response, err := client.GetVersion(t.Context())

		require.NoError(t, err)
		_ = response.Body.Close()
		sentHeaders := <-requestHeaders
		assert.Equal(t, "databasus_session=session-token", sentHeaders.Get("Cookie"))
		assert.Empty(t, sentHeaders.Get("Authorization"))
	})
}
