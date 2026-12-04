// Package sqlite backs up a SQLite database on a server that Databasus reaches only over SSH. For
// each check or copy it delivers the SQLite reader to that server and runs it in one SSH session,
// and the reader deletes itself. The healthcheck checks the file with the shell alone. This package
// never imports SQLite: it talks to the reader through readerprotocol.
package sqlite

import "databasus-backend/internal/lib/sshclient"

// Settings reach one SQLite database. The SSH secrets are in clear text: the caller decrypts them
// right before connecting.
type Settings struct {
	SSH sshclient.Settings
	// FilePath is the absolute path of the database file on the SSH server.
	FilePath string
}
