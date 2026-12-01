package logical

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	pgshared "databasus-backend/internal/engines/postgresql/shared"
)

var (
	ErrDatabaseNameRequired = errors.New("database name is required for single database backup (pg_dump)")
	ErrCreateRoleMissing    = errors.New("current database user lacks CREATEROLE privilege")
	ErrUserNameCollision    = errors.New("failed to generate unique username")
	ErrUnsupportedVersion   = errors.New("unsupported PostgreSQL version")
	ErrUnreadableVersion    = errors.New("could not parse version")
	ErrRowLevelSecurity     = errors.New("row-level security is enabled")

	ErrDumpDatabaseNameRequired    = errors.New("database name is required for pg_dump backups")
	ErrRestoreDatabaseNameRequired = errors.New("target database name is required for pg_restore")
)

// The message is what users read on a refused save and on a failed backup, so it names neither
// FerretDB, which is only one of the gateways DocumentDB runs behind, nor the tools a backup runs.
func newDocumentDBCollectionsError() error {
	return &pgshared.ConnectionTestError{
		Code: pgshared.ConnErrDocumentDBCollections,
		Message: "This database stores DocumentDB collections, which a PostgreSQL backup cannot restore. " +
			"Add it to Databasus as MongoDB, using the address of its MongoDB-compatible gateway.",
	}
}

type ArchiveRestoreError struct {
	Err error
}

func (e *ArchiveRestoreError) Error() string {
	return e.Err.Error()
}

func (e *ArchiveRestoreError) Unwrap() error {
	return e.Err
}

type serverErrorKind int

const (
	serverErrorOther serverErrorKind = iota
	serverErrorNameTaken
	serverErrorPermissionDenied
)

// classifyServerError reads what the server reported from its SQLSTATE: 42710 duplicate_object
// when a role name is taken, 42501 insufficient_privilege when the connecting role may not do what
// it asked.
func classifyServerError(err error) serverErrorKind {
	pgErr, isPgErr := errors.AsType[*pgconn.PgError](err)
	if !isPgErr {
		return serverErrorOther
	}

	switch pgErr.Code {
	case "42710":
		return serverErrorNameTaken
	case "42501":
		return serverErrorPermissionDenied
	default:
		return serverErrorOther
	}
}
