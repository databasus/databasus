package sessions

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	defaultSessionPageLimit = 20
	maxSessionPageLimit     = 100
)

type SessionListQuery struct {
	// Limit is nil for the default page size.
	Limit *int
	// After is the cursor of the previous page, nil for the first page.
	After *string
}

type ListedSession struct {
	Session   Session
	IsCurrent bool
}

type SessionPage struct {
	Sessions []ListedSession
	// NextCursor is nil on the last page.
	NextCursor *string
}

// sessionCursor is the position after the last session of a page. The list is ordered by the last
// recorded use, newest first, and the ID orders sessions used at the same moment.
type sessionCursor struct {
	lastUsedAt time.Time
	sessionID  uuid.UUID
}

func (c sessionCursor) encode() string {
	return base64.RawURLEncoding.EncodeToString(
		[]byte(c.lastUsedAt.UTC().Format(time.RFC3339Nano) + "|" + c.sessionID.String()),
	)
}

func decodeSessionCursor(encoded string) (sessionCursor, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return sessionCursor{}, ErrInvalidCursor
	}

	lastUsedAtText, sessionIDText, isFound := strings.Cut(string(decoded), "|")
	if !isFound {
		return sessionCursor{}, ErrInvalidCursor
	}

	lastUsedAt, err := time.Parse(time.RFC3339Nano, lastUsedAtText)
	if err != nil {
		return sessionCursor{}, ErrInvalidCursor
	}

	sessionID, err := uuid.Parse(sessionIDText)
	if err != nil {
		return sessionCursor{}, ErrInvalidCursor
	}

	return sessionCursor{lastUsedAt: lastUsedAt, sessionID: sessionID}, nil
}
