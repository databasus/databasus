// Package files backs up files and directories of a server over SFTP, as one tar.gz archive of the
// listed paths.
package files

import "databasus-backend/internal/modules/databases/internal/providers"

type Settings struct {
	// SSHConnection reuses the tunnel settings, with IsEnabled always true: the files are reached
	// only over SSH. Its secrets follow its host and port as a tunnel's do.
	SSHConnection providers.SSHTunnelSettings
	// Paths are absolute, as the SSH user sees them, in the order the user listed them.
	Paths             []string
	ExclusionPatterns []string
}

func (Settings) GetType() providers.Type {
	return providers.TypeFiles
}
