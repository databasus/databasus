package invitations

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	defaultInvitationPageLimit = 20
	maxInvitationPageLimit     = 100
)

type InvitationListQuery struct {
	WorkspaceID uuid.UUID
	// Limit is nil for the default page size.
	Limit *int
	// After is the cursor of the previous page, nil for the first page.
	After *string
}

type InvitationPage struct {
	Invitations []Invitation
	// NextCursor is nil on the last page.
	NextCursor *string
}

// invitationCursor is the position after the last invitation of a page. The list is ordered by
// creation time, the oldest first, and the ID orders invitations created at the same moment.
type invitationCursor struct {
	createdAt    time.Time
	invitationID uuid.UUID
}

func (c invitationCursor) encode() string {
	return base64.RawURLEncoding.EncodeToString(
		[]byte(c.createdAt.UTC().Format(time.RFC3339Nano) + "|" + c.invitationID.String()),
	)
}

func decodeInvitationCursor(encoded string) (invitationCursor, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return invitationCursor{}, ErrInvalidCursor
	}

	createdAtText, invitationIDText, isFound := strings.Cut(string(decoded), "|")
	if !isFound {
		return invitationCursor{}, ErrInvalidCursor
	}

	createdAt, err := time.Parse(time.RFC3339Nano, createdAtText)
	if err != nil {
		return invitationCursor{}, ErrInvalidCursor
	}

	invitationID, err := uuid.Parse(invitationIDText)
	if err != nil {
		return invitationCursor{}, ErrInvalidCursor
	}

	return invitationCursor{createdAt: createdAt, invitationID: invitationID}, nil
}
