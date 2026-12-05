// Package files backs up files and directories of a server that Databasus reaches over SFTP. It only
// stats, lists, reads links and reads files there: it runs no command and writes nothing. A backup
// is one PAX tar archive compressed with gzip, and a scan counts what a backup would hold.
package files

import "databasus-backend/internal/lib/sshclient"

// Settings reach the files of one Files database. The SSH secrets are in clear text: the caller
// decrypts them right before connecting.
type Settings struct {
	SSH sshclient.Settings
	// Paths are absolute, as the SSH user sees them, in the order the user listed them.
	Paths             []string
	ExclusionPatterns []string
}
