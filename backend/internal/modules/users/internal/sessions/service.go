package sessions

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/lib/clock"
	"databasus-backend/internal/modules/users/internal/identity"
)

type Deps struct {
	Repositories Repositories
	Clock        clock.Source
}

type Service struct {
	sessions *sessionRepository
	clock    clock.Source
}

func NewService(deps Deps) *Service {
	return &Service{sessions: deps.Repositories.sessions, clock: deps.Clock}
}

// Issue runs inside the sign-in's transaction when there is one, so a sign-in that rolls back leaves
// no session.
func (s *Service) Issue(ctx context.Context, userID uuid.UUID, device Device) (Issued, error) {
	token, err := newToken()
	if err != nil {
		return Issued{}, err
	}

	now := s.clock.Now().UTC()
	session := Session{
		ID:          uuid.New(),
		UserID:      userID,
		TokenSha256: GetTokenSha256(token),
		Device:      device,
		CreatedAt:   now,
		LastUsedAt:  now,
	}

	err = s.sessions.insert(ctx, session)
	if err != nil {
		return Issued{}, err
	}

	return Issued{Session: session, Token: token}, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (Current, error) {
	session, isFound, err := s.sessions.getByTokenSha256(ctx, GetTokenSha256(token))
	if err != nil {
		return Current{}, err
	}

	if !isFound {
		return Current{}, ErrSessionNotFound
	}

	isUseRecorded, err := s.sessions.recordUse(ctx, session.ID, s.clock.Now().UTC())
	if err != nil {
		return Current{}, err
	}

	return Current{
		ID: session.ID, UserID: session.UserID, TokenSha256: session.TokenSha256, IsUseRecorded: isUseRecorded,
	}, nil
}

// ListOwnSessions lists only the signed-in user's own sessions and marks the one the request runs in.
func (s *Service) ListOwnSessions(ctx context.Context, query SessionListQuery) (SessionPage, error) {
	actor, err := identity.RequireActor(ctx)
	if err != nil {
		return SessionPage{}, err
	}

	currentSessionID, _ := identity.GetSessionID(ctx)

	limit := defaultSessionPageLimit
	if query.Limit != nil {
		limit = *query.Limit
	}

	if limit < 1 || limit > maxSessionPageLimit {
		return SessionPage{}, apierror.NewInvalidFieldsProblem([]apierror.FieldError{{
			Field:  "limit",
			Detail: fmt.Sprintf("must be between 1 and %d", maxSessionPageLimit),
		}})
	}

	var after *sessionCursor

	if query.After != nil {
		cursor, err := decodeSessionCursor(*query.After)
		if err != nil {
			return SessionPage{}, err
		}

		after = &cursor
	}

	listed, err := s.sessions.list(ctx, sessionListFilter{userID: actor.UserID, limit: limit + 1, after: after})
	if err != nil {
		return SessionPage{}, err
	}

	pageSessions := listed[:min(len(listed), limit)]
	page := SessionPage{Sessions: make([]ListedSession, 0, len(pageSessions)), NextCursor: nil}

	for _, session := range pageSessions {
		page.Sessions = append(
			page.Sessions,
			ListedSession{Session: session, IsCurrent: session.ID == currentSessionID},
		)
	}

	if len(listed) > limit {
		lastSession := pageSessions[len(pageSessions)-1]
		nextCursor := sessionCursor{lastUsedAt: lastSession.LastUsedAt, sessionID: lastSession.ID}.encode()
		page.NextCursor = &nextCursor
	}

	return page, nil
}

// SignOut ends the session the request runs in; the user's other sessions keep working.
func (s *Service) SignOut(ctx context.Context) error {
	sessionID, hasSession := identity.GetSessionID(ctx)
	if !hasSession {
		return ErrNoSession
	}

	return s.sessions.deleteByID(ctx, sessionID)
}

// SignOutEverywhere ends the requesting session too.
func (s *Service) SignOutEverywhere(ctx context.Context) error {
	actor, err := identity.RequireActor(ctx)
	if err != nil {
		return err
	}

	return s.sessions.deleteByUserID(ctx, actor.UserID)
}

// EndUserSessions runs inside the caller's transaction, so a change that rolls back ends nothing.
func (s *Service) EndUserSessions(ctx context.Context, userID uuid.UUID) error {
	return s.sessions.deleteByUserID(ctx, userID)
}
