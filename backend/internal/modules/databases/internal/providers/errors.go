package providers

import (
	"errors"

	"databasus-backend/internal/lib/apierror"
)

var (
	ErrUnknownDatabaseType   = errors.New("no provider is registered for the database type")
	ErrSettingsOfAnotherType = errors.New("the settings belong to a provider of another type")
	// ErrSecretUnreadable marks a stored secret that does not decrypt, which is an internal failure
	// rather than a refusal of the user's server.
	ErrSecretUnreadable = errors.New("a stored secret does not decrypt")
	// ErrVersionNotDetected marks a type whose recorded version no logical backup detects: SQLite and
	// Files have none, and a physical PostgreSQL version changes only together with its cluster
	// identity.
	ErrVersionNotDetected = errors.New("the version of this database type is not detected by a logical backup")
)

// NewInvalidSettingError is the problem of a setting the provider refuses, named by its field in the
// contract.
func NewInvalidSettingError(field, detail string) error {
	return apierror.NewInvalidFieldsProblem([]apierror.FieldError{{Field: "settings." + field, Detail: detail}})
}
