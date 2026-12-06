package apiclient

import (
	"context"
	"net/http"
	"testing"
)

const SessionCookieName = "databasus_session"

// A test client sends the cookie explicitly instead of keeping a cookie jar, so a test can still
// send a token after the server deleted its cookie.
func WithSessionCookie(token string) ClientOption {
	return WithRequestEditorFn(func(_ context.Context, request *http.Request) error {
		// A request carries only the cookie's name and value; HttpOnly and Secure apply to Set-Cookie.
		// nosemgrep: go.lang.security.audit.net.cookie-missing-httponly.cookie-missing-httponly, go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure
		request.AddCookie(&http.Cookie{Name: SessionCookieName, Value: token})

		return nil
	})
}

func GetSessionCookie(response *http.Response) (*http.Cookie, bool) {
	for _, cookie := range response.Cookies() {
		if cookie.Name == SessionCookieName {
			return cookie, true
		}
	}

	return nil, false
}

func GetSessionToken(tb testing.TB, response *http.Response) string {
	tb.Helper()

	cookie, isSet := GetSessionCookie(response)
	if !isSet || cookie.Value == "" {
		tb.Fatalf("the response to %s %s set no session cookie", response.Request.Method, response.Request.URL.Path)
	}

	return cookie.Value
}
