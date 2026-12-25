package accounts

import (
	"time"

	"github.com/google/uuid"
)

type APIToken struct {
	ID        uuid.UUID `gorm:"column:id"`
	Name      string    `gorm:"column:name"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

type IssuedAPIToken struct {
	APIToken
	Token string
}

type APITokenPage struct {
	Items      []APIToken
	NextCursor *string
}
