package apiclient

import (
	"context"
	"net/http"
	"testing"
)

func WithBearer(token string) ClientOption {
	return WithRequestEditorFn(func(_ context.Context, request *http.Request) error {
		request.Header.Set("Authorization", "Bearer "+token)

		return nil
	})
}

func CreateAPIToken(tb testing.TB, client *ClientWithResponses) *CreateApiTokenResponse {
	tb.Helper()

	response, err := client.CreateApiTokenWithResponse(tb.Context(), CreateApiTokenJSONRequestBody{Name: "Monitoring"})
	if err != nil {
		tb.Fatalf("create API token: %v", err)
	}

	if response.JSON201 == nil || response.JSON201.Token == "" {
		tb.Fatalf("missing API token in creation response (status %d)", response.StatusCode())
	}

	return response
}
