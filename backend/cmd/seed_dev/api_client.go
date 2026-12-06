package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const sessionCookieName = "databasus_session"

// apiClient keeps the session cookie of its last completed sign-in and sends it with every request.
type apiClient struct {
	httpClient   *http.Client
	baseURL      string
	sessionToken string
}

func (c *apiClient) get(ctx context.Context, path string, response any) error {
	return c.send(ctx, http.MethodGet, path, nil, response)
}

func (c *apiClient) post(ctx context.Context, path string, body, response any) error {
	return c.send(ctx, http.MethodPost, path, body, response)
}

func (c *apiClient) put(ctx context.Context, path string, body, response any) error {
	return c.send(ctx, http.MethodPut, path, body, response)
}

func (c *apiClient) send(ctx context.Context, method, path string, body, response any) error {
	var requestBody io.Reader

	if body != nil {
		encodedBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request to %s: %w", path, err)
		}

		requestBody = bytes.NewReader(encodedBody)
	}

	request, err := http.NewRequestWithContext(ctx, method, c.baseURL+"/api/v1"+path, requestBody)
	if err != nil {
		return err
	}

	request.Header.Set("Content-Type", "application/json")

	if c.sessionToken != "" {
		// A request carries only the cookie's name and value; HttpOnly and Secure apply to Set-Cookie.
		// nosemgrep: go.lang.security.audit.net.cookie-missing-httponly.cookie-missing-httponly, go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure
		request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: c.sessionToken})
	}

	httpResponse, err := c.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = httpResponse.Body.Close() }()

	c.rememberSessionCookie(httpResponse)

	responseBody, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return fmt.Errorf("read response from %s: %w", path, err)
	}

	if httpResponse.StatusCode >= http.StatusBadRequest {
		return &apiError{httpResponse.StatusCode, readRefusalReason(httpResponse.StatusCode, responseBody)}
	}

	if response == nil {
		return nil
	}

	if err := json.Unmarshal(responseBody, response); err != nil {
		return fmt.Errorf("decode response from %s: %w", path, err)
	}

	return nil
}

func readRefusalReason(statusCode int, responseBody []byte) string {
	var refusal struct {
		Detail string `json:"detail"`
	}
	if json.Unmarshal(responseBody, &refusal) == nil && refusal.Detail != "" {
		return refusal.Detail
	}

	if text := strings.TrimSpace(string(responseBody)); text != "" {
		return fmt.Sprintf("HTTP %d: %s", statusCode, text)
	}

	return fmt.Sprintf("HTTP %d", statusCode)
}

func isAPIRefusal(err error) bool {
	var refusal *apiError

	return errors.As(err, &refusal)
}

func (c *apiClient) rememberSessionCookie(response *http.Response) {
	for _, cookie := range response.Cookies() {
		if cookie.Name == sessionCookieName && cookie.Value != "" {
			c.sessionToken = cookie.Value
		}
	}
}
