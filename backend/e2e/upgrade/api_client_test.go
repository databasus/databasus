package upgrade

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const sessionCookieName = "databasus_session"

// The requests and the response shapes of apiClient belong to
// previous_release_client_test.go and current_release_checks_test.go, because the two releases may
// speak different APIs. The previous release returns its session token in the body and reads it
// from Authorization; the current release sets the session cookie, which the client keeps.
type apiClient struct {
	httpClient          *http.Client
	baseURL             string
	previousBearerToken string
	sessionToken        string
}

func newAPIClient(hostPort int) *apiClient {
	return &apiClient{
		httpClient:          &http.Client{},
		baseURL:             fmt.Sprintf("http://127.0.0.1:%d/api/v1", hostPort),
		previousBearerToken: "",
		sessionToken:        "",
	}
}

// withoutSession talks to the same instance as nobody, so a sign-up through it leaves the session of c
// unchanged.
func (c *apiClient) withoutSession() *apiClient {
	return &apiClient{
		httpClient:          c.httpClient,
		baseURL:             c.baseURL,
		previousBearerToken: "",
		sessionToken:        "",
	}
}

func (c *apiClient) get(ctx context.Context, path string, response any) error {
	return c.send(ctx, http.MethodGet, path, nil, response)
}

func (c *apiClient) post(ctx context.Context, path string, body, response any) error {
	return c.send(ctx, http.MethodPost, path, body, response)
}

func (c *apiClient) send(ctx context.Context, method, path string, body, response any) error {
	var requestBody io.Reader

	if body != nil {
		encodedBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode the request to %s %s: %w", method, path, err)
		}

		requestBody = bytes.NewReader(encodedBody)
	}

	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, requestBody)
	if err != nil {
		return fmt.Errorf("build the request to %s %s: %w", method, path, err)
	}

	request.Header.Set("Content-Type", "application/json")

	if c.previousBearerToken != "" {
		request.Header.Set("Authorization", "Bearer "+c.previousBearerToken)
	}

	if c.sessionToken != "" {
		request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: c.sessionToken})
	}

	httpResponse, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer func() { _ = httpResponse.Body.Close() }()

	for _, cookie := range httpResponse.Cookies() {
		if cookie.Name == sessionCookieName && cookie.Value != "" {
			c.sessionToken = cookie.Value
		}
	}

	responseBody, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return fmt.Errorf("read the response to %s %s: %w", method, path, err)
	}

	if httpResponse.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("%s %s answered %d: %s",
			method, path, httpResponse.StatusCode, strings.TrimSpace(string(responseBody)))
	}

	if response == nil {
		return nil
	}

	err = json.Unmarshal(responseBody, response)
	if err != nil {
		return fmt.Errorf("decode the response to %s %s: %w", method, path, err)
	}

	return nil
}

type problemAnswer struct {
	status int
	code   string
}

func (c *apiClient) getProblemWithoutSession(
	ctx context.Context,
	path string,
	authorize func(request *http.Request),
) (problemAnswer, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return problemAnswer{}, fmt.Errorf("build the request to GET %s: %w", path, err)
	}

	authorize(request)

	httpResponse, err := c.httpClient.Do(request)
	if err != nil {
		return problemAnswer{}, fmt.Errorf("GET %s: %w", path, err)
	}
	defer func() { _ = httpResponse.Body.Close() }()

	var problem struct {
		Code string `json:"code"`
	}

	body, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return problemAnswer{}, fmt.Errorf("read the answer to GET %s: %w", path, err)
	}

	_ = json.Unmarshal(body, &problem)

	return problemAnswer{status: httpResponse.StatusCode, code: problem.Code}, nil
}
