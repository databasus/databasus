package sqlite

import (
	"strconv"
	"strings"
)

const (
	exitCodeNoSize        = 95
	exitCodeMalformedSize = 96
	exitCodeNoDirectory   = 97
	// exitCodeCannotRun is what a POSIX shell returns for a file it found but cannot run, such as one
	// in a home directory mounted noexec.
	exitCodeCannotRun = 126
)

// readerCommand runs the reader for one request in one session, as decision 5 of the design of
// SQLite backups lays out. It prints the platform and removes directories that a killed session left
// more than a day ago. Then it takes the size of the build and the build from stdin, runs the build
// from a private directory and removes the directory whatever happens. No value the user typed is
// part of it: the path reaches the reader through stdin.
//
// The login shell only has to start sh with one single-quoted word, so fish or csh run it too. That
// word therefore holds no single quote.
func readerCommand() string {
	scriptLines := []string{
		"uname -sm",
		`find "$HOME" -maxdepth 1 -name ".databasus-*" -type d -mmin +1440 -exec rm -rf {} + 2>/dev/null`,
		"IFS= read -r n || exit " + strconv.Itoa(exitCodeNoSize),
		`case $n in ""|*[!0-9]*) exit ` + strconv.Itoa(exitCodeMalformedSize) + " ;; esac",
		`d=$(mktemp -d "$HOME/.databasus-XXXXXX") || exit ` + strconv.Itoa(exitCodeNoDirectory),
		`head -c "$n" > "$d/r" && chmod 700 "$d/r" && "$d/r"`,
		"s=$?",
		`rm -rf "$d"`,
		"exit $s",
	}

	return "exec sh -c '" + strings.Join(scriptLines, "; ") + "'"
}

// livenessCommand checks the file without delivering the reader. The path arrives on stdin.
const livenessCommand = `exec sh -c 'IFS= read -r p; test -f "$p" && test -r "$p"'`
