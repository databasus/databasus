package signin

import (
	"context"

	"databasus-backend/internal/modules/users/internal/identity"
)

// SigningUpByInvitation is published inside the sign-up's transaction, after the user is created
// and before the session is issued.
type SigningUpByInvitation struct {
	User            identity.User
	InvitationToken string
}

// SigningUpByInvitationHandler runs in the sign-up's transaction, which ctx carries; an error rolls
// the new user back.
type SigningUpByInvitationHandler func(ctx context.Context, event SigningUpByInvitation) error
