// Package sqlite backs up one SQLite database over SSH, as a consistent copy of its file that the
// SQLite reader takes on the server.
package sqlite

import "databasus-backend/internal/modules/databases/internal/providers"

type Settings struct {
	// SSHConnection reuses the tunnel settings, with IsEnabled always true: a SQLite database is
	// reached only over SSH. Its secrets follow its host and port as a tunnel's do.
	SSHConnection providers.SSHTunnelSettings
	// FilePath is the absolute path of the database file on the SSH server.
	FilePath string
}

func (Settings) GetType() providers.Type {
	return providers.TypeSqlite
}
