// Package invitations creates, lists, checks, revokes and accepts the one-time invitation links into
// a workspace, and deletes the expired ones.
package invitations

import (
	"time"

	"github.com/google/uuid"

	"databasus-backend/internal/modules/workspaces/internal/access"
)

const invitationLifetime = 3 * 24 * time.Hour

// Invitation is a live invitation without its link; only the SHA-256 of the token is stored.
type Invitation struct {
	ID            uuid.UUID
	WorkspaceID   uuid.UUID
	Role          access.Role
	TemporaryName string
	CreatedAt     time.Time
	ExpiresAt     time.Time
}

type Creation struct {
	WorkspaceID   uuid.UUID
	Role          access.Role
	TemporaryName string
	// Email is nil when the inviter shares the link themselves.
	Email *string
}

type EmailDelivery string

const (
	EmailDeliverySent   EmailDelivery = "SENT"
	EmailDeliveryFailed EmailDelivery = "FAILED"
)

// CreatedInvitation carries the token of the link, which no other answer returns.
type CreatedInvitation struct {
	Invitation
	Token string
	// EmailDelivery is nil when the creation named no address.
	EmailDelivery *EmailDelivery
}

// CheckedInvitation is what the invitation page shows before sign-up.
type CheckedInvitation struct {
	WorkspaceName string
	TemporaryName string
}
