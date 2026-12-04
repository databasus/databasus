package providers

import pgshared "databasus-backend/internal/engines/postgresql/shared"

// PostgresqlPhysicalVerificationSettings are the settings of a physical PostgreSQL database that a
// verification of its backups needs. None of them is a secret.
type PostgresqlPhysicalVerificationSettings struct {
	Version pgshared.Version
	// Username is the role Databasus connects as, which a restored cluster also has.
	Username string
	// WalSegmentSizeBytes is nil until the first save detects it.
	WalSegmentSizeBytes *int64
}
