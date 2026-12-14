package signin

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/audit"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/lib/database"
	"databasus-backend/internal/lib/httpserver"
	"databasus-backend/internal/lib/mailer"
	"databasus-backend/internal/lib/ratelimit"
	"databasus-backend/internal/modules/users/internal/accounts"
	"databasus-backend/internal/modules/users/internal/authenticator"
	"databasus-backend/internal/modules/users/internal/oauth"
	"databasus-backend/internal/modules/users/internal/sessions"
	"databasus-backend/internal/modules/users/internal/settings"
	"databasus-backend/internal/modules/users/internal/turnstile"
)

type Deps struct {
	Repositories  Repositories
	Transactor    *database.Transactor
	Clock         clock.Source
	Sessions      *sessions.Service
	Accounts      *accounts.Service
	Authenticator *authenticator.Service
	Settings      *settings.Service
	AuditLog      *audit.Log
	Mailer        mailer.Sender
	RateLimiter   ratelimit.Counter
	Turnstile     *turnstile.Client
	GitHub        *oauth.GitHub
	Google        *oauth.Google
	Logger        *slog.Logger
}

type Service struct {
	pendingSignIns *pendingSignInRepository
	transactor     *database.Transactor
	clock          clock.Source
	sessions       *sessions.Service
	accounts       *accounts.Service
	authenticator  *authenticator.Service
	settings       *settings.Service
	auditLog       *audit.Log
	mailer         mailer.Sender
	rateLimiter    ratelimit.Counter
	turnstile      *turnstile.Client
	gitHub         *oauth.GitHub
	google         *oauth.Google
	logger         *slog.Logger

	invitationHandlers []SigningUpByInvitationHandler
}

func NewService(deps Deps) *Service {
	return &Service{
		pendingSignIns:     deps.Repositories.pendingSignIns,
		transactor:         deps.Transactor,
		clock:              deps.Clock,
		sessions:           deps.Sessions,
		accounts:           deps.Accounts,
		authenticator:      deps.Authenticator,
		settings:           deps.Settings,
		auditLog:           deps.AuditLog,
		mailer:             deps.Mailer,
		rateLimiter:        deps.RateLimiter,
		turnstile:          deps.Turnstile,
		gitHub:             deps.GitHub,
		google:             deps.Google,
		logger:             deps.Logger,
		invitationHandlers: nil,
	}
}

// Session is a signed-in user with the token that only the cookie of the completing response carries.
type Session struct {
	UserID uuid.UUID
	Token  string
}

// PendingSignInView names the pending sign-in, the address of its user and what it waits for. Setup
// carries the new secret only for a pending sign-in that waits for an app setup, and only in the
// answer of the password step that started it.
type PendingSignInView struct {
	PendingSignInID uuid.UUID
	Email           string
	Kind            PendingSignInKind
	Setup           *authenticator.StartedAuthenticatorAppSetup
}

// SignInOutcome holds exactly one of a session and a pending sign-in.
type SignInOutcome struct {
	Session       *Session
	PendingSignIn *PendingSignInView
}

type SignInOptions struct {
	InstallationType   string
	HasAnyUser         bool
	IsRegistrationOpen bool
}

func (s *Service) GetSignInOptions(ctx context.Context) (SignInOptions, error) {
	hasAnyUser, err := s.accounts.HasAnyUser(ctx)
	if err != nil {
		return SignInOptions{}, err
	}

	instanceSettings, err := s.settings.GetInstanceSettings(ctx)
	if err != nil {
		return SignInOptions{}, err
	}

	return SignInOptions{
		InstallationType:   instanceSettings.InstallationType,
		HasAnyUser:         hasAnyUser,
		IsRegistrationOpen: instanceSettings.IsAllowExternalRegistrations,
	}, nil
}

// A password replacement or a deactivation that committed after the password proof refuses the
// sign-in, and one that commits later waits for this transaction and ends the new session with the
// others.
func (s *Service) completeSignIn(ctx context.Context, user accounts.UserRecord) (Session, error) {
	var session Session

	err := s.transactor.Transaction(ctx, func(ctx context.Context) error {
		current, isFound, err := s.accounts.GetRecordHeldUntilCommit(ctx, user.ID)
		if err != nil {
			return err
		}

		if !isFound || current.PasswordVersion != user.PasswordVersion {
			return ErrPasswordIncorrect
		}

		if !current.IsActive() {
			return ErrUserDeactivated
		}

		session, err = s.issueSession(ctx, current)
		if err != nil {
			return err
		}

		return s.recordAuditEvent(ctx, current, "User signed in with email: "+current.Email)
	})
	if err != nil {
		return Session{}, err
	}

	s.logger.InfoContext(ctx, "user signed in", slog.String("user_id", user.ID.String()))

	return session, nil
}

func (s *Service) issueSession(ctx context.Context, user accounts.UserRecord) (Session, error) {
	device := sessions.ClassifyDevice(httpserver.GetClientUserAgent(ctx))

	issued, err := s.sessions.Issue(ctx, user.ID, device)
	if err != nil {
		return Session{}, err
	}

	return Session{UserID: user.ID, Token: issued.Token}, nil
}

func (s *Service) checkRegistrationOpen(ctx context.Context) error {
	instanceSettings, err := s.settings.GetSettings(ctx)
	if err != nil {
		return err
	}

	if !instanceSettings.IsAllowExternalRegistrations {
		return ErrRegistrationClosed
	}

	return nil
}

// checkRateLimit refuses the attempt when the limiter refuses it or cannot evaluate it, and logs
// a limiter failure without the identifier.
func (s *Service) checkRateLimit(ctx context.Context, attempt ratelimit.Attempt) error {
	isAllowed, err := s.rateLimiter.RecordAttemptAndCheckIsAllowed(ctx, attempt)
	if err != nil {
		s.logger.ErrorContext(ctx, "failed to evaluate a rate limit",
			slog.String("scope", attempt.Scope), slog.Any("error", err))

		return ErrRateLimited
	}

	if !isAllowed {
		return ErrRateLimited
	}

	return nil
}

func (s *Service) recordAuditEvent(ctx context.Context, author accounts.UserRecord, message string) error {
	return s.auditLog.Record(ctx, audit.Event{
		Author:      author.ToUser().GetAuditAuthor(),
		WorkspaceID: nil,
		Message:     message,
	})
}
