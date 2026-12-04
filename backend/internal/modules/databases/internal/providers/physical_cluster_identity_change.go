package providers

import (
	"github.com/google/uuid"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
)

// PhysicalClusterIdentityChange is the identity of a new cluster that took over a physical PostgreSQL
// database's address, such as after pg_upgrade, next to the identifier the caller last saw saved.
type PhysicalClusterIdentityChange struct {
	DatabaseID uuid.UUID
	// ExpectedSystemIdentifier is nil when the saved identity has no identifier yet.
	ExpectedSystemIdentifier *string
	SystemIdentifier         string
	Version                  pgshared.Version
	WalSegmentSizeBytes      int64
}
