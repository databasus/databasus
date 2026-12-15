package pipeline

import "databasus-backend/internal/modules/databases"

// newEngineRegistry is the only place in the module that maps a database type to its engine. A
// physical PostgreSQL database has no entry, because it has no logical backups.
func newEngineRegistry(deps Deps) map[databases.Type]logicalEngine {
	return map[databases.Type]logicalEngine{
		databases.TypePostgresqlLogical: &postgresqlEngine{
			privateTempDir: deps.PrivateTempDir,
			databases:      deps.Databases,
			clientToolsDir: deps.ClientToolsDir,
			tempDir:        deps.TempDir,
		},
		databases.TypeMysql: &mysqlEngine{
			privateTempDir: deps.PrivateTempDir,
			databases:      deps.Databases,
			clientToolsDir: deps.ClientToolsDir,
		},
		databases.TypeMariadb: &mariadbEngine{
			privateTempDir: deps.PrivateTempDir,
			databases:      deps.Databases,
			clientToolsDir: deps.ClientToolsDir,
		},
		databases.TypeMongodb: &mongodbEngine{databases: deps.Databases, clientToolsDir: deps.ClientToolsDir},
		databases.TypeSqlite:  &sqliteEngine{databases: deps.Databases, readerBuilds: deps.SqliteReaderBuilds},
		databases.TypeFiles:   &filesEngine{databases: deps.Databases},
	}
}
