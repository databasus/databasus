// Package module implements the users.Module contract on top of the module's services.
package module

import (
	"context"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/modules/users/internal/accounts"
	"databasus-backend/internal/modules/users/internal/authenticator"
	usershttpapi "databasus-backend/internal/modules/users/internal/httpapi"
	"databasus-backend/internal/modules/users/internal/identity"
	"databasus-backend/internal/modules/users/internal/identityproof"
	"databasus-backend/internal/modules/users/internal/passwordreset"
	"databasus-backend/internal/modules/users/internal/settings"
	"databasus-backend/internal/modules/users/internal/signin"
)

type Deps struct {
	Directory     *accounts.Directory
	Accounts      *accounts.Service
	PasswordReset *passwordreset.Service
	Settings      *settings.Service
	SignIn        *signin.Service
	IdentityProof *identityproof.Service
	Authenticator *authenticator.Service
	Access        *usershttpapi.Access
	Handler       *usershttpapi.Handler
	Logger        *slog.Logger
}

type Module struct {
	directory     *accounts.Directory
	accounts      *accounts.Service
	passwordReset *passwordreset.Service
	settings      *settings.Service
	signIn        *signin.Service
	identityProof *identityproof.Service
	authenticator *authenticator.Service
	access        *usershttpapi.Access
	handler       *usershttpapi.Handler
	logger        *slog.Logger
}

func New(deps Deps) *Module {
	return &Module{
		directory:     deps.Directory,
		accounts:      deps.Accounts,
		passwordReset: deps.PasswordReset,
		settings:      deps.Settings,
		signIn:        deps.SignIn,
		identityProof: deps.IdentityProof,
		authenticator: deps.Authenticator,
		access:        deps.Access,
		handler:       deps.Handler,
		logger:        deps.Logger,
	}
}

func (m *Module) RequirePersonalToken(ginContext *gin.Context) {
	m.access.RequirePersonalToken(ginContext)
}

func (m *Module) GetAccessMiddleware() gin.HandlerFunc {
	return m.access.GetAccessMiddleware()
}

func (m *Module) RegisterRoutes(routes gin.IRouter, hooks *apierror.Hooks) {
	usershttpapi.RegisterHandlersWithOptions(
		routes,
		usershttpapi.NewStrictHandlerWithOptions(m.handler, nil, usershttpapi.StrictGinServerOptions{
			RequestErrorHandlerFunc:  hooks.HandleRequestError,
			HandlerErrorFunc:         hooks.HandleHandlerError,
			ResponseErrorHandlerFunc: hooks.HandleResponseError,
		}),
		usershttpapi.GinServerOptions{BaseURL: "", Middlewares: nil, ErrorHandler: hooks.HandleParameterError},
	)
}

func (m *Module) SubscribeToUserSigningUpByInvitation(handler signin.SigningUpByInvitationHandler) {
	m.signIn.SubscribeToSigningUpByInvitation(handler)
}

func (m *Module) GetJobs() []background.Job {
	return []background.Job{m.newExpiredCodesCleanupJob()}
}

func (m *Module) GetUser(ctx context.Context, userID uuid.UUID) (identity.User, bool, error) {
	return m.directory.GetUser(ctx, userID)
}

func (m *Module) GetUsers(ctx context.Context, userIDs []uuid.UUID) ([]identity.User, error) {
	return m.directory.GetUsers(ctx, userIDs)
}

func (m *Module) RequireRootAdmin(ctx context.Context, actor identity.Actor) (identity.User, error) {
	return m.directory.RequireRootAdmin(ctx, actor)
}

func (m *Module) GetRootAdmin(ctx context.Context) (identity.User, bool, error) {
	return m.directory.GetRootAdmin(ctx)
}

func (m *Module) SendIdentityCode(
	ctx context.Context,
	actor identity.Actor,
	binding identityproof.Binding,
) (identityproof.Confirmation, error) {
	return m.identityProof.SendCode(ctx, actor, binding)
}

func (m *Module) VerifyIdentityCode(
	ctx context.Context,
	actor identity.Actor,
	binding identityproof.Binding,
	code *string,
) error {
	return m.identityProof.Verify(ctx, actor, binding, code)
}

func (m *Module) GetUserByEmail(ctx context.Context, email string) (identity.User, bool, error) {
	return m.directory.GetUserByEmail(ctx, email)
}

func (m *Module) CanInviteUsers(ctx context.Context, actor identity.Actor) (bool, error) {
	return m.settings.CanInviteUsers(ctx, actor)
}

func (m *Module) CanCreateWorkspaces(ctx context.Context, actor identity.Actor) (bool, error) {
	return m.settings.CanCreateWorkspaces(ctx, actor)
}

func (m *Module) IsTwoFactorAuthRequired(ctx context.Context) (bool, error) {
	requirement, err := m.settings.GetTwoFactorRequirement(ctx)
	if err != nil {
		return false, err
	}

	return requirement.IsRequired(), nil
}

func (m *Module) GetUserCount(ctx context.Context) (int64, error) {
	return m.directory.GetUserCount(ctx)
}

func (m *Module) SubscribeToAPITokenIssued(handler func(context.Context)) {
	m.accounts.SubscribeToAPITokenIssued(handler)
}

func (m *Module) SubscribeToAITokenUse(handler func(context.Context)) {
	m.access.SubscribeToAITokenUse(handler)
}

func (m *Module) HasAPITokens(ctx context.Context) (bool, error) {
	return m.accounts.HasAPITokens(ctx)
}

func (m *Module) CreateAPITokenFromConsole(ctx context.Context, email string) (string, error) {
	return m.accounts.CreateAPITokenFromConsole(ctx, email)
}

func (m *Module) CreateUserFromConsole(
	ctx context.Context,
	request accounts.ConsoleUserRequest,
) (accounts.ConsoleUserOutcome, error) {
	return m.accounts.CreateUserFromConsole(ctx, request)
}

func (m *Module) ChangePasswordFromConsole(ctx context.Context, change accounts.ConsolePasswordChange) error {
	return m.accounts.ChangePasswordFromConsole(ctx, change)
}

func (m *Module) DisableTwoFactorAuth(ctx context.Context) (bool, error) {
	return m.settings.DisableTwoFactorAuthFromConsole(ctx)
}

func (m *Module) ResetAuthenticatorAppFromConsole(ctx context.Context, email string) (bool, error) {
	return m.authenticator.ResetAppFromConsole(ctx, email)
}

func (m *Module) RenderAdminListing(ctx context.Context) (string, error) {
	return m.accounts.RenderAdminListing(ctx)
}
