package httpapi

import (
	"errors"
	"log/slog"

	"github.com/gin-gonic/gin"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/httpserver"
	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/modules/users/internal/identity"
	"databasus-backend/internal/modules/users/internal/signin"
)

type Access struct {
	signIn *signin.Service
	logger *slog.Logger
}

func NewAccess(signIn *signin.Service, logger *slog.Logger) *Access {
	return &Access{signIn: signIn, logger: logger}
}

// GetAccessMiddleware enforces the access mark that the contract guard put into the request
// context. A public operation runs without a session and ignores the cookie; any other needs a
// valid session, and an admin operation also the admin role.
func (a *Access) GetAccessMiddleware() gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		mark := httpserver.GetAccessMark(ginContext.Request.Context())
		if mark == httpserver.AccessMarkPublic {
			ginContext.Next()

			return
		}

		actor, isSignedIn := a.signInRequest(ginContext)
		if !isSignedIn {
			return
		}

		if mark == httpserver.AccessMarkAdmin && !actor.IsAdmin() {
			a.logger.WarnContext(ginContext.Request.Context(), "rejected a request from a user who is not an admin",
				slog.String("client_ip", ginContext.ClientIP()))

			apierror.Write(ginContext, errNotAdmin)

			return
		}

		ginContext.Next()
	}
}

// signInRequest puts the actor of the request's session into its context, or answers the request
// and reports false.
func (a *Access) signInRequest(ginContext *gin.Context) (identity.Actor, bool) {
	ctx := ginContext.Request.Context()

	token, err := ginContext.Cookie(sessionCookieName)
	if err != nil || token == "" {
		a.logger.WarnContext(ctx, "rejected a request without a session cookie",
			slog.String("client_ip", ginContext.ClientIP()))

		apierror.Write(ginContext, errUnauthenticated)

		return identity.Actor{}, false
	}

	actor, session, err := a.signIn.Authenticate(ctx, token)
	if errors.Is(err, signin.ErrInvalidSession) {
		a.logger.WarnContext(ctx, "rejected a request with an invalid session",
			slog.String("client_ip", ginContext.ClientIP()), slog.Any("error", err))

		apierror.Write(ginContext, errUnauthenticated)

		return identity.Actor{}, false
	}

	if err != nil {
		a.logger.ErrorContext(ctx, "failed to check a session", slog.Any("error", err))

		apierror.Write(ginContext, apierror.NewInternalProblem())

		return identity.Actor{}, false
	}

	ginContext.Request = ginContext.Request.WithContext(
		logging.With(
			identity.WithSession(identity.WithActor(ctx, actor), session.ID, session.TokenSha256),
			slog.String("user_id", actor.UserID.String()),
		),
	)

	// An operation that sets the cookie itself, such as a sign-out, replaces this header.
	if session.IsUseRecorded {
		ginContext.Header("Set-Cookie", newSessionCookie(ctx, token))
	}

	return actor, true
}
