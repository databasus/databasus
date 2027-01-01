package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/httpserver"
	"databasus-backend/internal/lib/logging"
	"databasus-backend/internal/modules/users/internal/identity"
	"databasus-backend/internal/modules/users/internal/sessions"
	"databasus-backend/internal/modules/users/internal/signin"
)

type Access struct {
	onAITokenUse func(context.Context)
	signIn       *signin.Service
	logger       *slog.Logger
}

func NewAccess(signIn *signin.Service, logger *slog.Logger) *Access {
	return &Access{signIn: signIn, logger: logger, onAITokenUse: nil}
}

func (a *Access) SubscribeToAITokenUse(handler func(context.Context)) {
	a.onAITokenUse = handler
}

func getRequestTokensOrRejectMixedCredentials(ginContext *gin.Context) (requestTokens, bool) {
	cookie, cookieErr := ginContext.Cookie(sessionCookieName)
	bearer, hasBearer := getBearer(ginContext.Request.Header.Values("Authorization"))

	if cookieErr == nil && hasBearer {
		apierror.Write(ginContext, errMixedCredentials)

		return requestTokens{}, false
	}

	return requestTokens{cookie: cookie, bearer: bearer}, true
}

func RefuseMixedCredentials(ginContext *gin.Context) {
	if _, isValid := getRequestTokensOrRejectMixedCredentials(ginContext); isValid {
		ginContext.Next()
	}
}

func (a *Access) RequirePersonalToken(ginContext *gin.Context) {
	tokens, isValid := getRequestTokensOrRejectMixedCredentials(ginContext)
	if !isValid {
		return
	}

	if tokens.bearer == "" {
		apierror.Write(ginContext, errUnauthenticated)
		return
	}

	// Only the selected user API route may attach an actor to its context.
	request := ginContext.Request
	if _, isSignedIn := a.signInRequest(ginContext, tokens); isSignedIn {
		ginContext.Request = request
		ginContext.Next()
	}
}

func (a *Access) GetAccessMiddleware() gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		tokens, isValid := getRequestTokensOrRejectMixedCredentials(ginContext)
		if !isValid {
			return
		}

		mark := httpserver.GetAccessMark(ginContext.Request.Context())
		if mark == httpserver.AccessMarkPublic {
			ginContext.Next()

			return
		}

		actor, isSignedIn := a.signInRequest(ginContext, tokens)
		if !isSignedIn {
			return
		}

		if a.onAITokenUse != nil && tokens.bearer != "" && ginContext.GetHeader("X-Databasus-Client") == "ai" {
			a.onAITokenUse(ginContext.Request.Context())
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

// A malformed Bearer value still counts as present for the mixed credential check.
func getBearer(headers []string) (string, bool) {
	for _, header := range headers {
		for value := range strings.SplitSeq(header, ",") {
			fields := strings.Fields(value)
			if len(fields) == 0 || !strings.EqualFold(fields[0], "Bearer") {
				continue
			}

			if len(headers) != 1 || value != header || len(fields) != 2 || !strings.HasPrefix(fields[1], "dbs_") {
				return "", true
			}

			return fields[1], true
		}
	}

	return "", false
}

type requestTokens struct {
	cookie string
	bearer string
}

func (a *Access) signInRequest(ginContext *gin.Context, tokens requestTokens) (identity.Actor, bool) {
	ctx := ginContext.Request.Context()

	var actor identity.Actor
	var err error

	switch {
	case tokens.bearer != "":
		digest := sessions.GetTokenSha256(tokens.bearer)
		actor, err = a.signIn.AuthenticateAPIToken(ctx, digest)
		ctx = identity.WithCredential(ctx, uuid.Nil, digest)
	case tokens.cookie != "":
		var session sessions.Current
		actor, session, err = a.signIn.Authenticate(ctx, tokens.cookie)
		ctx = identity.WithCredential(ctx, session.ID, session.TokenSha256)

		if err == nil && session.IsUseRecorded {
			ginContext.Header("Set-Cookie", newSessionCookie(ctx, tokens.cookie))
		}
	default:
		err = signin.ErrInvalidCredential
	}

	if errors.Is(err, signin.ErrInvalidCredential) {
		a.logger.WarnContext(ctx, "rejected a request without a valid user credential",
			slog.String("client_ip", ginContext.ClientIP()))

		apierror.Write(ginContext, errUnauthenticated)

		return identity.Actor{}, false
	}

	if err != nil {
		a.logger.ErrorContext(ctx, "failed to check a user credential", slog.Any("error", err))

		apierror.Write(ginContext, apierror.NewInternalProblem())

		return identity.Actor{}, false
	}

	ginContext.Request = ginContext.Request.WithContext(
		logging.With(
			identity.WithActor(ctx, actor),
			slog.String("user_id", actor.UserID.String()),
		),
	)

	return actor, true
}
