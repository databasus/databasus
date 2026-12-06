package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/httpserver"
)

func TestSessionCookie(t *testing.T) {
	t.Parallel()

	t.Run("sets the token for 400 days on the api path only, hidden from scripts", func(t *testing.T) {
		t.Parallel()
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/sessions", nil)

		cookie := buildCookieForRequest(t, request, func(ginContext *gin.Context) string {
			return newSessionCookie(ginContext.Request.Context(), "session-token")
		})

		assert.Equal(
			t,
			"databasus_session=session-token; Path=/api; Max-Age=34560000; HttpOnly; SameSite=Strict",
			cookie,
		)
	})

	t.Run("deletes the cookie with the same name and path", func(t *testing.T) {
		t.Parallel()
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/sign-outs", nil)

		cookie := buildCookieForRequest(t, request, func(ginContext *gin.Context) string {
			return newSessionCookieDeletion(ginContext.Request.Context())
		})

		assert.Equal(t, "databasus_session=; Path=/api; Max-Age=0; HttpOnly; SameSite=Strict", cookie)
	})

	t.Run("marks the cookie Secure when the browser uses https", func(t *testing.T) {
		t.Parallel()
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/sessions", nil)
		request.Header.Set("X-Forwarded-Proto", "https")

		cookie := buildCookieForRequest(t, request, func(ginContext *gin.Context) string {
			return newSessionCookie(ginContext.Request.Context(), "session-token")
		})

		assert.Equal(t,
			"databasus_session=session-token; Path=/api; Max-Age=34560000; HttpOnly; Secure; SameSite=Strict", cookie)
	})
}

func buildCookieForRequest(t *testing.T, request *http.Request, buildCookie func(*gin.Context) string) string {
	t.Helper()

	cookieByRequest := make(chan string, 1)
	engine := gin.New()
	engine.Use(httpserver.RememberClient())
	engine.POST(request.URL.Path, func(ginContext *gin.Context) {
		cookieByRequest <- buildCookie(ginContext)
		ginContext.Status(http.StatusNoContent)
	})

	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)

	require.Equal(t, http.StatusNoContent, response.Code)

	return <-cookieByRequest
}
