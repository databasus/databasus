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
	// ErrSlotWalLimitMissing marks a physical source without max_slot_wal_keep_size, which a save
	// refuses with its own problem code rather than as a failed connection.
	ErrSlotWalLimitMissing = errors.New("the source has no slot WAL limit")
	// ErrSlotWalLimitNotSettable marks a source whose slot WAL limit Databasus may not set: the user
	// lacks the rights, the source is in recovery, another slot would lose its WAL, or the source
	// refuses ALTER SYSTEM.
	ErrSlotWalLimitNotSettable = errors.New("the slot WAL limit cannot be set on this source")
)

// NewInvalidSettingError is the problem of a setting the provider refuses, named by its field in the
// contract.
func NewInvalidSettingError(field, detail string) error {
	return apierror.NewInvalidFieldsProblem([]apierror.FieldError{{Field: "settings." + field, Detail: detail}})
}

// SlotWalLimitMissingError keeps the engine's own explanation as the message, so the problem detail
// does not repeat the sentinel's text in front of it.
type SlotWalLimitMissingError struct {
	Err error
}

func (e *SlotWalLimitMissingError) Error() string {
	return e.Err.Error()
}

func (e *SlotWalLimitMissingError) Unwrap() []error {
	return []error{ErrSlotWalLimitMissing, e.Err}
}
