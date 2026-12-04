package configs

import (
	"databasus-backend/internal/lib/apierror"
	"databasus-backend/internal/modules/databases"
)

// MethodRules are the parts of a config that depend on how the database is verified: its preset
// and the fields only one method allows. The verification methods supply them.
type MethodRules interface {
	GetDefaultConfig(database databases.Database) Config
	ValidateConfig(database databases.Database, config Config) []apierror.FieldError
}
