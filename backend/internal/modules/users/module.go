// Package users owns users, sign-in, password reset, instance settings and the global roles. Other
// modules reach it only through this file.
package users

import (
	"context"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/audit"
	"databasus-backend/internal/lib/background"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/lib/mailer"
	"databasus-backend/internal/lib/ratelimit"
	"databasus-backend/internal/modules/users/internal/accounts"
	"databasus-backend/internal/modules/users/internal/authenticator"
	usershttpapi "databasus-backend/internal/modules/users/internal/httpapi"
	"databasus-backend/internal/modules/users/internal/identity"
	"databasus-backend/internal/modules/users/internal/identityproof"
	"databasus-backend/internal/modules/users/internal/instancerecovery"
	"databasus-backend/internal/modules/users/internal/module"
	"databasus-backend/internal/modules/users/internal/oauth"
	"databasus-backend/internal/modules/users/internal/passwordreset"
	"databasus-backend/internal/modules/users/internal/sessions"
	"databasus-backend/internal/modules/users/internal/settings"
	"databasus-backend/internal/modules/users/internal/signin"
	"databasus-backend/internal/modules/users/internal/turnstile"
)

type (
	// Actor is the user a request runs for: the user ID and the global role.
	Actor = identity.Actor
	// User is a user as other modules see it, without the password or the identity provider IDs.
	User = identity.User
	// ConsoleUserRequest, ConsoleUserOutcome and ConsolePasswordChange describe the console
	// commands that create a user and change a password.
	ConsoleUserRequest    = accounts.ConsoleUserRequest
	ConsoleUserOutcome    = accounts.ConsoleUserOutcome
	ConsolePasswordChange = accounts.ConsolePasswordChange
	// IdentityProofBinding names what an emailed confirmation code authorizes: a purpose and the
	// operation's subject.
	IdentityProofBinding = identityproof.Binding
	// IdentityConfirmation says how root admin confirms an operation: with the app or with an
	// emailed code, and when that code expires.
	IdentityConfirmation = identityproof.Confirmation
	// UserSigningUpByInvitation is published inside the sign-up's transaction when the request
	// carries an invitation token, after the user is created.
	UserSigningUpByInvitation = signin.SigningUpByInvitation
	// UserSigningUpByInvitationHandler accepts the invitation in the sign-up's transaction; an error
	// rolls the new user back.
	UserSigningUpByInvitationHandler = signin.SigningUpByInvitationHandler
	// RecoveryTargetState is what the users tables of a startup recovery target hold.
	RecoveryTargetState = instancerecovery.State
)

const (
	RoleAdmin  = identity.RoleAdmin
	RoleMember = identity.RoleMember

	IdentityProofPurposeMasterKeyExport  = identityproof.PurposeMasterKeyExport
	IdentityProofPurposeInstanceRecovery = identityproof.PurposeInstanceRecovery
)

// InspectRecoveryTarget reads the users tables of a startup recovery target before any migration
// runs, so recovery can refuse a target that holds accounts or changed settings. The database may
// be fresh or of an older schema; it is not changed.
func InspectRecoveryTarget(ctx context.Context, db *gorm.DB) (RecoveryTargetState, error) {
	return instancerecovery.NewService(instancerecovery.NewRepositories(db)).Inspect(ctx)
}

// NormalizeRecoveredState ends, in a database a recovery staged, every session and code of the lost
// instance.
func NormalizeRecoveredState(ctx context.Context, db *gorm.DB) error {
	return instancerecovery.NewService(instancerecovery.NewRepositories(db)).NormalizeRecoveredState(ctx)
}

func WithActor(ctx context.Context, actor Actor) context.Context {
	return identity.WithActor(ctx, actor)
}

func GetActor(ctx context.Context) (Actor, bool) {
	return identity.GetActor(ctx)
}

func RequireActor(ctx context.Context) (Actor, error) {
	return identity.RequireActor(ctx)
}

func RefuseMixedCredentials(ginContext *gin.Context) {
	usershttpapi.RefuseMixedCredentials(ginContext)
}

type Module interface {
	// The contract guard must run first to set each operation's access mark.
	GetAccessMiddleware() gin.HandlerFunc
	RequirePersonalToken(*gin.Context)
	RegisterRoutes(routes gin.IRouter, hooks *apierror.Hooks)
	GetJobs() []background.Job
	// SubscribeToUserSigningUpByInvitation is called by internal/app while it builds the
	// application. Without a subscriber a sign-up with an invitation token answers
	// invitation_not_found.
	SubscribeToUserSigningUpByInvitation(handler UserSigningUpByInvitationHandler)

	// GetUser and GetUserByEmail report false when no user matches.
	GetUser(ctx context.Context, userID uuid.UUID) (User, bool, error)
	// GetUsers leaves out the IDs that match no user.
	GetUsers(ctx context.Context, userIDs []uuid.UUID) ([]User, error)
	GetUserByEmail(ctx context.Context, email string) (User, bool, error)
	// RequireRootAdmin answers permission_denied unless the actor is the active root admin. Root
	// admin is the persisted bootstrap designation; the global role ADMIN alone does not grant it.
	RequireRootAdmin(ctx context.Context, actor Actor) (User, error)
	// GetRootAdmin reports false when the instance has no root admin yet.
	GetRootAdmin(ctx context.Context) (User, bool, error)
	// SendIdentityCode asks for root admin's second factor. With a connected app it sends nothing and
	// answers the app method; otherwise it emails a five-minute code bound to the session and the
	// binding. It answers identity_proof_unavailable while two-factor sign-in is off, or when root
	// admin has no app and mail cannot reach them, and rate_limited within a minute of another code.
	SendIdentityCode(ctx context.Context, actor Actor, binding IdentityProofBinding) (IdentityConfirmation, error)
	// VerifyIdentityCode consumes root admin's app code or recovery code when root admin has an app,
	// and a code emailed for this session and binding otherwise. Any other code answers
	// identity_proof_invalid, and too many wrong app codes answer too_many_wrong_codes.
	VerifyIdentityCode(ctx context.Context, actor Actor, binding IdentityProofBinding, code *string) error
	// CanInviteUsers answers the instance settings for a user who is not an instance admin; an
	// instance admin always may.
	CanInviteUsers(ctx context.Context, actor Actor) (bool, error)
	// CanCreateWorkspaces answers the instance settings for a user who is not an instance admin; an
	// instance admin always may.
	CanCreateWorkspaces(ctx context.Context, actor Actor) (bool, error)
	GetUserCount(ctx context.Context) (int64, error)
	HasAPITokens(context.Context) (bool, error)
	SubscribeToAPITokenIssued(func(context.Context))
	SubscribeToAITokenUse(func(context.Context))
	IsTwoFactorAuthRequired(ctx context.Context) (bool, error)

	// The console methods serve the commands an operator runs inside the instance. They take no
	// actor: whoever runs them can already run anything there.
	CreateUserFromConsole(ctx context.Context, request ConsoleUserRequest) (ConsoleUserOutcome, error)
	CreateAPITokenFromConsole(ctx context.Context, email string) (string, error)
	ChangePasswordFromConsole(ctx context.Context, change ConsolePasswordChange) error
	// DisableTwoFactorAuth reports false when the second factor was already off. Connected apps
	// stay connected.
	DisableTwoFactorAuth(ctx context.Context) (bool, error)
	// ResetAuthenticatorAppFromConsole removes one account's app and recovery codes. It reports false
	// when the account had no app, and fails when no account has the address.
	ResetAuthenticatorAppFromConsole(ctx context.Context, email string) (bool, error)
	RenderAdminListing(ctx context.Context) (string, error)
}

type DevSeedAccount = accounts.DevSeedAccount

type DevSeedAdmin interface {
	EnsureBootstrapAdmin(ctx context.Context, account DevSeedAccount) (bool, error)
}

type DevSeedAdminDeps struct {
	DB         *gorm.DB
	Transactor *database.Transactor
	AuditLog   *audit.Log
}

func NewDevSeedAdmin(deps DevSeedAdminDeps) DevSeedAdmin {
	return accounts.NewDevSeedAdmin(accounts.DevSeedAdminDeps{
		Repositories: accounts.NewRepositories(deps.DB),
		Transactor:   deps.Transactor,
		AuditLog:     deps.AuditLog,
	})
}

type Deps struct {
	InstallationType string
	DB               *gorm.DB
	Transactor       *database.Transactor
	Clock            clock.Source
	Logger           *slog.Logger
	MasterKey        *crypto.MasterKey
	Mailer           mailer.Sender
	AuditLog         *audit.Log
	RateLimiter      ratelimit.Counter
	Turnstile        TurnstileSettings
	GitHub           GitHubSettings
	Google           GoogleSettings

	IsPublicURLConfigured bool
}

// TurnstileSettings configure the human-verification challenge of sign-up, sign-in and the second
// factor. An empty SecretKey turns the challenge off.
type TurnstileSettings struct {
	SecretKey string
	VerifyURL string
}

type (
	// GitHubSettings and GoogleSettings configure sign-in with the provider. An empty client ID or
	// secret turns it off.
	GitHubSettings = oauth.GitHubSettings
	GoogleSettings = oauth.GoogleSettings
)

func New(deps Deps) Module {
	accountRepositories := accounts.NewRepositories(deps.DB)
	directory := accounts.NewDirectory(accountRepositories)

	settingsService := settings.NewService(settings.Deps{
		InstallationType: deps.InstallationType,
		Repositories:     settings.NewRepositories(deps.DB),
		Transactor:       deps.Transactor,
		Users:            directory,
		AuditLog:         deps.AuditLog,
		Mailer:           deps.Mailer,
		RateLimiter:      deps.RateLimiter,
		Logger:           deps.Logger,

		IsPublicURLConfigured: deps.IsPublicURLConfigured,
	})

	sessionsService := sessions.NewService(sessions.Deps{
		Repositories: sessions.NewRepositories(deps.DB),
		Clock:        deps.Clock,
	})

	authenticatorService := authenticator.NewService(authenticator.Deps{
		Repositories: authenticator.NewRepositories(deps.DB),
		Transactor:   deps.Transactor,
		Clock:        deps.Clock,
		MasterKey:    deps.MasterKey,
		Users:        directory,
		Settings:     settingsService,
		Sessions:     sessionsService,
		AuditLog:     deps.AuditLog,
		Logger:       deps.Logger,
	})

	accountsService := accounts.NewService(accounts.Deps{
		Repositories:  accountRepositories,
		Transactor:    deps.Transactor,
		Clock:         deps.Clock,
		AuditLog:      deps.AuditLog,
		Settings:      settingsService,
		Authenticator: authenticatorService,
		Sessions:      sessionsService,
		Logger:        deps.Logger,
	})

	turnstileClient := turnstile.New(turnstile.Deps{
		SecretKey: deps.Turnstile.SecretKey,
		VerifyURL: deps.Turnstile.VerifyURL,
		Logger:    deps.Logger,
	})

	signInService := signin.NewService(signin.Deps{
		Repositories:  signin.NewRepositories(deps.DB),
		Transactor:    deps.Transactor,
		Clock:         deps.Clock,
		Sessions:      sessionsService,
		Accounts:      accountsService,
		Authenticator: authenticatorService,
		Settings:      settingsService,
		AuditLog:      deps.AuditLog,
		Mailer:        deps.Mailer,
		RateLimiter:   deps.RateLimiter,
		Turnstile:     turnstileClient,
		GitHub:        oauth.NewGitHub(deps.GitHub),
		Google:        oauth.NewGoogle(deps.Google),
		Logger:        deps.Logger,
	})

	identityProofService := identityproof.NewService(identityproof.Deps{
		Repositories:  identityproof.NewRepositories(deps.DB),
		Transactor:    deps.Transactor,
		Clock:         deps.Clock,
		Accounts:      accountsService,
		Directory:     directory,
		Authenticator: authenticatorService,
		Settings:      settingsService,
		Mailer:        deps.Mailer,
		AuditLog:      deps.AuditLog,
		Logger:        deps.Logger,
	})

	passwordResetService := passwordreset.NewService(passwordreset.Deps{
		Repositories: passwordreset.NewRepositories(deps.DB),
		Transactor:   deps.Transactor,
		Clock:        deps.Clock,
		Accounts:     accountsService,
		AuditLog:     deps.AuditLog,
		Mailer:       deps.Mailer,
		RateLimiter:  deps.RateLimiter,
		Turnstile:    turnstileClient,
		Logger:       deps.Logger,
	})

	return module.New(module.Deps{
		Directory:     directory,
		Accounts:      accountsService,
		PasswordReset: passwordResetService,
		Settings:      settingsService,
		SignIn:        signInService,
		IdentityProof: identityProofService,
		Authenticator: authenticatorService,
		Access:        usershttpapi.NewAccess(signInService, deps.Logger),
		Handler: usershttpapi.NewHandler(usershttpapi.Deps{
			SignIn:        signInService,
			Accounts:      accountsService,
			Authenticator: authenticatorService,
			Settings:      settingsService,
			PasswordReset: passwordResetService,
			Sessions:      sessionsService,
		}),
		Logger: deps.Logger,
	})
}
