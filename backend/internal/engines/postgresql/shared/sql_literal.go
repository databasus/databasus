package shared

import "strings"

// QuoteLiteral quotes a value for a utility statement, such as CREATE USER ... PASSWORD, which
// PostgreSQL does not let take a bind parameter. Doubling the quote is enough because every
// connection sets standard_conforming_strings=on, so a backslash stays an ordinary character.
func QuoteLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
