package app

import (
	"errors"
	"fmt"
	"os"
)

var (
	errMissingSearch           = errors.New("provide a query or tag")
	errUnknownOperation        = errors.New("unknown user API operation")
	errWrongTool               = errors.New("operation does not match the selected tool")
	errInvalidParameters       = errors.New("check the declared path and query parameters with describe_operation")
	errUnexpectedBody          = errors.New("operation does not accept a JSON body")
	ErrUnknownConsoleCommand   = errors.New("unknown console command")
	ErrFatalClientTools        = errors.New("required client tools are broken")
	ErrDevSeedNotDevelopment   = errors.New("the dev seed runs only in development")
	ErrDevSeedDatabaseRequired = errors.New("DATABASE_DSN is required for the dev seed")
)

type devSeedDatabaseError struct {
	err error
}

// Connection-driver errors can include the credentials from the DSN.
func (*devSeedDatabaseError) Error() string {
	return "connect to the internal database for the dev seed: connection failed"
}

func (e *devSeedDatabaseError) Unwrap() error {
	return e.err
}

// StorageProbeError tells the operator which paths the process could not write to and how to fix
// their permissions.
type StorageProbeError struct {
	TempFolder string
	DataFolder string
	// Err names the operation that failed.
	Err error
}

func (e *StorageProbeError) Error() string {
	return fmt.Sprintf(
		"Databasus cannot write to local storage paths %s and %s as UID %d and GID %d.\n"+
			"Failed operation: %v.\n"+
			"Set PUID and PGID or fix the mounted directory permissions: %s",
		e.TempFolder,
		e.DataFolder,
		os.Geteuid(),
		os.Getegid(),
		e.Err,
		storagePermissionsDocumentationURL,
	)
}

func (e *StorageProbeError) Unwrap() error {
	return e.Err
}
