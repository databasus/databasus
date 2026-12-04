package verifications

import (
	pgshared "databasus-backend/internal/engines/postgresql/shared"
	"databasus-backend/internal/modules/databases"
)

type AssignedDatabase struct {
	Type               databases.Type
	PostgresqlLogical  *AssignedPostgresql
	PostgresqlPhysical *AssignedPostgresqlPhysical
}

type AssignedPostgresql struct {
	Version pgshared.Version
}

// AssignedPostgresqlPhysical is what the agent needs to start the restored cluster: the server
// version and an existing role to connect as.
type AssignedPostgresqlPhysical struct {
	Version  pgshared.Version
	Username string
}
