package httpapi

import (
	"context"
	"net/http"
	"time"

	"databasus-backend/internal/lib/httpserver"
)

const sessionCookieName = "databasus_session"

// sessionCookiePath keeps the cookie off the page's own requests, which never need it.
const sessionCookiePath = "/api"

// sessionCookieLifetime is the longest lifetime browsers accept for a cookie. A session itself has no
// time limit, so the access middleware renews the cookie while the browser keeps using it.
const sessionCookieLifetime = 400 * 24 * time.Hour

// newSessionCookie is the Set-Cookie value of a completed sign-in and of a renewal. Secure follows
// what the browser reported, because a browser on plain HTTP drops a Secure cookie.
func newSessionCookie(ctx context.Context, token string) string {
	return buildSessionCookie(ctx, token, int(sessionCookieLifetime.Seconds()))
}

func newSessionCookieDeletion(ctx context.Context) string {
	return buildSessionCookie(ctx, "", -1)
}

func buildSessionCookie(ctx context.Context, value string, maxAge int) string {
	// Secure follows the browser's scheme, as newSessionCookie explains.
	// nosemgrep: go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure
	cookie := http.Cookie{
		Name:     sessionCookieName,
		Value:    value,
		Path:     sessionCookiePath,
		MaxAge:   maxAge,
		Secure:   httpserver.IsClientUsingHTTPS(ctx),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}

	return cookie.String()
}
