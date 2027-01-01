package httpserver

import (
	"context"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"databasus-backend/internal/lib/logging"
)

const RequestIDHeader = "X-Request-Id"

type requestIDKey struct{}

// AssignRequestID ignores an inbound X-Request-Id: a client that picked its own ID could merge its
// actions into another user's trace.
func AssignRequestID() gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		ctx := ginContext.Request.Context()
		requestID, hasRequestID := ctx.Value(requestIDKey{}).(string)
		if !hasRequestID {
			requestID = uuid.NewString()
			ctx = context.WithValue(ctx, requestIDKey{}, requestID)
			ginContext.Request = ginContext.Request.WithContext(logging.With(ctx, slog.String("request_id", requestID)))
		}

		ginContext.Header(RequestIDHeader, requestID)
		ginContext.Next()
	}
}
