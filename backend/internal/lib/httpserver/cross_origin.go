package httpserver

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"databasus-backend/internal/lib/apierror"
)

// RefuseCrossOriginChanges refuses a POST, PUT, PATCH or DELETE that the browser reports as coming
// from another site, before any other check, so a page elsewhere cannot act with the session cookie.
// It reads Sec-Fetch-Site first and falls back to comparing Origin with Host. A request with
// neither header did not come from a browser page and passes, as every read does.
func RefuseCrossOriginChanges(logger *slog.Logger) gin.HandlerFunc {
	protection := http.NewCrossOriginProtection()

	return func(ginContext *gin.Context) {
		err := protection.Check(ginContext.Request)
		if err != nil {
			logger.WarnContext(ginContext.Request.Context(), "refused a cross-origin request",
				slog.String("client_ip", ginContext.ClientIP()), slog.Any("error", err))

			apierror.Write(ginContext, errCrossOriginRequest)

			return
		}

		ginContext.Next()
	}
}
