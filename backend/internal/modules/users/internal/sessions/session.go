// Package sessions keeps the sessions of signed-in browsers: one stored row per sign-in, found by the
// SHA-256 of the token in the session cookie. A session has no time limit.
package sessions

import (
	"time"

	"github.com/google/uuid"
)

const lastUseWriteInterval = 5 * time.Minute

type Session struct {
	ID          uuid.UUID `gorm:"column:id"`
	UserID      uuid.UUID `gorm:"column:user_id"`
	TokenSha256 string    `gorm:"column:token_sha256"`
	Device      Device    `gorm:"column:device"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	LastUsedAt  time.Time `gorm:"column:last_used_at"`
}

func (Session) TableName() string {
	return "users_sessions"
}

// Issued is a new session with the token that only the response that sets the cookie carries.
type Issued struct {
	Session Session
	Token   string
}

type Current struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	TokenSha256 string
	// IsUseRecorded is true when this request stored a new last use, at most once every five minutes,
	// and the cookie is renewed then.
	IsUseRecorded bool
}
