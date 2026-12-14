package mysqlfamily

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"databasus-backend/internal/engines/clienttools"
	"databasus-backend/internal/lib/privatefiles"
)

// ClientConnection is what a MySQL family client tool connects with. SSLOption is the .my.cnf line
// that sets TLS, which MySQL and MariaDB spell differently.
type ClientConnection struct {
	PrivateTempDir string
	Host           string
	Port           int
	Username       string
	Password       string
	SSLOption      string
}

// clientConfigFile is a .my.cnf with the connection's credentials, read by the tool through
// --defaults-file so the password never appears in the arguments.
type clientConfigFile struct {
	dir       string
	path      string
	clientDir string
	closeDir  func() error
}

// A line break in a value would let the caller add another client option.
func writeClientConfigFile(connection ClientConnection) (*clientConfigFile, error) {
	if hasControlCharacter(connection.Host) || hasControlCharacter(connection.Username) ||
		hasControlCharacter(connection.Password) {
		return nil, ErrControlCharacterInClientConfig
	}

	dir, err := privatefiles.NewTempDirectory(connection.PrivateTempDir, "mycnf_*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}

	configFile := &clientConfigFile{dir: dir, path: filepath.Join(dir, ".my.cnf"), clientDir: "", closeDir: nil}

	content := fmt.Sprintf("[client]\nuser=%s\npassword=\"%s\"\nhost=%s\nport=%d\n%s\n",
		connection.Username,
		escapeClientConfigPassword(connection.Password),
		connection.Host,
		connection.Port,
		connection.SSLOption,
	)

	err = privatefiles.WriteCredential(configFile.path, []byte(content))
	if err != nil {
		_ = os.RemoveAll(dir)

		return nil, fmt.Errorf("failed to write .my.cnf: %w", err)
	}

	configFile.clientDir, configFile.closeDir, err = clienttools.OpenClientDirectory(dir)
	if err != nil {
		return nil, errors.Join(err, os.RemoveAll(dir))
	}
	return configFile, nil
}

func (f *clientConfigFile) getDefaultsFileArg() string {
	return "--defaults-file=" + filepath.Join(f.clientDir, filepath.Base(f.path))
}

func (f *clientConfigFile) remove() error {
	return errors.Join(f.closeDir(), os.RemoveAll(f.dir))
}

// escapeClientConfigPassword escapes a password for the double-quoted value of a .my.cnf file.
func escapeClientConfigPassword(password string) string {
	password = strings.ReplaceAll(password, "\\", "\\\\")
	password = strings.ReplaceAll(password, "\"", "\\\"")

	return password
}
