package httpserver

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
)

type clientKey struct{}

type client struct {
	ip           string
	userAgent    string
	isUsingHTTPS bool
}

// RememberClient puts what the request says about its client into the request context, so a
// service or a strict handler that sees only a context can read it: the IP for human verification,
// the User-Agent for the session device and whether the browser reached the instance over HTTPS
// for the session cookie.
func RememberClient() gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		request := ginContext.Request
		remembered := client{
			ip:           ginContext.ClientIP(),
			userAgent:    request.UserAgent(),
			isUsingHTTPS: isRequestFromHTTPS(ginContext),
		}

		ginContext.Request = request.WithContext(context.WithValue(request.Context(), clientKey{}, remembered))

		ginContext.Next()
	}
}

func GetClientIP(ctx context.Context) string {
	return getClient(ctx).ip
}

func GetClientUserAgent(ctx context.Context) string {
	return getClient(ctx).userAgent
}

// IsClientUsingHTTPS trusts the forwarding header and the Origin without a list of trusted
// proxies, because the answer only decides whether that same client's own cookie is Secure.
func IsClientUsingHTTPS(ctx context.Context) bool {
	return getClient(ctx).isUsingHTTPS
}

func getClient(ctx context.Context) client {
	remembered, _ := ctx.Value(clientKey{}).(client)

	return remembered
}

func isRequestFromHTTPS(ginContext *gin.Context) bool {
	if ginContext.Request.TLS != nil {
		return true
	}

	if strings.EqualFold(ginContext.GetHeader("X-Forwarded-Proto"), "https") {
		return true
	}

	return strings.HasPrefix(strings.ToLower(ginContext.GetHeader("Origin")), "https://")
}
