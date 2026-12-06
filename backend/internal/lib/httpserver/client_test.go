package httpserver

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRememberClient(t *testing.T) {
	t.Parallel()

	t.Run("puts the client ip and user agent into the request context", func(t *testing.T) {
		t.Parallel()

		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/items", nil)
		request.RemoteAddr = "203.0.113.7:51234"
		request.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)")

		rememberedContext := serveAndGetHandlerContext(t, request)

		assert.Equal(t, "203.0.113.7", GetClientIP(rememberedContext))
		assert.Equal(t, "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)", GetClientUserAgent(rememberedContext))
	})

	httpsCases := []struct {
		name         string
		header       string
		value        string
		hasTLS       bool
		isUsingHTTPS bool
	}{
		{name: "a plain http request", header: "", value: "", hasTLS: false, isUsingHTTPS: false},
		{name: "a request over tls", header: "", value: "", hasTLS: true, isUsingHTTPS: true},
		{
			name:         "a proxy that reports https",
			header:       "X-Forwarded-Proto",
			value:        "https",
			hasTLS:       false,
			isUsingHTTPS: true,
		},
		{
			name:         "a proxy that reports http",
			header:       "X-Forwarded-Proto",
			value:        "http",
			hasTLS:       false,
			isUsingHTTPS: false,
		},
		{
			name:         "a page served over https",
			header:       "Origin",
			value:        "https://backups.example.com",
			hasTLS:       false,
			isUsingHTTPS: true,
		},
		{
			name:         "a page served over http",
			header:       "Origin",
			value:        "http://192.168.1.20:4005",
			hasTLS:       false,
			isUsingHTTPS: false,
		},
	}

	for _, httpsCase := range httpsCases {
		t.Run("reports whether the client uses https for "+httpsCase.name, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/sessions", nil)
			if httpsCase.header != "" {
				request.Header.Set(httpsCase.header, httpsCase.value)
			}

			if httpsCase.hasTLS {
				request.TLS = &tls.ConnectionState{}
			}

			rememberedContext := serveAndGetHandlerContext(t, request)

			assert.Equal(t, httpsCase.isUsingHTTPS, IsClientUsingHTTPS(rememberedContext))
		})
	}
}

func serveAndGetHandlerContext(t *testing.T, request *http.Request) context.Context {
	t.Helper()

	contextByRequest := make(chan context.Context, 1)
	engine := gin.New()
	engine.Use(RememberClient())
	engine.Handle(request.Method, request.URL.Path, func(ginContext *gin.Context) {
		contextByRequest <- ginContext.Request.Context()
		ginContext.Status(http.StatusNoContent)
	})

	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)

	require.Equal(t, http.StatusNoContent, response.Code)

	return <-contextByRequest
}
