package mysqlfamily

import (
	"errors"
	"fmt"
	"strings"

	mysqldriver "github.com/go-sql-driver/mysql"
)

var (
	ErrUserNameCollision              = errors.New("failed to generate unique username")
	ErrControlCharacterInClientConfig = errors.New(
		"the host, user name and password must not contain a line break or another control character",
	)
)

// erCannotUser is ER_CANNOT_USER, which both servers return when CREATE USER names an account that
// already exists.
const erCannotUser = 1396

type serverErrorKind int

const (
	serverErrorOther serverErrorKind = iota
	serverErrorNameTaken
)

// classifyServerError reads what the server reported from its error number.
func classifyServerError(err error) serverErrorKind {
	mysqlErr, isMysqlErr := errors.AsType[*mysqldriver.MySQLError](err)
	if !isMysqlErr {
		return serverErrorOther
	}

	if mysqlErr.Number == erCannotUser {
		return serverErrorNameTaken
	}

	return serverErrorOther
}

// InvalidSettingError names a connection setting that the client tools or the driver could read as
// more than a value. Setting is the setting's name in the API.
type InvalidSettingError struct {
	Setting string
	Reason  string
}

func (e *InvalidSettingError) Error() string {
	return e.Setting + " " + e.Reason
}

// MissingIncludedTablesError names the included tables the server did not list. The server lists
// only the tables the user holds some privilege on, so a table the user cannot see looks the same as
// one that does not exist.
type MissingIncludedTablesError struct {
	SchemaName string
	TableNames []string
}

func (e *MissingIncludedTablesError) Error() string {
	return fmt.Sprintf(
		"included tables not found: %s. Each table must exist in the database and be visible to the user, "+
			"and its name must match exactly, letter case included",
		strings.Join(qualifyTableNames(e.SchemaName, e.TableNames), ", "),
	)
}
